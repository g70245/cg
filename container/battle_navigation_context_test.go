package container

import (
	"cg/game"
	"cg/game/navigation"
	"errors"
	fynetest "fyne.io/fyne/v2/test"
	"github.com/g70245/win"
	"testing"
	"time"
)

func TestUnsupportedServerDoesNotStartOrSendInput(t *testing.T) {
	app := fynetest.NewApp()
	defer app.Quit()
	view := newBattleNavigationView(game.Games{"selected": 123}, game.Games{"Alpha": 123}, func() string { return "root" }, nil)
	defer view.close()
	view.compact, view.selected = true, "Alpha"
	view.beeperReady = func() bool { return true }
	view.readServer = func(win.HWND) (string, error) { return "", navigation.ErrUnsupportedServer }
	view.closeWindows = func(win.HWND) { t.Fatal("sent input for unknown server") }
	view.newRunner = func(win.HWND) navigation.Runner {
		t.Fatal("created runner for unknown server")
		return navigation.Runner{}
	}
	view.startNavigation()
	if view.navigationCancel != nil {
		t.Fatal("navigation started")
	}
	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) {
		return navigationSnapshot{east: 1, south: 2}, navigation.ErrUnsupportedServer
	}
	view.update(make(chan struct{}))
	if status, _ := view.status.Get(); status != "Server not supported." {
		t.Fatalf("status: %q", status)
	}
}

func TestRunnerEndsOnContextChangeWithoutMoving(t *testing.T) {
	cancel := make(chan struct{})
	done := make(chan error, 1)
	moved := make(chan struct{}, 1)
	runner := navigation.Runner{
		PollInterval: time.Millisecond,
		ReadSnapshot: func() (navigation.MovementSnapshot, error) {
			return navigation.MovementSnapshot{}, navigation.ErrContextChanged
		},
		CanMove: func() bool { return true },
		Move:    func(navigation.Point) { moved <- struct{}{} },
	}
	go func() { done <- runner.Run(cancel, navigation.StairUp, nil) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		close(cancel)
		<-done
		t.Fatal("context change did not stop runner")
	}
	select {
	case <-moved:
		t.Fatal("runner moved after context change")
	default:
	}
}

func TestNavigationContextChangeDiscardsStateAndStopsOldRunner(t *testing.T) {
	for _, changeRoot := range []bool{false, true} {
		app := fynetest.NewApp()
		root, server := "root-a", "6"
		view := newBattleNavigationView(game.Games{}, game.Games{}, func() string { return root }, nil)
		view.readServer = func(win.HWND) (string, error) { return server, nil }
		hWnd := win.HWND(123)
		runner := view.navigationRunner(hWnd)
		runner.State.BeginFloor(2915, "Floor", navigation.Point{}, []navigation.Stair{{Type: navigation.StairPassage}}, navigation.StairUp, false)
		runner.State.MarkExitAttempt(2915, "Floor", navigation.Point{East: 2})
		view.mapIdentities[hWnd] = navigationFloorIdentity{code: 2915, name: "Floor"}
		if changeRoot {
			root = "root-b"
		} else {
			server = "4"
		}
		context, _ := view.readNavigationContext(hWnd)
		view.rememberNavigationContext(hWnd, context)
		if _, ok := view.mapIdentities[hWnd]; ok {
			t.Fatal("old floor identity retained")
		}
		fresh := view.navigationState(hWnd)
		if fresh == runner.State || len(fresh.AttemptedExits(2915, "Floor")) != 0 {
			t.Fatal("old traversal state reused")
		}
		if entries := fresh.BeginFloor(2915, "Floor", navigation.Point{}, nil, navigation.StairUp, false); len(entries) != 0 {
			t.Fatal("old entry reused")
		}
		if _, err := runner.ReadSnapshot(); !errors.Is(err, navigation.ErrContextChanged) {
			t.Fatalf("old runner error: %v", err)
		}
		// Returning to the original server/root must not revive the old runner.
		root, server = "root-a", "6"
		if _, err := runner.ReadSnapshot(); !errors.Is(err, navigation.ErrContextChanged) {
			t.Fatalf("returned context revived runner: %v", err)
		}
		view.close()
		app.Quit()
	}
}
