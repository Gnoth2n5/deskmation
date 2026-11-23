# Control visibility

## Goal
Make inputs, textareas, and path buttons visible at rest. Show which control has focus.

## Next Step
Report the verified changes and the native test limit.

### Phase 1: Review
Status: complete

### Phase 2: Fix
Status: complete

### Phase 3: Verify
Status: complete

## Errors

- The first pnpm call had no executable on PATH. Used the installed Node toolchain.
- The pre-script install could not resolve the jsdom catalog. Disabled that install for focused checks.
- The browser harness used the wrong Set Fields type. Used deskmation.set from the catalog.
- The error border check compared two CSS color formats. Used a computed reference color instead.
- The root Biome config disables lint. Used a temporary config to enable the three focused rules.
- Biome check does not support --only. Used biome lint with the temporary config.
