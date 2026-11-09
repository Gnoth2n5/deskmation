# Findings

- The canvas has no edit history. Switch has a separate one-step undo.
- Nodes and edges live in App state. Execution and selection updates share those arrays.
- Shared utilities contain no reusable React canvas undo implementation. The n8n history system depends on Vue/Pinia.
- Handle hit boxes are 24 logical pixels. The visible dots sit at their centers. React Flow attaches edges to the hit-box sides. This leaves a visible gap.
- Action nodes have a target handle inside the body. They have no input connector line.
- History must ignore selection, execution state, dimensions, and viewport movement. One drag must create one history entry.

- React Flow deletes nodes and edges in separate updates. The history uses its onBeforeDelete hook to capture the action once.
- Deleting a selected node opened the catalog and focused its search input. This made Ctrl+Z use text editing. Deletion now retains dock state.
- Browser pointer checks confirmed drag connections still start at the visible source dot and finish at the target dot.
- Edge endpoints match dot centers within 0.001 screen pixels in the checked fixture.
