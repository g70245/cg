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

func TestReadBattleAlliesRejectsIncompleteTable(t *testing.T) {
	_, err := readBattleAllies(func(uint32, uint) ([]byte, error) {
		return make([]byte, uint32MemorySize), nil
	})
	if err == nil {
		t.Fatal("expected an error for the incomplete allied actor table")
	}
}
