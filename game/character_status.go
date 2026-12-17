package game

import (
	"encoding/binary"
	"fmt"

	"cg/internal"

	"github.com/g70245/win"
)

const (
	XOR_VALUE_SIZE        = 16
	CHARACTER_STATUS_SIZE = XOR_VALUE_SIZE * 4
	RIDING_STEPS_SIZE     = 4
)

type RidingStatus struct {
	Steps               uint32 // Raw remaining steps, even when the map attachment is absent.
	Scene               uint32
	CompletedTurns      uint32
	RoundPending        bool
	HasRidingAttachment bool // Sampled on the map only.
	MapRidingStateKnown bool // The map is ready and the actor context was readable.
}

type CharacterStatus struct {
	CurrentHP uint32
	MaximumHP uint32
	CurrentMP uint32
	MaximumMP uint32
}

func ReadCharacterStatus(hWnd win.HWND) (CharacterStatus, error) {
	data, err := internal.ReadMemoryAtAddress(hWnd, MEMORY_CHARACTER_STATUS, CHARACTER_STATUS_SIZE)
	if err != nil {
		return CharacterStatus{}, fmt.Errorf("read character status: %w", err)
	}

	status, err := decodeCharacterStatus(data)
	if err != nil {
		return CharacterStatus{}, fmt.Errorf("read character status: %w", err)
	}
	return status, nil
}

func ReadRidingSteps(hWnd win.HWND) (uint32, error) {
	data, err := internal.ReadMemoryAtAddress(hWnd, MEMORY_RIDING_REMAINING_STEPS, RIDING_STEPS_SIZE)
	if err != nil {
		return 0, fmt.Errorf("read riding steps: %w", err)
	}

	steps, err := decodeRidingSteps(data)
	if err != nil {
		return 0, fmt.Errorf("read riding steps: %w", err)
	}
	return steps, nil
}

// ReadRidingStatus samples the fields used by the Compact Battle status rows.
func ReadRidingStatus(hWnd win.HWND) (RidingStatus, error) {
	var status RidingStatus
	err := internal.WithMemoryReader(hWnd, func(read internal.MemoryReader) error {
		var err error
		status, err = readRidingStatus(read)
		return err
	})
	if err != nil {
		return RidingStatus{}, fmt.Errorf("read riding status: %w", err)
	}
	return status, nil
}

func readRidingStatus(read internal.MemoryReader) (RidingStatus, error) {
	const SCENE_SIZE = MEMORY_CLIENT_SUB_SCENE_OFFSET + UINT32_MEMORY_SIZE
	const ROUND_PENDING_OFFSET = MEMORY_BATTLE_ROUND_PENDING - MEMORY_BATTLE_ROUND
	for attempt := 0; attempt < 2; attempt++ {
		scene, err := read(MEMORY_CLIENT_SCENE, SCENE_SIZE)
		if err != nil {
			return RidingStatus{}, err
		}
		round, err := read(MEMORY_BATTLE_ROUND, ROUND_PENDING_OFFSET+UINT32_MEMORY_SIZE)
		if err != nil {
			return RidingStatus{}, err
		}

		sceneID := binary.LittleEndian.Uint32(scene)
		subScene := binary.LittleEndian.Uint32(scene[MEMORY_CLIENT_SUB_SCENE_OFFSET:])
		steps, err := read(MEMORY_RIDING_REMAINING_STEPS, RIDING_STEPS_SIZE)
		if err != nil {
			return RidingStatus{}, err
		}
		var hasAttachment, attachmentKnown bool
		if sceneID == CLIENT_SCENE_MAP {
			hasAttachment, attachmentKnown, err = readMapRidingAttachment(read)
			if err != nil {
				return RidingStatus{}, err
			}
		}

		currentScene, err := read(MEMORY_CLIENT_SCENE, SCENE_SIZE)
		if err != nil {
			return RidingStatus{}, err
		}
		if sceneID != binary.LittleEndian.Uint32(currentScene) ||
			sceneID == CLIENT_SCENE_MAP && subScene != binary.LittleEndian.Uint32(currentScene[MEMORY_CLIENT_SUB_SCENE_OFFSET:]) {
			continue
		}
		return RidingStatus{
			Steps:               binary.LittleEndian.Uint32(steps),
			Scene:               sceneID,
			CompletedTurns:      binary.LittleEndian.Uint32(round),
			RoundPending:        binary.LittleEndian.Uint32(round[ROUND_PENDING_OFFSET:]) != 0,
			HasRidingAttachment: hasAttachment,
			MapRidingStateKnown: attachmentKnown && subScene == CLIENT_SUB_SCENE_MAP_READY,
		}, nil
	}
	return RidingStatus{}, fmt.Errorf("scene changed during sample")
}

func readMapRidingAttachment(read internal.MemoryReader) (present, known bool, err error) {
	readPointer := func(address uint32) (uint32, error) {
		data, err := read(address, UINT32_MEMORY_SIZE)
		if err != nil {
			return 0, err
		}
		return binary.LittleEndian.Uint32(data), nil
	}
	actor, err := readPointer(MEMORY_LOCAL_ACTOR)
	if err != nil || actor == 0 {
		return false, false, err
	}
	context, err := readPointer(actor + MEMORY_ACTOR_CONTEXT_OFFSET)
	if err != nil || context == 0 {
		return false, false, err
	}
	attachment, err := readPointer(context + MEMORY_RIDING_ATTACHMENT_OFFSET)
	return attachment != 0, err == nil, err
}

func decodeCharacterStatus(data []byte) (CharacterStatus, error) {
	if len(data) < CHARACTER_STATUS_SIZE {
		return CharacterStatus{}, fmt.Errorf("got %d bytes, want %d", len(data), CHARACTER_STATUS_SIZE)
	}
	return CharacterStatus{
		CurrentHP: decodeXORValue(data[0*XOR_VALUE_SIZE : 1*XOR_VALUE_SIZE]),
		MaximumHP: decodeXORValue(data[1*XOR_VALUE_SIZE : 2*XOR_VALUE_SIZE]),
		CurrentMP: decodeXORValue(data[2*XOR_VALUE_SIZE : 3*XOR_VALUE_SIZE]),
		MaximumMP: decodeXORValue(data[3*XOR_VALUE_SIZE : 4*XOR_VALUE_SIZE]),
	}, nil
}

func decodeXORValue(data []byte) uint32 {
	return binary.LittleEndian.Uint32(data[4:8]) ^ binary.LittleEndian.Uint32(data[8:12])
}

func decodeRidingSteps(data []byte) (uint32, error) {
	if len(data) < RIDING_STEPS_SIZE {
		return 0, fmt.Errorf("decode riding steps: got %d bytes, want %d", len(data), RIDING_STEPS_SIZE)
	}

	return binary.LittleEndian.Uint32(data[:RIDING_STEPS_SIZE]), nil
}
