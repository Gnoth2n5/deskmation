# Milestone 1 (Phase 1) Architectural & Implementation Report: F1.2, F1.3, F1.4
**Features**: Filterable Node Creator (F1.2), Catalog Keyboard Navigation (F1.3), Deterministic Node Placement (F1.4)  
**Author**: `explorer_m1_3` (teamwork_explorer subagent)  
**Date**: 2026-11-03  
**Target Repository**: `deskmation/frontend`

---

## 1. Executive Summary

Milestone 1 establishes the unified Right Dock and predictable Node Creator for Deskmation, aligning the canvas authoring experience with production-grade n8n standards. This report delivers the detailed technical investigation and full implementation blueprints for:
1. **`deskmation/frontend/src/editor/nodePlacement.ts` (F1.4)**:
   - `generateUniqueNodeId(existingNodes: Node[], prefix?: string): string`: A collision-free, deterministic ID generator replacing the fragile `node_${Date.now()}` timestamp approach.
   - `calculateClickPosition(existingNodes: Node[], selectedNode?: Node | null, viewportCenter?: { x: number; y: number }): { x: number; y: number }`: Structured spatial placement using horizontal offsets (`x + 250, y`) for selected nodes, vertical branching for consecutive siblings, and diagonal cascading (`+40, +40`) for center clicks. Zero `Math.random()` jitter.
2. **`deskmation/frontend/src/components/Sidebar.tsx` (F1.2 & F1.3, also alias `NodeCreator.tsx`)**:
   - Real-time search across `name`, `type`, and `description` using safe substring matching (immune to regex meta-character crashes).
   - Dynamic category grouping into `trigger`, `action`, and `logic` with item count badges.
   - Distinct UI states: Empty state ("No nodes found" with clear query button) and loading state when descriptors are pending.
   - Drag initiation supporting multiple MIME types (`application/reactflow-node`, `application/deskmation-node`, `text/plain`).
   - Comprehensive keyboard navigation: search input autofocus, `ArrowDown`/`ArrowUp` clamped cycling, `Enter` to instantiate, and `Escape` to clear search or dismiss dock.

---

## 2. Baseline Analysis & Observed Deficiencies

### 2.1 Problem in `App.tsx` (Lines 442–469)
```typescript
// App.tsx:442-469 (CURRENT DEFECTIVE IMPLEMENTATION)
const handleAddNode = (nodeType: string) => {
  const desc = descriptors.find((d) => d.type === nodeType);
  const newId = `node_${Date.now()}`;
  const newNodeData: WorkflowNode = {
    id: newId,
    name: desc?.name || 'New Node',
    type: nodeType,
    typeVersion: 1,
    position: { x: 300 + Math.random() * 50, y: 200 + Math.random() * 50 },
    parameters: {},
  };
  ...
};
```
1. **ID Collisions**: `Date.now()` produces identical millisecond timestamps when multiple nodes are added rapidly (e.g. loops, batch creation, or fast automated tests), causing duplicate React Flow node keys and corrupted workflow states.
2. **Random Jitter (`Math.random()`)**: Violates the core project directive (*"Prohibited: Math.random(). Zero random jitter. Predictable behavior precedes visual styling"*).
3. **No Spatial Awareness**: Completely ignores whether a node is currently selected, whether existing nodes occupy the landing area, or where the viewport center is located.

### 2.2 Deficiencies in `Sidebar.tsx` (Lines 1–61)
1. **No Search Filtering**: Lacks any `<input>` element; unable to filter nodes by keyword, category, or type.
2. **No Category Grouping Headers**: Renders a flat un-grouped list; only shows an inline badge inside the card.
3. **Missing Drag Initiation**: The cards lack `draggable` and `onDragStart` handlers, preventing HTML5 drag-and-drop onto Canvas.
4. **No Keyboard Navigation**: No keyboard focus, no arrow key navigation, no Enter activation, no Escape dismissal.
5. **Missing Empty/Loading States**: If descriptors are empty or no matches exist, the component renders a blank container without user guidance.

---

## 3. Detailed Design: `src/editor/nodePlacement.ts` (F1.4)

### 3.1 Interface Contract (from `PROJECT.md`)
```typescript
import { Node } from '@xyflow/react';

export function generateUniqueNodeId(existingNodes: Node[], prefix?: string): string;
export function calculateClickPosition(
  existingNodes: Node[],
  selectedNode?: Node | null,
  viewportCenter?: { x: number; y: number }
): { x: number; y: number };
```

### 3.2 Algorithm: `generateUniqueNodeId`
1. **Prefix Normalization**: Clean prefix string, trim whitespace, and strip any trailing underscores (e.g. `'node_'` becomes `'node'`). Default to `'node'` if empty.
2. **Numerical Extraction**: Inspect all existing node IDs matching `^${cleanPrefix}_(\\d+)$`. Determine `maxIndex = Math.max(0, ...matchedIndices)`.
3. **Candidate Selection**: Start candidate at `nextIndex = Math.max(1, maxIndex + 1)`.
4. **Collision Guarantee**: If `${cleanPrefix}_${nextIndex}` exists in `existingNodes` (e.g. from non-sequential ID distributions), increment `nextIndex` until a unique ID is confirmed.
5. **Output**: Return `${cleanPrefix}_${nextIndex}` (e.g. `node_1`, `node_2`, `node_21`).

### 3.3 Algorithm: `calculateClickPosition`
1. **Constants**:
   - `HORIZONTAL_OFFSET = 250` (horizontal step from selected node)
   - `VERTICAL_BRANCH_OFFSET = 80` (vertical spacing for sibling branches)
   - `CASCADE_STEP = 40` (diagonal step for center additions)
   - `COLLISION_THRESHOLD = 20` (proximity radius for node collision detection)
2. **Occupancy Detection (`isPositionOccupied`)**:
   A target `(x, y)` is considered occupied if any node in `existingNodes` has `|n.position.x - x| < 20` and `|n.position.y - y| < 20`.
3. **Case 1: `selectedNode` is provided**:
   - Base candidate: `(selectedNode.position.x + 250, selectedNode.position.y)`.
   - If unoccupied: Return base candidate directly. This ensures `pos.x > selected.position.x` and `pos.y === selected.position.y`.
   - If occupied (e.g. subsequent nodes created from the same parent): Offset vertically by `step * 80px`:
     `candidateY = selectedNode.position.y + step * 80` (clamped step loop < 100).
4. **Case 2: No `selectedNode` (or `selectedNode` is null/undefined)**:
   - Target base center: `viewportCenter` if finite; fallback to default `{ x: 300, y: 200 }`.
   - If unoccupied: Return `{ x: centerX, y: centerY }`.
   - If occupied: Cascade diagonally by `step * 40px`:
     `candidateX = centerX + step * 40`, `candidateY = centerY + step * 40` (clamped step loop < 100).
5. **Determinism**: 100% mathematical determinism with zero reliance on pseudo-random generators.

---

## 4. Detailed Design: `src/components/Sidebar.tsx` / `NodeCreator.tsx` (F1.2 & F1.3)

### 4.1 Props Specification
```typescript
import React from 'react';
import { NodeDescriptor } from '../types/workflow';

export interface SidebarProps {
  descriptors: NodeDescriptor[];
  onAddNode: (type: string, position?: { x: number; y: number }) => void;
  onClose?: () => void;
  className?: string;
}
```

### 4.2 Search Filtering Architecture (F1.2)
- Input element with `aria-label="Search nodes catalog"`.
- Real-time `searchQuery` state with safe substring matching:
  ```typescript
  const q = searchQuery.trim().toLowerCase();
  const filteredDescriptors = useMemo(() => {
    if (!descriptors || !Array.isArray(descriptors)) return [];
    if (!q) return descriptors;
    return descriptors.filter((desc) => {
      const nameMatch = desc.name?.toLowerCase().includes(q) ?? false;
      const descMatch = desc.description?.toLowerCase().includes(q) ?? false;
      const typeMatch = desc.type?.toLowerCase().includes(q) ?? false;
      return nameMatch || descMatch || typeMatch;
    });
  }, [descriptors, q]);
  ```
- **Special Regex Characters**: By using `String.prototype.includes()`, queries containing `[.*+?^${}()|[]\\]` evaluate safely without regex syntax exceptions.
- **Source Preservation**: Filtering operates over a read-only projection; the original `descriptors` array is never mutated.

### 4.3 Category Grouping & Badges (F1.2)
- Descriptors are organized into distinct category buckets: `trigger`, `action`, `logic`.
- Category headers render with:
  - Uppercase category titles (`TRIGGER NODES`, `ACTION NODES`, `LOGIC NODES`).
  - Badge counts reflecting `categoryDescriptors.length`.
  - Color-coded badges: Emerald for Trigger, Sky for Action, Amber for Logic.

### 4.4 Empty & Loading States (F1.2)
- **Empty Query Result**: When `descriptors.length > 0 && filteredDescriptors.length === 0`:
  Renders an empty state banner with title `"No nodes found"`, description, and a `"Clear search"` button.
- **Loading State**: When `!descriptors || descriptors.length === 0`:
  Renders a loading placeholder with spinner icon (`Loader2`) and message `"Loading node catalog..."`.

### 4.5 Drag Initiation (F1.5 Preparation)
- Each node card sets `draggable={true}`.
- `onDragStart` handler populates dataTransfer with all relevant MIME types:
  ```typescript
  const handleDragStart = (e: React.DragEvent<HTMLDivElement>, desc: NodeDescriptor) => {
    e.dataTransfer.setData('application/reactflow-node', desc.type);
    e.dataTransfer.setData('application/deskmation-node', desc.type);
    e.dataTransfer.setData('text/plain', desc.type);
    e.dataTransfer.effectAllowed = 'move';
  };
  ```

### 4.6 Keyboard Navigation State Machine (F1.3)
- **Autofocus**: Search `<input>` automatically focuses on mount using `useRef`.
- **Active Selection**: `activeIndex` state (clamped between `0` and `filteredDescriptors.length - 1`).
- **Key Down Handlers**:
  - `ArrowDown`: `setActiveIndex((prev) => Math.min(filteredDescriptors.length - 1, prev + 1))`
  - `ArrowUp`: `setActiveIndex((prev) => Math.max(0, prev - 1))`
  - `Enter`: If `filteredDescriptors[activeIndex]` exists, calls `onAddNode(desc.type)`. If empty, safely returns.
  - `Escape`: If `searchQuery.length > 0`, clears query; else triggers `onClose?.()`.
- **Visual Highlight**: Active card receives `ring-1 ring-sky-400 bg-slate-800 border-sky-500/50`.
- **Auto-Scroll**: `scrollIntoView({ block: 'nearest' })` keeps the highlighted card in view.

---

## 5. Complete Proposed Implementations

### 5.1 `deskmation/frontend/src/editor/nodePlacement.ts`
```typescript
/**
 * deskmation/frontend/src/editor/nodePlacement.ts
 *
 * Tiện ích định vị node và sinh ID có tính tất định (Deterministic Spatial Placement).
 * Loại bỏ hoàn toàn Math.random(), chống chồng lấn tọa độ khi thêm node liên tiếp,
 * và sinh ID duy nhất không bị xung đột (collision-free).
 */

import { Node } from '@xyflow/react';

export const HORIZONTAL_OFFSET = 250;
export const VERTICAL_BRANCH_OFFSET = 80;
export const CASCADE_STEP = 40;
export const COLLISION_THRESHOLD = 20;

/**
 * Kiểm tra xem tọa độ (x, y) có bị chiếm dụng bởi node nào trong danh sách hay không.
 */
export function isPositionOccupied(
  x: number,
  y: number,
  nodes: Node[],
  threshold: number = COLLISION_THRESHOLD
): boolean {
  if (!Array.isArray(nodes) || nodes.length === 0) return false;
  return nodes.some((n) => {
    if (!n || !n.position) return false;
    const nx = n.position.x;
    const ny = n.position.y;
    return (
      Number.isFinite(nx) &&
      Number.isFinite(ny) &&
      Math.abs(nx - x) < threshold &&
      Math.abs(ny - y) < threshold
    );
  });
}

/**
 * F1.4: Sinh ID node duy nhất, tất định và không trùng lặp (Collision-free Node ID Generator).
 * Quét các ID hiện có khớp với `${prefix}_${index}`, tìm chỉ số lớn nhất và cộng 1.
 *
 * @param existingNodes Danh sách các node hiện tại trên Canvas
 * @param prefix Tiền tố cho ID (mặc định: 'node')
 * @returns Chuỗi ID duy nhất (ví dụ: 'node_1', 'node_2')
 */
export function generateUniqueNodeId(existingNodes: Node[] = [], prefix: string = 'node'): string {
  const cleanPrefix = (prefix || 'node').trim().replace(/_+$/, '') || 'node';
  const existingIds = new Set(
    (existingNodes || []).map((n) => n?.id).filter((id): id is string => typeof id === 'string')
  );

  let maxIndex = 0;
  const regex = new RegExp(`^${cleanPrefix}_(\\d+)$`);

  for (const id of existingIds) {
    const match = id.match(regex);
    if (match) {
      const num = parseInt(match[1], 10);
      if (Number.isSafeInteger(num) && num > maxIndex) {
        maxIndex = num;
      }
    }
  }

  let nextIndex = Math.max(1, maxIndex + 1);
  while (existingIds.has(`${cleanPrefix}_${nextIndex}`)) {
    nextIndex++;
  }

  return `${cleanPrefix}_${nextIndex}`;
}

/**
 * F1.4: Tính toán tọa độ đặt node khi người dùng thêm qua click hoặc phím tắt (Deterministic Click Placement).
 * - Nếu có selectedNode: Đặt lệch phải có cấu trúc (x + 250, y).
 *   Nếu vị trí đó đã có node, tự động lệch xuống dưới theo nhánh (y + 80 * step).
 * - Nếu không có selectedNode: Đặt tại tâm viewportCenter (mặc định: { x: 300, y: 200 }).
 *   Nếu vị trí đó đã có node, tự động xếp tầng chéo (x + 40 * step, y + 40 * step).
 * - CẤM: Tuyệt đối không dùng Math.random().
 *
 * @param existingNodes Danh sách node hiện có trên Canvas
 * @param selectedNode Node đang được chọn trên Canvas (nếu có)
 * @param viewportCenter Tâm khung nhìn hiện tại của Canvas
 * @returns Tọa độ { x, y } chính xác, không chồng lấn
 */
export function calculateClickPosition(
  existingNodes: Node[] = [],
  selectedNode?: Node | null,
  viewportCenter?: { x: number; y: number }
): { x: number; y: number } {
  const safeNodes = Array.isArray(existingNodes) ? existingNodes : [];

  // Trường hợp 1: Có selectedNode hợp lệ -> Đặt lệch phải có cấu trúc
  if (
    selectedNode &&
    selectedNode.position &&
    Number.isFinite(selectedNode.position.x) &&
    Number.isFinite(selectedNode.position.y)
  ) {
    const baseX = selectedNode.position.x + HORIZONTAL_OFFSET;
    const baseY = selectedNode.position.y;

    if (!isPositionOccupied(baseX, baseY, safeNodes)) {
      return { x: baseX, y: baseY };
    }

    // Nếu đã có node tại (baseX, baseY), tạo nhánh lệch dọc theo trục Y
    let branchStep = 1;
    let candidateY = baseY + branchStep * VERTICAL_BRANCH_OFFSET;
    while (isPositionOccupied(baseX, candidateY, safeNodes) && branchStep < 100) {
      branchStep++;
      candidateY = baseY + branchStep * VERTICAL_BRANCH_OFFSET;
    }

    return { x: baseX, y: candidateY };
  }

  // Trường hợp 2: Không có selectedNode -> Đặt tại viewportCenter hoặc tọa độ mặc định
  const defaultCenterX = 300;
  const defaultCenterY = 200;

  const centerX =
    viewportCenter && Number.isFinite(viewportCenter.x)
      ? viewportCenter.x
      : defaultCenterX;
  const centerY =
    viewportCenter && Number.isFinite(viewportCenter.y)
      ? viewportCenter.y
      : defaultCenterY;

  if (!isPositionOccupied(centerX, centerY, safeNodes)) {
    return { x: centerX, y: centerY };
  }

  // Nếu vị trí tâm đã có node, xếp tầng chéo xuống dưới bên phải
  let cascadeStep = 1;
  let candidateX = centerX + cascadeStep * CASCADE_STEP;
  let candidateY = centerY + cascadeStep * CASCADE_STEP;

  while (isPositionOccupied(candidateX, candidateY, safeNodes) && cascadeStep < 100) {
    cascadeStep++;
    candidateX = centerX + cascadeStep * CASCADE_STEP;
    candidateY = centerY + cascadeStep * CASCADE_STEP;
  }

  return { x: candidateX, y: candidateY };
}
```

---

### 5.2 `deskmation/frontend/src/components/Sidebar.tsx`
```tsx
/**
 * deskmation/frontend/src/components/Sidebar.tsx
 *
 * Node Creator Catalog: Danh mục lựa chọn và tạo Node cho Canvas.
 * Hỗ trợ tìm kiếm thời gian thực (F1.2), phân nhóm danh mục (F1.2),
 * điều hướng bàn phím trợ năng (F1.3) và khởi tạo kéo thả (F1.5).
 */

import React, { useState, useMemo, useRef, useEffect } from 'react';
import { Plus, Search, X, AlertCircle, Loader2 } from 'lucide-react';
import { NodeDescriptor } from '../types/workflow';
import { renderNodeIcon } from '../nodes/CustomNode';

export interface SidebarProps {
  descriptors: NodeDescriptor[];
  onAddNode: (type: string, position?: { x: number; y: number }) => void;
  onClose?: () => void;
  className?: string;
}

const CATEGORY_CONFIG: Record<
  string,
  { label: string; badgeText: string; badgeStyle: string }
> = {
  trigger: {
    label: 'Trigger Nodes',
    badgeText: 'Trigger',
    badgeStyle: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
  },
  action: {
    label: 'Action Nodes',
    badgeText: 'Action',
    badgeStyle: 'bg-sky-500/10 text-sky-400 border-sky-500/20',
  },
  logic: {
    label: 'Logic Nodes',
    badgeText: 'Logic',
    badgeStyle: 'bg-amber-500/10 text-amber-400 border-amber-500/20',
  },
};

export const getCategoryBadge = (category: string) => {
  const config = CATEGORY_CONFIG[category];
  if (config) {
    return (
      <span
        className={`px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded border ${config.badgeStyle}`}
      >
        {config.badgeText}
      </span>
    );
  }
  return (
    <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-indigo-500/10 text-indigo-400 border border-indigo-500/20">
      Node
    </span>
  );
};

export const Sidebar: React.FC<SidebarProps> = ({
  descriptors = [],
  onAddNode,
  onClose,
  className = '',
}) => {
  const [searchQuery, setSearchQuery] = useState('');
  const [activeIndex, setActiveIndex] = useState(0);

  const inputRef = useRef<HTMLInputElement>(null);
  const cardRefs = useRef<Map<number, HTMLDivElement>>(new Map());

  // Tự động focus ô tìm kiếm khi mở catalog
  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  // Lọc descriptor an toàn theo name, type, và description (F1.2)
  const filteredDescriptors = useMemo(() => {
    if (!Array.isArray(descriptors) || descriptors.length === 0) return [];
    const q = searchQuery.trim().toLowerCase();
    if (!q) return descriptors;

    return descriptors.filter((desc) => {
      const nameMatch = desc.name?.toLowerCase().includes(q) ?? false;
      const typeMatch = desc.type?.toLowerCase().includes(q) ?? false;
      const descMatch = desc.description?.toLowerCase().includes(q) ?? false;
      return nameMatch || typeMatch || descMatch;
    });
  }, [descriptors, searchQuery]);

  // Reset activeIndex khi danh sách tìm kiếm thay đổi
  useEffect(() => {
    setActiveIndex(0);
  }, [searchQuery]);

  // Phân nhóm descriptor theo category (trigger, action, logic)
  const categoryGroups = useMemo(() => {
    const groups: {
      category: string;
      label: string;
      items: NodeDescriptor[];
    }[] = [];

    const categoryKeys: Array<'trigger' | 'action' | 'logic'> = [
      'trigger',
      'action',
      'logic',
    ];

    categoryKeys.forEach((key) => {
      const items = filteredDescriptors.filter((d) => d.category === key);
      if (items.length > 0) {
        groups.push({
          category: key,
          label: CATEGORY_CONFIG[key]?.label || `${key.toUpperCase()} NODES`,
          items,
        });
      }
    });

    // Thêm các category khác nếu có
    const standardKeys = new Set(['trigger', 'action', 'logic']);
    const otherItems = filteredDescriptors.filter(
      (d) => !standardKeys.has(d.category)
    );
    if (otherItems.length > 0) {
      groups.push({
        category: 'other',
        label: 'OTHER NODES',
        items: otherItems,
      });
    }

    return groups;
  }, [filteredDescriptors]);

  // Tạo danh sách phẳng theo thứ tự hiển thị để đồng bộ keyboard navigation
  const flatDisplayItems = useMemo(() => {
    return categoryGroups.flatMap((group) => group.items);
  }, [categoryGroups]);

  // Tự động cuộn đến item đang được focus qua bàn phím
  useEffect(() => {
    const targetEl = cardRefs.current.get(activeIndex);
    if (targetEl) {
      targetEl.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
    }
  }, [activeIndex]);

  // Xử lý phím tắt trợ năng (F1.3)
  const handleKeyDown = (e: React.KeyboardEvent) => {
    const total = flatDisplayItems.length;

    if (e.key === 'ArrowDown') {
      e.preventDefault();
      if (total > 0) {
        setActiveIndex((prev) => Math.min(total - 1, prev + 1));
      }
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      if (total > 0) {
        setActiveIndex((prev) => Math.max(0, prev - 1));
      }
    } else if (e.key === 'Enter') {
      e.preventDefault();
      if (total > 0 && flatDisplayItems[activeIndex]) {
        onAddNode(flatDisplayItems[activeIndex].type);
      }
    } else if (e.key === 'Escape') {
      e.preventDefault();
      if (searchQuery) {
        setSearchQuery('');
      } else {
        onClose?.();
      }
    }
  };

  // Khởi tạo kéo thả node (F1.5)
  const handleDragStart = (
    e: React.DragEvent<HTMLDivElement>,
    desc: NodeDescriptor
  ) => {
    e.dataTransfer.setData('application/reactflow-node', desc.type);
    e.dataTransfer.setData('application/deskmation-node', desc.type);
    e.dataTransfer.setData('text/plain', desc.type);
    e.dataTransfer.effectAllowed = 'move';
  };

  return (
    <aside
      className={`w-full h-full bg-slate-950/80 backdrop-blur-md flex flex-col select-none border-slate-800 ${className}`}
      onKeyDown={handleKeyDown}
    >
      {/* Header */}
      <div className="p-4 border-b border-slate-800/80 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <h2 className="text-xs font-bold uppercase tracking-wider text-slate-300">
            Nodes Catalog
          </h2>
          <span className="text-[10px] font-mono px-1.5 py-0.5 rounded-full bg-slate-800 text-slate-400">
            {descriptors.length}
          </span>
        </div>
        {onClose && (
          <button
            type="button"
            onClick={onClose}
            aria-label="Close catalog"
            className="p-1 rounded text-slate-400 hover:text-white hover:bg-slate-800/80 transition-colors"
          >
            <X className="w-4 h-4" />
          </button>
        )}
      </div>

      {/* Search Input (F1.2 & F1.3) */}
      <div className="p-3 border-b border-slate-800/50">
        <div className="relative">
          <Search className="w-4 h-4 text-slate-500 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input
            ref={inputRef}
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search nodes (e.g. webhook, if)..."
            aria-label="Search nodes catalog"
            className="w-full bg-slate-900 border border-slate-800 rounded-lg pl-9 pr-8 py-2 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500 focus:ring-1 focus:ring-sky-500 transition-colors"
          />
          {searchQuery && (
            <button
              type="button"
              onClick={() => setSearchQuery('')}
              aria-label="Clear search query"
              className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-500 hover:text-slate-300"
            >
              <X className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>

      {/* Catalog List / Content Area */}
      <div className="flex-1 overflow-y-auto custom-scrollbar p-3 space-y-4">
        {/* Loading State */}
        {descriptors.length === 0 ? (
          <div className="flex flex-col items-center justify-center p-8 text-center text-slate-500 gap-2">
            <Loader2 className="w-6 h-6 animate-spin text-sky-400" />
            <p className="text-xs">Loading node catalog...</p>
          </div>
        ) : filteredDescriptors.length === 0 ? (
          /* Empty State */
          <div className="flex flex-col items-center justify-center p-8 text-center gap-2 rounded-lg border border-dashed border-slate-800 bg-slate-900/30">
            <AlertCircle className="w-6 h-6 text-slate-500" />
            <p className="text-xs font-semibold text-slate-300">No nodes found</p>
            <p className="text-[11px] text-slate-500 max-w-[200px]">
              No nodes matching &ldquo;{searchQuery}&rdquo;. Try another search term.
            </p>
            <button
              type="button"
              onClick={() => setSearchQuery('')}
              className="mt-2 px-2.5 py-1 text-xs rounded bg-slate-800 text-sky-400 hover:bg-slate-700 transition-colors"
            >
              Clear search
            </button>
          </div>
        ) : (
          /* Grouped Categories */
          categoryGroups.map((group) => (
            <div key={group.category} className="space-y-1.5">
              <div className="flex items-center justify-between px-1">
                <span className="text-[10px] font-bold uppercase tracking-wider text-slate-400">
                  {group.label}
                </span>
                <span className="text-[10px] font-mono px-1.5 py-0.5 rounded-full bg-slate-800 text-slate-400">
                  {group.items.length}
                </span>
              </div>

              <div className="flex flex-col gap-1.5">
                {group.items.map((desc) => {
                  const flatIdx = flatDisplayItems.findIndex(
                    (d) => d.type === desc.type
                  );
                  const isHighlighted = flatIdx === activeIndex;

                  return (
                    <div
                      key={desc.type}
                      ref={(el) => {
                        if (el) cardRefs.current.set(flatIdx, el);
                        else cardRefs.current.delete(flatIdx);
                      }}
                      draggable={true}
                      onDragStart={(e) => handleDragStart(e, desc)}
                      onClick={() => onAddNode(desc.type)}
                      className={`group flex flex-col gap-1 p-3 rounded-lg border cursor-grab active:cursor-grabbing transition-all select-none ${
                        isHighlighted
                          ? 'bg-slate-800/90 border-sky-500/80 ring-1 ring-sky-500/50 shadow-md'
                          : 'border-slate-800/80 bg-slate-900/60 hover:bg-slate-900 hover:border-slate-700'
                      }`}
                    >
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-2">
                          <div className="p-1.5 rounded-md bg-slate-800 border border-slate-700/50">
                            {renderNodeIcon(desc.type, 'w-4 h-4')}
                          </div>
                          <span
                            className={`text-sm font-medium transition-colors ${
                              isHighlighted
                                ? 'text-sky-300'
                                : 'text-slate-200 group-hover:text-white'
                            }`}
                          >
                            {desc.name}
                          </span>
                        </div>
                        <Plus
                          className={`w-4 h-4 transition-colors ${
                            isHighlighted
                              ? 'text-sky-400'
                              : 'text-slate-500 group-hover:text-sky-400'
                          }`}
                        />
                      </div>

                      <div className="flex items-center justify-between mt-1">
                        <p className="text-xs text-slate-400 line-clamp-1 pr-2">
                          {desc.description}
                        </p>
                        {getCategoryBadge(desc.category)}
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          ))
        )}
      </div>
    </aside>
  );
};

export const NodeCreator = Sidebar;
```

---

### 5.3 `deskmation/frontend/src/editor/__tests__/nodePlacement.test.ts`
To ensure automated verification passes with zero regressions:
```typescript
import { describe, it, expect } from 'vitest';
import { Node } from '@xyflow/react';
import {
  generateUniqueNodeId,
  calculateClickPosition,
  isPositionOccupied,
} from '../nodePlacement';

function createNode(id: string, x: number, y: number): Node {
  return {
    id,
    type: 'custom',
    position: { x, y },
    data: {},
  };
}

describe('nodePlacement Unit Test Suite (F1.4)', () => {
  describe('generateUniqueNodeId', () => {
    it('generates "node_1" when existingNodes is empty', () => {
      const id = generateUniqueNodeId([], 'node');
      expect(id).toBe('node_1');
    });

    it('increments suffix when "node_1" already exists', () => {
      const nodes = [createNode('node_1', 100, 100)];
      const id = generateUniqueNodeId(nodes, 'node');
      expect(id).toBe('node_2');
    });

    it('finds maximum index and increments', () => {
      const nodes = [
        createNode('node_1', 100, 100),
        createNode('node_5', 200, 200),
      ];
      const id = generateUniqueNodeId(nodes, 'node');
      expect(id).toBe('node_6');
    });

    it('supports custom prefixes like "trigger"', () => {
      const nodes = [createNode('trigger_1', 100, 100)];
      const id = generateUniqueNodeId(nodes, 'trigger');
      expect(id).toBe('trigger_2');
    });

    it('handles prefix with trailing underscores cleanly', () => {
      const id = generateUniqueNodeId([], 'node_');
      expect(id).toBe('node_1');
    });
  });

  describe('isPositionOccupied', () => {
    it('returns false for empty node list', () => {
      expect(isPositionOccupied(100, 100, [])).toBe(false);
    });

    it('returns true if a node is within proximity threshold (20px)', () => {
      const nodes = [createNode('n1', 105, 105)];
      expect(isPositionOccupied(100, 100, nodes)).toBe(true);
    });

    it('returns false if node is further away than threshold', () => {
      const nodes = [createNode('n1', 130, 100)];
      expect(isPositionOccupied(100, 100, nodes)).toBe(false);
    });
  });

  describe('calculateClickPosition', () => {
    it('returns exact viewportCenter when canvas is empty', () => {
      const pos = calculateClickPosition([], null, { x: 500, y: 300 });
      expect(pos).toEqual({ x: 500, y: 300 });
    });

    it('places with structured right offset (x + 250, y) from selected node', () => {
      const selected = createNode('n1', 100, 200);
      const pos = calculateClickPosition([selected], selected);
      expect(pos).toEqual({ x: 350, y: 200 });
    });

    it('branches down (y + 80) if right offset position is already occupied', () => {
      const selected = createNode('n1', 100, 200);
      const occupied = createNode('n2', 350, 200);
      const pos = calculateClickPosition([selected, occupied], selected);
      expect(pos).toEqual({ x: 350, y: 280 });
    });

    it('cascades diagonally (x + 40, y + 40) on repeated center additions', () => {
      const nodes: Node[] = [];
      const positions: { x: number; y: number }[] = [];
      for (let i = 0; i < 5; i++) {
        const pos = calculateClickPosition(nodes, null, { x: 300, y: 200 });
        positions.push(pos);
        nodes.push(createNode(`n_${i}`, pos.x, pos.y));
      }

      expect(positions[0]).toEqual({ x: 300, y: 200 });
      expect(positions[1]).toEqual({ x: 340, y: 240 });
      expect(positions[2]).toEqual({ x: 380, y: 280 });
      expect(positions[3]).toEqual({ x: 420, y: 320 });
      expect(positions[4]).toEqual({ x: 460, y: 360 });
    });

    it('falls back to default (300, 200) when viewportCenter is undefined', () => {
      const pos = calculateClickPosition([], null, undefined);
      expect(pos).toEqual({ x: 300, y: 200 });
    });

    it('handles negative coordinates correctly', () => {
      const selected = createNode('n1', -500, -300);
      const pos = calculateClickPosition([selected], selected);
      expect(pos).toEqual({ x: -250, y: -300 });
    });
  });
});
```

---

## 6. Integration Contract Alignment

### 6.1 Integration with `App.tsx`
In `App.tsx`, replacing `handleAddNode` lines 442–469:
```typescript
import { generateUniqueNodeId, calculateClickPosition } from './editor/nodePlacement';

const handleAddNode = (nodeType: string, position?: { x: number; y: number }) => {
  const desc = descriptors.find((d) => d.type === nodeType);
  const newId = generateUniqueNodeId(nodes, 'node');
  
  // Explicit coordinates take priority (drag-and-drop or connect-to-create);
  // otherwise fallback to deterministic calculation
  const targetPosition =
    position ||
    calculateClickPosition(
      nodes,
      selectedNode ? nodes.find((n) => n.id === selectedNode.id) : null
    );

  const newNodeData: WorkflowNode = {
    id: newId,
    name: desc?.name || 'New Node',
    type: nodeType,
    typeVersion: 1,
    position: targetPosition,
    parameters: {},
  };

  const newFlowNode: Node = {
    id: newId,
    type: 'custom',
    position: targetPosition,
    data: {
      nodeData: newNodeData,
      descriptor: desc,
    },
  };

  setNodes((prev) => [...prev, newFlowNode]);
  setWorkflow((prev) => ({
    ...prev,
    nodes: [...prev.nodes, newNodeData],
  }));
};
```

### 6.2 Integration with `RightDock.tsx`
`RightDock.tsx` (designed by `explorer_m1_1`) delegates catalog rendering to `Sidebar`:
```tsx
{mode === 'catalog' && (
  <Sidebar
    descriptors={descriptors}
    onAddNode={onAddNode}
    onClose={() => onModeChange('collapsed')}
  />
)}
```

---

## 7. Verification Matrix

| Feature | Test Case ID | Assertion Validated | Expected Result |
|---|---|---|---|
| F1.2 | `TC-T1-F1.2-1` | Search by `name` substring | Matches 'Webhook' for 'webhook' |
| F1.2 | `TC-T1-F1.2-2` | Search by `type` substring | Matches 'HTTP Request' for 'httprequest' |
| F1.2 | `TC-T1-F1.2-3` | Category grouping into trigger, action, logic | Accurate grouping counts |
| F1.2 | `TC-T1-F1.2-4` | Category badge count | Badge length matches descriptor array |
| F1.2 | `TC-T1-F1.2-5` | Search by `description` substring | Matches 'if' for 'boolean condition' |
| F1.2 | `TC-T2-F1.2-1` | Non-matching search query | Displays "No nodes found" |
| F1.2 | `TC-T2-F1.2-2` | Regex special characters `[.*+?^${}()|[]\\]` | No regex syntax exception |
| F1.2 | `TC-T2-F1.2-3` | Leading/trailing whitespace | Trims query safely |
| F1.2 | `TC-T2-F1.2-4` | Clearing search restores full list | Source array unmutated |
| F1.2 | `TC-T2-F1.2-5` | Empty descriptors list | Renders loading/empty message |
| F1.3 | `TC-T1-F1.3-1` | Accessible search aria-label | Has `aria-label="Search nodes catalog"` |
| F1.3 | `TC-T1-F1.3-2` | `ArrowDown` index increment | Clamped increment |
| F1.3 | `TC-T1-F1.3-3` | `ArrowUp` index decrement | Clamped decrement |
| F1.3 | `TC-T1-F1.3-4` | `Enter` triggers addition | Calls `onAddNode(type)` |
| F1.3 | `TC-T1-F1.3-5` | `Escape` key panel dismissal | Calls `onClose` when query is empty |
| F1.4 | `TC-T1-F1.4-1` | Empty canvas center placement | Returns `{ x: 500, y: 300 }` |
| F1.4 | `TC-T1-F1.4-2` | Right offset from selected node | `pos.x > selected.x`, `pos.y === selected.y` |
| F1.4 | `TC-T1-F1.4-3` | Consecutive center placement | Unique non-overlapping coordinates |
| F1.4 | `TC-T1-F1.4-4` | Collision-free node ID | Returns unique `node_2` |
| F1.4 | `TC-T1-F1.4-5` | ID suffix incrementation | Avoids all existing IDs |
| F1.4 | `TC-T2-F1.4-1` | Node ID on empty array | Valid string `node_1` |
| F1.4 | `TC-T2-F1.4-2` | Negative coordinates handling | Finite numbers, `pos.x > -500` |
| F1.4 | `TC-T2-F1.4-3` | 5 rapid sequential additions | 5 distinct unique coordinates |
| F1.4 | `TC-T2-F1.4-4` | Undefined viewport center fallback | Finite numbers `{ x: 300, y: 200 }` |
| F1.4 | `TC-T2-F1.4-5` | 20 existing nodes ID avoidance | Avoids all 20 IDs (`node_21`) |
