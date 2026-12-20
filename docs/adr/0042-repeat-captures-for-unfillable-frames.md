# ADR 0042: Repeat captures when no frame fits

**Status:** Accepted and implemented (2026-12-18)

When a finalized timed session has at least one capture but every operator-enabled frame requires more photos than were captured, the guest may choose an enabled frame and preview a composition that repeats selected captures to fill its slots. The interface tells the guest that photos repeat. The confirmed recipe records the capture ID for each slot, including repeated IDs; original captures remain unchanged. Repetition is rejected when any enabled frame fits the available capture count. Empty sessions do not enter editing. This does not change the quota, frame allowlist, or fixed-count auto-compose behavior.

The owner chose this behavior after a one-photo timeout left the guest unable to finish with only two- and three-slot frames. Recovery and final rendering use the persisted per-slot recipe, so repetition remains deterministic across restart.
