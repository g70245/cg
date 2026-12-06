# Enemy Stealable Item Detection

Status: active
Branch: dev
Last updated: 2026-12-06

## Objective

Identify the position of a wild enemy carrying a selected stealable item, without the in-game detective detector. The eventual alert only needs the battle position and item name.

## Scope

- Locate a client memory region that can be found again across encounters, then determine the entry size, field order, item ID, flags, and mapping to enemy positions.
- Test the hypothesis that the region contains fixed-size entries such as an item ID and flags for enemy A, followed by the same fields for enemy B. Entry values may differ. An empty position or an enemy with no item may have an empty entry. The per-enemy capacity and the existence of this array are unconfirmed.
- Use read-only comparisons of battle data. Keep chat buffers outside the investigation. Use post-theft inventory records only to verify the acquired item.
- The existing wild-battle actor table already exposes ten enemy slots, numbered 10 through 19. See [battle memory layout](../../../docs/game-memory-layout.md#battle-actor-slots-and-attached-layers). This supplies position controls for the experiment.

## Reference item IDs

The [public CrossGate 3.7 item table](https://github.com/romen2014/gmsv/blob/master/data/itemset.txt) provides search values. Verify each against the supported client before relying on it.

| Item | Reference ID | Client evidence |
| --- | ---: | --- |
| 地的水晶碎片 | 18310 | Item name, ID, and icon 27523 observed together in inventory data. |
| 水的水晶碎片 | 18311 | ID and reference icon 27512 observed together in captured item data. Enemy entry remains unverified. |
| 火的水晶碎片 | 18312 | ID and icon 27500 appeared together in a new inventory record after successful theft. |
| 哥布林的卡片 | 14942 | Reference value. Some memory hits matched the local graphic index. |
| 紅帽哥布林的卡片 | 14943 | Reference value. Some memory hits matched the local graphic index. |
| 封印卡（人形系） | 14400–14409 | Reference levels 1–10. A newly acquired level-1 card showed 卡片？ in inventory with ID 14400 and icon 26400. |

## Findings

- The inspected actor records, their attached contexts, and an additional position-linked record table yielded no verified held-item field. Two apparent card-ID matches were traced to a local graphic index.
- In a controlled encounter, 中前 explicitly had no item, 中後 yielded water crystal fragment 18311, and 左一後 yielded the level-1 humanoid sealing card 14400. The relevant actors remained in battle through all four captures.
- One 16-bit 14400 candidate stayed constant across those captures. The byte seven bytes after the ID followed 1, 1, 1, 0 and changed only after the sealing card was stolen. The surrounding region changed substantially at the same time. The same two ID bytes also form part of a value that can be read as a valid address. The 4 KiB around its target stayed unchanged through all four captures and showed no matching item name, 32-bit ID, or icon. The candidate's role is unconfirmed.
- The sealing-card candidate's 132 KiB region also held two 18311 values 20 bytes apart. Neither changed when water was stolen. Both became 18310 after the sealing card was stolen, and their +7 bytes stayed at 56 and 38. The same paired replacement appeared in five captured regions. Neither pair member verifies a matching entry layout.
- Four other 16-bit 18311 values cleared at the water theft in a separate region. Each occupied the upper half of an aligned 32-bit value that could be read as an address into a captured region. These hits do not establish a water item entry. No retained 18311 had the same +7 availability transition as the sealing-card candidate.
- The repeated pattern of 22 sealing-card ID fragments clearing, mostly at 64-byte intervals, also occurred after the explicit no-item attempt. It cannot distinguish a successful theft. A previous sample of 27 clearing fragments occurred alongside wider writes and did not establish a field.
- The four controlled captures contain about 472 MiB each with the candidate region fully saved. Selection was based on prior raw ID matches and covered about 42% of the readable-writable memory measured later in the same battle. A separate table, indices, or pointers could be outside those captures. Raw captures are temporary and are not part of this handoff.

## Next steps

1. Capture all readable-writable game regions before any theft in a fresh encounter. Record occupancy and position for each sample and confirm capture coverage.
2. Capture after an explicit no-item result, then immediately after each successful theft while the target remains alive. Wait for each capture before the next action. Include at least two distinct known items on different enemies. Verify the acquired identities through inventory.
3. Compare values present before theft and prioritize changes confined to the expected successful action. Test ID retention with flag changes, ID removal, and indirect or indexed representations. Exclude changes reproduced by the no-item control and newly acquired inventory entries.
4. Validate the same entry layout against at least two different item IDs and an empty case. Infer stride only from matches at a common field offset. Verify how to locate the region on a new encounter before proposing implementation.

## Blockers

The client-side table, reusable region locator, entry layout, and flags remain unverified. The next controlled comparison requires a fresh live encounter.

## Validation

Recorded results are from read-only live observations and saved-snapshot comparisons. No product code was changed. The full-region capture was prepared and syntax-checked in the research session. A new pre-theft capture is required to validate its coverage.
