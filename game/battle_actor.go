package game

import (
	"encoding/binary"
	"fmt"

	"cg/internal"

	"github.com/g70245/win"
)

const (
	uint32MemorySize    = 4
	BattleAllySlotCount = 10
	battleActorHPOffset = 0x170
	battleRoleOffset    = 0xFDC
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

func ReadBattleAllies(hWnd win.HWND) ([BattleAllySlotCount]BattleAlly, error) {
	return readBattleAllies(func(address uint32, size uint) ([]byte, error) {
		return internal.ReadMemoryAtAddress(hWnd, address, size)
	})
}

func readBattleAllies(readMemory processMemoryReader) ([BattleAllySlotCount]BattleAlly, error) {
	var allies [BattleAllySlotCount]BattleAlly
	actors, err := readBattleActors(readMemory, 0, BattleAllySlotCount)
	if err != nil {
		return allies, fmt.Errorf("read allied actor table: %w", err)
	}

	const hpOffset = battleActorHPOffset - MEMORY_ACTOR_CONTEXT_OFFSET
	const actorSize = hpOffset + 2*xorValueSize
	for slot, actor := range actors {
		if actor == 0 {
			continue
		}
		data, err := readMemory(actor+MEMORY_ACTOR_CONTEXT_OFFSET, actorSize)
		if err != nil || len(data) < actorSize {
			continue
		}

		ally := &allies[slot]
		ally.CurrentHP = decodeXORValue(data[hpOffset : hpOffset+xorValueSize])
		ally.MaximumHP = decodeXORValue(data[hpOffset+xorValueSize : actorSize])
		if ally.CurrentHP == 0 || ally.MaximumHP == 0 {
			continue
		}

		context := binary.LittleEndian.Uint32(data[:uint32MemorySize])
		if context == 0 {
			continue
		}
		observedRole, err := readBattleUint32(readMemory, context+battleRoleOffset)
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
		data, err := readMemory(actor+battleActorHPOffset, xorValueSize)
		if err != nil {
			return [BATTLE_ENEMY_SLOT_COUNT]bool{}, fmt.Errorf("read enemy slot %d HP: %w", BATTLE_ENEMY_SLOT_START+index, err)
		}
		if len(data) < xorValueSize {
			return [BATTLE_ENEMY_SLOT_COUNT]bool{}, fmt.Errorf("read enemy slot %d HP: got %d bytes, want %d", BATTLE_ENEMY_SLOT_START+index, len(data), xorValueSize)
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
	actorTableAddress := uint32(MEMORY_BATTLE_ACTOR_TABLE + firstSlot*uint32MemorySize)
	actorTableSize := uint(slotCount * uint32MemorySize)
	actorTable, err := readMemory(actorTableAddress, actorTableSize)
	if err != nil {
		return nil, err
	}
	if len(actorTable) < int(actorTableSize) {
		return nil, fmt.Errorf("got %d bytes, want %d", len(actorTable), actorTableSize)
	}

	actors := make([]uint32, slotCount)
	for index := range actors {
		actors[index] = binary.LittleEndian.Uint32(actorTable[index*uint32MemorySize:])
	}
	return actors, nil
}

func readBattleUint32(readMemory processMemoryReader, address uint32) (uint32, error) {
	data, err := readMemory(address, uint32MemorySize)
	if err != nil {
		return 0, err
	}
	if len(data) < uint32MemorySize {
		return 0, fmt.Errorf("got %d bytes, want %d", len(data), uint32MemorySize)
	}
	return binary.LittleEndian.Uint32(data), nil
}
