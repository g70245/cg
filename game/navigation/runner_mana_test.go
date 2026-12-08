package navigation

import (
	"errors"
	"testing"
	"time"
)

func TestRunnerChecksManaBeforeFirstMoveAndAfterBattle(t *testing.T) {
	data := walkableMap(15, 1)
	data.Stairs = []Stair{{East: 14, Type: StairUp}}
	tick, checks, moves, alerts := 0, 0, 0, 0
	position := Point{}
	cancel := make(chan struct{})
	timeout := time.AfterFunc(time.Second, func() { close(cancel) })
	defer timeout.Stop()
	var status string
	runner := Runner{
		PollInterval: time.Millisecond,
		ReadSnapshot: func() (MovementSnapshot, error) {
			tick++
			if tick == 3 {
				return MovementSnapshot{}, ErrMapUpdating
			}
			return MovementSnapshot{MapCode: 699, Map: data, InMaze: true, Position: position, PositionSettled: true}, nil
		},
		CanMove: func() bool { return tick != 3 },
		Move: func(delta Point) {
			moves++
			position.East += delta.East
		},
		CheckMana: func() (bool, error) {
			checks++
			switch checks {
			case 1:
				if tick != 1 || moves != 0 {
					t.Fatalf("first MP check at tick %d after %d moves", tick, moves)
				}
				return false, nil
			case 2:
				if tick != 4 || moves != 2 {
					t.Fatalf("post-battle MP check at tick %d after %d moves", tick, moves)
				}
				return true, nil
			default:
				t.Fatal("unexpected MP check")
				return false, nil
			}
		},
		OnLowMana: func() { alerts++ },
	}
	err := runner.Run(cancel, StairUp, func(s string) { status = s })
	if err != nil || status != STATU1_2O1_2ANA || checks != 2 || moves != 2 || alerts != 1 {
		t.Fatalf("Run() = %v, status %q, checks %d, moves %d, alerts %d", err, status, checks, moves, alerts)
	}
}

func TestRunnerStopsBeforeFirstMoveOnManaFailureAndRechecksOnPlay(t *testing.T) {
	data := walkableMap(2, 1)
	data.Stairs = []Stair{{East: 1, Type: StairUp}}
	var checks, moves, alerts int
	var low bool
	var checkErr error
	runner := Runner{
		PollInterval: time.Millisecond,
		ReadSnapshot: func() (MovementSnapshot, error) {
			if moves > 0 {
				return MovementSnapshot{MapCode: 700}, nil
			}
			return MovementSnapshot{MapCode: 699, Map: data, InMaze: true, PositionSettled: true}, nil
		},
		CanMove: func() bool { return true },
		Move:    func(Point) { moves++ },
		CheckMana: func() (bool, error) {
			checks++
			return low, checkErr
		},
		OnLowMana: func() { alerts++ },
	}
	for _, tt := range []struct {
		low                   bool
		err                   error
		status                string
		wantMoves, wantAlerts int
	}{
		{low: true, status: STATU1_2O1_2ANA, wantAlerts: 1},
		{err: errors.New("read failed"), status: STATU1_2AN1_2HEC1_2AILED},
		{status: STATU1_2OMPLETED, wantMoves: 1},
	} {
		low, checkErr = tt.low, tt.err
		checks, moves, alerts = 0, 0, 0
		cancel := make(chan struct{})
		timeout := time.AfterFunc(time.Second, func() { close(cancel) })
		var status string
		err := runner.Run(cancel, StairUp, func(s string) { status = s })
		timeout.Stop()
		if err != nil || status != tt.status || checks != 1 || moves != tt.wantMoves || alerts != tt.wantAlerts {
			t.Fatalf("Run() = %v, status %q (want %q), checks %d, moves %d, alerts %d", err, status, tt.status, checks, moves, alerts)
		}
	}
}
