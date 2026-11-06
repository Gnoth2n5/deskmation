# Phase 2 boundary challenge report

## Verdict
APPROVE. No blocking finding.

## Evidence
The independent probe passed 19 tests.

- A denied localStorage getter does not stop reads, writes, or cleanup.
- Missing storage returns no preference and does not stop editing.
- Fractional negative coordinates survive at both zoom limits.
- Path-like, prototype-like, and Unicode workflow IDs stay independent.
- Malformed JSON, primitive values, prototype-shaped data, non-finite values, and zoom outside the limits are rejected.
- Invalid new values keep the last valid preference.
- Quota and remove failures keep prior data without throwing.
- All five Switch outputs and both IF outputs survive a JSON round trip.
- Restored edges use the unnamed target contract. The connection correction matches that contract.

The first probe run compared negative zero after JSON encoding. JSON normalizes this to zero. Both represent the same viewport position. The probe now uses a negative fractional coordinate.

## Known unrelated failures
- TC-T2-F3.1-3 defines a local debounce example. Only the 350 ms input passes its 200 ms condition. It expects two saves.
- TC-T2-F3.5-1 uses JSON.stringify without indentation. Its assertion expects a space after the nodes colon.

These unchanged Phase 3 tests do not call the changed application code.

## Checks
- Ran the independent Vitest probe with one worker. Result: 19 passed.
- Ran the configured Biome formatter on the probe files.
- Ran git diff --check. It passed.

The probe uses the final application modules directly. It does not change application source or dependencies.

## Limits
This challenge tests the storage boundary and connection contract. It does not test browser rendering or native WebView2.
The first challenger owns browser evidence. The worker owns build evidence.

## Run the probe
Run from the repository root:

```bash
pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend exec vitest run --config ../../.agents/teamwork/challenger_m2_2/vitest.config.mjs --maxWorkers=1
```
