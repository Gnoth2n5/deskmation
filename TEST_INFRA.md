# TEST_INFRA.md — Deskmation UI/UX Test Infrastructure & Strategy

## 1. Test Philosophy & Principles

The Deskmation Desktop automation platform (Wails v2 + React 19 + Tailwind v4) is verified through an **opaque-box, requirement-driven testing architecture**. Tests validate system behavior, interface contracts, and user interactions strictly against specifications in `ORIGINAL_REQUEST.md`, `PROJECT.md`, and `.agents/artifact/ke-hoach-toi-uu-ui-ux.md`.

### Core Axioms
1. **Opaque-Box Requirement Derivation**: Tests assert against public contracts (`src/editor/connectionUtils.ts`, `src/editor/nodePlacement.ts`, `src/editor/viewportStorage.ts`, component props, and DOM behavior). Internal private state is never inspected.
2. **Deterministic & Isolated**: Zero reliance on nondeterministic clocks, network availability, or random number generators. Viewport persistence and Wails runtime bridges (`window.go`) are isolated and reset before every test.
3. **Data Integrity Above All (Behavior Precedes Visuals)**: Serialization, output index preservation (especially sparse outputs and indices >= 2), and deserialization round-trips are verified with exact mathematical precision before visual styling.
4. **Progressive Testability & Graceful Escalation**: Tests are structured across 4 rigorous tiers. Implementation bugs identified during execution are escalated to implementing agents rather than patched within test assertions.

---

## 2. Test Architecture & Runner Setup

### Test Runner Commands
The authoritative test runner commands are:
- **Primary Suite Execution**:
  ```bash
  pnpm --dir deskmation/frontend exec vitest run
  ```
- **Targeted Test Execution**:
  ```bash
  pnpm --dir deskmation/frontend exec vitest run src/__tests__/e2e/
  ```
- **Filtered Execution by Tier**:
  ```bash
  pnpm --dir deskmation/frontend exec vitest run src/__tests__/e2e/tier1-feature-coverage.test.ts
  pnpm --dir deskmation/frontend exec vitest run src/__tests__/e2e/tier2-boundary-corner.test.ts
  pnpm --dir deskmation/frontend exec vitest run src/__tests__/e2e/tier3-pairwise-combinations.test.ts
  pnpm --dir deskmation/frontend exec vitest run src/__tests__/e2e/tier4-real-world-scenarios.test.ts
  ```

### Directory Structure
```
deskmation/frontend/
├── vitest.config.ts                     # Vitest configuration for frontend test suite
└── src/
    └── __tests__/
        └── e2e/
            ├── test-helpers.ts          # Fixtures, mock descriptors, and harness helpers
            ├── tier1-feature-coverage.test.ts      # Tier 1: Isolated Happy Paths (>=5 per feature)
            ├── tier2-boundary-corner.test.ts       # Tier 2: Boundary & Corner Cases (>=5 per feature)
            ├── tier3-pairwise-combinations.test.ts # Tier 3: Pairwise Cross-Feature Interactions
            └── tier4-real-world-scenarios.test.ts  # Tier 4: Realistic Multi-Node Automation Workflows
```

---

## 3. Feature Inventory & Tier Mapping (F0.1 – F4.3)

All 25 features identified across Milestone 0 through Milestone 4 are mapped into the 4 testing tiers:

| Feature ID | Feature Name | Tier 1 (Happy Path >=5) | Tier 2 (Boundary >=5) | Tier 3 (Cross-Feature) | Tier 4 (Workflows) |
|---|---|---|---|---|---|
| **F0.1** | Output Index Parser (`getOutputIndex`) | Standard port strings (`output-0` to `output-4`) | Negative, null, undefined, malformed, non-numeric | Combined with serialization & deserialization | Multi-branch routing |
| **F0.2** | Accurate Edge Serialization | Sequential edges, single branch, multiple target edges | Sparse outputs (e.g. only port 4), empty arrays `[]` preservation | Edge serialize + node placement | Multi-port Switch serialization |
| **F0.3** | Connection Deserialization | Reconstructing edges with correct `sourceHandle` | Corrupt connection maps, missing keys, out-of-order slots | Deserialization + Canvas loading | Workflow reloading |
| **F0.4** | Dynamic Output Handles | Rendering dynamic handles from `descriptor.outputs` | Undefined outputs fallback to `output-0`, 0 outputs (Stop) | Dynamic handles + connect-to-create | Complex node branching |
| **F0.5** | Connection Round-Trip Tests | Switch (ports 0-4) and IF (ports 0-1) full round-trip | Non-contiguous sparse output round-trip, large port indices | Round-trip + live export/import | Multi-step pipeline persistence |
| **F1.1** | Unified Right Dock Container | Mutually exclusive modes (`catalog`, `details`, `collapsed`) | Canvas expansion to 100% on collapse, invalid mode fallback | Dock mode switches + Canvas selection | Canvas workspace management |
| **F1.2** | Filterable Node Creator | Category filtering (`trigger`, `action`, `logic`), search query | Empty search result, query clearing, special regex characters | Node search + drag addition | Catalog discovery in workflows |
| **F1.3** | Catalog Keyboard Navigation | Focus search, Arrow navigation, Enter to add, Escape to close | Blurring, rapid repeated keystrokes, out-of-bounds arrow | Keyboard add + deterministic placement | Rapid workflow composition |
| **F1.4** | Deterministic Node Placement | Collision-free node ID, structured coordinate offsets | Empty canvas center, offset from selected node, max cluster | Placement offset + collision prevention | Rapid node creation sequence |
| **F1.5** | Drag-and-Drop Node Addition | `screenToFlowPosition` coordinate translation | Out-of-bounds drops, unrecognized MIME types, invalid descriptors | Drag drop + dynamic handle connections | Manual canvas layout design |
| **F1.6** | ReactFlowProvider Hierarchy | Stable React Flow hook context throughout editor | Nested provider resilience, context boundary checks | Provider context + canvas interactions | Complete canvas editor mount |
| **F1.7** | Boundary-Constrained Controls | Controls & MiniMap clamped inside canvas dimensions | Right dock expanded vs collapsed position clamping | Viewport zoom + control placement | Clamped responsive navigation |
| **F1.8** | Connect-to-Create from Handle | Dragging edge from handle to empty space opens catalog | Edge release cancellation, connecting newly created node | Connect-to-create + dynamic handles | Rapid branch chaining |
| **F2.1** | Clamped Initial `fitView` | Auto fitView clamped between `[0.2, 0.9]` | Single isolated node (clamped <=0.9), 100-node graph (>=0.2) | Viewport clamp + canvas resize | Initial workflow loading |
| **F2.2** | Viewport Storage & Restore | Save & retrieve `{x, y, zoom}` keyed by `workflow.id` | Missing localStorage key, corrupted JSON, NaN coordinates | Viewport restore + workflow switching | Workflow session continuity |
| **F2.3** | On-Demand Fit View Action | Fit View button centers and fits all nodes smoothly | Empty workflow fit view, single node fit view | Manual fit view + dock collapse | User canvas navigation |
| **F2.4** | Canvas Interaction Integrity | Node drag, node selection, edge link, edge deletion | Delete/Backspace on multi-selection, isolated edge delete | Node deletion + edge cascading cleanup | Interactive workflow editing |
| **F3.1** | Minimalist Editor Header | Back button, name input, Active toggle, Save, Test/Stop | Long workflow name truncation, rapid toggle clicks | Header Save + serialization | Header-driven workflow execution |
| **F3.2** | Dedicated Workflow Menu | Dropdown items: Import, Export, Rename, Duplicate | Dismissal via Escape, outside click, re-opening toggle | Menu Export + serialized state | Workflow lifecycle operations |
| **F3.3** | Global Settings Segregation | Settings & Credentials removed from Editor Header | Navigating to Dashboard for Credentials/Settings | Editor/Dashboard route segregation | System configuration isolation |
| **F3.4** | Non-Destructive JSON Import | Importing valid workflow JSON updates canvas | Corrupt JSON, missing `nodes` array, alerts error, keeps active | Import invalid JSON + workflow preservation | Disaster recovery on import |
| **F3.5** | Live Canvas State Export | Exporting workflow captures live canvas nodes & edges | Export empty workflow, export without saving first | Export + round-trip deserialization | Workflow backup and transfer |
| **F4.1** | Standard Shared Button | Variants (`primary`, `secondary`, `danger`, `ghost`), sizes | Disabled state blocks clicks, `loading` shows spinner | Button variants across Header & Dock | Unified design system controls |
| **F4.2** | Semantic Action Colors | Action-oriented styling (primary, neutral, destructive) | Color contrast, focus rings, accessibility attributes | Semantic buttons in modals & panels | Consistent intent signifiers |
| **F4.3** | Scoped Custom Scrollbars | Custom scrollbar class applied to designated containers | Deep scrolling in catalog & property panel, no canvas disruption | Scrollbar in catalog + canvas pan/zoom | High-density panel navigation |

---

## 4. Test Tier Definitions & Thresholds

### Tier 1: Feature Coverage (Isolated Happy Paths)
- **Criterion**: Every feature (F0.1 to F4.3) must have at least 5 isolated happy-path test cases exercising core functionality under standard inputs.
- **Scope**: 25 features × >=5 test cases = **>= 125 test cases**.
- **Passing Threshold**: 100% pass rate.

### Tier 2: Boundary & Corner Cases
- **Criterion**: Every feature (F0.1 to F4.3) must have at least 5 boundary, edge, or error condition test cases (e.g. empty inputs, nulls, limits, sparse indices, corrupt storage, invalid JSON, key dismissals).
- **Scope**: 25 features × >=5 test cases = **>= 125 test cases**.
- **Passing Threshold**: 100% pass rate.

### Tier 3: Cross-Feature Combinations (Pairwise Interactions)
- **Criterion**: Multi-feature interactions verifying system coherence across modular boundaries (e.g. Output Handle Parser + Sparse Edge Serialization + Deserialization Round-Trip; Right Dock Collapsing + Canvas 100% Resize + Clamped Viewport; Dynamic Handles + Connect-to-Create + Deterministic Placement).
- **Scope**: **>= 20 test cases**.
- **Passing Threshold**: 100% pass rate.

### Tier 4: Real-World Application Scenarios
- **Criterion**: Complete end-to-end workflows simulating real-world desktop automation tasks:
  1. Multi-branch customer onboarding workflow (Webhook -> IF -> Switch -> HTTP requests).
  2. Data ingestion and transformation pipeline with sparse error-handling branches.
  3. Interactive canvas authoring: keyboard navigation, drag additions, edge rewiring, and non-destructive JSON export.
  4. Viewport persistence across multiple workflow switches with zoom clamping.
  5. Error recovery: corrupt workflow import rejection followed by successful live export.
- **Scope**: **>= 10 realistic automation workflow scenarios**.
- **Passing Threshold**: 100% pass rate.

---

## 5. Summary Matrix & Gate Status

- Total Planned Test Cases: **>= 280**
- Test Framework: **Vitest 5.x**
- Coverage Target: **100% of functional requirements and acceptance criteria in ORIGINAL_REQUEST.md**
