package battle

import (
	"image"
	"log"
	"slices"
	"time"

	"cg/game"
	"cg/game/enum/enemy"
	"cg/internal"

	"github.com/g70245/win"
)

var (
	MON_POS_T_1 = game.CheckTarget{X: 26, Y: 238, Color: game.COLOR_ANY}
	MON_POS_T_2 = game.CheckTarget{X: 92, Y: 204, Color: game.COLOR_ANY}
	MON_POS_T_3 = game.CheckTarget{X: 162, Y: 171, Color: game.COLOR_ANY}
	MON_POS_T_4 = game.CheckTarget{X: 225, Y: 133, Color: game.COLOR_ANY}
	MON_POS_T_5 = game.CheckTarget{X: 282, Y: 94, Color: game.COLOR_ANY}
	MON_POS_B_1 = game.CheckTarget{X: 93, Y: 289, Color: game.COLOR_ANY}
	MON_POS_B_2 = game.CheckTarget{X: 156, Y: 254, Color: game.COLOR_ANY}
	MON_POS_B_3 = game.CheckTarget{X: 216, Y: 218, Color: game.COLOR_ANY}
	MON_POS_B_4 = game.CheckTarget{X: 284, Y: 187, Color: game.COLOR_ANY}
	MON_POS_B_5 = game.CheckTarget{X: 343, Y: 148, Color: game.COLOR_ANY}

	PLAYER_L_1_C = game.CheckTarget{X: 329, Y: 431, Color: game.COLOR_ANY}
	PLAYER_L_2_C = game.CheckTarget{X: 394, Y: 396, Color: game.COLOR_ANY}
	PLAYER_L_3_C = game.CheckTarget{X: 459, Y: 361, Color: game.COLOR_ANY}
	PLAYER_L_4_C = game.CheckTarget{X: 524, Y: 326, Color: game.COLOR_ANY}
	PLAYER_L_5_C = game.CheckTarget{X: 589, Y: 291, Color: game.COLOR_ANY}
	PLAYER_L_1_P = game.CheckTarget{X: 269, Y: 386, Color: game.COLOR_ANY}
	PLAYER_L_2_P = game.CheckTarget{X: 333, Y: 350, Color: game.COLOR_ANY}
	PLAYER_L_3_P = game.CheckTarget{X: 397, Y: 314, Color: game.COLOR_ANY}
	PLAYER_L_4_P = game.CheckTarget{X: 460, Y: 277, Color: game.COLOR_ANY}
	PLAYER_L_5_P = game.CheckTarget{X: 524, Y: 241, Color: game.COLOR_ANY}

	allPlayers    = []game.CheckTarget{PLAYER_L_1_C, PLAYER_L_2_C, PLAYER_L_3_C, PLAYER_L_4_C, PLAYER_L_5_C, PLAYER_L_1_P, PLAYER_L_2_P, PLAYER_L_3_P, PLAYER_L_4_P, PLAYER_L_5_P}
	allCharacters = []game.CheckTarget{PLAYER_L_1_C, PLAYER_L_2_C, PLAYER_L_3_C, PLAYER_L_4_C, PLAYER_L_5_C}
	allPets       = []game.CheckTarget{PLAYER_L_1_P, PLAYER_L_2_P, PLAYER_L_3_P, PLAYER_L_4_P, PLAYER_L_5_P}

	F4_W                  = []game.CheckTarget{MON_POS_T_5, MON_POS_B_5, MON_POS_T_4, MON_POS_B_4, MON_POS_B_3, MON_POS_T_3, MON_POS_T_2, MON_POS_B_2, MON_POS_T_1, MON_POS_B_1}
	F4_P                  = []game.CheckTarget{MON_POS_B_3, MON_POS_T_5, MON_POS_B_5, MON_POS_T_4, MON_POS_B_4, MON_POS_T_3, MON_POS_T_2, MON_POS_B_2, MON_POS_T_1, MON_POS_B_1}
	EnemyEnumMap          = map[enemy.Position]game.CheckTarget{enemy.T1: MON_POS_T_1, enemy.T2: MON_POS_T_2, enemy.T3: MON_POS_T_3, enemy.T4: MON_POS_T_4, enemy.T5: MON_POS_T_5, enemy.B1: MON_POS_B_1, enemy.B2: MON_POS_B_2, enemy.B3: MON_POS_B_3, enemy.B4: MON_POS_B_4, enemy.B5: MON_POS_B_5}
	tShapedEnemyNeighbors = map[game.CheckTarget][]game.CheckTarget{
		MON_POS_T_1: {MON_POS_T_2, MON_POS_B_1},
		MON_POS_T_2: {MON_POS_T_1, MON_POS_T_3, MON_POS_B_2},
		MON_POS_T_3: {MON_POS_T_2, MON_POS_T_4, MON_POS_B_3},
		MON_POS_T_4: {MON_POS_T_3, MON_POS_T_5, MON_POS_B_4},
		MON_POS_T_5: {MON_POS_T_4, MON_POS_B_5},
		MON_POS_B_1: {MON_POS_B_2, MON_POS_T_1},
		MON_POS_B_2: {MON_POS_B_1, MON_POS_B_3, MON_POS_T_2},
		MON_POS_B_3: {MON_POS_B_2, MON_POS_B_4, MON_POS_T_3},
		MON_POS_B_4: {MON_POS_B_3, MON_POS_B_5, MON_POS_T_4},
		MON_POS_B_5: {MON_POS_B_4, MON_POS_T_5},
	}
)

const (
	FLAWLES1_2E1_2A1_2ETRIES    = 5
	FLAWLES1_2E1_2ETR1_2NTERVAL = 50 * time.Millisecond
)

var flawlessPetColors = []win.COLORREF{
	COLOR_BATTLE_FLAWLESS_PET_MORNING,
	COLOR_BATTLE_FLAWLESS_PET_DAY,
	COLOR_BATTLE_FLAWLESS_PET_DUSK,
	COLOR_BATTLE_FLAWLESS_PET_NIGHT,
}

// The actor table starts each row at its center. Click positions run left to right.
var enemyTargetPositions = [game.BATTLE_ENEMY_SLOT_COUNT]struct {
	slot   int
	target game.CheckTarget
}{
	{14, MON_POS_T_1}, {12, MON_POS_T_2}, {10, MON_POS_T_3}, {11, MON_POS_T_4}, {13, MON_POS_T_5},
	{19, MON_POS_B_1}, {17, MON_POS_B_2}, {15, MON_POS_B_3}, {16, MON_POS_B_4}, {18, MON_POS_B_5},
}

func livingEnemyTargets(living [game.BATTLE_ENEMY_SLOT_COUNT]bool) []game.CheckTarget {
	var targets []game.CheckTarget
	for _, position := range enemyTargetPositions {
		if living[position.slot-game.BATTLE_ENEMY_SLOT_START] {
			targets = append(targets, position.target)
		}
	}
	return targets
}

func customEnemyTargets(custom, living []game.CheckTarget) []game.CheckTarget {
	var targets []game.CheckTarget
	for _, target := range custom {
		if slices.Contains(living, target) {
			targets = append(targets, target)
		}
	}
	return targets
}

// searchFlawlessPetByCapture retains the previous screenshot detector for rollback.
// The active Flawless Pet path uses game.HasFlawlessPet without a capture fallback.
func (s *ActionState) searchFlawlessPetByCapture(checkTargets []game.CheckTarget) bool {
	if len(checkTargets) == 0 {
		return false
	}

	captureFailureLogged := false
	for attempt := 0; attempt < FLAWLES1_2E1_2A1_2ETRIES; attempt++ {
		capture, err := internal.CaptureClientArea(s.hWnd, 0, 0, game.GAME_WIDTH, game.GAME_HEIGHT)
		if err != nil && !captureFailureLogged {
			log.Printf("# Handle %v cannot capture battle scene for flawless pet detection: %v; using pixel fallback", s.hWnd, err)
			captureFailureLogged = true
		}

		if err == nil {
			if captureContainsFlawlessPetColor(capture) {
				return true
			}
		}

		if err != nil {
			for i := range checkTargets {
				originX := checkTargets[i].X - 38
				originY := checkTargets[i].Y - 10
				destinationX := checkTargets[i].X + 26
				destinationY := checkTargets[i].Y + 18

				if windowContainsFlawlessPetColor(s.hWnd, originX, originY, destinationX, destinationY) {
					return true
				}
			}
		}

		if attempt+1 < FLAWLES1_2E1_2A1_2ETRIES {
			time.Sleep(FLAWLES1_2E1_2ETR1_2NTERVAL)
		}
	}
	return false
}

func captureContainsFlawlessPetColor(capture *image.RGBA) bool {
	if capture == nil {
		return false
	}

	bounds := capture.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		return false
	}

	for y := 0; y < height; y++ {
		maxX := width - 1
		if height > 1 {
			maxX = (width - 1) * (height - 1 - y) / (height - 1)
		}

		offset := capture.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		for x := 0; x <= maxX; x++ {
			actualColor := win.COLORREF(capture.Pix[offset]) |
				win.COLORREF(capture.Pix[offset+1])<<8 |
				win.COLORREF(capture.Pix[offset+2])<<16
			for _, expectedColor := range flawlessPetColors {
				if actualColor == expectedColor {
					return true
				}
			}
			offset += 4
		}
	}
	return false
}

func windowContainsFlawlessPetColor(hWnd win.HWND, originX, originY, destinationX, destinationY int32) bool {
	for _, expectedColor := range flawlessPetColors {
		if game.CheckAreaColor(hWnd, originX, originY, destinationX, destinationY, expectedColor) {
			return true
		}
	}
	return false
}
