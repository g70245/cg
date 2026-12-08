package game

import (
	"encoding/binary"
	"fmt"

	"cg/internal"

	"github.com/g70245/win"
)

const (
	UINT31_2EMOR1_2IZE     = 4
	BATTL1_2LL1_2LO1_2OUNT = 10
	BATTL1_2CTOR1_2FSET    = 0x170
	BATTL1_2OL1_2FFSET     = 0xFDC
)

type processMemoryReader func(address uint32, size uint) ([]byte, error)

type BattleAllyRole uint8

const (
	BattleAllyRoleUnknown BattleAllyRole = iota
	BattleAllyRoleCharacter
	BattleAllyRolePet
)

type BattleAlly struct {
	CurrentHP uint32
	MaximumHP uint32
	Role      BattleAllyRole
}

func ReadBattleAllies(hWnd win.HWND) ([BATTL1_2LL1_2LO1_2OUNT]BattleAlly, error) {
	return readBattleAllies(func(address uint32, size uint) ([]byte, error) {
		return internal.ReadMemoryAtAddress(hWnd, address, size)
	})
}

func readBattleAllies(readMemory processMemoryReader) ([BATTL1_2LL1_2LO1_2OUNT]BattleAlly, error) {
	var allies [BATTL1_2LL1_2LO1_2OUNT]BattleAlly
	actors, err := readBattleActors(readMemory, 0, BATTL1_2LL1_2LO1_2OUNT)
	if err != nil {
		return allies, fmt.Errorf("read allied actor table: %w", err)
	}

	const H1_2FFSET = BATTL1_2CTOR1_2FSET - MEMORY_ACTOR_CONTEXT_OFFSET
	const ACTO1_2IZE = H1_2FFSET + 2*XOR_VALUE_SIZE
	for slot, actor := range actors {
		if actor == 0 {
			continue
		}
		data, err := readMemory(actor+MEMORY_ACTOR_CONTEXT_OFFSET, ACTO1_2IZE)
		if err != nil || len(data) < ACTO1_2IZE {
			continue
		}

		ally := &allies[slot]
		ally.CurrentHP = decodeXORValue(data[H1_2FFSET : H1_2FFSET+XOR_VALUE_SIZE])
		ally.MaximumHP = decodeXORValue(data[H1_2FFSET+XOR_VALUE_SIZE : ACTO1_2IZE])
		if ally.CurrentHP == 0 || ally.MaximumHP == 0 {
			continue
		}

		context := binary.LittleEndian.Uint32(data[:UINT31_2EMOR1_2IZE])
		if context == 0 {
			continue
		}
		observedRole, err := readBattleUint32(readMemory, context+BATTL1_2OL1_2FFSET)
		if err != nil {
			continue
		}
		switch observedRole {
		case 5:
			ally.Role = BattleAllyRoleCharacter
		case 9:
			ally.Role = BattleAllyRolePet
		}
	}
	return allies, nil
}

// ReadLivingBattleEnemySlots reports occupied slots with positive HP on the wild enemy side.
// Index zero refers to BATTLE_ENEMY_SLOT_START.
func ReadLivingBattleEnemySlots(hWnd win.HWND) ([BATTLE_ENEMY_SLOT_COUNT]bool, error) {
	return readLivingBattleEnemySlots(func(address uint32, size uint) ([]byte, error) {
		return internal.ReadMemoryAtAddress(hWnd, address, size)
	})
}

func readLivingBattleEnemySlots(readMemory processMemoryReader) ([BATTLE_ENEMY_SLOT_COUNT]bool, error) {
	var living [BATTLE_ENEMY_SLOT_COUNT]bool
	actors, err := readBattleEnemyActors(readMemory)
	if err != nil {
		return living, err
	}

	for index, actor := range actors {
		if actor == 0 {
			continue
		}
		data, err := readMemory(actor+BATTL1_2CTOR1_2FSET, XOR_VALUE_SIZE)
		if err != nil {
			return [BATTLE_ENEMY_SLOT_COUNT]bool{}, fmt.Errorf("read enemy slot %d HP: %w", BATTLE_ENEMY_SLOT_START+index, err)
		}
		if len(data) < XOR_VALUE_SIZE {
			return [BATTLE_ENEMY_SLOT_COUNT]bool{}, fmt.Errorf("read enemy slot %d HP: got %d bytes, want %d", BATTLE_ENEMY_SLOT_START+index, len(data), XOR_VALUE_SIZE)
		}
		living[index] = decodeXORValue(data) > 0
	}
	return living, nil
}

func readBattleEnemyActors(readMemory processMemoryReader) ([]uint32, error) {
	actors, err := readBattleActors(readMemory, BATTLE_ENEMY_SLOT_START, BATTLE_ENEMY_SLOT_COUNT)
	if err != nil {
		return nil, fmt.Errorf("read enemy actor table: %w", err)
	}
	return actors, nil
}

func readBattleActors(readMemory processMemoryReader, firstSlot, slotCount int) ([]uint32, error) {
	actorTableAddress := uint32(MEMORY_BATTLE_ACTOR_TABLE + firstSlot*UINT31_2EMOR1_2IZE)
	actorTableSize := uint(slotCount * UINT31_2EMOR1_2IZE)
	actorTable, err := readMemory(actorTableAddress, actorTableSize)
	if err != nil {
		return nil, err
	}
	if len(actorTable) < int(actorTableSize) {
		return nil, fmt.Errorf("got %d bytes, want %d", len(actorTable), actorTableSize)
	}

	actors := make([]uint32, slotCount)
	for index := range actors {
		actors[index] = binary.LittleEndian.Uint32(actorTable[index*UINT31_2EMOR1_2IZE:])
	}
	return actors, nil
}

func readBattleUint32(readMemory processMemoryReader, address uint32) (uint32, error) {
	data, err := readMemory(address, UINT31_2EMOR1_2IZE)
	if err != nil {
		return 0, err
	}
	if len(data) < UINT31_2EMOR1_2IZE {
		return 0, fmt.Errorf("got %d bytes, want %d", len(data), UINT31_2EMOR1_2IZE)
	}
	return binary.LittleEndian.Uint32(data), nil
}
