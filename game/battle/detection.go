package battle

import (
	"fmt"
	"image"
	"log"
	"time"

	"cg/game"
	"cg/internal"

	"github.com/g70245/win"
)

const (
	DURATION_DID_MISS_SKILL_WAITING     = 80 * time.Millisecond
	DRUATION_IS_ON_RIDE                 = 80 * time.Millisecond
	DURATION_BATTLE_RESULT_DISAPPEARING = 2 * time.Second
)

var (
	BATTLE_COMMAND_ATTACK  = game.CheckTarget{X: 386, Y: 28, Color: game.COLOR_ANY}
	BATTLE_COMMAND_DEFENCE = game.CheckTarget{X: 386, Y: 54, Color: game.COLOR_ANY}
	BATTLE_COMMAND_SKILL   = game.CheckTarget{X: 450, Y: 28, Color: game.COLOR_ANY}
	BATTLE_COMMAND_ITEM    = game.CheckTarget{X: 450, Y: 54, Color: game.COLOR_ANY}
	BATTLE_COMMAND_PET     = game.CheckTarget{X: 524, Y: 28, Color: game.COLOR_ANY}
	BATTLE_COMMAND_MOVE    = game.CheckTarget{X: 524, Y: 54, Color: game.COLOR_ANY}
	BATTLE_COMMAND_ESCAPE  = game.CheckTarget{X: 594, Y: 54, Color: game.COLOR_ANY}

	BATTLE_COMMAND_PET_SKILL_RIDING = game.CheckTarget{X: 524, Y: 54, Color: game.COLOR_ANY}
	BATTLE_COMMAND_PET_SKILL_ESCAPE = game.CheckTarget{X: 594, Y: 54, Color: game.COLOR_ANY}

	BATTLE_STAGE_CHARACTER = game.CheckTarget{X: 594, Y: 28, Color: COLOR_BATTLE_STAGE_CHARACTER}
	BATTLE_STAGE_PET       = game.CheckTarget{X: 594, Y: 28, Color: COLOR_BATTLE_STAGE_PET}

	BATTLE_WINDOW_SKILL_FIRST       = game.CheckTarget{X: 154, Y: 132, Color: game.COLOR_WINDOW_SKILL_UNSELECTED}
	BATTLE_WINDOW_PET_RECALL_BUTTON = game.CheckTarget{X: 384, Y: 280, Color: game.COLOR_ANY}

	BATTLE_INVENTORY_MONEY_PIVOT = game.CheckTarget{X: 196, Y: 114, Color: COLOR_BS_INVENTORY_PIVOT}
)

func (s *ActionState) isBattleCommandEnable(checkTarget game.CheckTarget) bool {
	internal.MoveCursorToNowhere(s.hWnd)
	return internal.GetColor(s.hWnd, checkTarget.X, checkTarget.Y) == COLOR_BATTLE_COMMAND_ENABLE
}

func (s *ActionState) isCharacterStageStable() bool {
	internal.MoveCursorToNowhere(s.hWnd)
	return internal.GetColor(s.hWnd, BATTLE_STAGE_CHARACTER.X, BATTLE_STAGE_CHARACTER.Y) == BATTLE_STAGE_CHARACTER.Color
}

func (s *ActionState) isPetStageStable() bool {
	internal.MoveCursorToNowhere(s.hWnd)
	return internal.GetColor(s.hWnd, BATTLE_STAGE_PET.X, BATTLE_STAGE_PET.Y) == BATTLE_STAGE_PET.Color
}

func (s *ActionState) isPetSkillWindowOpened() bool {
	return internal.GetColor(s.hWnd, BATTLE_COMMAND_ESCAPE.X, BATTLE_COMMAND_ESCAPE.Y) == COLOR_BATTLE_COMMAND_ENABLE
}

func (s *ActionState) isCharacterActionSuccessful() bool {
	internal.MoveCursorToNowhere(s.hWnd)
	return internal.GetColor(s.hWnd, BATTLE_STAGE_CHARACTER.X, BATTLE_STAGE_CHARACTER.Y) != BATTLE_STAGE_CHARACTER.Color
}

func (s *ActionState) isPetActionSuccessful() bool {
	internal.MoveCursorToNowhere(s.hWnd)
	return internal.GetColor(s.hWnd, BATTLE_STAGE_PET.X, BATTLE_STAGE_PET.Y) != BATTLE_STAGE_PET.Color
}

func (s *ActionState) getSkillWindowPos() (int32, int32, bool) {
	internal.MoveCursorToNowhere(s.hWnd)
	capture, err := internal.CaptureClientArea(s.hWnd, 0, 0, game.GAME_WIDTH, game.GAME_HEIGHT)
	if err != nil {
		log.Printf("# Handle %v cannot capture battle skill window for position detection: %v", s.hWnd, err)
		return 0, 0, false
	}

	return getSkillWindowPosFromCapture(capture)
}

func (s *ActionState) getInventoryPos() (int32, int32, bool) {
	internal.MoveCursorToNowhere(s.hWnd)
	capture, err := internal.CaptureClientArea(s.hWnd, 0, 0, game.GAME_WIDTH, game.GAME_HEIGHT)
	if err != nil {
		log.Printf("# Handle %v cannot capture battle inventory window for position detection: %v", s.hWnd, err)
		return 0, 0, false
	}

	return getInventoryPosFromCapture(capture)
}

func getSkillWindowPosFromCapture(capture *image.RGBA) (int32, int32, bool) {
	return internal.RGBAFindColor(
		capture,
		BATTLE_WINDOW_SKILL_FIRST.X,
		BATTLE_WINDOW_SKILL_FIRST.Y,
		164,
		232,
		BATTLE_WINDOW_SKILL_FIRST.Color,
		1,
	)
}

func getInventoryPosFromCapture(capture *image.RGBA) (int32, int32, bool) {
	x, y, found := internal.RGBAFindColor(
		capture,
		BATTLE_INVENTORY_MONEY_PIVOT.X,
		BATTLE_INVENTORY_MONEY_PIVOT.Y,
		BATTLE_INVENTORY_MONEY_PIVOT.X+50,
		BATTLE_INVENTORY_MONEY_PIVOT.Y+50,
		BATTLE_INVENTORY_MONEY_PIVOT.Color,
		1,
	)
	if !found {
		return 0, 0, false
	}

	return x - 78, y + 20, true
}

func (s *ActionState) isBattleCommandStuck() bool {
	return s.isBattleCommandEnable(BATTLE_COMMAND_SKILL) ||
		s.isBattleCommandEnable(BATTLE_COMMAND_ITEM) ||
		s.isBattleCommandEnable(BATTLE_COMMAND_PET)
}

func (s *ActionState) isInventoryStillOpened(x, y int32) bool {
	return internal.GetColor(s.hWnd, x+78, y-20) == BATTLE_INVENTORY_MONEY_PIVOT.Color
}

func (s *ActionState) didCharacterMissSkill(x, y int32) bool {
	internal.MoveCursorToNowhere(s.hWnd)
	time.Sleep(DURATION_DID_MISS_SKILL_WAITING)
	return internal.GetColor(s.hWnd, x, y+16*10) == game.COLOR_WINDOW_SKILL_BOTTOM_SPACE
}

func (s *ActionState) didPetMissSkill() bool {
	return internal.GetColor(s.hWnd, BATTLE_COMMAND_PET_SKILL_ESCAPE.X, BATTLE_COMMAND_PET_SKILL_ESCAPE.Y) == COLOR_BATTLE_COMMAND_ENABLE
}

func (s *ActionState) didOnRideMissSkill() bool {
	return internal.GetColor(s.hWnd, BATTLE_COMMAND_PET_SKILL_RIDING.X, BATTLE_COMMAND_PET_SKILL_RIDING.Y) == COLOR_BATTLE_COMMAND_ENABLE
}

func (s *ActionState) isOnRide() bool {
	steps, err := game.ReadRidingSteps(s.hWnd)
	if err == nil {
		return steps > 0
	}

	internal.MoveCursorToNowhere(s.hWnd)
	time.Sleep(DRUATION_IS_ON_RIDE)

	return internal.GetColor(s.hWnd, BATTLE_COMMAND_PET_SKILL_ESCAPE.X, BATTLE_COMMAND_PET_SKILL_ESCAPE.Y) == COLOR_BATTLE_COMMAND_DISABLE &&
		(internal.GetColor(s.hWnd, BATTLE_COMMAND_PET_SKILL_RIDING.X, BATTLE_COMMAND_PET_SKILL_RIDING.Y) == COLOR_BATTLE_COMMAND_DISABLE ||
			internal.GetColor(s.hWnd, BATTLE_COMMAND_PET_SKILL_RIDING.X, BATTLE_COMMAND_PET_SKILL_RIDING.Y) == COLOR_BATTLE_COMMAND_ENABLE)
}

func (s *ActionState) canRecall() bool {
	internal.MoveCursorToNowhere(s.hWnd)

	return internal.GetColor(s.hWnd, BATTLE_WINDOW_PET_RECALL_BUTTON.X, BATTLE_WINDOW_PET_RECALL_BUTTON.Y) == COLOR_BATTLE_RECALL_BUTTON
}

func (s *ActionState) isHealthLowerThan(ratio float32, checkTarget *game.CheckTarget) bool {
	healthPoint := int32(ratio*30) + checkTarget.X

	return internal.GetColor(s.hWnd, checkTarget.X-2, checkTarget.Y-2) == COLOR_BATTLE_STATUS_PIVOT &&
		internal.GetColor(s.hWnd, healthPoint+1, checkTarget.Y) != COLOR_BATTLE_BLOOD_UPPER
}

func isRatioLowerThan(current, maximum uint32, ratio float32) (bool, error) {
	if maximum == 0 {
		return false, fmt.Errorf("maximum value is zero")
	}
	return float32(current)/float32(maximum) < ratio, nil
}

func (s *ActionState) needsSelfHeal(role game.BattleAllyRole, ratio float32) (bool, error) {
	hp, err := game.ReadOwnBattleHP(s.hWnd, role)
	if err != nil {
		return false, err
	}
	below, err := isRatioLowerThan(hp.CurrentHP, hp.MaximumHP, ratio)
	return hp.CurrentHP > 0 && below, err
}

func (s *ActionState) searchSingleHealTarget(ratio float32) (*game.CheckTarget, bool, error) {
	formation, err := readHealFormation(s.hWnd)
	if err != nil {
		return nil, false, err
	}

	index, ok := findSingleHealTarget(formation, ratio)
	if !ok {
		return nil, false, nil
	}
	return &allPlayers[index], true, nil
}

func findSingleHealTarget(formation [game.BATTLE_ALLY_SLOT_COUNT]game.BattleAlly, ratio float32) (int, bool) {
	const CRITICAL_HP_PERCENT = 25
	lowest := -1
	lowestCritical := -1
	lowestCriticalCharacter := -1
	criticalRoleUnknown := false

	for index, ally := range formation {
		if ally.CurrentHP == 0 || ally.MaximumHP == 0 {
			continue
		}
		belowThreshold, _ := isRatioLowerThan(ally.CurrentHP, ally.MaximumHP, ratio)
		if !belowThreshold {
			continue
		}

		lowest = lowerHPSlot(formation[:], lowest, index)
		if uint64(ally.CurrentHP)*100 > uint64(ally.MaximumHP)*CRITICAL_HP_PERCENT {
			continue
		}

		lowestCritical = lowerHPSlot(formation[:], lowestCritical, index)
		switch ally.Role {
		case game.BattleAllyRoleCharacter:
			lowestCriticalCharacter = lowerHPSlot(formation[:], lowestCriticalCharacter, index)
		case game.BattleAllyRolePet:
		default:
			criticalRoleUnknown = true
		}
	}

	if lowestCritical < 0 {
		return lowest, lowest >= 0
	}
	if !criticalRoleUnknown && lowestCriticalCharacter >= 0 {
		return lowestCriticalCharacter, true
	}
	return lowestCritical, true
}

func lowerHPSlot(formation []game.BattleAlly, current, candidate int) int {
	if current < 0 {
		return candidate
	}
	a, b := formation[candidate], formation[current]
	if uint64(a.CurrentHP)*uint64(b.MaximumHP) < uint64(b.CurrentHP)*uint64(a.MaximumHP) {
		return candidate
	}
	return current
}

func (s *ActionState) countHealthLowerThan(ratio float32) (count int) {
	internal.MoveCursorToNowhere(s.hWnd)

	for i := range allPlayers {

		if s.isHealthLowerThan(ratio, &allPlayers[i]) {
			count++
		}
	}
	return
}

func readHealFormation(hWnd win.HWND) ([game.BATTLE_ALLY_SLOT_COUNT]game.BattleAlly, error) {
	var formation [game.BATTLE_ALLY_SLOT_COUNT]game.BattleAlly
	allies, err := game.ReadBattleAllies(hWnd)
	if err != nil {
		return formation, err
	}

	// The actor table starts each row at its center. Click positions run left to right.
	slots := [...]int{4, 2, 0, 1, 3, 9, 7, 5, 6, 8}
	for index, slot := range slots {
		formation[index] = allies[slot]
	}
	return formation, nil
}

func (s *ActionState) searchTShapedHealTarget(ratio float32) (*game.CheckTarget, bool, error) {
	formation, err := readHealFormation(s.hWnd)
	if err != nil {
		return nil, false, err
	}
	index, ok := findTShapedHealTarget(formation, ratio)
	if !ok {
		return nil, false, nil
	}
	return &allPlayers[index], true, nil
}

func findTShapedHealTarget(formation [game.BATTLE_ALLY_SLOT_COUNT]game.BattleAlly, ratio float32) (int, bool) {
	const COLUMNS = 5
	var alive, low [game.BATTLE_ALLY_SLOT_COUNT]bool
	rolesKnown := true
	for index, ally := range formation {
		if ally.CurrentHP == 0 || ally.MaximumHP == 0 {
			continue
		}
		alive[index] = true
		low[index] = float32(ally.CurrentHP)/float32(ally.MaximumHP) < ratio
		if ally.Role == game.BattleAllyRoleUnknown {
			rolesKnown = false
		}
	}

	type coverage struct {
		low        int
		characters int
		members    int
	}
	bestIndex := -1
	var best coverage
	for center := range formation {
		if !alive[center] {
			continue
		}

		row, column := center/COLUMNS, center%COLUMNS
		covered := [4]int{center, (1-row)*COLUMNS + column}
		count := 2
		if column > 0 {
			covered[count] = center - 1
			count++
		}
		if column+1 < COLUMNS {
			covered[count] = center + 1
			count++
		}

		var current coverage
		for _, index := range covered[:count] {
			if !alive[index] {
				continue
			}
			current.members++
			if low[index] {
				current.low++
			}
			if rolesKnown && formation[index].Role == game.BattleAllyRoleCharacter {
				current.characters++
			}
		}
		if current.low < 2 {
			continue
		}
		if bestIndex == -1 || current.characters > best.characters ||
			(current.characters == best.characters && current.members > best.members) {
			bestIndex = center
			best = current
		}
	}
	return bestIndex, bestIndex >= 0
}

func findBestTShapedEnemyTarget(enemies []game.CheckTarget, randomIndex func(int) int) (*game.CheckTarget, bool) {
	occupied := make(map[game.CheckTarget]struct{}, len(enemies))
	for _, enemy := range enemies {
		occupied[enemy] = struct{}{}
	}

	bestIndices := make([]int, 0, len(enemies))
	bestCount := 1
	for i := range enemies {
		neighbors, knownPosition := tShapedEnemyNeighbors[enemies[i]]
		if !knownPosition {
			continue
		}

		count := 1
		for _, neighbor := range neighbors {
			if _, exists := occupied[neighbor]; exists {
				count++
			}
		}
		if count > bestCount {
			bestCount = count
			bestIndices = append(bestIndices[:0], i)
		} else if count == bestCount && count >= 2 {
			bestIndices = append(bestIndices, i)
		}
	}

	if len(bestIndices) == 0 {
		return nil, false
	}
	selectedIndex := bestIndices[randomIndex(len(bestIndices))]
	return &enemies[selectedIndex], true
}

func (s *ActionState) getSelfTarget(characterFirst bool) (*game.CheckTarget, bool) {
	internal.MoveCursorToNowhere(s.hWnd)
	capture, err := internal.CaptureClientArea(s.hWnd, 0, 0, game.GAME_WIDTH, game.GAME_HEIGHT)
	if err != nil {
		log.Printf("# Handle %v cannot capture battle scene for self-target detection: %v", s.hWnd, err)
		return nil, false
	}

	return getSelfTargetFromCapture(capture, characterFirst)
}

func getSelfTargetFromCapture(capture *image.RGBA, characterFirst bool) (*game.CheckTarget, bool) {
	var prioritizedTargetGroups [][]game.CheckTarget
	if characterFirst {
		prioritizedTargetGroups = append(prioritizedTargetGroups, allCharacters, allPets)
	} else {
		prioritizedTargetGroups = append(prioritizedTargetGroups, allPets, allCharacters)
	}

	nameColors := []win.COLORREF{COLOR_BATTLE_SELF_NAME_1, COLOR_BATTLE_SELF_NAME_2, COLOR_BATTLE_SELF_NAME_3, COLOR_BATTLE_SELF_NAME_4, COLOR_BATTLE_SELF_NAME_5}

	for groupIndex := range prioritizedTargetGroups {
		for targetIndex := range prioritizedTargetGroups[groupIndex] {
			target := &prioritizedTargetGroups[groupIndex][targetIndex]
			if !internal.RGBAAreaContainsColor(capture, target.X, target.Y, target.X, target.Y, COLOR_BATTLE_BLOOD_UPPER) {
				continue
			}

			for _, nameColor := range nameColors {
				if internal.RGBAAreaContainsColor(capture, target.X+8, target.Y-26, target.X+30, target.Y-10, nameColor) {
					return target, true
				}
			}
		}
	}
	return nil, false
}

func isInventoryFullForActivity(hWnd win.HWND) bool {
	defer game.CloseAllWindows(hWnd)
	defer time.Sleep(game.DURATION_INVENTORY_CHECKER_WAITING)

	time.Sleep(DURATION_BATTLE_RESULT_DISAPPEARING)
	game.CloseAllWindows(hWnd)
	internal.LeftClick(hWnd, game.GAME_WIDTH/2, game.GAME_HEIGHT/2)

	game.OpenInventory(hWnd)

	if px, py, ok := game.GetItemWindowPos(hWnd); ok {
		return !game.AreMoreThanTwoInventorySlotsFree(hWnd, px, py)
	}
	return false
}

func isInventoryFull(hWnd win.HWND) bool {
	defer game.CloseAllWindows(hWnd)
	defer time.Sleep(game.DURATION_INVENTORY_CHECKER_WAITING)

	time.Sleep(DURATION_BATTLE_RESULT_DISAPPEARING)
	game.CloseAllWindows(hWnd)

	internal.LeftClick(hWnd, game.GAME_WIDTH/2, game.GAME_HEIGHT/2)

	game.OpenInventory(hWnd)

	if px, py, ok := game.GetItemWindowPos(hWnd); ok {
		return !game.IsAnyInventorySlotFree(hWnd, px, py)
	}
	return false
}
