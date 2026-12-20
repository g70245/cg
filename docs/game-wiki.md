# Game Wiki

This wiki records what the project knows about the supported game client. Code links identify the current implementation. Live observations describe the conditions under which they were verified. Candidate fields and provisional server mappings still need more evidence.

- [Client and screen layout](#client-and-screen-layout)
- [Battle and party formation](#battle-and-party-formation)
- [Vitals, pets, and riding](#vitals-pets-and-riding)
- [Maps and maze navigation](#maps-and-maze-navigation)
- [Game logs and production](#game-logs-and-production)
- [Open research](#open-research)

## Client and screen layout

- The verified environment is Windows with a 1920 x 1080 desktop, 100% display scaling, and a 640 x 480 game client coordinate area. Pixel cues, click coordinates, keyboard shortcuts, and memory layouts are client-specific. [Compatibility details](architecture.md#24-runtime-dependencies)
- The client scene check reads the main scene at `0x00F62930` and the subscene at `0x00F62954` together. It reports the normal scene when the client reaches its normal map update phase (`9 / 3`) and battle when the main scene is `10`. Other combinations report an unknown scene, including map transitions. If the read fails, it checks the normal-scene pixel first and the battle-scene pixel second. The normal inventory has 5 columns and 4 rows. The normal and battle inventory lookups use different pixel landmarks. [Scene and inventory detection](../game/detection.go), [Battle detection](../game/battle/detection.go)
- The game folder supplies local map files, graphical metadata, and the `Log` directory. The client uses Big5 for the game strings and logs read by the project. [Memory string reader](../internal/memory.go), [Log reader](../internal/file.go)

## Battle and party formation

| Side in wild battles | Back row | Front row |
| --- | --- | --- |
| Friendly | `0-4` | `5-9` |
| Enemy | `10-14` | `15-19` |

- One window exposes 20 logical actor slots. Opposite rows on one side pair by a difference of five, and an empty slot holds a null pointer. Actor records expose the name, location, level, and HP/MP blocks. In PvP the friendly side can differ. [Battle actor layout](game-memory-layout.md#battle-actor-slots-and-attached-layers)
- In five grouped clients, `context + 0xFE0` was `1` for each client's own character and active pet. Those same units had value `0` in teammate clients. At `context + 0xFDC`, characters had values `4` or `5`, and pets had `8` or `9`. The role values stayed with the character and pet when they swapped rows. Boheme's active pet, Gaia BH3, also matched its local pet slot at `2391/2391` HP and `1203/1203` MP. [Live battle observations](game-memory-layout.md#local-ownership-and-character-or-pet-classification)
- Character and pet `HealSelf` use the ownership and role fields to select their own unit and read its battle HP. They skip the action if the requested unit has no unique match. [Self-heal actions](../game/battle/action.go)
- Wild encounters are random and battles run in turns. Party members can return to the normal scene at different times. With the group `Party` toggle enabled, battle automation waits for party members before resuming movement. Maze navigation checks that every grouped window is in the normal scene before issuing a movement command. [Battle worker](../game/battle/worker.go), [Maze movement check](../container/battle_navigation.go)
- `Heal Ally`, `Pet Heal Ally`, and `Potion` select targets from battle memory. Each action first considers living allies whose HP percentage is strictly below its configured threshold. With eligible targets at 25% HP or less, the selector chooses the character with the lowest HP percentage in that group, or the pet with the lowest HP percentage if the group has no characters. An unknown role in the critical group falls back to its lowest HP percentage. When the critical group is empty, the selector compares HP percentages across all eligible roles. Equal percentages at the same priority retain formation order. [Single-target healing](../game/battle/detection.go), [Skill and potion actions](../game/battle/action.go)
- A T-shaped target covers the center, the immediate neighbors in the same row, and the paired slot in the other row. T-shaped attack selection maximizes occupied enemy coverage and requires at least two enemies. T-shaped healing reads battle actor HP once per occupied slot. An interior center can cover four slots, and an edge center can cover three. A center qualifies when its area contains at least two living allies below the HP threshold. The selector then favors more characters, followed by more living allies. If an occupied living slot has an unknown role, the selector uses total coverage for that decision. [Target geometry](../game/battle/target.go), [T-shaped target selection](../game/battle/detection.go)
- The `Level 1` monitor checks the level of occupied enemy slots before `Flawless Pet` runs. The current `Flawless Pet` monitor checks the enemy's variant-2 layer and resource ID `0x1C46E`, with parent and slot validation. A match alerts and pauses that window's battle actions while the encounter remains active. Use the wild-battle side mapping when interpreting either monitor. [Level 1 reader](../game/level_one.go), [Flawless Pet reader](../game/flawless_pet.go), [Battle action checks](../game/battle/action.go)

## Vitals, pets, and riding

- Current and maximum HP and MP occupy four consecutive 16-byte blocks. Each value is the XOR of the little-endian integers at offsets `+0x04` and `+0x08` within its block. Ratio checks require a positive maximum. The local character has a fixed status location, while party actor pointers lead to individual status records. Party table entries can represent the local character or a teammate and have no confirmed fixed identity order. [Status encoding](game-memory-layout.md#xor-encoded-values), [Party actor pointer table](game-memory-layout.md#party-actor-pointer-table)
- A window stores five local pet slots. State `0` was observed for unselected pets, `1` for standby, and `2` for active or mounted pets. Group pet monitoring scans the local slots of each grouped window. Single-window access to teammates' pet rosters remains unverified. [Local pet slots](game-memory-layout.md#local-pet-slots)
- Battle automation checks enabled group HP and MP settings in the normal scene, including movement mode `None`. Maze navigation uses the group's `MP` and `Pet MP` settings before its first movement and before resuming after a battle interruption. Low MP stops navigation with an alert, and a read error stops it with a diagnostic status. [Battle vitals monitor](../game/battle/vitals_monitor.go), [Maze runner](../game/navigation/runner.go)
- The initial riding allowance is `800 * pet loyalty ratio`. For example, 60% loyalty gives 480 steps. Each battle escape attempt costs 50 steps, and 150 steps cover three attempts. With at least 150 riding steps left, the character HP monitor halves its threshold. The MP threshold stays at the configured value. The exact behavior at zero remaining steps and the layout of displayed combined mounted HP remain open. [Riding observations](game-memory-layout.md#riding-state-and-remaining-steps)

## Maps and maze navigation

### Map identity and files

- Map code and name come from client memory. Position values are floats divided by 64 to obtain tile coordinates. The runner identifies a floor by **both map code and map name** because generated floors can reuse a code and file. It refreshes the map after an observed floor change and waits for a transition near the new spawn before resuming. [Coordinate reader](../game/detection.go), [Map loading and navigation](architecture.md#62-battle-group-configuration-and-execution)
- For decimal map code `N`, lookup checks `map/1/<server>/N.dat`, then `map/N.dat`, then `map/0/N.dat`. A file under `map/1/` is treated as a maze. Path selection is cached by game folder, server, and code. The server comes from one recognized bracketed token in the window title. [Map resolver](../game/navigation/navigation.go), [Exact title tokens](../game/navigation/server.go)

| Map directory | Server name in English | Evidence |
| --- | --- | --- |
| `1` | Sakura Dance | Historical mapping. Bracketed title recognition verified live. |
| `2` | Karen | Historical mapping pending live verification. |
| `3` | Lion | Historical mapping pending live verification. |
| `4` | Ruby | Operator observation pending live map verification. |
| `5` | Songstress | Operator observation pending live map verification. |
| `6` | Gemini | Operator mapping with a matching live maze-file observation. |

The English names are reference labels. The parser uses the exact client title tokens. [Server assignments and provenance](../game/navigation/server.go)

### Tile data and transitions

- The supported `MAP` file starts with a 20-byte header. Width and height are little-endian 32-bit values at byte offsets 12 and 16. The header is followed by ground, object, and transition sections. Each section stores one little-endian 16-bit value per cell in row-major order. A cell is known when at least one section has a nonzero value. [Map parser](../game/navigation/navigation.go)
- The transition prefix `0xC0xx` marks an initially walkable cell. `0xC002` is an observed monster-occupied cell. Navigation tries to route around these cells and allows them if that is the only route. Ground and object collision can override walkability through the cell's `GraphicInfo` MapID record. Records are 40 bytes, the passability byte is at offset 30, and the MapID is at offset 36. Graphic width and height do not determine collision for adjacent cells. [Tile parser](../game/navigation/navigation.go), [GraphicInfo decoder](../game/navigation/graphic_info.go)
- `0xC003` marks a transition tile. Its object ID identifies a known `Up`, `Down`, or `Passage` transition. Other transition objects are `Unknown`. The route finder first seeks the selected direction, then a usable passage. If neither is reachable, it can test duplicate opposite-direction stairs as candidates or explore known tiles toward new map data. An opposite-direction stair is counted as a tried candidate after a floor change. [Transition object IDs](../game/navigation/navigation.go), [Route selection](../game/navigation/runner.go)
- The remembered entry is scoped by the floor and the direction used to enter it, so continuing in that direction avoids walking back through it. An explicit change of direction can use the remembered entry. Maze navigation uses eight-direction paths and combines straight cells into waypoints of up to four cardinal cells or two diagonal cells, with a validated corner extension in some wall-adjacent turns. [Traversal state and segments](../game/navigation/runner.go)

### Pauses and recovery

- When a battle interrupts movement, the runner waits for the normal scene and settled coordinates, then replans any unfinished waypoint from the current tile. The interrupted attempt does not count as a stall. If the character reached a stair, its transition is handled normally. [Battle recovery](../game/navigation/runner.go)
- A real stall can temporarily block the exact next cell after roughly 300 ms without progress. If temporary blocks or completed frontiers exhaust the route, the runner can clear that transient state and retry. The automatic runner ends when it detects that the selected character has left the maze. [Stall and exit handling](../game/navigation/runner.go)

## Game logs and production

| Event | Game signal and current use |
| --- | --- |
| Teleport | Battle automation can detect a changed map name or a recent teleport phrase. |
| Lure depletion | A recent resource-depletion phrase can pause automatic battle movement. |
| Verification | A recent verification phrase triggers an alert. Maze navigation polls for it about every 500 ms and stops while displaying `Verification required`. |
| Activity encounter | The optional `Activities` monitor matches the built-in activity phrases. Level 1 detection uses battle memory. |
| Production warning | A recent match for the configured production worker name pauses the worker and alerts. |

The log checks look for literal phrases in recent timestamped lines. See the source for the current phrase lists, lookback durations, and log directory validation. [Game log checks](../game/log.go), [Battle polling](../game/battle/worker.go), [Maze polling](../game/navigation/runner.go), [Production polling](../game/production/worker.go)

- Production locates the inventory and production window by pixel landmarks. After transferring materials, the produce button pixel indicates readiness. A separate in-progress pixel confirms the action started, and the success pixel ends the completion wait. A missing window, an unavailable action button, or an unrecognized start can require manual attention. The completion wait has no fixed time limit and can be interrupted by `Stop`. [Production detection](../game/production/detection.go), [Production worker](../game/production/worker.go)
- Gathering mode leaves the production cycle idle while retaining inventory, log, and alert checks. The inventory-full check uses the normal inventory layout and has a path that keeps the other client panels open. [Gathering and inventory checks](../game/production/worker.go), [Inventory-full detection](../game/detection.go)

## Open research

| Question | What remains to verify |
| --- | --- |
| Character and pet classification | Confirm that the context value follows the actor when a character is in front or a pet is in back. |
| Enemy-held stealable items | Locate a reusable client data region and establish the entry size, item ID, flags, and mapping to enemy slots. Previous snapshots confirmed backpack item IDs and produced flag candidates. The enemy table remains unverified. |
| Server mapping coverage | Verify untested title formats and server-specific map files in the supported client. |
| Memory layout boundaries | Confirm stable party identity, teammate pet access, the variant-1 layer, and riding behavior at step exhaustion. |

[Battle-memory validation notes](game-memory-layout.md#confirmed-and-unresolved-boundaries), [Stealable item research task](../.ai/state/tasks/enemy-stealable-item-detection.md)
