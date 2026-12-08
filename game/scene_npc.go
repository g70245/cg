package game

import (
	"bytes"
	"cg/internal"
	"encoding/binary"
	"fmt"
	"strings"
	"unicode"

	"github.com/g70245/win"
	"golang.org/x/text/encoding/traditionalchinese"
)

const (
	SCENE_UNIT_COUNT_ADDRESS = MEMORY_MODULE_BASE + 0x1E6470
	SCENE_UNIT_TABLE_ADDRESS = MEMORY_MODULE_BASE + 0x1991F8
	SCENE_LIST_ENDS_ADDRESS  = MEMORY_MODULE_BASE + 0x18B2A8

	SCENE_UNIT_SIZE     = 0x13C
	SCENE_UNIT_CAPACITY = 1000
	SCENE_LIST_LIMIT    = 2 * SCENE_UNIT_CAPACITY

	SCENE_UNIT_ACTIVE   = 2
	SCENE_UNIT_NPC      = 1
	SCENE_UNIT_NPC_FLAG = 0x1000
)

// SceneNPC is an NPC currently loaded in the selected client's scene.
type SceneNPC struct {
	Name        string
	East, South int
}

type sceneNPCCandidate struct {
	SceneNPC
	actor uint32
}

// ReadSceneNPCs reads the unit table and verifies membership in the live scene list.
func ReadSceneNPCs(hWnd win.HWND) ([]SceneNPC, error) {
	var npcs []SceneNPC
	err := internal.WithMemoryReader(hWnd, func(read internal.MemoryReader) error {
		var readErr error
		npcs, readErr = readSceneNPCs(read)
		return readErr
	})
	if err != nil {
		return nil, fmt.Errorf("read scene NPCs: %w", err)
	}
	return npcs, nil
}

func readSceneNPCs(read internal.MemoryReader) ([]SceneNPC, error) {
	countData, err := read(SCENE_UNIT_COUNT_ADDRESS, 4)
	if err != nil {
		return nil, err
	}
	count := binary.LittleEndian.Uint32(countData)
	if count > SCENE_UNIT_CAPACITY {
		return nil, fmt.Errorf("invalid scene unit count %d", count)
	}
	if count == 0 {
		return nil, nil
	}

	ends, err := read(SCENE_LIST_ENDS_ADDRESS, 8)
	if err != nil {
		return nil, err
	}
	table, err := read(SCENE_UNIT_TABLE_ADDRESS, uint(count)*SCENE_UNIT_SIZE)
	if err != nil {
		return nil, err
	}
	candidates := decodeSceneNPCs(table)
	if len(candidates) == 0 {
		return nil, nil
	}
	active, err := readSceneActors(read, ends)
	if err != nil {
		return nil, err
	}
	currentEnds, err := read(SCENE_LIST_ENDS_ADDRESS, 8)
	if err != nil {
		return nil, err
	}
	currentCount, err := read(SCENE_UNIT_COUNT_ADDRESS, 4)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(ends, currentEnds) || !bytes.Equal(countData, currentCount) {
		return nil, fmt.Errorf("scene changed during read")
	}

	var npcs []SceneNPC
	for _, candidate := range candidates {
		if _, ok := active[candidate.actor]; ok {
			npcs = append(npcs, candidate.SceneNPC)
			delete(active, candidate.actor)
		}
	}
	return npcs, nil
}

func decodeSceneNPCs(table []byte) []sceneNPCCandidate {
	var candidates []sceneNPCCandidate
	for offset := 0; offset+SCENE_UNIT_SIZE <= len(table); offset += SCENE_UNIT_SIZE {
		record := table[offset : offset+SCENE_UNIT_SIZE]
		if binary.LittleEndian.Uint16(record) != SCENE_UNIT_ACTIVE ||
			binary.LittleEndian.Uint16(record[2:]) != SCENE_UNIT_NPC ||
			binary.LittleEndian.Uint32(record[8:]) == 0 ||
			binary.LittleEndian.Uint32(record[0x114:])&SCENE_UNIT_NPC_FLAG == 0 {
			continue
		}
		actor := binary.LittleEndian.Uint32(record[0x11C:])
		if actor == 0 {
			continue
		}
		rawName, _, _ := bytes.Cut(record[0x54:0x74], []byte{0})
		decoded, err := traditionalchinese.Big5.NewDecoder().Bytes(rawName)
		name := strings.TrimSpace(string(decoded))
		if err != nil || name == "" || strings.ContainsRune(name, unicode.ReplacementChar) {
			continue
		}
		east := binary.LittleEndian.Uint32(record[0x10:]) ^ binary.LittleEndian.Uint32(record[0x14:])
		south := binary.LittleEndian.Uint32(record[0x20:]) ^ binary.LittleEndian.Uint32(record[0x24:])
		candidates = append(candidates, sceneNPCCandidate{
			SceneNPC: SceneNPC{Name: name, East: int(int32(east)), South: int(int32(south))},
			actor:    actor,
		})
	}
	return candidates
}

func readSceneActors(read internal.MemoryReader, ends []byte) (map[uint32]struct{}, error) {
	tail := binary.LittleEndian.Uint32(ends)
	head := binary.LittleEndian.Uint32(ends[4:])
	if head == 0 || tail == 0 || head == tail {
		return nil, fmt.Errorf("invalid scene list endpoints")
	}
	actors := make(map[uint32]struct{})
	var previous uint32
	for count, current := 0, head; current != 0 && count < SCENE_LIST_LIMIT; count++ {
		links, err := read(current, 8)
		if err != nil {
			return nil, err
		}
		if binary.LittleEndian.Uint32(links) != previous {
			return nil, fmt.Errorf("scene list changed during read")
		}
		next := binary.LittleEndian.Uint32(links[4:])
		if current == tail && next == 0 {
			return actors, nil
		}
		if current != head {
			actors[current] = struct{}{}
		}
		previous, current = current, next
	}
	return nil, fmt.Errorf("scene list did not reach its tail")
}
