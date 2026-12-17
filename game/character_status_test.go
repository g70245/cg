package game

import (
	"encoding/binary"
	"fmt"
	"testing"
)

func TestDecodeCharacterStatus(t *testing.T) {
	data := make([]byte, CHARACTER_STATUS_SIZE)
	values := []uint32{2540, 3000, 480, 1079}
	for index, value := range values {
		start := index * XOR_VALUE_SIZE
		encodeTestXORValue(data[start:start+XOR_VALUE_SIZE], value, uint32(index+1)*0x11111111)
	}

	status, err := decodeCharacterStatus(data)
	if err != nil {
		t.Fatalf("decodeCharacterStatus() error = %v", err)
	}
	if status.CurrentHP != 2540 || status.MaximumHP != 3000 || status.CurrentMP != 480 || status.MaximumMP != 1079 {
		t.Fatalf("decodeCharacterStatus() = %+v", status)
	}
}

func TestDecodeCharacterStatusRejectsShortData(t *testing.T) {
	if _, err := decodeCharacterStatus(make([]byte, CHARACTER_STATUS_SIZE-1)); err == nil {
		t.Fatal("decodeCharacterStatus() error = nil, want an error")
	}
}

func TestDecodeRidingSteps(t *testing.T) {
	data := make([]byte, RIDING_STEPS_SIZE)
	binary.LittleEndian.PutUint32(data, 480)

	steps, err := decodeRidingSteps(data)
	if err != nil {
		t.Fatalf("decodeRidingSteps() error = %v", err)
	}
	if steps != 480 {
		t.Fatalf("decodeRidingSteps() = %d, want 480", steps)
	}
}

func TestDecodeRidingStepsRejectsShortData(t *testing.T) {
	if _, err := decodeRidingSteps(make([]byte, RIDING_STEPS_SIZE-1)); err == nil {
		t.Fatal("decodeRidingSteps() error = nil, want an error")
	}
}

func TestReadRidingStatusChecksLocalAttachmentOnMapScene(t *testing.T) {
	const LOCAL_ACTOR = 0x10000
	const ACTOR_CONTEXT = 0x20000
	const RIDING_ATTACHMENT = 0x30000

	for _, tc := range []struct {
		name           string
		scene          uint32
		subScene       uint32
		localActor     uint32
		actorContext   uint32
		attachment     uint32
		wantAttachment bool
		wantKnown      bool
		wantActorReads int
	}{
		{"dismounted with residual steps", CLIENT_SCENE_MAP, CLIENT_SUB_SCENE_MAP_READY, LOCAL_ACTOR, ACTOR_CONTEXT, 0, false, true, 1},
		{"mounted", CLIENT_SCENE_MAP, CLIENT_SUB_SCENE_MAP_READY, LOCAL_ACTOR, ACTOR_CONTEXT, RIDING_ATTACHMENT, true, true, 1},
		{"actor unavailable", CLIENT_SCENE_MAP, CLIENT_SUB_SCENE_MAP_READY, 0, 0, 0, false, false, 1},
		{"context unavailable", CLIENT_SCENE_MAP, CLIENT_SUB_SCENE_MAP_READY, LOCAL_ACTOR, 0, 0, false, false, 1},
		{"map transition without mount", CLIENT_SCENE_MAP, 2, LOCAL_ACTOR, ACTOR_CONTEXT, 0, false, false, 1},
		{"mounted during map transition", CLIENT_SCENE_MAP, 2, LOCAL_ACTOR, ACTOR_CONTEXT, RIDING_ATTACHMENT, true, false, 1},
		{"battle", CLIENT_SCENE_BATTLE, 4, 0, 0, 0, false, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scene := make([]byte, MEMORY_CLIENT_SUB_SCENE_OFFSET+UINT32_MEMORY_SIZE)
			binary.LittleEndian.PutUint32(scene, tc.scene)
			binary.LittleEndian.PutUint32(scene[MEMORY_CLIENT_SUB_SCENE_OFFSET:], tc.subScene)
			round := make([]byte, MEMORY_BATTLE_ROUND_PENDING-MEMORY_BATTLE_ROUND+UINT32_MEMORY_SIZE)
			binary.LittleEndian.PutUint32(round, 2)
			memory := map[uint32][]byte{
				MEMORY_CLIENT_SCENE:                             scene,
				MEMORY_RIDING_REMAINING_STEPS:                   binary.LittleEndian.AppendUint32(nil, 720),
				MEMORY_BATTLE_ROUND:                             round,
				MEMORY_LOCAL_ACTOR:                              binary.LittleEndian.AppendUint32(nil, tc.localActor),
				LOCAL_ACTOR + MEMORY_ACTOR_CONTEXT_OFFSET:       binary.LittleEndian.AppendUint32(nil, tc.actorContext),
				ACTOR_CONTEXT + MEMORY_RIDING_ATTACHMENT_OFFSET: binary.LittleEndian.AppendUint32(nil, tc.attachment),
			}
			actorReads := 0
			status, err := readRidingStatus(func(address uint32, size uint) ([]byte, error) {
				if address == MEMORY_LOCAL_ACTOR {
					actorReads++
				}
				data := memory[address]
				if uint(len(data)) != size {
					return nil, fmt.Errorf("unexpected read at %#x of %d bytes", address, size)
				}
				return data, nil
			})
			if err != nil || status.Steps != 720 || status.Scene != tc.scene || status.CompletedTurns != 2 || status.HasRidingAttachment != tc.wantAttachment || status.MapRidingStateKnown != tc.wantKnown || actorReads != tc.wantActorReads {
				t.Fatalf("status = %+v, actor reads = %d, error = %v; want scene %d, 720 raw steps, 2 turns, attachment %t, known %t and %d actor reads", status, actorReads, err, tc.scene, tc.wantAttachment, tc.wantKnown, tc.wantActorReads)
			}
		})
	}
}

func encodeTestXORValue(data []byte, value, key uint32) {
	binary.LittleEndian.PutUint32(data[4:8], value^key)
	binary.LittleEndian.PutUint32(data[8:12], key)
}
