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

	actorTable := make([]byte, BATTL1_2LL1_2LO1_2OUNT*UINT31_2EMOR1_2IZE)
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
		binary.LittleEndian.PutUint32(actorTable[fixture.slot*UINT31_2EMOR1_2IZE:], fixture.actor)
		context := fixture.actor + 0x800
		hpOffset := BATTL1_2CTOR1_2FSET - MEMORY_ACTOR_CONTEXT_OFFSET
		data := make([]byte, hpOffset+2*XOR_VALUE_SIZE)
		binary.LittleEndian.PutUint32(data, context)
		encodeTestXORValue(data[hpOffset:], fixture.current, 0x1234)
		encodeTestXORValue(data[hpOffset+XOR_VALUE_SIZE:], 100, 0x4567)
		memory[fixture.actor+MEMORY_ACTOR_CONTEXT_OFFSET] = data
		if fixture.role != 0 {
			role := make([]byte, UINT31_2EMOR1_2IZE)
			binary.LittleEndian.PutUint32(role, fixture.role)
			memory[context+BATTL1_2OL1_2FFSET] = role
		}
	}
	binary.LittleEndian.PutUint32(actorTable[8*UINT31_2EMOR1_2IZE:], unavailableAlly)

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

	want := [BATTL1_2LL1_2LO1_2OUNT]BattleAlly{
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
	const tableAddress = MEMORY_BATTLE_ACTOR_TABLE + BATTLE_ENEMY_SLOT_START*UINT31_2EMOR1_2IZE
	const firstActor = 0x03000000
	const secondActor = 0x03100000
	const lastActor = 0x03200000

	table := make([]byte, BATTLE_ENEMY_SLOT_COUNT*UINT31_2EMOR1_2IZE)
	binary.LittleEndian.PutUint32(table[0:], firstActor)
	binary.LittleEndian.PutUint32(table[2*UINT31_2EMOR1_2IZE:], secondActor)
	binary.LittleEndian.PutUint32(table[9*UINT31_2EMOR1_2IZE:], lastActor)

	liveHP := make([]byte, XOR_VALUE_SIZE)
	encodeTestXORValue(liveHP, 117, 0x1234)
	zeroHP := make([]byte, XOR_VALUE_SIZE)
	encodeTestXORValue(zeroHP, 0, 0x2345)
	memory := map[uint32][]byte{
		tableAddress:                      table,
		firstActor + BATTL1_2CTOR1_2FSET:  liveHP,
		secondActor + BATTL1_2CTOR1_2FSET: zeroHP,
		lastActor + BATTL1_2CTOR1_2FSET:   liveHP,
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
	memory[secondActor+BATTL1_2CTOR1_2FSET] = zeroHP[:XOR_VALUE_SIZE-1]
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
		return make([]byte, UINT31_2EMOR1_2IZE), nil
	})
	if err == nil {
		t.Fatal("expected an error for the incomplete allied actor table")
	}
}
