package game

import (
	"encoding/binary"
	"image"
	"log"

	"cg/game/items"
	"cg/internal"

	"github.com/g70245/win"
)

type CheckTarget struct {
	X     int32
	Y     int32
	Color win.COLORREF
}

const (
	clientSubSceneOffset   = 0x24 // Relative to clientSceneAddress.
	clientMapReadySubScene = 3
)

var (
	NOWHERE_SCENE = CheckTarget{}
	NORMAL_SCENE  = CheckTarget{92, 26, COLOR_SCENE_NORMAL}
	BATTLE_SCENE  = CheckTarget{108, 10, COLOR_SCENE_BATTLE}

	MENU_STATUS           = CheckTarget{60, 468, COLOR_MENU_BUTTON_NORMAL}
	MENU_SKILL            = CheckTarget{136, 468, COLOR_MENU_BUTTON_NORMAL}
	MENU_INVENTORY        = CheckTarget{212, 468, COLOR_MENU_BUTTON_NORMAL}
	MENU_PET              = CheckTarget{288, 468, COLOR_MENU_BUTTON_NORMAL}
	MENU_CONTACT          = CheckTarget{366., 468, COLOR_MENU_BUTTON_CONTACT}
	MENU_ESC              = CheckTarget{514, 468, COLOR_MENU_BUTTON_NORMAL}
	MENU_STATUS_POPOUT    = CheckTarget{60, 468, COLOR_MENU_BUTTON_POPOUT}
	MENU_SKILL_POPOUT     = CheckTarget{136, 468, COLOR_MENU_BUTTON_POPOUT}
	MENU_INVENTORY_POPOUT = CheckTarget{212, 468, COLOR_MENU_BUTTON_POPOUT}
	MENU_PET_POPOUT       = CheckTarget{288, 468, COLOR_MENU_BUTTON_PET_POPOUT}
	MENU_CONTACT_POPOUT   = CheckTarget{366., 468, COLOR_MENU_BUTTON_POPOUT}
	MENU_ESC_POPOUT       = CheckTarget{514, 468, COLOR_MENU_BUTTON_POPOUT}

	NORMAL_WINDOW_ITEM_MONEY_PIVOT = CheckTarget{354, 134, COLOR_NS_INVENTORY_PIVOT}
)

func IsBattleScene(hWnd win.HWND) bool {
	return GetScene(hWnd) == BATTLE_SCENE
}

func GetScene(hWnd win.HWND) CheckTarget {
	return getSceneWith(hWnd, internal.ReadMemoryAtAddress, internal.GetColor)
}

func getSceneWith(hWnd win.HWND, readMemory func(win.HWND, uint32, uint) ([]byte, error), getColor func(win.HWND, int32, int32) win.COLORREF) CheckTarget {
	scene, err := readMemory(hWnd, clientSceneAddress, clientSubSceneOffset+4)
	if err == nil {
		switch binary.LittleEndian.Uint32(scene) {
		case ClientMapScene:
			if binary.LittleEndian.Uint32(scene[clientSubSceneOffset:]) == clientMapReadySubScene {
				return NORMAL_SCENE
			}
		case ClientBattleScene:
			return BATTLE_SCENE
		}
		return NOWHERE_SCENE
	}

	if getColor(hWnd, NORMAL_SCENE.X, NORMAL_SCENE.Y) == NORMAL_SCENE.Color {
		return NORMAL_SCENE
	}
	if getColor(hWnd, BATTLE_SCENE.X, BATTLE_SCENE.Y) == BATTLE_SCENE.Color {
		return BATTLE_SCENE
	}
	return NOWHERE_SCENE
}

func GetItemWindowPos(hWnd win.HWND) (int32, int32, bool) {
	internal.MoveCursorToNowhere(hWnd)
	x := NORMAL_WINDOW_ITEM_MONEY_PIVOT.X
	for x <= NORMAL_WINDOW_ITEM_MONEY_PIVOT.X+34 {
		y := NORMAL_WINDOW_ITEM_MONEY_PIVOT.Y
		for y <= NORMAL_WINDOW_ITEM_MONEY_PIVOT.Y+54 {
			if internal.GetColor(hWnd, x, y) == NORMAL_WINDOW_ITEM_MONEY_PIVOT.Color {
				return x, y + 20, true
			}
			y += 1
		}
		x += 1
	}
	return 0, 0, false
}

func IsAnyInventorySlotFree(hWnd win.HWND, px, py int32) bool {
	internal.MoveCursorToNowhere(hWnd)
	x := px
	y := py
	var i, j int32

	for i = 0; i < 5; i++ {
		for j = 0; j < 4; j++ {
			if IsInventorySlotFree(hWnd, x+i*ITEM_COL_LEN, y+j*ITEM_COL_LEN) {
				return true
			}
		}
	}

	return false
}

func AreMoreThanTwoInventorySlotsFree(hWnd win.HWND, px, py int32) bool {
	internal.MoveCursorToNowhere(hWnd)
	x := px
	y := py

	counter := 0
	var i, j int32

	for i = 0; i < 5; i++ {
		for j = 0; j < 4; j++ {
			if IsInventorySlotFree(hWnd, x+i*ITEM_COL_LEN, y+j*ITEM_COL_LEN) {
				counter++
			}
		}
	}

	return counter > 2
}

func IsInventorySlotFree(hWnd win.HWND, px, py int32) bool {
	x := px
	for x < px+30 {
		y := py
		for y < py+30 {
			if internal.GetColor(hWnd, x, y) != COLOR_NS_INVENTORY_SLOT_EMPTY {
				return false
			}
			y += 5
		}
		x += 5
	}
	return true
}

func GetItemPos(hWnd win.HWND, px, py int32, color win.COLORREF, fallbackGranularity int32) (int32, int32, bool) {
	internal.MoveCursorToNowhere(hWnd)

	capture, err := internal.CaptureClientArea(hWnd, 0, 0, GAME_WIDTH, GAME_HEIGHT)
	if err == nil {
		return getItemPosFromCapture(capture, px, py, color, 1)
	}

	log.Printf("# Handle %v cannot capture client area for item detection: %v; using pixel fallback", hWnd, err)
	return getItemPosFromWindow(hWnd, px, py, color, fallbackGranularity)
}

func getItemPosFromCapture(capture *image.RGBA, px, py int32, color win.COLORREF, granularity int32) (int32, int32, bool) {
	if capture == nil || granularity <= 0 {
		return 0, 0, false
	}

	x := px
	y := py
	var i, j int32

	for j = 0; j < 4; j++ {
		for i = 0; i < 5; i++ {
			if tx, ty, found := searchCapturedSlotForColor(capture, x+i*ITEM_COL_LEN, y+j*ITEM_COL_LEN, color, granularity); found {
				return tx, ty, found
			}
		}
	}

	return 0, 0, false
}

func searchCapturedSlotForColor(capture *image.RGBA, px, py int32, color win.COLORREF, granularity int32) (int32, int32, bool) {
	bounds := capture.Bounds()
	expectedRed := byte(color)
	expectedGreen := byte(color >> 8)
	expectedBlue := byte(color >> 16)
	disabledRed := byte(items.COLOR_ITEM_CAN_NOT_BE_USED)
	disabledGreen := byte(items.COLOR_ITEM_CAN_NOT_BE_USED >> 8)
	disabledBlue := byte(items.COLOR_ITEM_CAN_NOT_BE_USED >> 16)

	for x := px; x < px+30; x += granularity {
		for y := py; y < py+30; y += granularity {
			if !image.Pt(int(x), int(y)).In(bounds) {
				continue
			}

			offset := capture.PixOffset(int(x), int(y))
			red := capture.Pix[offset]
			green := capture.Pix[offset+1]
			blue := capture.Pix[offset+2]
			if red == expectedRed && green == expectedGreen && blue == expectedBlue {
				return x, y, true
			} else if red == disabledRed && green == disabledGreen && blue == disabledBlue {
				return 0, 0, false
			}
		}
	}
	return 0, 0, false
}

func getItemPosFromWindow(hWnd win.HWND, px, py int32, color win.COLORREF, granularity int32) (int32, int32, bool) {
	if granularity <= 0 {
		return 0, 0, false
	}

	var i, j int32
	for j = 0; j < 4; j++ {
		for i = 0; i < 5; i++ {
			if tx, ty, found := searchSlotForColor(hWnd, px+i*ITEM_COL_LEN, py+j*ITEM_COL_LEN, color, granularity); found {
				return tx, ty, found
			}
		}
	}

	return 0, 0, false
}

func searchSlotForColor(hWnd win.HWND, px, py int32, color win.COLORREF, granularity int32) (int32, int32, bool) {
	x := px
	for x < px+30 {
		y := py
		for y < py+30 {
			currentColor := internal.GetColor(hWnd, x, y)
			if currentColor == color {
				return x, y, true
			} else if currentColor == items.COLOR_ITEM_CAN_NOT_BE_USED {
				return 0, 0, false
			}
			y += granularity
		}
		x += granularity
	}
	return 0, 0, false
}

func IsInventoryFullWithoutClosingAllWindows(hWnd win.HWND) bool {
	defer SwitchWindow(hWnd, 0x45)
	SwitchWindow(hWnd, 0x45)

	if px, py, ok := GetItemWindowPos(hWnd); ok {
		return !IsAnyInventorySlotFree(hWnd, px, py)
	}
	return false
}

func GetMapName(hWnd win.HWND) string {
	return internal.ReadMemoryString(hWnd, MEMORY_MAP_NAME, 32)
}

func GetMapCode(hWnd win.HWND) uint32 {
	return internal.ReadMemoryUint32(hWnd, MEMORY_MAP_CODE)
}

type GamePos struct {
	X, Y float64
}

func GetCurrentGamePos(hWnd win.HWND) GamePos {
	fx := internal.ReadMemoryFloat32(hWnd, MEMORY_MAP_POS_X, 32)
	fy := internal.ReadMemoryFloat32(hWnd, MEMORY_MAP_POS_Y, 32)
	return GamePos{float64(fx / 64), float64(fy / 64)}
}

func CheckAreaColor(hWnd win.HWND, originX, originY, destinationX, destinationY int32, expectedColor win.COLORREF) bool {
	return internal.AreaContainsColor(hWnd, originX, originY, destinationX, destinationY, expectedColor)
}
