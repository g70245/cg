package game

import (
	"encoding/binary"
	"errors"
	"testing"
)

func TestReadBattleAllies(t *testing.T) {
	const frontCharacter = 0x03000000
	const backPet = 0x03100000
	const unknownAlly = 0x03200000
	const unavailableAlly = 0x03300000
	const unavailableRole = 0x03400000

	actorTable := make([]byte, BattleAllySlotCount*uint32MemorySize)
	memory := map[uint32][]byte{MEMORY_BATTLE_ACTOR_TABLE: actorTable}
	for _, fixture := range []struct {
		slot    int
		actor   uint32
		role    uint32
		current uint32
	}{
		{slot: 2, actor: backPet, role: 9, current: 40},
		{slot: 5, actor: frontCharacter, role: 5, current: 20},
		{slot: 6, actor: unknownAlly, role: 3, current: 60},
		{slot: 7, actor: unavailableRole, current: 80},
	} {
		binary.LittleEndian.PutUint32(actorTable[fixture.slot*uint32MemorySize:], fixture.actor)
		context := fixture.actor + 0x800
		hpOffset := battleActorHPOffset - MEMORY_ACTOR_CONTEXT_OFFSET
		data := make([]byte, hpOffset+2*xorValueSize)
		binary.LittleEndian.PutUint32(data, context)
		encodeTestXORValue(data[hpOffset:], fixture.current, 0x1234)
		encodeTestXORValue(data[hpOffset+xorValueSize:], 100, 0x4567)
		memory[fixture.actor+MEMORY_ACTOR_CONTEXT_OFFSET] = data
		if fixture.role != 0 {
			role := make([]byte, uint32MemorySize)
			binary.LittleEndian.PutUint32(role, fixture.role)
			memory[context+battleRoleOffset] = role
		}
	}
	binary.LittleEndian.PutUint32(actorTable[8*uint32MemorySize:], unavailableAlly)

	got, err := readBattleAllies(func(address uint32, size uint) ([]byte, error) {
		data := memory[address]
		if len(data) < int(size) {
			return nil, errors.New("address unavailable")
		}
		return data[:size], nil
	})
	if err != nil {
		t.Fatal(err)
	}

	want := [BattleAllySlotCount]BattleAlly{
		2: {CurrentHP: 40, MaximumHP: 100, Role: BattleAllyRolePet},
		5: {CurrentHP: 20, MaximumHP: 100, Role: BattleAllyRoleCharacter},
		6: {CurrentHP: 60, MaximumHP: 100},
		7: {CurrentHP: 80, MaximumHP: 100},
	}
	if got != want {
		t.Fatalf("readBattleAllies() = %v, want %v", got, want)
	}
}

func TestReadLivingBattleEnemySlots(t *testing.T) {
	const tableAddress = MEMORY_BATTLE_ACTOR_TABLE + BATTLE_ENEMY_SLOT_START*uint32MemorySize
	const firstActor = 0x03000000
	const secondActor = 0x03100000
	const lastActor = 0x03200000

	table := make([]byte, BATTLE_ENEMY_SLOT_COUNT*uint32MemorySize)
	binary.LittleEndian.PutUint32(table[0:], firstActor)
	binary.LittleEndian.PutUint32(table[2*uint32MemorySize:], secondActor)
	binary.LittleEndian.PutUint32(table[9*uint32MemorySize:], lastActor)

	liveHP := make([]byte, xorValueSize)
	encodeTestXORValue(liveHP, 117, 0x1234)
	zeroHP := make([]byte, xorValueSize)
	encodeTestXORValue(zeroHP, 0, 0x2345)
	memory := map[uint32][]byte{
		tableAddress:                      table,
		firstActor + battleActorHPOffset:  liveHP,
		secondActor + battleActorHPOffset: zeroHP,
		lastActor + battleActorHPOffset:   liveHP,
	}
	read := func(address uint32, _ uint) ([]byte, error) {
		data, ok := memory[address]
		if !ok {
			return nil, errors.New("address unavailable")
		}
		return data, nil
	}

	got, err := readLivingBattleEnemySlots(read)
	want := [BATTLE_ENEMY_SLOT_COUNT]bool{0: true, 9: true}
	if err != nil || got != want {
		t.Fatalf("readLivingBattleEnemySlots() = %v, %v, want %v, nil", got, err, want)
	}

	// A short read after a valid slot must discard the partial formation.
	memory[secondActor+battleActorHPOffset] = zeroHP[:xorValueSize-1]
	got, err = readLivingBattleEnemySlots(read)
	if err == nil || got != ([BATTLE_ENEMY_SLOT_COUNT]bool{}) {
		t.Fatalf("short HP read = %v, %v, want an empty formation with an error", got, err)
	}

	delete(memory, tableAddress)
	got, err = readLivingBattleEnemySlots(read)
	if err == nil || got != ([BATTLE_ENEMY_SLOT_COUNT]bool{}) {
		t.Fatalf("failed table read = %v, %v, want an empty formation with an error", got, err)
	}
}

func TestReadBattleAlliesRejectsIncompleteTable(t *testing.T) {
	_, err := readBattleAllies(func(uint32, uint) ([]byte, error) {
		return make([]byte, uint32MemorySize), nil
	})
	if err == nil {
		t.Fatal("expected an error for the incomplete allied actor table")
	}
}
