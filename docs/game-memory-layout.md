# Game Memory Layout

## Purpose and scope

This document records reusable process-memory knowledge confirmed through live reads of the supported game client. It intentionally omits window handles, process IDs, and dynamic absolute addresses because those values are specific to one running process.

All offsets are relative to the compatible client's main module unless stated otherwise. The layout is client-version-specific and must be revalidated after a client update.

The initial layout was validated on 2026-09-21. Later observations are dated in their sections. The character-status, local-pet-status, remaining-riding-steps, wild-battle level-one, and flawless-pet readers are implemented in the application. The party-actor layout is available as a reference for future work.

## XOR-encoded values

Character, pet, and party-actor status values use the same 16-byte XOR-encoded block:

```text
decodedValue(block) = littleEndianUint32(block + 0x04)
                    XOR littleEndianUint32(block + 0x08)
```

Current and maximum HP/MP are four adjacent blocks:

```text
currentHP = decodedValue(hpBase + 0x00)
maximumHP = decodedValue(hpBase + 0x10)
currentMP = decodedValue(hpBase + 0x20)
maximumMP = decodedValue(hpBase + 0x30)
```

A maximum HP or MP value of zero must not be used as a ratio denominator. Memory-read failures must remain distinguishable from a legitimate zero value.

## Local character status

The local character's four HP/MP blocks are stored directly at a stable module-relative address:

```text
hpBase = module + 0x00B4C308
```

The application currently implements this layout in `game/character_status.go` and reads all four blocks in one 64-byte operation. A live read decoded character MP as `480/1079`, confirming the MP block positions. Runtime addresses are derived in `game/constant.go` from the supported client's fixed `0x00400000` module base so repeated reads do not create module snapshots.

## Local pet slots

The client stores five local pet slots at fixed module-relative positions:

```text
petBase(index) = module + 0x00AD4FF4 + index * 0x5110
index          = 0..4
```

Each pet slot contains the following observed fields:

| Relative offset | Field |
| --- | --- |
| `+0x000` | Current HP XOR block |
| `+0x010` | Maximum HP XOR block |
| `+0x020` | Current MP XOR block |
| `+0x030` | Maximum MP XOR block |
| `+0x69E` | Pet state byte |

Observed pet-state values are:

| Value | Observed meaning |
| --- | --- |
| `0` | Unselected |
| `1` | Standby |
| `2` | Active in battle or used as the mounted pet |

State value `2` does not by itself distinguish ordinary battle use from riding. The five slots describe the local character's pet roster; access to teammates' pets has not been confirmed.

The application implements this layout in `game/pet_status.go`. It reads the state byte first and decodes all four HP/MP blocks in one 64-byte operation only for state `2`. Group Pet HP and Pet MP monitoring repeat that local-slot scan for every game window in the external application group, so they do not depend on access to teammates through one process.

## Normal-scene NPCs

The supported client's current scene unit table begins at `module + 0x1991F8`.
The 32-bit unit count at `module + 0x1E6470` is bounded by the client's
1,000-entry table. Each entry is `0x13C` bytes.

| Entry offset | Field |
| --- | --- |
| `+0x00` | 16-bit validity, with `2` denoting an active entry |
| `+0x02` | 16-bit unit type |
| `+0x08` | 32-bit model ID |
| `+0x10`, `+0x14` | East grid coordinate as the XOR of two 32-bit words |
| `+0x20`, `+0x24` | South grid coordinate as the XOR of two 32-bit words |
| `+0x54` | Big5 name, at most 32 bytes |
| `+0x114` | 32-bit unit flags |
| `+0x11C` | 32-bit scene object pointer |

NPC navigation requires active type-`1` entries with flag `0x1000`, a
nonzero model ID, and a nonempty name. A stair can share type `1` and
the flag, with a zero model ID and blank name in the observed sample.
Slots can retain names and coordinates from earlier maps after becoming
inactive. The NPC reader also requires the entry's pointer to be present
in the current scene list.

The 32-bit tail and head sentinel pointers are at `module + 0x18B2A8`
and `module + 0x18B2AC`, respectively. Each node starts with the previous
and next pointers. The reader checks the links and rechecks the endpoints
and unit count before publishing a snapshot. Two different maze floors
provided matching unit and scene coordinates for 福絡肯 and 那魯.

## Battle actor slots and attached layers

The battle scene maintains 20 logical actor slots in a stable pointer table:

```text
entryAddress = module + 0x0018C6C4 + slot * 4
actorPointer = littleEndianUint32(entryAddress)
slot         = 0..19
```

Slots `0..9` represent the right side of the battle screen and slots `10..19` represent the left side. The following row mapping was observed in wild encounters. Paired positions differ by five.

| Side | Back row | Front row |
| --- | --- | --- |
| Right (friendly) | `0..4` | `5..9` |
| Left (enemy) | `10..14` | `15..19` |

Live wild encounters matched three occupied enemy slots to the existing click targets:

| Actor slot | Screen position | Click target | Observed actor coordinates |
| --- | --- | --- | --- |
| `10` | Back row, center | `T3` | `(158, 178)` |
| `12` | Back row, one position left of center | `T2` | `(94, 214)` |
| `15` | Front row, center | `B3` | `(218, 228)` |

These observations support the candidate order below, which follows the observed friendly-side order. Each row is listed from screen left to right. The other seven slots still need live confirmation.

| Click targets | Candidate actor slots |
| --- | --- |
| `T1` through `T5` | `14, 12, 10, 11, 13` |
| `B1` through `B5` | `19, 17, 15, 16, 18` |

Enemy detection reads slots 10 through 19 once per detection pass. It skips null slots and treats an occupied slot as living when its current HP XOR block decodes to a positive value. In one live encounter, slot 15 became null after the front-center enemy was defeated while the back-center enemy in slot 10 remained active.

Empty positions contain a null pointer. The table follows logical battle positions, so occupied slots can have gaps. A single window exposes the slots and names for both sides.

Wild encounters consistently place the player's side on the right and monsters on the left, making slots `10..19` the enemy range used by Flawless Pet monitoring. Player-versus-player battles may assign the local player to either side, so the wild-encounter rule must not be treated as a universal enemy-side rule.

Observed actor fields include:

| Relative offset | Field |
| --- | --- |
| `+0x00C` | Battle/render context pointer |
| `+0x030` | Integer X coordinate |
| `+0x034` | Integer Y coordinate |
| `+0x0C4` | Actor name |
| `+0x170` | Current HP XOR block |
| `+0x180` | Maximum HP XOR block |
| `+0x1B0` | Current MP XOR block |
| `+0x1C0` | Maximum MP XOR block |
| `+0x1D0` | Level |

### Local ownership and character or pet classification

Read the context pointer at `actor + 0x00C`. In five grouped clients observed during wild battles, the byte at `context + 0xFE0` was `1` for that client's own character and active pet, and `0` for the same actors when observed from a teammate's client.

The 32-bit little-endian value at `context + 0xFDC` was `4` or `5` for characters and `8` or `9` for pets. In the swapped-row sample, the character in front-row slot `9` had value `4` while its pet in back-row slot `4` had value `8`. Other characters in the back row and pets in the front row had the same respective values in that battle.

Character and pet `HealSelf` scan all 20 slots for a unique actor with the ownership byte set to `1` and the requested role, then read that actor's HP. A missing or ambiguous match skips the action. These ownership and role values were verified in wild battles. The existing allied-formation reader recognizes role values `5` and `9`.

### Attached layers and encounter monitors

The actor context stores two dedicated special-layer pointers:

```text
context + 0x13B0 = variant-2 layer pointer
context + 0x13B4 = variant-1 layer pointer
```

The variant-2 layer is used for the confirmed flawless-pet glow. Relevant fields are:

| Relative offset | Field |
| --- | --- |
| `+0x008` | Update handler (`module + 0x001F760`) |
| `+0x010` | Parent actor pointer |
| `+0x1D4` | Parent battle-slot index |
| `+0x270` | Variant (`2`) |
| `+0x2A8` | Animation resource ID |

A flawless pet was repeatedly observed with resource ID `0x1C46E`; ordinary enemies had no variant-2 layer. The client receives this resource ID directly in the parsed battle record and creates the attached layer before battle actions begin. The runtime detector scans wild-enemy slots `10..19` and accepts the resource only when the layer's saved slot and parent pointer match the current actor. This rejects a layer left from a previous actor or battle. The retained screenshot/color implementation is not used as a runtime fallback.

Level 1 monitoring scans the same slots and reads the level at `actor + 0x1D0`. A non-null actor with level `1` pauses battle actions and alerts the user. The check intentionally does not distinguish a wild encounter from player-versus-player combat, so it should remain disabled during PvP. Level 1 runs before Flawless Pet; if it pauses the battle, the later glow check does not run for that encounter.

The separate active-render-object list near `module + 0x0018C2BC` contains actors, attached layers, and other render objects in dynamic order. It must not be treated as the logical 20-slot battle table.

## Party actor pointer table

Local and remote party actors are reached through a stable pointer table rather than through reusable absolute actor addresses:

```text
entryAddress = module + 0x00B66BF4 + index * 0x28
actorPointer = littleEndianUint32(entryAddress)
hpBase       = actorPointer + 0x170
```

The HP blocks at `actorPointer + 0x170` use the common XOR layout described above.

Live reads from two grouped client processes confirmed that the same table entry address resolves to different dynamic actor addresses while still decoding the expected HP. Actor pointers were observed at consecutive `0x28` intervals. The earlier apparent `0x78` stride was the distance across three pointer entries, not the actor-pointer stride. The total supported entry count has not yet been confirmed.

The table is not teammate-only. The local character appears in it as an actor even though the client also provides the dedicated local-character HP address at `module + 0x00B4C308`. This means the same local character health can be represented both by the fixed local status block and by an actor entry.

Index meaning is not fixed. A tested index represented the local character in one process and a teammate in another process. Consumers must therefore iterate non-null actor pointers and identify actors using a separate stable identity field. That identity field has not yet been located.

Some non-null entries decode as `0/0` when the character HP offset is applied. These entries may represent pets or intermediate actor wrappers, but that interpretation is not confirmed. Scanning those objects and one level of their internal pointers did not locate any known local or teammate pet HP pair.

Two dynamic teammate HP records in one process were observed `0x12000` bytes apart. That spacing is not the stable lookup mechanism and must not replace the module-relative pointer table.

## Riding state and remaining steps

The value at `module + 0x00B4C464` stores the remaining riding steps. The initial allowance is calculated as `800 * pet loyalty ratio`; for example, `60%` loyalty produces `480` steps. Returning to town can leave a positive allowance after dismounting. On any map scene (`9`), Compact Battle follows the local actor pointer at `module + 0x00B61EA4`, the actor context pointer at `actor + 0x0C`, and the riding attachment pointer at `context + 0x38`, including while the map subscene is transitioning. A null local actor, context, or riding attachment hides that window's Ride entry. The raw steps are sampled separately and used for round accounting even when the attachment is temporarily absent after a battle.

For each window, Compact Battle remembers whether the riding attachment was present on the last ready map (`9/3`) with a readable local actor context. Battle hides Ride if that sample confirmed the character was dismounted, even when the raw steps remain positive. When the view has no confirmed map sample, the battle display uses the raw steps as before. Map transitions leave the remembered state intact, and the login scene (`2`) clears it.

Compact Battle also reads the scene at `module + 0x00B62930` (`9` for the map and `10` for battle), the completed-turn count at `module + 0x00198940`, and the round initialization flag at `module + 0x001989A4`. The old turn count can remain during battle entry and on the map. The Turn row is shown only when a sampled window is in scene `10`. It starts each observed battle at zero turns and accepts the counter once the initialization flag clears. The Ride estimate subtracts 50 steps for each observed completed turn and rolls the current battle into the window's total once on return to the map. A rise in the raw allowance resets that window's deduction and, during battle, sets the current completed-turn count as the starting point for the new allowance. These estimates are kept for the lifetime of the group view.

Each battle escape attempt consumes `50` riding steps. Escape can fail at most twice and succeeds on the third attempt, so a future dedicated riding-step monitor should preserve `150` steps. The current HP monitor does not stop movement based on the step count alone. Its configured character-HP ratio remains unchanged below `150` steps; the riding adjustment of `ratio / 2` applies only when at least `150` steps remain.

Repeated riding-related operations during battle can crash the game client. Low-step monitoring must therefore remain read-only: stop movement and notify the user to refresh riding before another battle, rather than automatically issuing repeated ride or dismount operations in battle.

The application samples riding status once per second for every window in a battle group. Compact Battle displays the eligible aliases in a comma-separated row such as `Ride 1: 475, 2: 320`. The Ride entry is limited to map and battle scenes. A zero raw allowance hides an entry, while a positive allowance reduced to zero by round deductions displays `0` if the entry is otherwise eligible. The Ride row disappears when all entries are hidden. Reads continue while the group is in full view so compact view can immediately show the latest values without affecting the full-view group controls.

Battle actions also treat a nonzero remaining-step value as riding and zero as not riding. If the memory read fails, they fall back to the legacy battle-command color check.

Mounted combined HP was not found as one exact XOR-encoded value during live scans. The displayed total may be calculated from the separate character and mounted-pet HP values.

## Confirmed and unresolved boundaries

Confirmed:

- The common 16-byte XOR decoding layout.
- The local-character HP/MP module offset and four-block layout.
- Five local pet slots, their stride, HP/MP block positions, and observed state byte.
- The party actor pointer-table base, `0x28` pointer-entry stride, and character actor HP field offset.
- The pointer table includes the local character as well as remote party actors.
- Dynamic absolute actor addresses differ between client processes.
- The remaining-riding-steps field and its `800 * pet loyalty ratio` initial value.
- The `50`-steps-per-escape cost and the resulting `150`-step movement reserve.
- The 20-entry battle actor table, four-byte pointer stride, and front/back row ranges in wild battles.
- The actor level field at `+0x1D0` and the left-side Level 1 monitor built from it.
- The variant-2 layer pointer, parent and slot validation fields, and flawless-pet resource ID `0x1C46E`.

Not yet confirmed:

- Whether the observed battle ownership and role fields behave the same way in PvP and other battle types.
- A stable identity field for distinguishing the local character from teammates in the separate party actor table.
- The party actor table's total entry count and empty/stale-entry lifecycle.
- Whether the non-character entries are pet actors, wrappers, or another actor type.
- Teammate pet access.
- The exact semantic purpose and resource mapping of the variant-1 special layer.
- The exact riding-step decrement behavior and whether reaching zero automatically ends riding.
- Compatibility of these offsets with other client versions.
