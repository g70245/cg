package container

import (
	"cg/game"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/g70245/win"
)

const RIDING_STEPS_UPDATE_INTERVAL = time.Second
const RIDING_STEPS_PER_TURN = 50

type ridingRoundState struct {
	lastSteps           uint32
	hasSample           bool
	inBattle            bool
	completedTurns      uint32
	turnAtReset         uint32
	totalTurns          uint64
	mapRidingStateKnown bool
	mountedOnLastMap    bool
}

func (state *ridingRoundState) update(sample game.RidingStatus) uint32 {
	switch sample.Scene {
	case game.CLIENT_SCENE_BATTLE:
		state.inBattle = true
		if !sample.RoundPending {
			state.completedTurns = max(state.completedTurns, sample.CompletedTurns)
		}
	case game.CLIENT_SCENE_MAP:
		if sample.MapRidingStateKnown {
			state.mapRidingStateKnown = true
			state.mountedOnLastMap = sample.HasRidingAttachment
		}
		if state.inBattle {
			if !sample.RoundPending {
				state.completedTurns = max(state.completedTurns, sample.CompletedTurns)
			}
			state.totalTurns += uint64(state.completedTurns - state.turnAtReset)
			state.inBattle = false
			state.completedTurns = 0
			state.turnAtReset = 0
		}
	case game.CLIENT_SCENE_LOGIN:
		state.mapRidingStateKnown = false
		state.mountedOnLastMap = false
	}

	if state.hasSample && sample.Steps > state.lastSteps {
		state.totalTurns = 0
		state.turnAtReset = state.completedTurns
	}
	state.lastSteps = sample.Steps
	state.hasSample = true
	cost := (state.totalTurns + uint64(state.completedTurns-state.turnAtReset)) * RIDING_STEPS_PER_TURN
	if cost >= uint64(sample.Steps) {
		return 0
	}
	return sample.Steps - uint32(cost)
}

type ridingStepsTarget struct {
	alias string
	hWnd  win.HWND
}

type ridingStepsView struct {
	container fyne.CanvasObject
	status    *widget.RichText
	read      func(win.HWND) (game.RidingStatus, error)
	rounds    map[win.HWND]ridingRoundState // Owned by the updater goroutine.
	interval  time.Duration

	mu        sync.RWMutex
	targets   map[win.HWND]string
	visible   bool
	text      string
	onVisible func(bool)
	wake      chan struct{}
	cancel    chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

func newRidingStepsView(games, allGames game.Games) *ridingStepsView {
	return newRidingStepsViewWith(games, allGames, game.ReadRidingStatus, RIDING_STEPS_UPDATE_INTERVAL)
}

func newRidingStepsViewWith(games, allGames game.Games, read func(win.HWND) (game.RidingStatus, error), interval time.Duration) *ridingStepsView {
	status := widget.NewRichText()
	view := &ridingStepsView{
		container: container.NewHScroll(status),
		status:    status,
		read:      read,
		rounds:    make(map[win.HWND]ridingRoundState, len(games)),
		interval:  interval,
		targets:   make(map[win.HWND]string, len(games)),
		wake:      make(chan struct{}, 1),
		cancel:    make(chan struct{}),
		done:      make(chan struct{}),
	}
	view.container.Hide()
	view.refreshAliases(games, allGames)
	go view.run()
	return view
}

func (view *ridingStepsView) refreshAliases(games, allGames game.Games) {
	targets := make(map[win.HWND]string, len(games))
	for groupAlias, hWnd := range games {
		alias := allGames.FindKey(hWnd)
		if alias == "" {
			alias = groupAlias
		}
		targets[hWnd] = alias
	}

	view.mu.Lock()
	view.targets = targets
	view.mu.Unlock()

	select {
	case view.wake <- struct{}{}:
	default:
	}
}

func (view *ridingStepsView) setVisibilityChanged(callback func(bool)) {
	view.mu.Lock()
	view.onVisible = callback
	visible := view.visible
	view.mu.Unlock()

	callback(visible)
}

func (view *ridingStepsView) run() {
	defer close(view.done)
	view.update()

	ticker := time.NewTicker(view.interval)
	defer ticker.Stop()
	for {
		select {
		case <-view.cancel:
			return
		case <-view.wake:
			view.update()
		case <-ticker.C:
			view.update()
		}
	}
}

func (view *ridingStepsView) update() {
	view.mu.RLock()
	for hWnd := range view.rounds {
		if _, present := view.targets[hWnd]; !present {
			delete(view.rounds, hWnd)
		}
	}
	targets := make([]ridingStepsTarget, 0, len(view.targets))
	for hWnd, alias := range view.targets {
		targets = append(targets, ridingStepsTarget{alias: alias, hWnd: hWnd})
	}
	view.mu.RUnlock()

	sort.Slice(targets, func(i, j int) bool {
		return targets[i].alias < targets[j].alias
	})

	var turn string
	values := make([]string, 0, len(targets))
	for _, target := range targets {
		sample, err := view.read(target.hWnd)
		if err != nil {
			values = append(values, fmt.Sprintf("%s: ERR", target.alias))
			continue
		}
		state := view.rounds[target.hWnd]
		steps := state.update(sample)
		view.rounds[target.hWnd] = state
		if turn == "" && sample.Scene == game.CLIENT_SCENE_BATTLE {
			turn = fmt.Sprintf("Turn %d", state.completedTurns)
		}
		mountedOnMap := sample.Scene == game.CLIENT_SCENE_MAP && sample.HasRidingAttachment
		showRideInBattle := sample.Scene == game.CLIENT_SCENE_BATTLE && (!state.mapRidingStateKnown || state.mountedOnLastMap)
		if sample.Steps != 0 && (showRideInBattle || mountedOnMap) {
			values = append(values, fmt.Sprintf("%s: %d", target.alias, steps))
		}
	}

	var lines []string
	if turn != "" {
		lines = append(lines, turn)
	}
	if len(values) > 0 {
		lines = append(lines, "Ride "+strings.Join(values, ", "))
	}
	view.setText(lines)
}

func (view *ridingStepsView) setText(lines []string) {
	text := strings.Join(lines, "\n")
	view.mu.RLock()
	unchanged := text == view.text
	view.mu.RUnlock()
	if unchanged {
		return
	}

	style := widget.RichTextStyleInline
	style.Inline = false
	style.TextStyle.Monospace = true
	style.ColorName = RIDING_STATUS_TEXT_COLOR
	segments := make([]widget.RichTextSegment, 0, len(lines))
	for _, line := range lines {
		segments = append(segments, &widget.TextSegment{Text: line, Style: style})
	}
	rowCountChanged := len(view.status.Segments) != len(segments)
	view.status.Segments = segments
	view.status.Refresh()
	view.container.Refresh()
	view.setVisible(len(lines) > 0, rowCountChanged)
	view.mu.Lock()
	view.text = text
	view.mu.Unlock()
}

func (view *ridingStepsView) isVisible() bool {
	view.mu.RLock()
	defer view.mu.RUnlock()
	return view.visible
}

func (view *ridingStepsView) setVisible(visible, rowCountChanged bool) {
	view.mu.Lock()
	visibilityChanged := view.visible != visible
	if !visibilityChanged && !rowCountChanged {
		view.mu.Unlock()
		return
	}
	view.visible = visible
	callback := view.onVisible
	view.mu.Unlock()

	if visibilityChanged {
		if visible {
			view.container.Show()
		} else {
			view.container.Hide()
		}
	}
	if callback != nil {
		callback(visible)
	}
}

func (view *ridingStepsView) close() {
	view.closeOnce.Do(func() {
		close(view.cancel)
		<-view.done
	})
}
