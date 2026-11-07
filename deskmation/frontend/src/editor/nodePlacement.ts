/**
 * deskmation/frontend/src/editor/nodePlacement.ts
 *
 * Tiện ích định vị node và sinh ID có tính tất định (Deterministic Spatial Placement).
 * Loại bỏ hoàn toàn Math.random(), chống chồng lấn tọa độ khi thêm node liên tiếp,
 * và sinh ID duy nhất không bị xung đột (collision-free).
 */

import { Node } from '@xyflow/react';
import { WorkflowNode } from '../types/workflow';

export type PositionableNode = Node | WorkflowNode | { position?: { x: number; y: number } };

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

  let maxIndex = 0n;
  const idPrefix = `${cleanPrefix}_`;

  for (const id of existingIds) {
    if (!id.startsWith(idPrefix)) continue;
    const suffix = id.slice(idPrefix.length);
    if (/^\d+$/.test(suffix)) {
      const index = BigInt(suffix);
      if (index > maxIndex) maxIndex = index;
    }
  }

  return `${cleanPrefix}_${maxIndex + 1n}`;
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
  selectedNode?: PositionableNode | null,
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
    while (isPositionOccupied(baseX, candidateY, safeNodes) && branchStep <= safeNodes.length) {
      branchStep++;
      candidateY = baseY + branchStep * VERTICAL_BRANCH_OFFSET;
    }

    if (isPositionOccupied(baseX, candidateY, safeNodes)) {
      return calculateClickPosition(safeNodes, null, viewportCenter);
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

  while (isPositionOccupied(candidateX, candidateY, safeNodes) && cascadeStep <= safeNodes.length) {
    cascadeStep++;
    candidateX = centerX + cascadeStep * CASCADE_STEP;
    candidateY = centerY + cascadeStep * CASCADE_STEP;
  }

  // Fall back if large coordinates prevent a distinct floating-point step.
  if (isPositionOccupied(candidateX, candidateY, safeNodes)) {
    return calculateClickPosition(safeNodes, null);
  }
  return { x: candidateX, y: candidateY };
}
