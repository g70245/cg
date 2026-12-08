package battle

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"

	"cg/game"

	"github.com/g70245/win"
)

func TestLivingEnemyTargetSlotMapping(t *testing.T) {
	want := [...]game.CheckTarget{
		MON_POS_T_3, MON_POS_T_4, MON_POS_T_2, MON_POS_T_5, MON_POS_T_1,
		MON_POS_B_3, MON_POS_B_4, MON_POS_B_2, MON_POS_B_5, MON_POS_B_1,
	}
	for index, target := range want {
		var living [game.BATTLE_ENEMY_SLOT_COUNT]bool
		living[index] = true
		if got := livingEnemyTargets(living); !slices.Equal(got, []game.CheckTarget{target}) {
			t.Errorf("slot %d maps to %v, want %v", game.BATTLE_ENEMY_SLOT_START+index, got, target)
		}
	}
}

func TestCustomEnemyTargetsKeepsFormationAvailableToTShapedSkill(t *testing.T) {
	living := livingEnemyTargets([game.BATTLE_ENEMY_SLOT_COUNT]bool{
		0: true, 1: true, 2: true, 5: true,
	})
	custom := []game.CheckTarget{MON_POS_B_3, MON_POS_T_1, MON_POS_T_2}
	want := []game.CheckTarget{MON_POS_B_3, MON_POS_T_2}
	if got := customEnemyTargets(custom, living); !slices.Equal(got, want) {
		t.Fatalf("customEnemyTargets() = %v, want %v", got, want)
	}
	if got := customEnemyTargets([]game.CheckTarget{MON_POS_T_1}, living); len(got) != 0 {
		t.Errorf("customEnemyTargets() selected %v with no living custom target", got)
	}
	if len(living) != 4 {
		t.Fatalf("full formation size = %d, want 4", len(living))
	}
	target, found := findBestTShapedEnemyTarget(living, func(int) int { return 0 })
	if !found || *target != MON_POS_T_3 {
		t.Fatalf("T-shaped target = %v, %t, want T3, true", target, found)
	}
}

func TestGetSkillWindowPosFromCapture(t *testing.T) {
	capture := image.NewRGBA(image.Rect(0, 0, game.GAME_WIDTH, game.GAME_HEIGHT))
	wantX := BATTLE_WINDOW_SKILL_FIRST.X + 1
	wantY := BATTLE_WINDOW_SKILL_FIRST.Y + 1
	setBattleCaptureColor(capture, wantX, wantY, BATTLE_WINDOW_SKILL_FIRST.Color)

	gotX, gotY, found := getSkillWindowPosFromCapture(capture)
	if gotX != wantX || gotY != wantY || !found {
		t.Fatalf("getSkillWindowPosFromCapture() = (%d, %d, %t), want (%d, %d, true)", gotX, gotY, found, wantX, wantY)
	}
}

func TestFindSingleHealTarget(t *testing.T) {
	const character = game.BattleAllyRoleCharacter
	const pet = game.BattleAllyRolePet
	const unknown = game.BattleAllyRoleUnknown
	atPercent := func(hp uint32, role game.BattleAllyRole) game.BattleAlly {
		return game.BattleAlly{CurrentHP: hp, MaximumHP: 100, Role: role}
	}

	tests := []struct {
		name      string
		threshold float32
		allies    []game.BattleAlly
		want      int
	}{
		{"critical pet wins over noncritical character", 0.5, []game.BattleAlly{atPercent(45, character), atPercent(10, pet)}, 1},
		{"critical character wins over lower critical pet", 0.5, []game.BattleAlly{atPercent(24, character), atPercent(1, pet)}, 0},
		{"25 percent is critical", 0.5, []game.BattleAlly{atPercent(25, character), atPercent(10, pet)}, 0},
		{"selects lowest critical character", 0.5, []game.BattleAlly{atPercent(24, character), atPercent(1, pet), atPercent(18, character)}, 2},
		{"selects lowest critical pet when there is no critical character", 0.5, []game.BattleAlly{atPercent(40, character), atPercent(15, pet), atPercent(9, pet)}, 2},
		{"noncritical group ignores role", 0.5, []game.BattleAlly{atPercent(35, character), atPercent(30, pet)}, 1},
		{"below-25 threshold excludes a higher critical character", 0.2, []game.BattleAlly{atPercent(22, character), atPercent(18, pet)}, 1},
		{"below-25 threshold still prioritizes critical characters", 0.2, []game.BattleAlly{atPercent(18, character), atPercent(10, pet)}, 0},
		{"25 percent is excluded at a 25 percent heal threshold", 0.25, []game.BattleAlly{atPercent(25, character), atPercent(30, pet)}, -1},
		{"exact heal threshold is excluded", 0.5, []game.BattleAlly{atPercent(50, character)}, -1},
		{"dead and unreadable allies are excluded", 0.5, []game.BattleAlly{atPercent(0, character), {CurrentHP: 1}, {}, atPercent(40, pet)}, 3},
		{"unknown critical role falls back to the lowest critical HP", 0.5, []game.BattleAlly{atPercent(24, character), atPercent(10, unknown), atPercent(4, pet)}, 2},
		{"unknown noncritical role does not change critical priority", 0.5, []game.BattleAlly{atPercent(35, unknown), atPercent(18, character), atPercent(4, pet)}, 1},
		{"noncritical ties keep position order", 0.5, []game.BattleAlly{atPercent(40, pet), {CurrentHP: 80, MaximumHP: 200, Role: character}}, 0},
		{"orders by percentage rather than raw HP", 0.5, []game.BattleAlly{atPercent(40, character), {CurrentHP: 70, MaximumHP: 200, Role: pet}}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var formation [game.BATTL1_2LL1_2LO1_2OUNT]game.BattleAlly
			copy(formation[:], tt.allies)
			got, found := findSingleHealTarget(formation, tt.threshold)
			if got != tt.want || found != (tt.want >= 0) {
				t.Fatalf("findSingleHealTarget() = (%d, %t), want (%d, %t)", got, found, tt.want, tt.want >= 0)
			}
		})
	}
}

func TestFindTShapedHealTarget(t *testing.T) {
	healthyCharacter := game.BattleAlly{CurrentHP: 90, MaximumHP: 100, Role: game.BattleAllyRoleCharacter}
	lowCharacter := game.BattleAlly{CurrentHP: 20, MaximumHP: 100, Role: game.BattleAllyRoleCharacter}
	healthyPet := game.BattleAlly{CurrentHP: 90, MaximumHP: 100, Role: game.BattleAllyRolePet}
	lowPet := game.BattleAlly{CurrentHP: 20, MaximumHP: 100, Role: game.BattleAllyRolePet}
	unknown := game.BattleAlly{CurrentHP: 90, MaximumHP: 100}
	tests := []struct {
		name  string
		slots map[int]game.BattleAlly
		want  int
	}{
		{"back left edge with two low pets", map[int]game.BattleAlly{0: healthyCharacter, 1: lowPet, 5: lowPet}, 0},
		{"back right edge with two low pets", map[int]game.BattleAlly{4: healthyCharacter, 3: lowPet, 9: lowPet}, 4},
		{"front left edge with two low pets", map[int]game.BattleAlly{5: healthyCharacter, 6: lowPet, 0: lowPet}, 5},
		{"front right edge with two low pets", map[int]game.BattleAlly{9: healthyCharacter, 8: lowPet, 4: lowPet}, 9},
		{"low pets on both sides of a healthy center", map[int]game.BattleAlly{1: lowPet, 2: healthyCharacter, 3: lowPet}, 2},
		{"low allies on opposite edges", map[int]game.BattleAlly{0: lowPet, 2: healthyCharacter, 4: lowCharacter}, -1},
		{"empty center cannot join adjacent low allies", map[int]game.BattleAlly{1: lowPet, 3: lowCharacter}, -1},
		{"dead ally does not meet the threshold", map[int]game.BattleAlly{0: healthyCharacter, 1: lowPet, 5: {MaximumHP: 100}}, -1},
		{"HP at the threshold does not count", map[int]game.BattleAlly{0: healthyCharacter, 1: lowPet, 5: {CurrentHP: 50, MaximumHP: 100}}, -1},
		{
			"more characters win over more members",
			map[int]game.BattleAlly{0: healthyCharacter, 1: lowPet, 5: lowCharacter, 2: healthyPet, 3: lowPet, 4: lowPet, 8: healthyCharacter},
			0,
		},
		{
			"equal character counts favor more members",
			map[int]game.BattleAlly{0: healthyCharacter, 1: lowPet, 5: lowPet, 2: healthyPet, 3: lowPet, 4: lowPet, 8: healthyCharacter},
			3,
		},
		{
			"unknown role falls back to total coverage",
			map[int]game.BattleAlly{0: healthyCharacter, 1: lowPet, 5: lowCharacter, 2: healthyPet, 3: lowPet, 4: lowPet, 8: unknown},
			3,
		},
		{
			"ties retain existing position order",
			map[int]game.BattleAlly{0: healthyCharacter, 1: lowPet, 5: lowPet, 3: lowPet, 4: healthyCharacter, 9: lowPet},
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var formation [game.BATTL1_2LL1_2LO1_2OUNT]game.BattleAlly
			for index, ally := range tt.slots {
				formation[index] = ally
			}
			got, found := findTShapedHealTarget(formation, 0.5)
			if got != tt.want || found != (tt.want >= 0) {
				t.Fatalf("findTShapedHealTarget() = (%d, %t), want (%d, %t)", got, found, tt.want, tt.want >= 0)
			}
		})
	}
}

func TestIsRatioLowerThan(t *testing.T) {
	tests := []struct {
		name      string
		current   uint32
		maximum   uint32
		ratio     float32
		want      bool
		wantError bool
	}{
		{name: "below threshold", current: 499, maximum: 1000, ratio: 0.5, want: true},
		{name: "equal to threshold", current: 500, maximum: 1000, ratio: 0.5},
		{name: "above threshold", current: 501, maximum: 1000, ratio: 0.5},
		{name: "zero maximum", current: 0, maximum: 0, ratio: 0.5, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := isRatioLowerThan(tt.current, tt.maximum, tt.ratio)
			if (err != nil) != tt.wantError {
				t.Fatalf("isRatioLowerThan() error = %v, wantError %t", err, tt.wantError)
			}
			if got != tt.want {
				t.Errorf("isRatioLowerThan() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestGetInventoryPosFromCapture(t *testing.T) {
	capture := image.NewRGBA(image.Rect(0, 0, game.GAME_WIDTH, game.GAME_HEIGHT))
	pivotX := BATTLE_INVENTORY_MONEY_PIVOT.X + 1
	pivotY := BATTLE_INVENTORY_MONEY_PIVOT.Y + 1
	setBattleCaptureColor(capture, pivotX, pivotY, BATTLE_INVENTORY_MONEY_PIVOT.Color)

	gotX, gotY, found := getInventoryPosFromCapture(capture)
	wantX := pivotX - 78
	wantY := pivotY + 20
	if gotX != wantX || gotY != wantY || !found {
		t.Fatalf("getInventoryPosFromCapture() = (%d, %d, %t), want (%d, %d, true)", gotX, gotY, found, wantX, wantY)
	}
}

func TestBattleWindowPositionSearchHandlesNilCapture(t *testing.T) {
	tests := []struct {
		name   string
		search func(*image.RGBA) (int32, int32, bool)
	}{
		{name: "skill window", search: getSkillWindowPosFromCapture},
		{name: "inventory window", search: getInventoryPosFromCapture},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if x, y, found := test.search(nil); x != 0 || y != 0 || found {
				t.Fatalf("search(nil) = (%d, %d, %t), want (0, 0, false)", x, y, found)
			}
		})
	}
}

func TestGetSelfTargetFromCapturePreservesGroupPriority(t *testing.T) {
	tests := []struct {
		name           string
		characterFirst bool
		want           *game.CheckTarget
	}{
		{name: "characters first", characterFirst: true, want: &allCharacters[0]},
		{name: "pets first", characterFirst: false, want: &allPets[0]},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			capture := image.NewRGBA(image.Rect(0, 0, game.GAME_WIDTH, game.GAME_HEIGHT))
			markSelfTarget(capture, &allCharacters[0], COLOR_BATTLE_SELF_NAME_1)
			markSelfTarget(capture, &allPets[0], COLOR_BATTLE_SELF_NAME_1)

			got, found := getSelfTargetFromCapture(capture, test.characterFirst)
			if got != test.want || !found {
				t.Fatalf("getSelfTargetFromCapture() = (%v, %t), want (%v, true)", got, found, test.want)
			}
		})
	}
}

func TestGetSelfTargetFromCaptureSkipsMissingPlayer(t *testing.T) {
	capture := image.NewRGBA(image.Rect(0, 0, game.GAME_WIDTH, game.GAME_HEIGHT))
	setBattleCaptureColor(capture, allCharacters[0].X+8, allCharacters[0].Y-10, COLOR_BATTLE_SELF_NAME_1)
	markSelfTarget(capture, &allCharacters[1], COLOR_BATTLE_SELF_NAME_1)

	got, found := getSelfTargetFromCapture(capture, true)
	want := &allCharacters[1]
	if got != want || !found {
		t.Fatalf("getSelfTargetFromCapture() = (%v, %t), want (%v, true)", got, found, want)
	}
}

func TestGetSelfTargetFromCaptureRecognizesAllNameColors(t *testing.T) {
	nameColors := []win.COLORREF{COLOR_BATTLE_SELF_NAME_1, COLOR_BATTLE_SELF_NAME_2, COLOR_BATTLE_SELF_NAME_3, COLOR_BATTLE_SELF_NAME_4, COLOR_BATTLE_SELF_NAME_5}

	for _, nameColor := range nameColors {
		t.Run(nameColorTestName(nameColor), func(t *testing.T) {
			capture := image.NewRGBA(image.Rect(0, 0, game.GAME_WIDTH, game.GAME_HEIGHT))
			markSelfTarget(capture, &allCharacters[0], nameColor)

			got, found := getSelfTargetFromCapture(capture, true)
			want := &allCharacters[0]
			if got != want || !found {
				t.Fatalf("getSelfTargetFromCapture() = (%v, %t), want (%v, true)", got, found, want)
			}
		})
	}
}

func TestGetSelfTargetFromCaptureHandlesNilCapture(t *testing.T) {
	if target, found := getSelfTargetFromCapture(nil, true); target != nil || found {
		t.Fatalf("getSelfTargetFromCapture(nil) = (%v, %t), want (nil, false)", target, found)
	}
}

func TestCaptureContainsFlawlessPetColorRecognizesKnownSparkles(t *testing.T) {
	tests := []struct {
		name      string
		color     win.COLORREF
		wantFound bool
	}{
		{name: "morning sparkle", color: COLOR_BATTLE_FLAWLESS_PET_MORNING, wantFound: true},
		{name: "day sparkle", color: COLOR_BATTLE_FLAWLESS_PET_DAY, wantFound: true},
		{name: "dusk sparkle", color: COLOR_BATTLE_FLAWLESS_PET_DUSK, wantFound: true},
		{name: "night sparkle", color: COLOR_BATTLE_FLAWLESS_PET_NIGHT, wantFound: true},
		{name: "unconfirmed dusk sparkle", color: 11528959},
		{name: "unlisted color", color: 0xffff00},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			capture := image.NewRGBA(image.Rect(0, 0, game.GAME_WIDTH, game.GAME_HEIGHT))
			setBattleCaptureColor(capture, 100, 100, test.color)

			got := captureContainsFlawlessPetColor(capture)
			if got != test.wantFound {
				t.Fatalf("captureContainsFlawlessPetColor() = %t, want %t", got, test.wantFound)
			}
		})
	}
}

func TestCaptureContainsFlawlessPetColorExcludesLowerRightTriangle(t *testing.T) {
	capture := image.NewRGBA(image.Rect(0, 0, game.GAME_WIDTH, game.GAME_HEIGHT))
	setBattleCaptureColor(capture, 500, 400, COLOR_BATTLE_FLAWLESS_PET_NIGHT)

	if captureContainsFlawlessPetColor(capture) {
		t.Fatal("captureContainsFlawlessPetColor() included the lower-right player area")
	}
}

func TestCaptureContainsFlawlessPetColorHandlesNilCapture(t *testing.T) {
	if captureContainsFlawlessPetColor(nil) {
		t.Fatal("captureContainsFlawlessPetColor(nil) = true, want false")
	}
}

func TestFindBestTShapedEnemyTarget(t *testing.T) {
	tests := []struct {
		name    string
		enemies []game.CheckTarget
		want    *game.CheckTarget
	}{
		{name: "no enemies"},
		{name: "one enemy", enemies: []game.CheckTarget{MON_POS_T_3}},
		{name: "horizontal pair", enemies: []game.CheckTarget{MON_POS_T_2, MON_POS_T_3}, want: &MON_POS_T_2},
		{name: "vertical pair", enemies: []game.CheckTarget{MON_POS_T_3, MON_POS_B_3}, want: &MON_POS_T_3},
		{name: "full T shape", enemies: []game.CheckTarget{MON_POS_T_1, MON_POS_T_2, MON_POS_T_3, MON_POS_B_2}, want: &MON_POS_T_2},
		{name: "selects largest hit count", enemies: []game.CheckTarget{MON_POS_T_1, MON_POS_T_2, MON_POS_T_3, MON_POS_B_2, MON_POS_B_5}, want: &MON_POS_T_2},
		{name: "missing center", enemies: []game.CheckTarget{MON_POS_T_3, MON_POS_B_2, MON_POS_B_4}},
		{name: "left edge", enemies: []game.CheckTarget{MON_POS_T_1, MON_POS_T_2, MON_POS_B_1}, want: &MON_POS_T_1},
		{name: "right edge", enemies: []game.CheckTarget{MON_POS_T_5, MON_POS_B_4, MON_POS_B_5}, want: &MON_POS_B_5},
		{name: "tie can select first candidate", enemies: []game.CheckTarget{MON_POS_B_4, MON_POS_T_2, MON_POS_B_5, MON_POS_T_1}, want: &MON_POS_B_4},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, found := findBestTShapedEnemyTarget(test.enemies, func(int) int { return 0 })
			if test.want == nil {
				if got != nil || found {
					t.Fatalf("findBestTShapedEnemyTarget() = (%v, %t), want (nil, false)", got, found)
				}
				return
			}
			if got == nil || *got != *test.want || !found {
				t.Fatalf("findBestTShapedEnemyTarget() = (%v, %t), want (%v, true)", got, found, test.want)
			}
		})
	}
}

func TestFindBestTShapedEnemyTargetCanSelectAnotherTiedCandidate(t *testing.T) {
	enemies := []game.CheckTarget{MON_POS_B_4, MON_POS_T_2, MON_POS_B_5, MON_POS_T_1}

	got, found := findBestTShapedEnemyTarget(enemies, func(candidateCount int) int {
		return candidateCount - 1
	})
	if got == nil || *got != MON_POS_T_1 || !found {
		t.Fatalf("findBestTShapedEnemyTarget() = (%v, %t), want (%v, true)", got, found, MON_POS_T_1)
	}
}

func markSelfTarget(capture *image.RGBA, target *game.CheckTarget, nameColor win.COLORREF) {
	setBattleCaptureColor(capture, target.X, target.Y, COLOR_BATTLE_BLOOD_UPPER)
	setBattleCaptureColor(capture, target.X+8, target.Y-10, nameColor)
}

func nameColorTestName(nameColor win.COLORREF) string {
	return fmt.Sprintf("color %d", nameColor)
}

func setBattleCaptureColor(capture *image.RGBA, x, y int32, colorRef win.COLORREF) {
	capture.SetRGBA(int(x), int(y), color.RGBA{
		R: byte(colorRef),
		G: byte(colorRef >> 8),
		B: byte(colorRef >> 16),
		A: 0xff,
	})
}
