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
	SCEN1_2NI1_2OUN1_2DDRESS = MEMORY_MODULE_BASE + 0x1E6470
	SCEN1_2NI1_2ABL1_2DDRESS = MEMORY_MODULE_BASE + 0x1991F8
	SCEN1_2IS1_2ND1_2DDRESS  = MEMORY_MODULE_BASE + 0x18B2A8

	SCEN1_2NI1_2IZE     = 0x13C
	SCEN1_2NI1_2APACITY = 1000
	SCEN1_2IS1_2IMIT    = 2 * SCEN1_2NI1_2APACITY

	SCEN1_2NI1_2CTIVE = 2
	SCEN1_2NI1_2PC    = 1
	SCEN1_2NIT1_2AG   = 0x1000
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
	countData, err := read(SCEN1_2NI1_2OUN1_2DDRESS, 4)
	if err != nil {
		return nil, err
	}
	count := binary.LittleEndian.Uint32(countData)
	if count > SCEN1_2NI1_2APACITY {
		return nil, fmt.Errorf("invalid scene unit count %d", count)
	}
	if count == 0 {
		return nil, nil
	}

	ends, err := read(SCEN1_2IS1_2ND1_2DDRESS, 8)
	if err != nil {
		return nil, err
	}
	table, err := read(SCEN1_2NI1_2ABL1_2DDRESS, uint(count)*SCEN1_2NI1_2IZE)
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
	currentEnds, err := read(SCEN1_2IS1_2ND1_2DDRESS, 8)
	if err != nil {
		return nil, err
	}
	currentCount, err := read(SCEN1_2NI1_2OUN1_2DDRESS, 4)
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
	for offset := 0; offset+SCEN1_2NI1_2IZE <= len(table); offset += SCEN1_2NI1_2IZE {
		record := table[offset : offset+SCEN1_2NI1_2IZE]
		if binary.LittleEndian.Uint16(record) != SCEN1_2NI1_2CTIVE ||
			binary.LittleEndian.Uint16(record[2:]) != SCEN1_2NI1_2PC ||
			binary.LittleEndian.Uint32(record[8:]) == 0 ||
			binary.LittleEndian.Uint32(record[0x114:])&SCEN1_2NIT1_2AG == 0 {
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
	for count, current := 0, head; current != 0 && count < SCEN1_2IS1_2IMIT; count++ {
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
