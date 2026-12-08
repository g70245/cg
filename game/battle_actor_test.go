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

	actorTable := make([]byte, BATTLE_ALLY_SLOT_COUNT*UINT32_MEMORY_SIZE)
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
		binary.LittleEndian.PutUint32(actorTable[fixture.slot*UINT32_MEMORY_SIZE:], fixture.actor)
		context := fixture.actor + 0x800
		hpOffset := BATTLE_ACTOR_HP_OFFSET - MEMORY_ACTOR_CONTEXT_OFFSET
		data := make([]byte, hpOffset+2*XOR_VALUE_SIZE)
		binary.LittleEndian.PutUint32(data, context)
		encodeTestXORValue(data[hpOffset:], fixture.current, 0x1234)
		encodeTestXORValue(data[hpOffset+XOR_VALUE_SIZE:], 100, 0x4567)
		memory[fixture.actor+MEMORY_ACTOR_CONTEXT_OFFSET] = data
		if fixture.role != 0 {
			role := make([]byte, UINT32_MEMORY_SIZE)
			binary.LittleEndian.PutUint32(role, fixture.role)
			memory[context+BATTLE_ROLE_OFFSET] = role
		}
	}
	binary.LittleEndian.PutUint32(actorTable[8*UINT32_MEMORY_SIZE:], unavailableAlly)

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

	want := [BATTLE_ALLY_SLOT_COUNT]BattleAlly{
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
	const tableAddress = MEMORY_BATTLE_ACTOR_TABLE + BATTLE_ENEMY_SLOT_START*UINT32_MEMORY_SIZE
	const firstActor = 0x03000000
	const secondActor = 0x03100000
	const lastActor = 0x03200000

	table := make([]byte, BATTLE_ENEMY_SLOT_COUNT*UINT32_MEMORY_SIZE)
	binary.LittleEndian.PutUint32(table[0:], firstActor)
	binary.LittleEndian.PutUint32(table[2*UINT32_MEMORY_SIZE:], secondActor)
	binary.LittleEndian.PutUint32(table[9*UINT32_MEMORY_SIZE:], lastActor)

	liveHP := make([]byte, XOR_VALUE_SIZE)
	encodeTestXORValue(liveHP, 117, 0x1234)
	zeroHP := make([]byte, XOR_VALUE_SIZE)
	encodeTestXORValue(zeroHP, 0, 0x2345)
	memory := map[uint32][]byte{
		tableAddress:                         table,
		firstActor + BATTLE_ACTOR_HP_OFFSET:  liveHP,
		secondActor + BATTLE_ACTOR_HP_OFFSET: zeroHP,
		lastActor + BATTLE_ACTOR_HP_OFFSET:   liveHP,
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
	memory[secondActor+BATTLE_ACTOR_HP_OFFSET] = zeroHP[:XOR_VALUE_SIZE-1]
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
		return make([]byte, UINT32_MEMORY_SIZE), nil
	})
	if err == nil {
		t.Fatal("expected an error for the incomplete allied actor table")
	}
}
