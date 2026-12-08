package game

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"testing"

	"cg/game/items"

	"github.com/g70245/win"
)

func TestGetSceneUsesMemoryWhenReadable(t *testing.T) {
	for _, tc := range []struct {
		name     string
		scene    uint32
		subScene uint32
		want     CheckTarget
	}{
		{"map ready", CLIENT_SCENE_MAP, 3, NORMAL_SCENE},
		{"battle entry while still on map", CLIENT_SCENE_MAP, 5, NOWHERE_SCENE},
		{"map return delay", CLIENT_SCENE_MAP, 11, NOWHERE_SCENE},
		{"map return animation", CLIENT_SCENE_MAP, 2, NOWHERE_SCENE},
		{"map return setup", CLIENT_SCENE_MAP, 20, NOWHERE_SCENE},
		{"map warp", CLIENT_SCENE_MAP, 201, NOWHERE_SCENE},
		{"battle entry", CLIENT_SCENE_BATTLE, 0, BATTLE_SCENE},
		{"battle round resolution", CLIENT_SCENE_BATTLE, 2, BATTLE_SCENE},
		{"unknown scene with ready map subscene", 0, 3, NOWHERE_SCENE},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const hWnd win.HWND = 42
			readMemory := func(window win.HWND, address uint32, size uint) ([]byte, error) {
				if window != hWnd || address != MEMORY_CLIENT_SCENE || size != 0x28 {
					t.Fatalf("readMemory(%v, %#x, %d), want (%v, %#x, 40)", window, address, size, hWnd, MEMORY_CLIENT_SCENE)
				}
				data := make([]byte, size)
				binary.LittleEndian.PutUint32(data, tc.scene)
				binary.LittleEndian.PutUint32(data[0x24:], tc.subScene)
				return data, nil
			}
			getColor := func(win.HWND, int32, int32) win.COLORREF {
				t.Fatal("read scene pixel after successful memory read")
				return 0
			}
			if got := getSceneWith(hWnd, readMemory, getColor); got != tc.want {
				t.Fatalf("scene = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGetSceneFallsBackToPixelsOnReadError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		colors []win.COLORREF
		want   CheckTarget
	}{
		{"map first", []win.COLORREF{NORMAL_SCENE.Color}, NORMAL_SCENE},
		{"battle second", []win.COLORREF{0, BATTLE_SCENE.Color}, BATTLE_SCENE},
		{"neither matches", []win.COLORREF{0, 0}, NOWHERE_SCENE},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const hWnd win.HWND = 42
			readMemory := func(win.HWND, uint32, uint) ([]byte, error) {
				return nil, errors.New("cannot read process memory")
			}
			var reads int
			pixels := []CheckTarget{NORMAL_SCENE, BATTLE_SCENE}
			getColor := func(window win.HWND, x, y int32) win.COLORREF {
				if reads >= len(tc.colors) || window != hWnd || x != pixels[reads].X || y != pixels[reads].Y {
					t.Fatalf("unexpected scene pixel read %d at (%d, %d) in window %v", reads+1, x, y, window)
				}
				color := tc.colors[reads]
				reads++
				return color
			}
			if got := getSceneWith(hWnd, readMemory, getColor); got != tc.want || reads != len(tc.colors) {
				t.Fatalf("scene = %v after %d pixel reads, want %v after %d reads", got, reads, tc.want, len(tc.colors))
			}
		})
	}
}

func TestGetItemPosFromCapture(t *testing.T) {
	const (
		originX     int32        = 100
		originY     int32        = 120
		targetColor win.COLORREF = items.COLOR_ITEM_POTION
	)

	tests := []struct {
		name        string
		granularity int32
		prepare     func(*image.RGBA)
		wantX       int32
		wantY       int32
		wantFound   bool
	}{
		{
			name:        "finds an item at granularity one",
			granularity: 1,
			prepare: func(capture *image.RGBA) {
				setCaptureColor(capture, originX+1, originY+1, targetColor)
			},
			wantX:     originX + 1,
			wantY:     originY + 1,
			wantFound: true,
		},
		{
			name:        "coarser granularity can skip the item pixel",
			granularity: 2,
			prepare: func(capture *image.RGBA) {
				setCaptureColor(capture, originX+1, originY+1, targetColor)
			},
		},
		{
			name:        "returns the first matching inventory slot",
			granularity: 1,
			prepare: func(capture *image.RGBA) {
				setCaptureColor(capture, originX+ITEM_COL_LEN+4, originY+3, targetColor)
				setCaptureColor(capture, originX+2*ITEM_COL_LEN+4, originY+3, targetColor)
			},
			wantX:     originX + ITEM_COL_LEN + 4,
			wantY:     originY + 3,
			wantFound: true,
		},
		{
			name:        "skips a disabled slot and searches the next slot",
			granularity: 1,
			prepare: func(capture *image.RGBA) {
				setCaptureColor(capture, originX, originY, items.COLOR_ITEM_CAN_NOT_BE_USED)
				setCaptureColor(capture, originX+1, originY, targetColor)
				setCaptureColor(capture, originX+ITEM_COL_LEN+2, originY+2, targetColor)
			},
			wantX:     originX + ITEM_COL_LEN + 2,
			wantY:     originY + 2,
			wantFound: true,
		},
		{
			name:        "returns not found when no item matches",
			granularity: 1,
			prepare:     func(*image.RGBA) {},
		},
		{
			name:        "rejects non-positive granularity",
			granularity: 0,
			prepare: func(capture *image.RGBA) {
				setCaptureColor(capture, originX, originY, targetColor)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			capture := image.NewRGBA(image.Rect(0, 0, GAME_WIDTH, GAME_HEIGHT))
			test.prepare(capture)

			gotX, gotY, gotFound := getItemPosFromCapture(capture, originX, originY, targetColor, test.granularity)
			if gotX != test.wantX || gotY != test.wantY || gotFound != test.wantFound {
				t.Fatalf("getItemPosFromCapture() = (%d, %d, %t), want (%d, %d, %t)", gotX, gotY, gotFound, test.wantX, test.wantY, test.wantFound)
			}
		})
	}
}

func TestGetItemPosFromCaptureHandlesNilCapture(t *testing.T) {
	if x, y, found := getItemPosFromCapture(nil, 0, 0, items.COLOR_ITEM_POTION, 1); x != 0 || y != 0 || found {
		t.Fatalf("getItemPosFromCapture(nil) = (%d, %d, %t), want (0, 0, false)", x, y, found)
	}
}

func setCaptureColor(capture *image.RGBA, x, y int32, colorRef win.COLORREF) {
	capture.SetRGBA(int(x), int(y), color.RGBA{
		R: byte(colorRef),
		G: byte(colorRef >> 8),
		B: byte(colorRef >> 16),
		A: 0xff,
	})
}
