# Canvas undo and connector repair

## Goal

Add Ctrl+Z to workflow canvas edits. Show input connector lines on action nodes. Remove gaps between edges and ports. Keep IDs, branch indexes, saved connections, viewport, and native text editing.

## Phases

1. Inspect callers and existing utilities. Status: complete
2. Add bounded edit history and repair handle geometry. Status: complete
3. Verify unit behavior and real browser interaction. Status: complete

## Next step

Source changes and browser checks are complete. Use the normal desktop build to include them in the app.
