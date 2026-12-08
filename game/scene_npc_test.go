package game

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"

	"golang.org/x/text/encoding/traditionalchinese"
)

func TestReadSceneNPCsFiltersInactiveAndNonNPCUnits(t *testing.T) {
	const head, npc, stair, player, pet, tail = 0x1000, 0x2000, 0x3000, 0x4000, 0x5000, 0x6000
	makeUnit := func(name string, x, y uint32, status, kind uint16, model, flags, actor uint32) []byte {
		data := make([]byte, SCEN1_2NI1_2IZE)
		binary.LittleEndian.PutUint16(data, status)
		binary.LittleEndian.PutUint16(data[2:], kind)
		binary.LittleEndian.PutUint32(data[8:], model)
		binary.LittleEndian.PutUint32(data[0x10:], x^0x1234)
		binary.LittleEndian.PutUint32(data[0x14:], 0x1234)
		binary.LittleEndian.PutUint32(data[0x20:], y^0x5678)
		binary.LittleEndian.PutUint32(data[0x24:], 0x5678)
		binary.LittleEndian.PutUint32(data[0x114:], flags)
		binary.LittleEndian.PutUint32(data[0x11C:], actor)
		encoded, err := traditionalchinese.Big5.NewEncoder().Bytes([]byte(name))
		if err != nil {
			t.Fatal(err)
		}
		copy(data[0x54:], encoded)
		return data
	}
	table := bytes.Join([][]byte{
		makeUnit("那魯", 34, 15, 2, 1, 14019, SCEN1_2NIT1_2AG|0x80, npc),
		makeUnit("", 29, 42, 2, 1, 0, SCEN1_2NIT1_2AG, stair),
		makeUnit("鶉衣", 34, 16, 2, 8, 180, SCEN1_2NIT1_2AG, player),
		makeUnit("寵物", 34, 17, 2, 2, 14020, 0, pet),
		makeUnit("福絡肯", 30, 43, 0, 1, 14005, SCEN1_2NIT1_2AG, npc),
		makeUnit("場景外", 30, 43, 2, 1, 14005, SCEN1_2NIT1_2AG, 0x7000),
		makeUnit("缺少旗標", 30, 43, 2, 1, 14005, 0, npc),
	}, nil)
	words := func(values ...uint32) []byte {
		var data []byte
		for _, value := range values {
			data = binary.LittleEndian.AppendUint32(data, value)
		}
		return data
	}
	memory := map[uint32][]byte{
		SCEN1_2NI1_2OUN1_2DDRESS: words(uint32(len(table) / SCEN1_2NI1_2IZE)),
		SCEN1_2NI1_2ABL1_2DDRESS: table,
		SCEN1_2IS1_2ND1_2DDRESS:  words(tail, head),
		head:                     words(0, npc),
		npc:                      words(head, stair),
		stair:                    words(npc, player),
		player:                   words(stair, pet),
		pet:                      words(player, tail),
		tail:                     words(pet, 0),
	}
	read := func(address uint32, size uint) ([]byte, error) {
		data := memory[address]
		if uint(len(data)) != size {
			return nil, fmt.Errorf("unexpected read %#x (%d bytes)", address, size)
		}
		return data, nil
	}
	npcs, err := readSceneNPCs(read)
	if want := []SceneNPC{{Name: "那魯", East: 34, South: 15}}; err != nil || !reflect.DeepEqual(npcs, want) {
		t.Fatalf("readSceneNPCs() = %v, %v, want %v", npcs, err, want)
	}

	memory[tail] = words(npc, 0)
	if npcs, err := readSceneNPCs(read); len(npcs) != 0 || err == nil {
		t.Fatalf("inconsistent scene list returned %v, %v", npcs, err)
	}
	memory[SCEN1_2NI1_2OUN1_2DDRESS] = words(SCEN1_2NI1_2APACITY + 1)
	if npcs, err := readSceneNPCs(read); len(npcs) != 0 || err == nil {
		t.Fatalf("invalid scene count returned %v, %v", npcs, err)
	}
}
