/**
 * deskmation/frontend/src/editor/nodePlacement.ts
 *
 * Tiện ích định vị node và sinh ID có tính tất định (Deterministic Spatial Placement).
 * Loại bỏ hoàn toàn Math.random(), chống chồng lấn tọa độ khi thêm node liên tiếp,
 * và sinh ID duy nhất không bị xung đột (collision-free).
 */

import { Node } from '@xyflow/react';
import { WorkflowNode } from '../types/workflow';
import {
	NODE_FOOTPRINT_WIDTH,
	NODE_NAME_HEIGHT,
	NODE_TOOLBAR_HEIGHT,
	NODE_SIZE,
	NODE_PORT_ROW_HEIGHT,
	getNodeOutputs,
	isNodeDescriptor,
} from './nodePorts';
import { isWorkflowNode } from './workflowImport';

export type PositionableNode = Node | WorkflowNode | { position?: { x: number; y: number } };

export const HORIZONTAL_OFFSET = 250;
export const VERTICAL_BRANCH_OFFSET = 144;
export const CASCADE_STEP = 40;
export const COLLISION_THRESHOLD = 20;
const DEFAULT_NODE_WIDTH = NODE_FOOTPRINT_WIDTH;
const DEFAULT_NODE_HEIGHT = NODE_SIZE + NODE_NAME_HEIGHT + NODE_TOOLBAR_HEIGHT;

function nodeSize(node: Node) {
	const width = node.measured?.width ?? node.width ?? DEFAULT_NODE_WIDTH;
	const height =
		node.measured?.height ??
		node.height ??
		(isWorkflowNode(node.data.nodeData)
			? Math.max(
					NODE_SIZE,
					getNodeOutputs(
						node.data.nodeData,
						isNodeDescriptor(node.data.descriptor) ? node.data.descriptor : undefined,
					).length * NODE_PORT_ROW_HEIGHT,
				) +
				NODE_NAME_HEIGHT +
				NODE_TOOLBAR_HEIGHT
			: DEFAULT_NODE_HEIGHT);
	return {
		width: width > 0 && width <= Number.MAX_SAFE_INTEGER ? width : DEFAULT_NODE_WIDTH,
		height: height > 0 && height <= Number.MAX_SAFE_INTEGER ? height : DEFAULT_NODE_HEIGHT,
	};
}

function overlappingNode(x: number, y: number, nodes: Node[], padding: number) {
	if (!Array.isArray(nodes)) return undefined;
	return nodes.find((node) => {
		if (!node?.position || !Number.isFinite(node.position.x) || !Number.isFinite(node.position.y))
			return false;
		const size = nodeSize(node);
		return (
			x < node.position.x + size.width + padding &&
			x + DEFAULT_NODE_WIDTH + padding > node.position.x &&
			y < node.position.y + size.height + padding &&
			y + DEFAULT_NODE_HEIGHT + padding > node.position.y
		);
	});
}

function usablePosition(x: number, y: number) {
	return (
		Number.isFinite(x) &&
		Number.isFinite(y) &&
		x + DEFAULT_NODE_WIDTH > x &&
		y + DEFAULT_NODE_HEIGHT > y
	);
}

/**
 * Check the proposed card against measured node bounds and the required gap.
 */
export function isPositionOccupied(
	x: number,
	y: number,
	nodes: Node[],
	threshold: number = COLLISION_THRESHOLD,
): boolean {
	return Boolean(overlappingNode(x, y, nodes, threshold));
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
		(existingNodes || []).map((n) => n?.id).filter((id): id is string => typeof id === 'string'),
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
	viewportCenter?: { x: number; y: number },
): { x: number; y: number } {
	const safeNodes = Array.isArray(existingNodes) ? existingNodes : [];
	let baseX = viewportCenter?.x ?? 300;
	let baseY = viewportCenter?.y ?? 200;
	if (!usablePosition(baseX, baseY)) {
		baseX = 300;
		baseY = 200;
	}
	let stepX = CASCADE_STEP;
	let stepY = CASCADE_STEP;
	if (
		selectedNode?.position &&
		usablePosition(selectedNode.position.x + HORIZONTAL_OFFSET, selectedNode.position.y)
	) {
		baseX = selectedNode.position.x + HORIZONTAL_OFFSET;
		baseY = selectedNode.position.y;
		stepX = 0;
		stepY = VERTICAL_BRANCH_OFFSET;
	}

	let step = 0;
	for (let attempt = 0; attempt <= safeNodes.length; attempt++) {
		const x = baseX + step * stepX;
		const y = baseY + step * stepY;
		if (!usablePosition(x, y)) return calculateClickPosition(safeNodes, null);
		const occupied = overlappingNode(x, y, safeNodes, COLLISION_THRESHOLD);
		if (!occupied) return { x, y };
		const size = nodeSize(occupied);
		const xSteps = stepX
			? (occupied.position.x + size.width + COLLISION_THRESHOLD - baseX) / stepX
			: Infinity;
		const ySteps = (occupied.position.y + size.height + COLLISION_THRESHOLD - baseY) / stepY;
		// Jump beyond the intersecting card instead of scanning its occupied grid cells.
		step = Math.max(step + 1, Math.ceil(Math.min(xSteps, ySteps)));
	}
	return calculateClickPosition(safeNodes, null);
}
