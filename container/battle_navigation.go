package container

import (
	"cg/game"
	"cg/game/battle"
	"cg/game/enum/movement"
	"cg/game/navigation"
	"cg/internal"
	"cg/utils"
	"errors"
	"fmt"
	"image/color"
	"log"
	"math"
	"sort"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/g70245/win"
)

const (
	NAVIGATION_OFF_OPTION           = "Navigation Off"
	NAVIGATION_ALERT_MUSIC_REMINDER = "Select alert music before navigation."
	NAVIGATION_UPDATE_INTERVAL      = 500 * time.Millisecond
)

type navigationSnapshot struct {
	east, south   int
	routes        []navigation.Route
	npcs          []game.SceneNPC
	npcFloor      navigationNPCFloor
	npcReadFailed bool
}

type navigationNPCFloor struct {
	path         string
	headerSecond uint32
}

type navigationNPCMemory struct {
	headerSecond uint32
	seen         map[game.SceneNPC]struct{}
}

type navigationFloorIdentity struct {
	code uint32
	name string
}

type navigationContext struct {
	root   string
	server string
}

type battleNavigationView struct {
	container         *fyne.Container
	controls          *fyne.Container
	selector          *widget.Select
	destination       *widget.Select
	navigationButton  *widget.Button
	listFrame         *fyne.Container
	collapsedControls []fyne.CanvasObject
	expandedControls  []fyne.CanvasObject
	collapsedObjects  []fyne.CanvasObject
	expandedObjects   []fyne.CanvasObject

	position              binding.String
	status                binding.String
	statusLabel           *widget.Label
	navigationStatus      binding.String
	navigationStatusLabel *widget.Label
	routeList             *widget.List
	scrollToTop           func()
	routesMu              sync.RWMutex
	routes                []string
	stairRouteCount       int

	games               game.Games
	allGames            game.Games
	gameDir             func() string
	readSnapshot        func(win.HWND) (navigationSnapshot, error)
	readServer          func(win.HWND) (string, error)
	checkMana           func() (bool, error)
	newRunner           func(win.HWND) navigation.Runner
	closeWindows        func(win.HWND)
	beeperReady         func() bool
	playBeeper          func()
	stopBeeper          func()
	notifyBeeperMissing func()
	interval            time.Duration
	onCollapsed         func()

	mu               sync.Mutex
	mapLoadMu        sync.Mutex
	displayMu        sync.Mutex
	scrollRevision   uint64
	npcsByMapPath    map[string]navigationNPCMemory // Resolved path includes the game folder, server, and filename.
	aliases          map[string]win.HWND
	selected         string
	compact          bool
	revision         uint64
	cancel           chan struct{}
	wake             chan struct{}
	done             chan struct{}
	cache            navigation.FileCache
	resolver         navigation.PathResolver
	mapIdentities    map[win.HWND]navigationFloorIdentity
	mapContexts      map[win.HWND]navigationContext
	workers          map[win.HWND]*battle.Worker
	navigationStates map[win.HWND]*navigation.TraversalState
	navigationCancel chan struct{}
	navigationDone   chan struct{}
}

func newBattleNavigationView(games, allGames game.Games, gameDir func() string, onCollapsed func()) *battleNavigationView {
	view := &battleNavigationView{
		games:            games,
		allGames:         allGames,
		gameDir:          gameDir,
		interval:         NAVIGATION_UPDATE_INTERVAL,
		selected:         NAVIGATION_OFF_OPTION,
		aliases:          make(map[string]win.HWND),
		position:         binding.NewString(),
		status:           binding.NewString(),
		navigationStatus: binding.NewString(),
		navigationStates: make(map[win.HWND]*navigation.TraversalState),
		mapIdentities:    make(map[win.HWND]navigationFloorIdentity),
		onCollapsed:      onCollapsed,
	}
	view.readSnapshot = view.loadSnapshot
	view.readServer = func(hWnd win.HWND) (string, error) {
		title, err := internal.WindowTitle(hWnd)
		if err != nil {
			return "", fmt.Errorf("navigation server title: %w", err)
		}
		return navigation.ServerDirectory(title)
	}
	view.newRunner = view.navigationRunner
	view.closeWindows = game.CloseAllWindows
	view.beeperReady = utils.Beeper.IsReady
	view.playBeeper = utils.Beeper.Play
	view.stopBeeper = utils.Beeper.Stop
	view.notifyBeeperMissing = func() { notifySetupMessage("Navigation Setup", NAVIGATION_ALERT_MUSIC_REMINDER) }
	view.refreshAliases()

	view.selector = widget.NewSelect(view.aliasOptions(), view.selectAlias)
	view.selector.PlaceHolder = NAVIGATION_OFF_OPTION
	view.selector.Selected = NAVIGATION_OFF_OPTION

	positionLabel := widget.NewLabelWithData(view.position)
	view.statusLabel = widget.NewLabelWithData(view.status)
	view.navigationStatusLabel = widget.NewLabelWithData(view.navigationStatus)
	view.navigationStatusLabel.Hide()
	positionRow := container.NewHBox(positionLabel, view.navigationStatusLabel)
	view.destination = widget.NewSelect([]string{string(navigation.StairUp), string(navigation.StairDown)}, func(selected string) {
		view.stopNavigation(true)
		view.clearNavigationExitAttempts()
	})
	view.destination.Selected = string(navigation.StairUp)
	view.navigationButton = widget.NewButtonWithIcon("", theme.MediaPlayIcon(), view.toggleNavigation)
	view.navigationButton.Importance = widget.WarningImportance
	navigationControls := container.NewBorder(nil, nil, nil, view.navigationButton, view.destination)
	view.routeList = widget.NewList(
		func() int {
			view.routesMu.RLock()
			defer view.routesMu.RUnlock()
			return len(view.routes)
		},
		func() fyne.CanvasObject {
			return widget.NewRichTextWithText("")
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			view.routesMu.RLock()
			if id >= len(view.routes) {
				view.routesMu.RUnlock()
				return
			}
			text, isStair := view.routes[id], id < view.stairRouteCount
			view.routesMu.RUnlock()

			row := object.(*widget.RichText)
			segment := row.Segments[0].(*widget.TextSegment)
			style := widget.RichTextStyleInline
			style.ColorName = NAVIGATION_NPC_TEXT_COLOR
			style.TextStyle.Monospace = !isStair
			style.TextStyle.Symbol = isStair
			if isStair {
				style.ColorName = NAVIGATION_STAIR_TEXT_COLOR
			}
			*segment = widget.TextSegment{Text: text, Style: style}
			row.Refresh()
		},
	)
	view.scrollToTop = view.routeList.ScrollToTop
	listSize := canvas.NewRectangle(color.Transparent)
	listSize.SetMinSize(fyne.NewSize(280, 132))
	view.listFrame = container.NewMax(listSize, view.routeList)

	view.collapsedControls = []fyne.CanvasObject{view.selector}
	view.expandedControls = append(append([]fyne.CanvasObject(nil), view.collapsedControls...),
		navigationControls,
		positionRow,
		view.statusLabel,
	)
	view.controls = container.NewVBox(view.collapsedControls...)
	view.collapsedObjects = []fyne.CanvasObject{view.controls}
	view.expandedObjects = []fyne.CanvasObject{view.controls, view.listFrame}
	view.container = container.NewVBox(view.collapsedObjects...)
	view.clearDisplay("Navigation is off.")
	return view
}

func (view *battleNavigationView) aliasOptions() []string {
	view.mu.Lock()
	defer view.mu.Unlock()
	return view.aliasOptionsLocked()
}

func (view *battleNavigationView) aliasOptionsLocked() []string {
	aliases := make([]string, 0, len(view.aliases))
	for alias := range view.aliases {
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	return append([]string{NAVIGATION_OFF_OPTION}, aliases...)
}

func (view *battleNavigationView) refreshAliases() {
	aliases := make(map[string]win.HWND)
	for _, hWnd := range view.games.GetHWNDs() {
		if alias := view.allGames.FindKey(hWnd); alias != "" {
			aliases[alias] = hWnd
		}
	}

	view.mu.Lock()
	view.aliases = aliases
	view.mu.Unlock()
}

func (view *battleNavigationView) selectAlias(alias string) {
	view.stopNavigation(true)
	view.refreshAliases()

	view.mu.Lock()
	if _, ok := view.aliases[alias]; !ok {
		alias = NAVIGATION_OFF_OPTION
	}
	view.selected = alias
	view.revision++
	compact := view.compact
	running := view.cancel != nil
	wake := view.wake
	view.mu.Unlock()

	if alias == NAVIGATION_OFF_OPTION {
		view.stopUpdater()
		view.selector.Selected = NAVIGATION_OFF_OPTION
		view.selector.Refresh()
		view.setExpanded(false)
		view.clearDisplay("Navigation is off.")
		if compact && view.onCollapsed != nil {
			view.onCollapsed()
		}
		return
	}

	view.setExpanded(true)
	view.clearDisplay("Loading route data...")
	if compact {
		if running {
			select {
			case wake <- struct{}{}:
			default:
			}
		} else {
			view.startUpdater()
		}
	}
}

func (view *battleNavigationView) setCompact(compact bool) {
	if !compact {
		view.stopNavigation(true)
	}
	view.stopUpdater()
	view.refreshAliases()

	view.mu.Lock()
	view.compact = compact
	selected := view.selected
	_, valid := view.aliases[selected]
	options := view.aliasOptionsLocked()
	if selected != NAVIGATION_OFF_OPTION && !valid {
		view.selected = NAVIGATION_OFF_OPTION
		selected = NAVIGATION_OFF_OPTION
	}
	view.mu.Unlock()

	view.selector.Options = options
	view.selector.Selected = selected
	view.selector.Refresh()
	view.setExpanded(selected != NAVIGATION_OFF_OPTION)
	if compact && selected != NAVIGATION_OFF_OPTION {
		view.startUpdater()
	}
}

func (view *battleNavigationView) startUpdater() {
	view.mu.Lock()
	if !view.compact || view.selected == NAVIGATION_OFF_OPTION || view.cancel != nil {
		view.mu.Unlock()
		return
	}
	cancel := make(chan struct{})
	wake := make(chan struct{}, 1)
	done := make(chan struct{})
	view.cancel = cancel
	view.wake = wake
	view.done = done
	view.mu.Unlock()

	go view.runUpdater(cancel, wake, done)
}

func (view *battleNavigationView) runUpdater(cancel, wake <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	if !view.update(cancel) {
		return
	}

	ticker := time.NewTicker(view.interval)
	defer ticker.Stop()
	for {
		select {
		case <-cancel:
			return
		case <-wake:
			if !view.update(cancel) {
				return
			}
		case <-ticker.C:
			if !view.update(cancel) {
				return
			}
		}
	}
}

func (view *battleNavigationView) update(cancel <-chan struct{}) bool {
	view.mu.Lock()
	alias := view.selected
	hWnd, ok := view.aliases[alias]
	reader := view.readSnapshot
	revision := view.revision
	view.mu.Unlock()
	if !ok {
		view.resetMissingAlias(cancel)
		return false
	}

	snapshot, err := reader(hWnd)
	select {
	case <-cancel:
		return false
	default:
	}
	view.mu.Lock()
	current := view.revision == revision && view.selected == alias && view.aliases[alias] == hWnd
	view.mu.Unlock()
	if !current {
		return true
	}
	view.displayMu.Lock()
	defer view.displayMu.Unlock()
	select {
	case <-cancel:
		return false
	default:
	}
	view.mu.Lock()
	current = view.revision == revision && view.selected == alias && view.aliases[alias] == hWnd
	view.mu.Unlock()
	if !current {
		return true
	}
	position := fmt.Sprintf("Position: (%d, %d)", snapshot.east, snapshot.south)
	if err != nil {
		message := "Map data unavailable."
		if errors.Is(err, navigation.ErrUnsupportedServer) {
			message = "Server not supported."
		}
		view.setDisplay(position, message, nil, nil)
		return true
	}

	items := make([]string, len(snapshot.routes))
	for i, route := range snapshot.routes {
		items[i] = fmt.Sprintf("%s (%d, %d)  %s", route.Direction, route.East, route.South, route.Type)
	}
	npcs := view.updateSeenNPCs(snapshot)
	var status string
	if snapshot.npcReadFailed {
		status = "NPC data unavailable."
	} else if len(items) == 0 && len(npcs) == 0 {
		status = "No routes found."
	}
	view.setDisplay(position, status, items, npcs)
	if len(items) == 0 && len(npcs) == 0 {
		return true
	}
	if view.scrollRevision != revision {
		view.scrollRevision = revision
		view.scrollToTop()
	}
	return true
}

// Caller holds displayMu after confirming the snapshot still belongs to the selected window.
func (view *battleNavigationView) updateSeenNPCs(snapshot navigationSnapshot) []string {
	floor := snapshot.npcFloor
	if floor.path == "" {
		return nil
	}
	memory, exists := view.npcsByMapPath[floor.path]
	if !exists || memory.headerSecond != floor.headerSecond {
		if view.npcsByMapPath == nil {
			view.npcsByMapPath = make(map[string]navigationNPCMemory)
		}
		memory = navigationNPCMemory{
			headerSecond: floor.headerSecond,
			seen:         make(map[game.SceneNPC]struct{}),
		}
		view.npcsByMapPath[floor.path] = memory
	}
	for _, npc := range snapshot.npcs {
		memory.seen[npc] = struct{}{}
	}
	return formatNavigationNPCs(memory.seen, navigation.Point{East: snapshot.east, South: snapshot.south})
}

func formatNavigationNPCs(seen map[game.SceneNPC]struct{}, position navigation.Point) []string {
	npcs := make([]game.SceneNPC, 0, len(seen))
	for npc := range seen {
		npcs = append(npcs, npc)
	}
	distance := func(npc game.SceneNPC) int64 {
		east := int64(npc.East) - int64(position.East)
		south := int64(npc.South) - int64(position.South)
		return east*east + south*south
	}
	sort.Slice(npcs, func(i, j int) bool {
		left, right := npcs[i], npcs[j]
		if a, b := distance(left), distance(right); a != b {
			return a < b
		}
		if left.East != right.East {
			return left.East < right.East
		}
		if left.South != right.South {
			return left.South < right.South
		}
		return left.Name < right.Name
	})
	items := make([]string, len(npcs))
	for i, npc := range npcs {
		target := navigation.Point{East: npc.East, South: npc.South}
		direction := navigation.DirectionBetween(position, target)
		items[i] = fmt.Sprintf("%s (%d, %d)  NPC %s", direction, npc.East, npc.South, npc.Name)
	}
	return items
}

func (view *battleNavigationView) resetMissingAlias(cancel <-chan struct{}) {
	select {
	case <-cancel:
		return
	default:
	}
	view.stopNavigation(true)
	view.mu.Lock()
	view.selected = NAVIGATION_OFF_OPTION
	compact := view.compact
	view.mu.Unlock()
	view.selector.Selected = NAVIGATION_OFF_OPTION
	view.selector.Refresh()
	view.setExpanded(false)
	view.clearDisplay("Navigation is off.")
	if compact && view.onCollapsed != nil {
		view.onCollapsed()
	}
}

func (view *battleNavigationView) stopUpdater() {
	view.mu.Lock()
	cancel := view.cancel
	done := view.done
	view.cancel = nil
	view.wake = nil
	view.done = nil
	view.mu.Unlock()
	if cancel == nil {
		return
	}
	close(cancel)
	<-done
}

func (view *battleNavigationView) close() {
	done := view.stopNavigation(true)
	if done != nil {
		<-done
	}
	view.stopUpdater()
}

func (view *battleNavigationView) setWorkers(workers battle.Workers) {
	view.mu.Lock()
	view.workers = make(map[win.HWND]*battle.Worker, len(workers))
	for _, worker := range workers {
		view.workers[worker.GetHandle()] = worker
	}
	view.mu.Unlock()
}

func (view *battleNavigationView) toggleNavigation() {
	view.mu.Lock()
	running := view.navigationCancel != nil
	view.mu.Unlock()
	if running {
		view.stopNavigation(false)
		view.setNavigationStatus("Navigation stopped")
		return
	}
	view.startNavigation()
}

func (view *battleNavigationView) startNavigation() {
	status, _ := view.navigationStatus.Get()
	if (status == navigation.STATUS_VERIFICATION || status == navigation.STATUS_LOW_MANA) && view.stopBeeper != nil {
		view.stopBeeper()
	}
	view.stopNavigation(true)
	view.mu.Lock()
	alias := view.selected
	hWnd, ok := view.aliases[alias]
	compact := view.compact
	worker := view.workers[hWnd]
	view.mu.Unlock()
	if !compact || !ok || alias == NAVIGATION_OFF_OPTION {
		return
	}
	if worker != nil && worker.MovementMode() != movement.None {
		view.setNavigationStatus("Disable battle movement first.")
		return
	}
	if view.beeperReady == nil || !view.beeperReady() {
		if view.notifyBeeperMissing != nil {
			view.notifyBeeperMissing()
		}
		return
	}
	if view.gameDir == nil || view.gameDir() == "" {
		return
	}
	if _, err := view.readNavigationContext(hWnd); err != nil {
		view.setNavigationStatus("Server not supported.")
		return
	}
	view.closeWindows(hWnd)
	targetType := navigation.StairType(view.destination.Selected)
	cancel := make(chan struct{})
	done := make(chan struct{})
	view.mu.Lock()
	view.navigationCancel = cancel
	view.navigationDone = done
	view.mu.Unlock()
	turn(theme.MediaStopIcon(), view.navigationButton)

	runner := view.newRunner(hWnd)
	go func() {
		defer close(done)
		err := runner.Run(cancel, targetType, func(status string) {
			view.mu.Lock()
			current := view.navigationDone == done
			view.mu.Unlock()
			if current {
				view.setNavigationStatus(runnerNavigationStatus(status))
			}
		})
		view.mu.Lock()
		current := view.navigationDone == done
		if current {
			view.navigationCancel = nil
			view.navigationDone = nil
		}
		view.mu.Unlock()
		if !current {
			return
		}
		if err != nil {
			view.setNavigationStatus("Navigation unavailable.")
		}
		turn(theme.MediaPlayIcon(), view.navigationButton)
	}()
}

func runnerNavigationStatus(status string) string {
	if status == navigation.STATUS_UNAVAILABLE {
		return ""
	}
	return status
}

func (view *battleNavigationView) navigationRunner(hWnd win.HWND) navigation.Runner {
	expected, contextErr := view.readNavigationContext(hWnd)
	if contextErr == nil {
		view.mapLoadMu.Lock()
		view.rememberNavigationContext(hWnd, expected)
		view.mapLoadMu.Unlock()
	}
	state := view.navigationState(hWnd)
	checkContext := func() error {
		if contextErr != nil {
			return navigation.ErrUnsupportedServer
		}
		current, err := view.readNavigationContext(hWnd)
		if err != nil || current != expected {
			return navigation.ErrContextChanged
		}
		view.mu.Lock()
		stateCurrent := view.navigationStates[hWnd] == state
		view.mu.Unlock()
		if !stateCurrent {
			return navigation.ErrContextChanged
		}
		return nil
	}
	runner := navigation.Runner{
		ReadSnapshot: func() (navigation.MovementSnapshot, error) {
			if err := checkContext(); err != nil {
				return navigation.MovementSnapshot{}, err
			}
			snapshot, err := view.loadMovementSnapshot(hWnd)
			if contextErr := checkContext(); contextErr != nil {
				return navigation.MovementSnapshot{}, contextErr
			}
			return snapshot, err
		},
		CanMove: view.allWindowsCanMove,
		Move: func(delta navigation.Point) {
			if checkContext() == nil {
				game.MoveMapOffset(hWnd, delta.East, delta.South)
			}
		},
		State: state,
		VerificationTriggered: func() bool {
			return game.IsVerificationTriggered(view.gameDir())
		},
		OnVerification: view.playBeeper,
		OnLowMana:      view.playBeeper,
	}
	if view.checkMana != nil {
		runner.CheckMana = func() (bool, error) {
			low, err := view.checkMana()
			if err != nil {
				log.Printf("Navigation MP check failed: %v", err)
			}
			return low, err
		}
	}
	return runner
}

func (view *battleNavigationView) navigationState(hWnd win.HWND) *navigation.TraversalState {
	view.mu.Lock()
	state := view.navigationStates[hWnd]
	if state == nil {
		state = &navigation.TraversalState{}
		view.navigationStates[hWnd] = state
	}
	view.mu.Unlock()
	return state
}

func (view *battleNavigationView) clearNavigationExitAttempts() {
	view.mu.Lock()
	states := make([]*navigation.TraversalState, 0, len(view.navigationStates))
	for _, state := range view.navigationStates {
		states = append(states, state)
	}
	view.mu.Unlock()
	for _, state := range states {
		state.ClearExitAttempts()
	}
}

func (view *battleNavigationView) stopNavigation(clearStatus bool) chan struct{} {
	view.mu.Lock()
	cancel := view.navigationCancel
	done := view.navigationDone
	view.navigationCancel = nil
	view.navigationDone = nil
	view.mu.Unlock()
	if cancel != nil {
		close(cancel)
	}
	if view.navigationButton != nil {
		turn(theme.MediaPlayIcon(), view.navigationButton)
	}
	if clearStatus {
		view.setNavigationStatus("")
	}
	return done
}

func (view *battleNavigationView) allWindowsCanMove() bool {
	for _, hWnd := range view.games.GetHWNDs() {
		if game.GetScene(hWnd) != game.NORMAL_SCENE {
			return false
		}
	}
	return true
}

func (view *battleNavigationView) setExpanded(expanded bool) {
	if expanded {
		view.controls.Objects = view.expandedControls
		view.controls.Refresh()
		view.container.Layout = layout.NewBorderLayout(view.controls, nil, nil, nil)
		view.container.Objects = view.expandedObjects
	} else {
		view.controls.Objects = view.collapsedControls
		view.controls.Refresh()
		view.container.Layout = layout.NewVBoxLayout()
		view.container.Objects = view.collapsedObjects
	}
	view.container.Refresh()
}

func (view *battleNavigationView) clearDisplay(status string) {
	view.displayMu.Lock()
	defer view.displayMu.Unlock()
	view.setDisplay("", status, nil, nil)
}

func (view *battleNavigationView) setDisplay(position, status string, routes, npcs []string) {
	view.position.Set(position)
	view.status.Set(status)
	statusVisible := status != ""
	visibilityChanged := view.statusLabel.Visible() != statusVisible
	if !statusVisible {
		view.statusLabel.Hide()
	} else {
		view.statusLabel.Show()
	}
	if visibilityChanged {
		view.controls.Refresh()
		view.container.Refresh()
	}
	view.routesMu.Lock()
	view.routes = append(view.routes[:0], routes...)
	view.stairRouteCount = len(view.routes)
	view.routes = append(view.routes, npcs...)
	view.routesMu.Unlock()
	view.routeList.Refresh()
}

func (view *battleNavigationView) setNavigationStatus(status string) {
	view.navigationStatus.Set(status)
	visible := status != ""
	visibilityChanged := view.navigationStatusLabel.Visible() != visible
	if visible {
		view.navigationStatusLabel.Show()
	} else {
		view.navigationStatusLabel.Hide()
	}
	if visibilityChanged {
		view.controls.Refresh()
		view.container.Refresh()
	}
}

func (view *battleNavigationView) routeSnapshot() []string {
	view.routesMu.RLock()
	defer view.routesMu.RUnlock()
	return append([]string(nil), view.routes...)
}

func (view *battleNavigationView) loadSnapshot(hWnd win.HWND) (navigationSnapshot, error) {
	code, name, path, data, position, err := view.loadMap(hWnd)
	if err != nil {
		position = game.GetCurrentGamePos(hWnd)
		return navigationSnapshot{east: int(position.X), south: int(position.Y)}, err
	}
	inMaze := navigation.IsMazePath(view.gameDir(), path)
	if !inMaze {
		view.navigationState(hWnd).Reset()
	}
	east, south := int(position.X), int(position.Y)
	snapshot := navigationSnapshot{
		east:   east,
		south:  south,
		routes: navigation.BuildRoutes(data.Stairs, east, south),
	}
	if !inMaze {
		return snapshot, nil
	}
	snapshot.npcFloor = navigationNPCFloor{
		path:         path,
		headerSecond: data.MazeHeaderSecond,
	}
	if game.GetScene(hWnd) != game.NORMAL_SCENE {
		return snapshot, nil
	}

	npcs, npcErr := game.ReadSceneNPCs(hWnd)
	if game.GetMapCode(hWnd) != code || game.GetMapName(hWnd) != name {
		return snapshot, navigation.ErrMapUpdating
	}
	if game.GetScene(hWnd) != game.NORMAL_SCENE {
		return snapshot, nil
	}
	if npcErr != nil {
		snapshot.npcReadFailed = true
		return snapshot, nil
	}
	for _, npc := range npcs {
		if npc.East >= 0 && npc.East < data.Width && npc.South >= 0 && npc.South < data.Height {
			snapshot.npcs = append(snapshot.npcs, npc)
		}
	}
	return snapshot, nil
}

func (view *battleNavigationView) loadMovementSnapshot(hWnd win.HWND) (navigation.MovementSnapshot, error) {
	code, name, path, data, position, err := view.loadMap(hWnd)
	if err != nil {
		return navigation.MovementSnapshot{}, err
	}
	roundedEast := math.Round(position.X)
	roundedSouth := math.Round(position.Y)
	return navigation.MovementSnapshot{
		MapCode: code,
		MapName: name,
		Position: navigation.Point{
			East:  int(roundedEast),
			South: int(roundedSouth),
		},
		PositionSettled: math.Abs(position.X-roundedEast) < 0.1 && math.Abs(position.Y-roundedSouth) < 0.1,
		ExactEast:       position.X,
		ExactSouth:      position.Y,
		Map:             data,
		InMaze:          navigation.IsMazePath(view.gameDir(), path),
	}, nil
}

func (view *battleNavigationView) loadMap(hWnd win.HWND) (uint32, string, string, navigation.MapData, game.GamePos, error) {
	view.mapLoadMu.Lock()
	defer view.mapLoadMu.Unlock()

	context, err := view.readNavigationContext(hWnd)
	if err != nil {
		view.rememberNavigationContext(hWnd, context)
		return 0, "", "", navigation.MapData{}, game.GamePos{}, err
	}
	view.rememberNavigationContext(hWnd, context)
	code := game.GetMapCode(hWnd)
	name := game.GetMapName(hWnd)
	identity := navigationFloorIdentity{code: code, name: name}
	if view.mapIdentities == nil {
		view.mapIdentities = make(map[win.HWND]navigationFloorIdentity)
	}
	previous, knownIdentity := view.mapIdentities[hWnd]
	floorChanged := knownIdentity && previous != identity
	if floorChanged {
		view.cache.Invalidate()
	}
	path, err := view.resolver.Resolve(context.root, context.server, code)
	if err != nil {
		return 0, "", "", navigation.MapData{}, game.GamePos{}, err
	}
	data, err := view.cache.Load(context.root, path)
	if err != nil {
		return 0, "", "", navigation.MapData{}, game.GamePos{}, err
	}
	after, contextErr := view.readNavigationContext(hWnd)
	if contextErr != nil || after != context {
		view.rememberNavigationContext(hWnd, after)
		return 0, "", "", navigation.MapData{}, game.GamePos{}, navigation.ErrContextChanged
	}
	if game.GetMapCode(hWnd) != code || game.GetMapName(hWnd) != name {
		view.cache.Invalidate()
		return 0, "", "", navigation.MapData{}, game.GamePos{}, navigation.ErrMapUpdating
	}
	position := game.GetCurrentGamePos(hWnd)
	if floorChanged && navigation.IsMazePath(context.root, path) && !hasNearbyTransition(data.Stairs, position) {
		view.cache.Invalidate()
		return 0, "", "", navigation.MapData{}, game.GamePos{}, navigation.ErrMapUpdating
	}
	view.mapIdentities[hWnd] = identity
	return code, name, path, data, position, nil
}

func (view *battleNavigationView) readNavigationContext(hWnd win.HWND) (navigationContext, error) {
	server, err := view.readServer(hWnd)
	return navigationContext{root: view.gameDir(), server: server}, err
}

// Called under mapLoadMu. Replace the state so an old runner cannot mutate
// the new server's entry/exit memory while cancellation is being observed.
func (view *battleNavigationView) rememberNavigationContext(hWnd win.HWND, context navigationContext) {
	if view.mapContexts == nil {
		view.mapContexts = make(map[win.HWND]navigationContext)
	}
	previous, known := view.mapContexts[hWnd]
	if known && previous != context {
		view.cache.Invalidate()
		delete(view.mapIdentities, hWnd)
		view.mu.Lock()
		delete(view.navigationStates, hWnd)
		view.mu.Unlock()
	}
	view.mapContexts[hWnd] = context
}

func hasNearbyTransition(stairs []navigation.Stair, position game.GamePos) bool {
	east := int(math.Round(position.X))
	south := int(math.Round(position.Y))
	for _, stair := range stairs {
		if absInt(stair.East-east) <= 1 && absInt(stair.South-south) <= 1 {
			return true
		}
	}
	return false
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
