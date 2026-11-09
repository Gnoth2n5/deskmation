/**
 * deskmation/frontend/src/editor/connectionUtils.ts
 *
 * Tiện ích chuẩn hóa Serialization và Deserialization kết nối giữa React Flow và Workflow Model.
 * Tuân thủ cấu trúc chuẩn n8n và bảo toàn toàn vẹn output index cho Switch (0-4), IF (0-1) và các node đa luồng.
 */

import { Edge } from '@xyflow/react';
import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import { Connections, ConnectionTarget, WorkflowNode } from '../types/workflow';

/**
 * Trả về màu stroke chuẩn cho edge dựa vào outputIndex.
 * - outputIndex === 1: màu đỏ (#f43f5e) - đại diện cho nhánh False của IF.
 * - outputIndex !== 1: màu xanh neon (#38bdf8) - mặc định cho True / Main / Switch ports.
 */
export function getEdgeStrokeColor(outputIndex: number, nodeType?: string): string {
  return outputIndex === 1 && nodeType === 'deskmation.if' ? '#f43f5e' : '#38bdf8';
}

/**
 * F0.1: Trích xuất chỉ số output port (outputIndex) từ sourceHandle.
 *
 * Định dạng chuẩn: `output-${index}` (ví dụ: "output-0", "output-1", "output-4").
 * Trả về default 0 nếu handle là null, undefined, rỗng hoặc không khớp định dạng.
 *
 * @param sourceHandle Chuỗi handle đầu ra từ React Flow edge (ví dụ "output-0", "output-4")
 * @returns Chỉ số integer >= 0 của output port
 */
export function getOutputIndex(sourceHandle?: string | null): number {
  if (!sourceHandle || typeof sourceHandle !== 'string') {
    return 0;
  }

  const match = sourceHandle.match(/^output-(\d+)$/);
  if (!match) {
    return 0;
  }

  const index = parseInt(match[1], 10);
  return Number.isSafeInteger(index) && index >= 0 ? index : 0;
}

/**
 * F0.2: Chuyển đổi danh sách React Flow Edges thành cấu trúc Connections chuẩn n8n.
 *
 * Cấu trúc n8n:
 * Connections = Record<sourceNodeId, Record<category, ConnectionTarget[][]>>
 * Trong đó category mặc định là "main".
 * Mảng ngoài là danh sách các output ports (theo outputIndex).
 * Mảng trong là danh sách các target nodes nối tới output port đó.
 *
 * Đảm bảo bảo toàn sparse array: Nếu chỉ có output 4 được nối, các vị trí 0, 1, 2, 3
 * sẽ là các mảng rỗng [] để giữ nguyên vị trí index trong Go engine và n8n schema.
 *
 * @param edges Danh sách edges từ React Flow canvas
 * @returns Đối tượng Connections hoàn chỉnh
 */
export function serializeConnections(edges: Edge[]): Connections {
  const connections: Connections = {};

  if (!Array.isArray(edges) || edges.length === 0) {
    return connections;
  }

  for (const edge of edges) {
    if (!edge.source || !edge.target) {
      continue;
    }

    const outputIndex = getOutputIndex(edge.sourceHandle);
    const sourceId = edge.source;

    const sourceType = typeof edge.data?.sourceConnectionType === 'string'
      ? edge.data.sourceConnectionType : 'main';
    const storedTarget = edge.data?.connectionTarget;
    const targetType = isRecord(storedTarget) && typeof storedTarget.type === 'string'
      ? storedTarget.type : 'main';
    const targetIndex = isRecord(storedTarget) && typeof storedTarget.index === 'number'
      ? storedTarget.index : 0;
    if (!Object.hasOwn(connections, sourceId)) {
      // Imported IDs can match inherited object keys.
      Object.defineProperty(connections, sourceId, { value: {}, enumerable: true });
    }
    const sourceMap = connections[sourceId];
    if (!Object.hasOwn(sourceMap, sourceType)) {
      Object.defineProperty(sourceMap, sourceType, { value: [], enumerable: true });
    }
    const sourceMain = sourceMap[sourceType];

    // Mở rộng mảng bằng các mảng rỗng [] cho các slot trung gian chưa kết nối
    while (sourceMain.length <= outputIndex) {
      sourceMain.push([]);
    }

    const targetList = sourceMain[outputIndex];

    // Phòng ngừa trùng lặp kết nối giữa cùng source port và target node
    const exists = targetList.some(
      (target: ConnectionTarget) =>
        target.node === edge.target &&
        target.type === targetType &&
        target.index === targetIndex
    );

    if (!exists) {
      targetList.push({
        ...(isRecord(storedTarget) ? storedTarget : {}),
        node: edge.target,
        type: targetType,
        index: targetIndex,
      });
    }
  }

  return connections;
}

/**
 * F0.3: Tái tạo danh sách React Flow Edges từ đối tượng Connections của Workflow.
 *
 * Duyệt qua từng source node, category ("main"), và từng outputIndex trong targetLists,
 * sinh ra các edge với `sourceHandle: "output-${outputIndex}"` và gán style màu sắc thích hợp.
 *
 * @param connections Đối tượng Connections từ Workflow nạp vào
 * @returns Mảng Edge[] sẵn sàng đưa vào React Flow state
 */
export function deserializeConnections(connections?: Connections | null, nodes: WorkflowNode[] = []): Edge[] {
  const edges: Edge[] = [];
  const edgeIds = new Set<string>();

  if (!connections || typeof connections !== 'object') {
    return edges;
  }

  for (const [sourceNode, outputMap] of Object.entries(connections)) {
    if (!outputMap || typeof outputMap !== 'object') {
      continue;
    }

    for (const [outputType, targetLists] of Object.entries(outputMap)) {
      if (!Array.isArray(targetLists)) {
        continue;
      }

      targetLists.forEach((targets, outputIndex) => {
        if (!Array.isArray(targets)) {
          return;
        }

        targets.forEach((target: ConnectionTarget) => {
          if (!target || !target.node) {
            return;
          }

          let edgeId = `e-${sourceNode}-${outputIndex}-${target.node}${outputType === 'main' && target.type === 'main' && target.index === 0 ? '' : `-${JSON.stringify([outputType, target.type, target.index])}`}`;
          let collision = 0;
          while (edgeIds.has(edgeId)) {
            edgeId = `e-${JSON.stringify([sourceNode, outputType, outputIndex, target.node, target.type, target.index, ++collision])}`;
          }
          edgeIds.add(edgeId);
          edges.push({
            id: edgeId,
            data: { sourceConnectionType: outputType, connectionTarget: target },
            source: sourceNode,
            sourceHandle: `output-${outputIndex}`,
            target: target.node,
            animated: false,
            style: {
              stroke: getEdgeStrokeColor(outputIndex, nodes.find((node) => node.id === sourceNode)?.type),
              strokeWidth: 2,
            },
          });
        });
      });
    }
  }

  return edges;
}
