package game

import (
	"encoding/binary"
	"fmt"

	"cg/internal"

	"github.com/g70245/win"
)

const (
	UINT32_MEMORY_SIZE     = 4
	BATTLE_ALLY_SLOT_COUNT = 10
	BATTLE_ACTOR_HP_OFFSET = 0x170
	BATTLE_ROLE_OFFSET     = 0xFDC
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

func ReadBattleAllies(hWnd win.HWND) ([BATTLE_ALLY_SLOT_COUNT]BattleAlly, error) {
	return readBattleAllies(func(address uint32, size uint) ([]byte, error) {
		return internal.ReadMemoryAtAddress(hWnd, address, size)
	})
}

func readBattleAllies(readMemory processMemoryReader) ([BATTLE_ALLY_SLOT_COUNT]BattleAlly, error) {
	var allies [BATTLE_ALLY_SLOT_COUNT]BattleAlly
	actors, err := readBattleActors(readMemory, 0, BATTLE_ALLY_SLOT_COUNT)
	if err != nil {
		return allies, fmt.Errorf("read allied actor table: %w", err)
	}

	const HP_OFFSET = BATTLE_ACTOR_HP_OFFSET - MEMORY_ACTOR_CONTEXT_OFFSET
	const ACTOR_SIZE = HP_OFFSET + 2*XOR_VALUE_SIZE
	for slot, actor := range actors {
		if actor == 0 {
			continue
		}
		data, err := readMemory(actor+MEMORY_ACTOR_CONTEXT_OFFSET, ACTOR_SIZE)
		if err != nil || len(data) < ACTOR_SIZE {
			continue
		}

		ally := &allies[slot]
		ally.CurrentHP = decodeXORValue(data[HP_OFFSET : HP_OFFSET+XOR_VALUE_SIZE])
		ally.MaximumHP = decodeXORValue(data[HP_OFFSET+XOR_VALUE_SIZE : ACTOR_SIZE])
		if ally.CurrentHP == 0 || ally.MaximumHP == 0 {
			continue
		}

		context := binary.LittleEndian.Uint32(data[:UINT32_MEMORY_SIZE])
		if context == 0 {
			continue
		}
		observedRole, err := readBattleUint32(readMemory, context+BATTLE_ROLE_OFFSET)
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
		data, err := readMemory(actor+BATTLE_ACTOR_HP_OFFSET, XOR_VALUE_SIZE)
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
	actorTableAddress := uint32(MEMORY_BATTLE_ACTOR_TABLE + firstSlot*UINT32_MEMORY_SIZE)
	actorTableSize := uint(slotCount * UINT32_MEMORY_SIZE)
	actorTable, err := readMemory(actorTableAddress, actorTableSize)
	if err != nil {
		return nil, err
	}
	if len(actorTable) < int(actorTableSize) {
		return nil, fmt.Errorf("got %d bytes, want %d", len(actorTable), actorTableSize)
	}

	actors := make([]uint32, slotCount)
	for index := range actors {
		actors[index] = binary.LittleEndian.Uint32(actorTable[index*UINT32_MEMORY_SIZE:])
	}
	return actors, nil
}

func readBattleUint32(readMemory processMemoryReader, address uint32) (uint32, error) {
	data, err := readMemory(address, UINT32_MEMORY_SIZE)
	if err != nil {
		return 0, err
	}
	if len(data) < UINT32_MEMORY_SIZE {
		return 0, fmt.Errorf("got %d bytes, want %d", len(data), UINT32_MEMORY_SIZE)
	}
	return binary.LittleEndian.Uint32(data), nil
}
