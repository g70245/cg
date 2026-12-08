package container

import (
	"cg/game"
	"cg/game/navigation"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/g70245/win"
)

func TestNavigationListsNPCsAfterRoutesAndRemembersFloors(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	const handle = win.HWND(123)
	const second = win.HWND(456)
	view := newBattleNavigationView(
		game.Games{"selected": handle, "second": second},
		game.Games{"Alpha": handle, "Beta": second},
		func() string { return "" }, nil,
	)
	defer view.close()
	view.selectAlias("Alpha")

	snapshot := navigationSnapshot{
		east: 34, south: 16,
		routes: []navigation.Route{{Stair: navigation.Stair{East: 33, South: 16, Type: navigation.StairUp}, Direction: "←"}},
		npcFloor: navigationNPCFloor{
			path:         "map/1/4/1029.dat",
			headerSecond: 1776,
		},
		npcs: []game.SceneNPC{
			{Name: "福絡肯", East: 34, South: 20},
			{Name: "那魯", East: 34, South: 15},
		},
	}
	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) { return snapshot, nil }
	cancel := make(chan struct{})
	if !view.update(cancel) {
		t.Fatal("navigation update stopped")
	}
	want := []string{"← (33, 16)  Up", "↑ (34, 15)  NPC 那魯", "↓ (34, 20)  NPC 福絡肯"}
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("list rows = %v, want %v", got, want)
	}
	row := view.routeList.CreateItem().(*widget.RichText)
	if len(row.Segments) != 1 {
		t.Fatalf("navigation row has %d segments, want one", len(row.Segments))
	}
	segment := row.Segments[0].(*widget.TextSegment)
	view.routeList.UpdateItem(0, row)
	if segment.Text != want[0] || !segment.Style.TextStyle.Symbol || segment.Style.TextStyle.Monospace || segment.Style.ColorName != NAVIGATION_STAIR_TEXT_COLOR {
		t.Fatalf("whole stair row has unexpected text or style: %+v", segment)
	}
	view.routeList.UpdateItem(1, row)
	if segment.Text != want[1] || !segment.Style.TextStyle.Monospace || segment.Style.TextStyle.Symbol || segment.Style.ColorName != NAVIGATION_NPC_TEXT_COLOR {
		t.Fatalf("recycled NPC row has unexpected text or style: %+v", segment)
	}

	snapshot.routes = nil
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, want[1:]) {
		t.Fatalf("NPC-only rows = %v, want %v", got, want[1:])
	}
	snapshot.npcs = nil
	snapshot.south = 23
	view.update(cancel)
	rememberedNPCs := []string{"↑ (34, 20)  NPC 福絡肯", "↑ (34, 15)  NPC 那魯"}
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, rememberedNPCs) {
		t.Fatalf("same-floor remembered NPC rows = %v, want %v", got, rememberedNPCs)
	}
	snapshot.npcs = []game.SceneNPC{{Name: "福絡肯", East: 34, South: 20}}
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, rememberedNPCs) {
		t.Fatalf("reobserved NPC rows = %v, want %v", got, rememberedNPCs)
	}
	// In battle the floor and stair data are still available, but no NPC scan runs.
	snapshot.npcs = nil
	snapshot.routes = []navigation.Route{{Stair: navigation.Stair{East: 33, South: 16, Type: navigation.StairUp}, Direction: "←"}}
	view.update(cancel)
	rememberedRows := append([]string{want[0]}, rememberedNPCs...)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, rememberedRows) {
		t.Fatalf("battle displayed %v, want stairs and remembered NPCs %v", got, rememberedRows)
	}

	snapshot.npcReadFailed = true
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, rememberedRows) {
		t.Fatalf("NPC read failure affected stair or remembered NPC rows: %v, want %v", got, rememberedRows)
	}
	if status, _ := view.status.Get(); status != "NPC data unavailable." {
		t.Fatalf("NPC read failure status = %q", status)
	}

	snapshot.npcReadFailed = false
	firstFloor := snapshot.npcFloor
	snapshot.npcFloor.path = "map/1/4/1030.dat"
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("another floor displayed NPC rows %v", got)
	}
	snapshot.npcs = []game.SceneNPC{{Name: "另一樓", East: 34, South: 20}}
	view.update(cancel)
	secondFloor := snapshot.npcFloor
	snapshot.npcs = nil

	inMaze := snapshot
	snapshot = navigationSnapshot{}
	view.update(cancel)
	if got := view.routeSnapshot(); len(got) != 0 {
		t.Fatalf("outside the maze displayed NPC rows %v", got)
	}
	snapshot = inMaze
	snapshot.npcFloor = firstFloor
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, rememberedRows) {
		t.Fatalf("returning to first floor displayed %v, want %v", got, rememberedRows)
	}

	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) {
		return navigationSnapshot{}, navigation.ErrMapUpdating
	}
	view.update(cancel)
	if got := view.routeSnapshot(); len(got) != 0 {
		t.Fatalf("map read failure displayed NPC rows %v", got)
	}
	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) { return snapshot, nil }
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, rememberedRows) {
		t.Fatalf("recovered map displayed %v, want %v", got, rememberedRows)
	}

	view.selectAlias("Beta")
	snapshot.npcFloor.path = "map/1/5/1029.dat"
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("same filename on another server displayed NPC rows %v", got)
	}

	view.selectAlias("Alpha")
	snapshot.npcFloor = firstFloor
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, rememberedRows) {
		t.Fatalf("returning to original server displayed %v, want %v", got, rememberedRows)
	}

	snapshot.npcFloor.headerSecond = 2185
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("replacement map displayed old NPC rows %v", got)
	}
	snapshot.npcFloor = firstFloor
	view.update(cancel)
	if got := view.routeSnapshot(); !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("old key recovered the discarded NPC rows %v", got)
	}

	snapshot.npcFloor = secondFloor
	view.selectAlias(NAVIGATION_OFF_OPTION)
	view.selectAlias("Alpha")
	view.update(cancel)
	if got, expected := view.routeSnapshot(), []string{want[0], "↑ (34, 20)  NPC 另一樓"}; !reflect.DeepEqual(got, expected) {
		t.Fatalf("other filename after re-enabling navigation displayed %v, want %v", got, expected)
	}
}

func TestNavigationNPCsUseThinArrows(t *testing.T) {
	position := navigation.Point{East: 10, South: 10}
	tests := []struct {
		npc  game.SceneNPC
		want string
	}{
		{game.SceneNPC{Name: "NPC-1", East: 10, South: 9}, "↑ (10, 9)  NPC NPC-1"},
		{game.SceneNPC{Name: "NPC-1", East: 11, South: 9}, "↗ (11, 9)  NPC NPC-1"},
		{game.SceneNPC{Name: "NPC-1", East: 11, South: 10}, "→ (11, 10)  NPC NPC-1"},
		{game.SceneNPC{Name: "NPC-1", East: 11, South: 11}, "↘ (11, 11)  NPC NPC-1"},
		{game.SceneNPC{Name: "NPC-1", East: 10, South: 11}, "↓ (10, 11)  NPC NPC-1"},
		{game.SceneNPC{Name: "NPC-1", East: 9, South: 11}, "↙ (9, 11)  NPC NPC-1"},
		{game.SceneNPC{Name: "NPC-1", East: 9, South: 10}, "← (9, 10)  NPC NPC-1"},
		{game.SceneNPC{Name: "NPC-1", East: 9, South: 9}, "↖ (9, 9)  NPC NPC-1"},
	}
	for _, test := range tests {
		got := formatNavigationNPCs(map[game.SceneNPC]struct{}{test.npc: {}}, position)
		if !reflect.DeepEqual(got, []string{test.want}) {
			t.Errorf("NPC at (%d, %d) displayed %v, want %q", test.npc.East, test.npc.South, got, test.want)
		}
	}
}

func TestHasNearbyTransitionRequiresFreshFloorSpawnData(t *testing.T) {
	stairs := []navigation.Stair{{East: 25, South: 35, Type: navigation.StairUp}}
	if !hasNearbyTransition(stairs, game.GamePos{X: 24, Y: 35}) {
		t.Fatal("adjacent spawn transition was not recognized")
	}
	if hasNearbyTransition(stairs, game.GamePos{X: 36, Y: 44}) {
		t.Fatal("distant stale-floor transition was accepted")
	}
}

func TestClearNavigationExitAttemptsPreservesEntryState(t *testing.T) {
	state := &navigation.TraversalState{}
	state.BeginFloor(699, "Floor 1", navigation.Point{}, []navigation.Stair{{Type: navigation.StairDown}}, navigation.StairUp, true)
	state.MarkExitAttempt(699, "Floor 1", navigation.Point{East: 2})
	view := &battleNavigationView{
		navigationStates: map[win.HWND]*navigation.TraversalState{win.HWND(123): state},
	}

	view.clearNavigationExitAttempts()

	if len(state.AttemptedExits(699, "Floor 1")) != 0 {
		t.Fatalf("exit attempts remain after selector change: %v", state.AttemptedExits(699, "Floor 1"))
	}
	entry := state.BeginFloor(699, "Floor 1", navigation.Point{}, nil, navigation.StairUp, false)
	if !entry[navigation.Point{}] {
		t.Fatalf("entry memory was cleared with selector attempts: %v", entry)
	}
}

func TestNavigationIsOptInAndFollowsCompactLifecycle(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	games := game.Games{"selected": win.HWND(123)}
	allGames := game.Games{"Alpha": win.HWND(123)}
	var collapses atomic.Int32
	view := newBattleNavigationView(games, allGames, func() string { return "" }, func() { collapses.Add(1) })
	defer view.close()
	view.interval = 10 * time.Millisecond

	var reads atomic.Int32
	var scrolls atomic.Int32
	view.scrollToTop = func() { scrolls.Add(1) }
	view.readSnapshot = func(hWnd win.HWND) (navigationSnapshot, error) {
		reads.Add(1)
		return navigationSnapshot{
			east:  10,
			south: 20,
			routes: []navigation.Route{{
				Stair:     navigation.Stair{East: 12, South: 18, Type: navigation.StairUp},
				Direction: "↗",
			}}}, nil
	}

	if got, want := view.selector.Options, []string{NAVIGATION_OFF_OPTION, "Alpha"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("selector options = %v, want %v", got, want)
	}
	if got, want := len(view.container.Objects), len(view.collapsedObjects); got != want {
		t.Fatalf("Off object count = %d, want %d", got, want)
	}
	if got := collapses.Load(); got != 0 {
		t.Fatalf("initial collapse callbacks = %d, want 0", got)
	}
	view.setCompact(true)
	time.Sleep(25 * time.Millisecond)
	if got := reads.Load(); got != 0 {
		t.Fatalf("default Off performed %d reads", got)
	}

	view.selectAlias("Alpha")
	if got, want := len(view.container.Objects), len(view.expandedObjects); got != want {
		t.Fatalf("selected object count = %d, want %d", got, want)
	}
	view.container.Resize(fyne.NewSize(320, 400))
	if got := view.listFrame.Size().Height; got <= 132 {
		t.Fatalf("resized route list height = %.1f, want greater than 132", got)
	}
	waitForNavigationTest(t, func() bool {
		return len(view.routeSnapshot()) == 1 && scrolls.Load() == 1
	})
	if position, _ := view.position.Get(); position != "Position: (10, 20)" {
		t.Fatalf("position = %q", position)
	}
	if routes := view.routeSnapshot(); !reflect.DeepEqual(routes, []string{"↗ (12, 18)  Up"}) {
		t.Fatalf("routes = %v", routes)
	}
	if status, _ := view.status.Get(); status != "" {
		t.Fatalf("route status = %q, want empty", status)
	}
	if view.statusLabel.Visible() {
		t.Fatal("route statistics row is still visible")
	}

	view.mu.Lock()
	firstDone := view.done
	view.mu.Unlock()
	readsBeforeSwitch := reads.Load()
	view.selectAlias("Alpha")
	select {
	case <-firstDone:
		t.Fatal("switching aliases stopped the shared updater")
	default:
	}
	view.mu.Lock()
	secondDone := view.done
	view.mu.Unlock()
	if firstDone != secondDone {
		t.Fatal("switching aliases started a duplicate updater")
	}
	waitForNavigationTest(t, func() bool { return reads.Load() > readsBeforeSwitch })
	waitForNavigationTest(t, func() bool { return scrolls.Load() == 2 })

	view.setCompact(false)
	stoppedAt := reads.Load()
	time.Sleep(25 * time.Millisecond)
	if got := reads.Load(); got != stoppedAt {
		t.Fatalf("leaving compact view performed %d additional reads", got-stoppedAt)
	}

	view.setCompact(true)
	waitForNavigationTest(t, func() bool { return reads.Load() > stoppedAt })
	view.selectAlias(NAVIGATION_OFF_OPTION)
	if got, want := len(view.container.Objects), len(view.collapsedObjects); got != want {
		t.Fatalf("Off object count = %d, want %d", got, want)
	}
	if got := collapses.Load(); got != 1 {
		t.Fatalf("collapse callbacks = %d, want 1", got)
	}
	stoppedAt = reads.Load()
	time.Sleep(25 * time.Millisecond)
	if got := reads.Load(); got != stoppedAt {
		t.Fatalf("Off performed %d additional reads", got-stoppedAt)
	}
}

func TestNavigationRunnerReusesFloorStatePerAlias(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(game.Games{}, game.Games{}, func() string { return "" }, nil)
	defer view.close()
	first := view.navigationRunner(win.HWND(101)).State
	restarted := view.navigationRunner(win.HWND(101)).State
	otherAlias := view.navigationRunner(win.HWND(202)).State
	if first == nil || first != restarted {
		t.Fatal("same alias did not retain its navigation floor state")
	}
	if first == otherAlias {
		t.Fatal("different aliases shared navigation floor state")
	}
}

func TestNavigationMissingAliasResetsToOff(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(
		game.Games{"selected": win.HWND(123)},
		game.Games{"Alpha": win.HWND(123)},
		func() string { return "" },
		nil,
	)
	defer view.close()
	view.interval = 10 * time.Millisecond
	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) {
		return navigationSnapshot{}, nil
	}
	view.setCompact(true)
	view.selectAlias("Alpha")

	view.mu.Lock()
	delete(view.aliases, "Alpha")
	view.mu.Unlock()
	waitForNavigationTest(t, func() bool {
		view.mu.Lock()
		defer view.mu.Unlock()
		return view.selected == NAVIGATION_OFF_OPTION
	})
	if status, _ := view.status.Get(); status != "Navigation is off." {
		t.Fatalf("status = %q, want navigation off", status)
	}
}

func TestNavigationSwitchDoesNotWaitForPreviousRead(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(
		game.Games{"first": win.HWND(123), "second": win.HWND(456)},
		game.Games{"Alpha": win.HWND(123), "Beta": win.HWND(456)},
		func() string { return "" },
		nil,
	)
	defer view.close()
	firstReadStarted := make(chan struct{})
	releaseFirstRead := make(chan struct{})
	view.readSnapshot = func(hWnd win.HWND) (navigationSnapshot, error) {
		if hWnd == win.HWND(123) {
			select {
			case <-firstReadStarted:
			default:
				close(firstReadStarted)
			}
			<-releaseFirstRead
			return navigationSnapshot{east: 1, south: 1}, nil
		}
		return navigationSnapshot{east: 2, south: 2}, nil
	}
	view.setCompact(true)
	view.selectAlias("Alpha")
	select {
	case <-firstReadStarted:
	case <-time.After(time.Second):
		t.Fatal("first read did not start")
	}

	switched := make(chan struct{})
	go func() {
		view.selectAlias("Beta")
		close(switched)
	}()
	select {
	case <-switched:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("alias switch waited for the previous read")
	}
	close(releaseFirstRead)
	waitForNavigationTest(t, func() bool {
		position, _ := view.position.Get()
		return position == "Position: (2, 2)"
	})
}

func TestNavigationHidingStatusRemovesItsLayoutSpace(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(game.Games{}, game.Games{}, func() string { return "" }, nil)
	view.setExpanded(true)
	view.setDisplay("", "Map data unavailable.", nil, nil)
	view.container.Resize(fyne.NewSize(320, 400))
	withStatus := view.listFrame.Position().Y

	view.setDisplay("Position: (10, 20)", "", []string{"↗ (12, 18)  Up"}, nil)
	withoutStatus := view.listFrame.Position().Y
	if withoutStatus >= withStatus {
		t.Fatalf("list Y after hiding status = %.1f, want less than %.1f", withoutStatus, withStatus)
	}
}

func TestNavigationMapErrorPreservesPosition(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(
		game.Games{"selected": win.HWND(123)},
		game.Games{"Alpha": win.HWND(123)},
		func() string { return "" },
		nil,
	)
	defer view.close()
	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) {
		return navigationSnapshot{east: 28, south: 48}, errors.New("map unavailable")
	}
	view.setCompact(true)
	view.selectAlias("Alpha")

	waitForNavigationTest(t, func() bool {
		position, _ := view.position.Get()
		status, _ := view.status.Get()
		return position == "Position: (28, 48)" && status == "Map data unavailable."
	})
}

func TestRunnerNavigationStatusLeavesMapAvailabilityToUpdater(t *testing.T) {
	if status := runnerNavigationStatus(navigation.STATUS_UNAVAILABLE); status != "" {
		t.Fatalf("unavailable runner status = %q, want hidden duplicate", status)
	}
	if status := runnerNavigationStatus(navigation.STATUS_EXPLORING); status != navigation.STATUS_EXPLORING {
		t.Fatalf("exploring runner status = %q, want %q", status, navigation.STATUS_EXPLORING)
	}
}

func TestNavigationMovementCanStartAndStopIndependently(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(
		game.Games{"selected": win.HWND(123)},
		game.Games{"Alpha": win.HWND(123)},
		func() string { return "C:\\CG" },
		nil,
	)
	defer view.close()
	view.interval = time.Hour
	view.beeperReady = func() bool { return true }
	view.readServer = func(win.HWND) (string, error) { return "6", nil }
	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) {
		return navigationSnapshot{east: 1, south: 1}, nil
	}
	data := navigation.MapData{Width: 2, Height: 1, Walkable: []bool{true, true}, Stairs: []navigation.Stair{{East: 1, Type: navigation.StairUp}}}
	view.newRunner = func(win.HWND) navigation.Runner {
		return navigation.Runner{
			PollInterval: time.Millisecond,
			ReadSnapshot: func() (navigation.MovementSnapshot, error) {
				return navigation.MovementSnapshot{MapCode: 699, PositionSettled: true, Map: data, InMaze: true}, nil
			},
			CanMove: func() bool { return false },
			Move: func(navigation.Point) {
				t.Fatal("navigation moved while paused")
			},
		}
	}
	closedWindows := 0
	view.closeWindows = func(hWnd win.HWND) {
		if hWnd != win.HWND(123) {
			t.Fatalf("closed windows for HWND %v, want 123", hWnd)
		}
		closedWindows++
	}
	stoppedAlerts := 0
	view.stopBeeper = func() { stoppedAlerts++ }
	view.setCompact(true)
	view.selectAlias("Alpha")
	view.setNavigationStatus(navigation.STATUS_VERIFICATION)
	view.toggleNavigation()
	if stoppedAlerts != 1 {
		t.Fatalf("stopped verification alerts = %d, want 1 on Play", stoppedAlerts)
	}
	if closedWindows != 1 {
		t.Fatalf("CloseAllWindows calls = %d, want 1 on navigation start", closedWindows)
	}
	waitForNavigationTest(t, func() bool {
		status, _ := view.navigationStatus.Get()
		return status == navigation.STATUS_PAUSED
	})

	view.mu.Lock()
	done := view.navigationDone
	view.mu.Unlock()
	view.toggleNavigation()
	if closedWindows != 1 {
		t.Fatalf("CloseAllWindows calls = %d, want no call on navigation stop", closedWindows)
	}
	if status, _ := view.navigationStatus.Get(); status != "Navigation stopped" {
		t.Fatalf("status = %q, want stopped", status)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("navigation runner did not stop")
	}
}

func TestNavigationPlayRequiresAlertMusic(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(
		game.Games{"selected": win.HWND(123)},
		game.Games{"Alpha": win.HWND(123)},
		func() string { return "" },
		nil,
	)
	defer view.close()
	view.interval = time.Hour
	view.readSnapshot = func(win.HWND) (navigationSnapshot, error) {
		return navigationSnapshot{}, nil
	}
	view.beeperReady = func() bool { return false }
	notifications := 0
	view.notifyBeeperMissing = func() { notifications++ }
	closedWindows := 0
	view.closeWindows = func(win.HWND) { closedWindows++ }
	view.setCompact(true)
	view.selectAlias("Alpha")

	view.toggleNavigation()

	if status, _ := view.navigationStatus.Get(); status != "" {
		t.Fatalf("status = %q, want no inline alert music message", status)
	}
	if notifications != 1 {
		t.Fatalf("missing beeper notifications = %d, want 1", notifications)
	}
	if closedWindows != 0 {
		t.Fatalf("CloseAllWindows calls = %d, want none when alert music is missing", closedWindows)
	}
	view.mu.Lock()
	running := view.navigationCancel != nil
	view.mu.Unlock()
	if running {
		t.Fatal("navigation started without alert music")
	}
}

func TestNavigationPlayWithoutGameFolderDoesNotStart(t *testing.T) {
	testApp := fynetest.NewApp()
	defer testApp.Quit()

	view := newBattleNavigationView(
		game.Games{"selected": win.HWND(123)},
		game.Games{"Alpha": win.HWND(123)},
		func() string { return "" },
		nil,
	)
	defer view.close()
	view.interval = time.Hour
	view.beeperReady = func() bool { return true }
	notifications := 0
	view.notifyBeeperMissing = func() { notifications++ }
	closedWindows := 0
	view.closeWindows = func(win.HWND) { closedWindows++ }
	view.setCompact(true)
	view.selectAlias("Alpha")

	view.toggleNavigation()

	if notifications != 0 {
		t.Fatalf("setup notifications = %d, want none for missing game folder", notifications)
	}
	if closedWindows != 0 {
		t.Fatalf("CloseAllWindows calls = %d, want none when game folder is missing", closedWindows)
	}
	view.mu.Lock()
	running := view.navigationCancel != nil
	view.mu.Unlock()
	if running {
		t.Fatal("navigation started without a game folder")
	}
}

func waitForNavigationTest(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for navigation state")
}
