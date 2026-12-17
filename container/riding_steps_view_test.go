package container

import (
	"cg/game"
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2/widget"
	"github.com/g70245/win"
)

func TestRidingStepsViewDisplaysSortedNonzeroAliasesAndReadErrors(t *testing.T) {
	games := game.Games{
		"old-zero":  win.HWND(3),
		"old-beta":  win.HWND(2),
		"old-alpha": win.HWND(1),
	}
	allGames := game.Games{
		"Zero":  win.HWND(3),
		"Beta":  win.HWND(2),
		"Alpha": win.HWND(1),
	}
	view := newRidingStepsViewWith(games, allGames, func(hWnd win.HWND) (game.RidingStatus, error) {
		switch hWnd {
		case win.HWND(1):
			return game.RidingStatus{Steps: 439, Scene: game.CLIENT_SCENE_MAP, HasRidingAttachment: true}, nil
		case win.HWND(2):
			return game.RidingStatus{}, errors.New("read failed")
		default:
			return game.RidingStatus{}, nil
		}
	}, time.Hour)
	defer view.close()

	waitForRidingStepsText(t, view, "Ride Alpha: 439, Beta: ERR")
	if !view.container.Visible() {
		t.Fatal("riding steps view is hidden with nonzero steps")
	}
}

func TestRidingStepsViewHidesWhenAllStepsAreZero(t *testing.T) {
	games := game.Games{"Alpha": win.HWND(1)}
	view := newRidingStepsViewWith(games, games, func(win.HWND) (game.RidingStatus, error) {
		return game.RidingStatus{}, nil
	}, time.Hour)
	defer view.close()

	waitForRidingStepsText(t, view, "")
	if view.container.Visible() {
		t.Fatal("riding steps view is visible when all steps are zero")
	}
}

func TestRidingStepsViewRefreshesAliases(t *testing.T) {
	games := game.Games{"Old": win.HWND(1)}
	allGames := game.Games{"Old": win.HWND(1)}
	view := newRidingStepsViewWith(games, allGames, func(win.HWND) (game.RidingStatus, error) {
		return game.RidingStatus{Steps: 480, Scene: game.CLIENT_SCENE_MAP, HasRidingAttachment: true}, nil
	}, time.Hour)
	defer view.close()

	waitForRidingStepsText(t, view, "Ride Old: 480")
	allGames.RemoveValue(win.HWND(1))
	allGames.Add("New", win.HWND(1))
	view.refreshAliases(games, allGames)
	waitForRidingStepsText(t, view, "Ride New: 480")
}

func TestRidingStepsViewCloseStopsUpdater(t *testing.T) {
	view := newRidingStepsViewWith(game.Games{}, game.Games{}, func(win.HWND) (game.RidingStatus, error) {
		return game.RidingStatus{}, nil
	}, time.Hour)
	view.close()

	select {
	case <-view.done:
	default:
		t.Fatal("riding steps updater is still running after close")
	}
}

func waitForRidingStepsText(t *testing.T, view *ridingStepsView, want string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	var got string
	for time.Now().Before(deadline) {
		view.mu.RLock()
		got = view.text
		view.mu.RUnlock()
		if got == want {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("riding steps text = %q, want %q", got, want)
}

func TestRidingStepsViewTracksEachWindowAndShowsFirstBattleTurn(t *testing.T) {
	games := game.Games{"1": 1, "2": 2}
	view := newRidingStepsViewWith(games, games, func(hWnd win.HWND) (game.RidingStatus, error) {
		if hWnd == 1 {
			return game.RidingStatus{Steps: 480, Scene: game.CLIENT_SCENE_BATTLE, CompletedTurns: 1}, nil
		}
		return game.RidingStatus{Steps: 480, Scene: game.CLIENT_SCENE_BATTLE, CompletedTurns: 2}, nil
	}, time.Hour)
	defer view.close()
	turnAndRide := "Turn 1\nRide 1: 430, 2: 380"
	waitForRidingStepsText(t, view, turnAndRide)
	if got := len(view.status.Segments); got != 2 {
		t.Fatalf("status has %d rows, want 2", got)
	}
	for _, segment := range view.status.Segments {
		style := segment.(*widget.TextSegment).Style
		if style.Inline || !style.TextStyle.Monospace || style.ColorName != RIDING_STATUS_TEXT_COLOR {
			t.Fatalf("status row has unexpected style: %+v", style)
		}
	}
}

func TestRidingStepsViewHidesTurnWhenBattleGoesDirectlyToLogin(t *testing.T) {
	sample := game.RidingStatus{Scene: game.CLIENT_SCENE_BATTLE}
	view := &ridingStepsView{
		container: widget.NewLabel(""),
		status:    widget.NewRichText(),
		read:      func(win.HWND) (game.RidingStatus, error) { return sample, nil },
		rounds:    make(map[win.HWND]ridingRoundState),
		targets:   map[win.HWND]string{1: "Alpha"},
	}
	view.update()
	if view.text != "Turn 0" {
		t.Fatalf("battle display = %q, want Turn 0", view.text)
	}

	sample.Scene = game.CLIENT_SCENE_LOGIN
	view.update()
	if view.text != "" {
		t.Fatalf("login display = %q, want hidden", view.text)
	}
}

func TestRidingStepsViewUsesLastKnownMapRidingStateInBattle(t *testing.T) {
	const mapScene = game.CLIENT_SCENE_MAP
	mounted := game.RidingStatus{Scene: mapScene, Steps: 480, HasRidingAttachment: true, MapRidingStateKnown: true}
	dismounted := game.RidingStatus{Scene: mapScene, Steps: 480, MapRidingStateKnown: true}
	transition := game.RidingStatus{Scene: mapScene, Steps: 480}
	battle := game.RidingStatus{Scene: game.CLIENT_SCENE_BATTLE, Steps: 480, CompletedTurns: 1}
	login := game.RidingStatus{Scene: game.CLIENT_SCENE_LOGIN, Steps: 480}
	var sample game.RidingStatus
	view := &ridingStepsView{
		container: widget.NewLabel(""),
		status:    widget.NewRichText(),
		read:      func(win.HWND) (game.RidingStatus, error) { return sample, nil },
		rounds:    make(map[win.HWND]ridingRoundState),
		targets:   map[win.HWND]string{1: "Alpha"},
	}
	for _, step := range []struct {
		name   string
		sample game.RidingStatus
		want   string
	}{
		{"started during battle", battle, "Turn 1\nRide Alpha: 430"},
		{"dismounted before next battle", dismounted, ""},
		{"residual steps while dismounted", battle, "Turn 1"},
		{"back on map, mounted", mounted, "Ride Alpha: 380"},
		{"attachment temporarily unavailable", transition, ""},
		{"mounted before battle", battle, "Turn 1\nRide Alpha: 330"},
		{"dismounted before logout", dismounted, ""},
		{"login screen", login, ""},
		{"login clears remembered dismount", battle, "Turn 1\nRide Alpha: 280"},
	} {
		sample = step.sample
		view.update()
		if view.text != step.want {
			t.Fatalf("%s: display = %q, want %q", step.name, view.text, step.want)
		}
	}
}

func TestRidingStepsViewPreservesDeductionAcrossSceneChanges(t *testing.T) {
	sample := game.RidingStatus{Steps: 488, Scene: game.CLIENT_SCENE_BATTLE, CompletedTurns: 7}
	view := &ridingStepsView{
		container: widget.NewLabel(""),
		status:    widget.NewRichText(),
		read:      func(win.HWND) (game.RidingStatus, error) { return sample, nil },
		rounds:    make(map[win.HWND]ridingRoundState),
		targets:   map[win.HWND]string{1: "Alpha"},
	}
	view.update()
	if view.text != "Turn 7\nRide Alpha: 138" {
		t.Fatalf("battle display = %q", view.text)
	}

	sample.Scene = game.CLIENT_SCENE_MAP
	view.update()
	if view.text != "" {
		t.Fatalf("map display without attachment = %q, want hidden", view.text)
	}

	sample.HasRidingAttachment = true
	view.update()
	if view.text != "Ride Alpha: 138" {
		t.Fatalf("map display after attachment returns = %q, want Ride Alpha: 138", view.text)
	}

	sample.Steps = 350
	view.update()
	if view.text != "Ride Alpha: 0" {
		t.Fatalf("map display with zero adjusted steps = %q, want Ride Alpha: 0", view.text)
	}

	sample.Scene = 0
	sample.HasRidingAttachment = false
	view.update()
	if view.text != "" {
		t.Fatalf("display outside map and battle = %q, want hidden", view.text)
	}
}

func TestRidingRoundState(t *testing.T) {
	const battle = game.CLIENT_SCENE_BATTLE
	const normal = game.CLIENT_SCENE_MAP
	type observation struct {
		status game.RidingStatus
		steps  uint32
		turns  uint32
	}
	for _, tc := range []struct {
		name    string
		samples []observation
	}{
		{
			name: "ignore the previous round during entry and settle once on return",
			samples: []observation{
				{game.RidingStatus{Steps: 480, Scene: normal, CompletedTurns: 1}, 480, 0},
				{game.RidingStatus{Steps: 480, Scene: battle, CompletedTurns: 1, RoundPending: true}, 480, 0},
				{game.RidingStatus{Steps: 480, Scene: battle}, 480, 0},
				{game.RidingStatus{Steps: 480, Scene: battle, CompletedTurns: 1}, 430, 1},
				{game.RidingStatus{Steps: 480, Scene: normal, CompletedTurns: 2}, 380, 0},
				{game.RidingStatus{Steps: 479, Scene: normal, CompletedTurns: 2}, 379, 0},
				{game.RidingStatus{Steps: 479, Scene: battle, CompletedTurns: 2, RoundPending: true}, 379, 0},
				{game.RidingStatus{Steps: 479, Scene: normal, CompletedTurns: 1}, 329, 0},
			},
		},
		{
			name: "start a new allowance at the present turn and clamp the display",
			samples: []observation{
				{game.RidingStatus{Steps: 100, Scene: battle, CompletedTurns: 2}, 0, 2},
				{game.RidingStatus{Steps: 800, Scene: battle, CompletedTurns: 2}, 800, 2},
				{game.RidingStatus{Steps: 800, Scene: battle, CompletedTurns: 3}, 750, 3},
				{game.RidingStatus{Steps: 800, Scene: normal, CompletedTurns: 3}, 750, 0},
				{game.RidingStatus{Steps: 801, Scene: normal, CompletedTurns: 3}, 801, 0},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state ridingRoundState
			for i, sample := range tc.samples {
				if steps := state.update(sample.status); steps != sample.steps || state.completedTurns != sample.turns {
					t.Fatalf("sample %d: got (%d steps, %d turns), want (%d steps, %d turns)", i, steps, state.completedTurns, sample.steps, sample.turns)
				}
			}
		})
	}
}
