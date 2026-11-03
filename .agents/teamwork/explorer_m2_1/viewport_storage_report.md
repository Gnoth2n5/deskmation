# Viewport Storage & Interface Contract Blueprint (Milestone 2 / Feature F2.2)

**Author:** explorer_m2_1 (Viewport Storage Explorer)  
**Date:** 2026-11-03  
**Target Module:** `deskmation/frontend/src/editor/viewportStorage.ts`  
**Target Unit Test:** `deskmation/frontend/src/editor/__tests__/viewportStorage.test.ts`  
**Reference Specifications:**
- `PROJECT.md` §3 (Viewport Storage Interface Contract) & §Phase 2 (Milestone M2)
- `.agents/artifact/ke-hoach-toi-uu-ui-ux.md` §5 (Chính sách Viewport & Thao tác Canvas)
- `src/__tests__/e2e/tier1-feature-coverage.test.ts` (§F2.2: TC-T1-F2.2-1 to TC-T1-F2.2-5)
- `src/__tests__/e2e/tier2-boundary-corner.test.ts` (§F2.2: TC-T2-F2.2-1 to TC-T2-F2.2-5)
- `src/__tests__/e2e/tier3-pairwise-combinations.test.ts` (TC-T3-PAIR-07, 08, 18)
- `src/__tests__/e2e/tier4-real-world-scenarios.test.ts` (TC-T4-SCENARIO-05)

---

## 1. Executive Summary

Milestone 2, Feature F2.2 requires persisting and restoring the React Flow canvas viewport (`{ x, y, zoom }`) across workflow editing sessions, keyed uniquely per workflow ID in browser `localStorage`. When a user navigates between workflows or reloads the application, their exact panning offsets and zoom level must be restored if valid. If no saved viewport exists or if stored data is corrupted/out-of-bounds, the canvas safely falls back to initial fit-view clamping (`[0.2, 0.9]`, `padding: 0.2`).

Currently, `deskmation/frontend/src/editor/viewportStorage.ts` is not yet implemented, causing 5 test failures in Tier 1 (`TC-T1-F2.2-1` to `5`) and 5 failures in Tier 2 (`TC-T2-F2.2-1` to `5`), as well as dependent failures in Tier 3 and Tier 4.

This report establishes the complete specification, mathematical boundary conditions, error-handling guarantees, API contract, and proposed production-ready implementation for `viewportStorage.ts`, along with a dedicated unit test suite in `src/editor/__tests__/viewportStorage.test.ts`.

---

## 2. Interface Contract Analysis & Harmonization

There are two naming conventions observed across specifications and consumers:

### 2.1 Specification in `PROJECT.md` & E2E Test Suite
In `PROJECT.md § 3` and `src/__tests__/e2e/test-helpers.ts` (line 122-126):
```typescript
export interface ViewportState {
  x: number;
  y: number;
  zoom: number;
}

export function saveWorkflowViewport(workflowId: string, viewport: ViewportState): void;
export function getWorkflowViewport(workflowId: string): ViewportState | null;
```

### 2.2 Specification in Task Dispatch & `explorer_m2_3` Lifecycle Explorer
In `DISPATCH.md` and `explorer_m2_3/DISPATCH.md`:
```typescript
export interface Viewport {
  x: number;
  y: number;
  zoom: number;
}

export function saveViewport(workflowId: string, viewport: Viewport): void;
export function loadViewport(workflowId: string): Viewport | null;
export function clearViewport(workflowId: string): void;
```

### 2.3 Unified Harmonized Contract
To provide 100% backward and forward compatibility across all consumers (E2E tests, App lifecycle, Canvas hooks, and unit tests), `viewportStorage.ts` MUST export both the canonical `Workflow` naming and the streamlined alias naming:

```typescript
// Core Types
export interface ViewportState {
  x: number;
  y: number;
  zoom: number;
}
export type Viewport = ViewportState;

// Primary Canonical Functions (used by test-helpers.ts & E2E tests)
export function saveWorkflowViewport(workflowId: string, viewport: ViewportState): void;
export function getWorkflowViewport(workflowId: string): ViewportState | null;
export function clearWorkflowViewport(workflowId: string): void;

// Aliases (used by App lifecycle, Canvas components, and dispatch contracts)
export const saveViewport = saveWorkflowViewport;
export const loadViewport = getWorkflowViewport;
export const clearViewport = clearWorkflowViewport;
```

---

## 3. Storage Key Format & Isolation

### 3.1 Key Construction Rule
- **Prefix constant**: `export const VIEWPORT_STORAGE_KEY_PREFIX = 'deskmation_viewport_';`
- **Helper function**: `export function getViewportStorageKey(workflowId: string): string`
- **Output format**: `'deskmation_viewport_' + workflowId`

### 3.2 Key Isolation & Edge Cases
As validated by test cases:
1. **Multi-workflow independence (`TC-T1-F2.2-3`)**: Storing `wf_A` and `wf_B` writes to distinct keys `deskmation_viewport_wf_A` and `deskmation_viewport_wf_B`. Neither mutates nor clobbers the other.
2. **Idempotent overwrite (`TC-T1-F2.2-4`)**: Saving updated coordinates for the same workflow ID updates that exact key in-place.
3. **Special characters in IDs (`TC-T2-F2.2-4`)**: Workflow IDs containing URI path characters or delimiters (such as `wf/special:123`, `tenant@branch#42`) are standard UTF-16 string keys in `localStorage` and do not require URL-encoding or escaping.
4. **Empty or invalid workflow IDs**: If `workflowId` is null, undefined, empty string `""`, or non-string, `saveWorkflowViewport` and `clearWorkflowViewport` must return silently without throwing, and `getWorkflowViewport` must return `null`.

---

## 4. Zoom Clamping & Coordinate Sanitization Policy

### 4.1 Boundary Limits
- `export const MIN_ZOOM = 0.2;`
- `export const MAX_ZOOM = 0.9;`
- `export const DEFAULT_PADDING = 0.2;`
- `export const DEFAULT_FIT_VIEW_OPTIONS = { padding: 0.2, minZoom: 0.2, maxZoom: 0.9 } as const;`

### 4.2 Behavior on Save vs. Load (Critical Distinction)

1. **On Save (`saveWorkflowViewport`)**:
   - Sanitizes `x` and `y`: coordinates must be finite numbers (`Number.isFinite`). If non-finite (`NaN`, `Infinity`, `null`, `'bad'`), the save operation aborts safely without mutating storage.
   - Clamps `zoom`: if a user or fitView passes zoom outside `[0.2, 0.9]`, `saveWorkflowViewport` clamps it using:
     ```typescript
     export function clampZoom(zoom: number, min = MIN_ZOOM, max = MAX_ZOOM): number {
       if (!Number.isFinite(zoom)) return max;
       return Math.min(max, Math.max(min, zoom));
     }
     ```
   - Persists serialized JSON: `JSON.stringify({ x, y, zoom: clampedZoom })`.

2. **On Load (`getWorkflowViewport`)**:
   - `ke-hoach-toi-uu-ui-ux.md §5` stipulates:
     > *"Chỉ khôi phục viewport nếu viewport đó hợp lệ. Nếu không, dùng fitView."*
     > (Only restore viewport if that viewport is valid. If not, use fitView.)
   - Test `TC-T2-F2.2-3` explicitly asserts:
     ```typescript
     localStorage.setItem('deskmation_viewport_zoom_wf', JSON.stringify({ x: 10, y: 10, zoom: 999 }));
     expect(storage!.getWorkflowViewport('zoom_wf')).toBeNull();
     ```
   - **Crucial Rule**: `getWorkflowViewport` MUST NOT clamp out-of-bounds zoom on read! If stored `zoom < 0.2` or `zoom > 0.9`, the stored state is considered corrupt or stale, and `getWorkflowViewport` MUST return `null`. Returning a clamped value would violate `TC-T2-F2.2-3` and prevent the editor from falling back to dynamic `fitView`.
   - Similarly, if `x`, `y`, or `zoom` is `null`, `'bad'`, `NaN`, or missing (`TC-T2-F2.2-2`), `getWorkflowViewport` MUST return `null`.

### 4.3 Viewport Schema Validation Predicate
```typescript
export function isValidViewport(candidate: unknown): candidate is ViewportState {
  if (!candidate || typeof candidate !== 'object') {
    return false;
  }
  const { x, y, zoom } = candidate as Record<string, unknown>;

  if (
    typeof x !== 'number' ||
    !Number.isFinite(x) ||
    typeof y !== 'number' ||
    !Number.isFinite(y) ||
    typeof zoom !== 'number' ||
    !Number.isFinite(zoom)
  ) {
    return false;
  }

  if (zoom < MIN_ZOOM || zoom > MAX_ZOOM) {
    return false;
  }

  return true;
}
```

---

## 5. Resilience, Fault Tolerance & Error Recovery

### 5.1 Corrupted JSON Recovery (`TC-T2-F2.2-1`)
If `localStorage.getItem` returns a string that fails `JSON.parse` (e.g. `"{ invalid json text"`), the `SyntaxError` is trapped in a `try...catch` block. The function returns `null` cleanly without logging error noise or crashing the UI thread.

### 5.2 Storage Quota & Private Browsing Failures (`TC-T2-F2.2-5`)
In constrained storage environments (e.g., quota exceeded `QuotaExceededError`, or Safari private mode `SecurityError`), `localStorage.setItem` or `localStorage.removeItem` throws.
All `localStorage` operations are encapsulated inside `try...catch`. In the event of an exception, `saveWorkflowViewport` catches it silently, preventing disruption to workflow editing.

### 5.3 Safe LocalStorage Accessor
In SSR, headless test environments, or restricted iframes, `window` or `localStorage` might be undefined. Accessing `localStorage` directly via a helper ensures safe degradation:
```typescript
function getSafeLocalStorage(): Storage | null {
  try {
    if (typeof globalThis !== 'undefined' && globalThis.localStorage) {
      return globalThis.localStorage as Storage;
    }
    if (typeof window !== 'undefined' && window.localStorage) {
      return window.localStorage;
    }
  } catch {
    return null;
  }
  return null;
}
```

---

## 6. Proposed Implementation Blueprint for `src/editor/viewportStorage.ts`

```typescript
/**
 * deskmation/frontend/src/editor/viewportStorage.ts
 *
 * Tiện ích lưu trữ và khôi phục trạng thái Viewport ({ x, y, zoom }) cho React Flow Canvas (F2.2).
 * Đảm bảo:
 * - Khóa lưu trữ độc lập theo từng workflow: deskmation_viewport_${workflowId}
 * - Giới hạn zoom nằm trong ngưỡng chuẩn [0.2, 0.9]
 * - Khôi phục an toàn khi JSON lỗi, tọa độ NaN, hoặc bộ nhớ vượt quota (Graceful Degradation)
 * - Tương thích song song cả naming convention của PROJECT.md và App Lifecycle
 */

export interface ViewportState {
  x: number;
  y: number;
  zoom: number;
}

export type Viewport = ViewportState;

/**
 * Tiền tố khóa lưu trữ trong localStorage (F2.2)
 */
export const VIEWPORT_STORAGE_KEY_PREFIX = 'deskmation_viewport_';

/**
 * Ngưỡng zoom chuẩn của Deskmation Canvas
 */
export const MIN_ZOOM = 0.2;
export const MAX_ZOOM = 0.9;
export const DEFAULT_PADDING = 0.2;

/**
 * Tùy chọn fitView chuẩn cho React Flow
 */
export const DEFAULT_FIT_VIEW_OPTIONS = {
  minZoom: MIN_ZOOM,
  maxZoom: MAX_ZOOM,
  padding: DEFAULT_PADDING,
} as const;

/**
 * Lấy tham chiếu an toàn tới localStorage (phòng ngừa môi trường SSR / restricted iframe).
 */
function getSafeLocalStorage(): Storage | null {
  try {
    if (typeof globalThis !== 'undefined' && globalThis.localStorage) {
      return globalThis.localStorage as Storage;
    }
    if (typeof window !== 'undefined' && window.localStorage) {
      return window.localStorage;
    }
  } catch {
    return null;
  }
  return null;
}

/**
 * Sinh khóa localStorage cho workflow ID đã chỉ định.
 */
export function getViewportStorageKey(workflowId: string): string {
  return `${VIEWPORT_STORAGE_KEY_PREFIX}${workflowId}`;
}

/**
 * Giới hạn giá trị zoom trong phạm vi [min, max].
 */
export function clampZoom(zoom: number, min: number = MIN_ZOOM, max: number = MAX_ZOOM): number {
  if (!Number.isFinite(zoom)) {
    return max;
  }
  return Math.min(max, Math.max(min, zoom));
}

/**
 * Kiểm tra tính hợp lệ của đối tượng Viewport.
 * Tọa độ x, y, zoom phải là số hữu hạn và zoom phải nằm trong [MIN_ZOOM, MAX_ZOOM].
 */
export function isValidViewport(candidate: unknown): candidate is ViewportState {
  if (!candidate || typeof candidate !== 'object') {
    return false;
  }

  const { x, y, zoom } = candidate as Record<string, unknown>;

  if (
    typeof x !== 'number' ||
    !Number.isFinite(x) ||
    typeof y !== 'number' ||
    !Number.isFinite(y) ||
    typeof zoom !== 'number' ||
    !Number.isFinite(zoom)
  ) {
    return false;
  }

  if (zoom < MIN_ZOOM || zoom > MAX_ZOOM) {
    return false;
  }

  return true;
}

/**
 * F2.2: Lưu trạng thái Viewport của workflow vào localStorage.
 * Tự động giới hạn zoom trong khoảng [0.2, 0.9] và bỏ qua nếu tọa độ không hợp lệ.
 * Bắt lỗi ngoại lệ (QuotaExceededError) mà không ném ra ngoài (TC-T2-F2.2-5).
 */
export function saveWorkflowViewport(workflowId: string, viewport: ViewportState): void {
  if (!workflowId || typeof workflowId !== 'string' || workflowId.trim() === '') {
    return;
  }

  if (!viewport || typeof viewport !== 'object') {
    return;
  }

  const x = Number(viewport.x);
  const y = Number(viewport.y);
  const rawZoom = Number(viewport.zoom);

  if (!Number.isFinite(x) || !Number.isFinite(y) || !Number.isFinite(rawZoom)) {
    return;
  }

  const clampedZoom = clampZoom(rawZoom, MIN_ZOOM, MAX_ZOOM);
  const payload: ViewportState = {
    x,
    y,
    zoom: clampedZoom,
  };

  try {
    const storage = getSafeLocalStorage();
    if (!storage) return;
    storage.setItem(getViewportStorageKey(workflowId), JSON.stringify(payload));
  } catch {
    // Gracefully absorb QuotaExceededError or security policy errors
  }
}

/**
 * F2.2: Lấy trạng thái Viewport đã lưu của workflow từ localStorage.
 * Trả về null nếu chưa lưu, chuỗi JSON hỏng, hoặc giá trị zoom vượt ngoài [0.2, 0.9] (TC-T2-F2.2-1..3).
 */
export function getWorkflowViewport(workflowId: string): ViewportState | null {
  if (!workflowId || typeof workflowId !== 'string' || workflowId.trim() === '') {
    return null;
  }

  try {
    const storage = getSafeLocalStorage();
    if (!storage) return null;

    const raw = storage.getItem(getViewportStorageKey(workflowId));
    if (!raw) return null;

    const parsed = JSON.parse(raw);
    if (!isValidViewport(parsed)) {
      return null;
    }

    return {
      x: parsed.x,
      y: parsed.y,
      zoom: parsed.zoom,
    };
  } catch {
    return null;
  }
}

/**
 * Xóa trạng thái Viewport đã lưu của workflow.
 */
export function clearWorkflowViewport(workflowId: string): void {
  if (!workflowId || typeof workflowId !== 'string' || workflowId.trim() === '') {
    return;
  }

  try {
    const storage = getSafeLocalStorage();
    if (!storage) return;
    storage.removeItem(getViewportStorageKey(workflowId));
  } catch {
    // Graceful recovery
  }
}

// Aliases for unified developer ergonomics
export const saveViewport = saveWorkflowViewport;
export const loadViewport = getWorkflowViewport;
export const clearViewport = clearWorkflowViewport;
```

---

## 7. Unit Test Suite Blueprint for `src/editor/__tests__/viewportStorage.test.ts`

To ensure isolated test coverage beyond the E2E suites, a dedicated Vitest test suite should be placed at `deskmation/frontend/src/editor/__tests__/viewportStorage.test.ts`:

```typescript
import { describe, it, expect, beforeEach } from 'vitest';
import {
  saveWorkflowViewport,
  getWorkflowViewport,
  clearWorkflowViewport,
  saveViewport,
  loadViewport,
  clearViewport,
  getViewportStorageKey,
  clampZoom,
  isValidViewport,
  MIN_ZOOM,
  MAX_ZOOM,
  VIEWPORT_STORAGE_KEY_PREFIX,
} from '../viewportStorage';

class MockStorage implements Storage {
  private store = new Map<string, string>();
  get length() { return this.store.size; }
  clear() { this.store.clear(); }
  getItem(key: string) { return this.store.has(key) ? this.store.get(key)! : null; }
  key(index: number) { return Array.from(this.store.keys())[index] || null; }
  removeItem(key: string) { this.store.delete(key); }
  setItem(key: string, value: string) { this.store.set(key, value); }
}

describe('viewportStorage unit tests', () => {
  beforeEach(() => {
    const mock = new MockStorage();
    Object.defineProperty(globalThis, 'localStorage', {
      value: mock,
      writable: true,
      configurable: true,
    });
  });

  describe('Key Formatting & Constants', () => {
    it('generates storage key prefixed with deskmation_viewport_', () => {
      expect(getViewportStorageKey('wf_123')).toBe('deskmation_viewport_wf_123');
      expect(VIEWPORT_STORAGE_KEY_PREFIX).toBe('deskmation_viewport_');
    });

    it('exposes zoom bounds 0.2 and 0.9', () => {
      expect(MIN_ZOOM).toBe(0.2);
      expect(MAX_ZOOM).toBe(0.9);
    });
  });

  describe('clampZoom', () => {
    it('clamps values below MIN_ZOOM to 0.2', () => {
      expect(clampZoom(0.05)).toBe(0.2);
      expect(clampZoom(-10)).toBe(0.2);
    });

    it('clamps values above MAX_ZOOM to 0.9', () => {
      expect(clampZoom(1.5)).toBe(0.9);
      expect(clampZoom(999)).toBe(0.9);
    });

    it('preserves values within range [0.2, 0.9]', () => {
      expect(clampZoom(0.5)).toBe(0.5);
      expect(clampZoom(0.75)).toBe(0.75);
    });

    it('returns MAX_ZOOM for non-finite values', () => {
      expect(clampZoom(NaN)).toBe(0.9);
    });
  });

  describe('isValidViewport', () => {
    it('returns true for valid viewports within range', () => {
      expect(isValidViewport({ x: 0, y: 0, zoom: 0.5 })).toBe(true);
      expect(isValidViewport({ x: -100, y: 500, zoom: 0.2 })).toBe(true);
      expect(isValidViewport({ x: 250, y: 350, zoom: 0.9 })).toBe(true);
    });

    it('returns false for null, primitives, or incomplete objects', () => {
      expect(isValidViewport(null)).toBe(false);
      expect(isValidViewport(undefined)).toBe(false);
      expect(isValidViewport('string')).toBe(false);
      expect(isValidViewport({ x: 10, y: 20 })).toBe(false);
    });

    it('returns false for non-finite coordinates', () => {
      expect(isValidViewport({ x: NaN, y: 0, zoom: 0.5 })).toBe(false);
      expect(isValidViewport({ x: 0, y: Infinity, zoom: 0.5 })).toBe(false);
      expect(isValidViewport({ x: null, y: 'bad', zoom: 0.8 })).toBe(false);
    });

    it('returns false for zoom outside [0.2, 0.9]', () => {
      expect(isValidViewport({ x: 0, y: 0, zoom: 0.19 })).toBe(false);
      expect(isValidViewport({ x: 0, y: 0, zoom: 0.91 })).toBe(false);
      expect(isValidViewport({ x: 0, y: 0, zoom: 999 })).toBe(false);
    });
  });

  describe('saveWorkflowViewport & getWorkflowViewport CRUD', () => {
    it('saves and retrieves exact viewport', () => {
      saveWorkflowViewport('wf_test', { x: 100, y: 200, zoom: 0.7 });
      expect(getWorkflowViewport('wf_test')).toEqual({ x: 100, y: 200, zoom: 0.7 });
    });

    it('automatically clamps zoom on save if passed out-of-range value', () => {
      saveWorkflowViewport('wf_unclamped', { x: 50, y: 50, zoom: 2.0 });
      expect(getWorkflowViewport('wf_unclamped')).toEqual({ x: 50, y: 50, zoom: 0.9 });
    });

    it('clears viewport entry correctly', () => {
      saveWorkflowViewport('wf_del', { x: 10, y: 10, zoom: 0.5 });
      expect(getWorkflowViewport('wf_del')).not.toBeNull();
      clearWorkflowViewport('wf_del');
      expect(getWorkflowViewport('wf_del')).toBeNull();
    });

    it('supports alias functions saveViewport, loadViewport, clearViewport', () => {
      saveViewport('wf_alias', { x: 30, y: 40, zoom: 0.6 });
      expect(loadViewport('wf_alias')).toEqual({ x: 30, y: 40, zoom: 0.6 });
      clearViewport('wf_alias');
      expect(loadViewport('wf_alias')).toBeNull();
    });
  });

  describe('Edge Cases & Fault Tolerance', () => {
    it('returns null when id is empty string or whitespace', () => {
      expect(getWorkflowViewport('')).toBeNull();
      expect(getWorkflowViewport('   ')).toBeNull();
    });

    it('gracefully handles JSON parse failure without throwing', () => {
      localStorage.setItem('deskmation_viewport_bad_json', '{ broken json');
      expect(getWorkflowViewport('bad_json')).toBeNull();
    });

    it('gracefully handles setItem QuotaExceededError without throwing', () => {
      const faultyStorage = {
        setItem: () => { throw new Error('QuotaExceededError'); },
        getItem: () => null,
      };
      Object.defineProperty(globalThis, 'localStorage', {
        value: faultyStorage,
        writable: true,
      });
      expect(() => saveWorkflowViewport('wf_quota', { x: 0, y: 0, zoom: 0.8 })).not.toThrow();
    });
  });
});
```

---

## 8. Integration Points with Upstream Modules

### 8.1 Integration with `Canvas.tsx` (Milestone M2.2)
- In `Canvas.tsx` / `FlowCanvas`:
  - Attach `onMoveEnd` callback to `<ReactFlow>`:
    ```tsx
    const handleMoveEnd = useCallback((_event: any, viewport: Viewport) => {
      onViewportChange?.(viewport);
    }, [onViewportChange]);
    ```
  - When mounting or switching workflows, if a saved viewport is provided, invoke `setViewport(savedViewport)` from `useReactFlow()`.
  - If no saved viewport exists, call `fitView(DEFAULT_FIT_VIEW_OPTIONS)`.

### 8.2 Integration with `App.tsx` (Milestone M2.3)
- In `App.tsx`:
  - Maintain a reference to current active workflow ID (`workflow.id`).
  - When opening a workflow in `handleOpenWorkflow(wf)`:
    ```tsx
    const initialViewport = loadViewport(wf.id);
    // Pass initialViewport into Canvas or state
    ```
  - On Canvas viewport change event (`onViewportChange`):
    ```tsx
    const handleViewportChange = useCallback((viewport: Viewport) => {
      if (workflow?.id) {
        saveViewport(workflow.id, viewport);
      }
    }, [workflow?.id]);
    ```

---

## 9. Verification & Invalidation Matrix

| Test Suite | Test Identifier | Requirement Covered | Expected Pass Condition |
|---|---|---|---|
| Tier 1 E2E | `TC-T1-F2.2-1` | Save viewport `{x, y, zoom}` | `localStorage.getItem('deskmation_viewport_wf_test_1')` not null |
| Tier 1 E2E | `TC-T1-F2.2-2` | Retrieve exact saved viewport | `restored` equals `{ x: 250, y: 350, zoom: 0.65 }` |
| Tier 1 E2E | `TC-T1-F2.2-3` | Multi-workflow key independence | `wf_A` and `wf_B` isolated |
| Tier 1 E2E | `TC-T1-F2.2-4` | Subsequent save overwrites | Subsequent write updates in-place |
| Tier 1 E2E | `TC-T1-F2.2-5` | Unseen workflow returns null | `getWorkflowViewport('unseen') === null` |
| Tier 2 E2E | `TC-T2-F2.2-1` | Corrupted JSON recovery | Returns `null` without throwing |
| Tier 2 E2E | `TC-T2-F2.2-2` | NaN coordinates return null | Returns `null` |
| Tier 2 E2E | `TC-T2-F2.2-3` | Out-of-bounds zoom returns null | Stored `zoom: 999` returns `null` |
| Tier 2 E2E | `TC-T2-F2.2-4` | Special characters in workflow ID | `wf/special:123` round-trips cleanly |
| Tier 2 E2E | `TC-T2-F2.2-5` | QuotaExceededError safety | Caught gracefully without throwing |
| Tier 3 E2E | `TC-T3-PAIR-07` | Clamped initial fitView + persistence | Preserves clamped zoom 0.9 |
| Tier 3 E2E | `TC-T3-PAIR-08` | Persistence across JSON export | Viewport preserved during export |
| Tier 3 E2E | `TC-T3-PAIR-18` | Persistence across workflow imports | Different IDs don't clobber each other |
| Tier 4 E2E | `TC-T4-SCENARIO-05` | Multi-workflow switching session | Exact zoom & position across A, B, C |
