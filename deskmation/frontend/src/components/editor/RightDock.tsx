import { t } from "../../i18n";
import { Button } from '../ui/Button';
/**
 * deskmation/frontend/src/components/editor/RightDock.tsx
 *
 * Unified Right Dock Component (F1.1):
 * Hợp nhất quản lý Node Creator (catalog) và Node Details / PropertyPanel (details),
 * hoặc thu gọn (collapsed). Chỉ hiển thị một chế độ tại một thời điểm hoặc thu gọn;
 * giúp Canvas tự động co giãn 100% khi thu gọn.
 */

import React from 'react';
import { Node } from '@xyflow/react';
import { ChevronLeft, Plus } from 'lucide-react';
import {
  NodeDescriptor,
  WorkflowNode,
  NodeExecutionResult,
} from '../../types/workflow';
import { Sidebar } from '../Sidebar';
import { PropertyPanel } from '../PropertyPanel';

export type RightDockMode = 'catalog' | 'details' | 'collapsed';

export interface RightDockProps {
  /** Chế độ hiển thị hiện tại của Right Dock */
  mode: RightDockMode;
  /** Node đang được chọn trên Canvas (hỗ trợ React Flow Node hoặc domain WorkflowNode) */
  selectedNode: Node | WorkflowNode | null;
  /** Danh sách đặc tả các node từ backend */
  descriptors: NodeDescriptor[];
  /** Kết quả thực thi của node đang chọn (nếu có) */
  nodeResult?: NodeExecutionResult;
  /** Callback chuyển đổi chế độ của Dock */
  onModeChange: (mode: RightDockMode) => void;
  /** Callback thêm node vào Canvas */
  onAddNode: (type: string, position?: { x: number; y: number }) => void;
  /** Callback đóng chi tiết node (chuyển về catalog mode) */
  onCloseDetails: () => void;
  /** Callback cập nhật dữ liệu node */
  onUpdateNode?: (node: WorkflowNode) => void;
  /** Callback cập nhật dữ liệu theo nodeId */
  onUpdateNodeData?: (nodeId: string, data: any) => void;
}

/**
 * Trích xuất domain WorkflowNode an toàn từ React Flow Node hoặc WorkflowNode.
 */
export function extractWorkflowNode(
  node: Node | WorkflowNode | null
): WorkflowNode | null {
  if (!node) return null;
  if ('data' in node && (node as Node).data?.nodeData) {
    return (node as Node).data.nodeData as WorkflowNode;
  }
  return node as WorkflowNode;
}

export const RightDock: React.FC<RightDockProps> = ({
  mode,
  selectedNode,
  descriptors = [],
  nodeResult,
  onModeChange,
  onAddNode,
  onCloseDetails,
  onUpdateNode,
}) => {
  // TC-T2-F1.1-1: Bảo đảm giá trị state hợp lệ, fallback an toàn về 'catalog' nếu chuỗi không hợp lệ
  const safeMode: RightDockMode =
    mode === 'catalog' || mode === 'details' || mode === 'collapsed'
      ? mode
      : 'catalog';

  const workflowNode = extractWorkflowNode(selectedNode);

  // 1. Chế độ Thu gọn (Collapsed Mode)
  if (safeMode === 'collapsed') {
    return (
      <aside
        className="w-12 flex-shrink-0 h-full border-l border-slate-800 bg-slate-950/80 backdrop-blur-md flex flex-col items-center py-4 gap-3 z-20 select-none transition-all duration-300"
        aria-label={t("rightDock.rightDockCollapsed")}
      >
        <Button
          variant="ghost"
          size="icon"
          type="button"
          onClick={() => onModeChange('catalog')}
          title={t("rightDock.expandRightDock")}
          aria-label={t("rightDock.expandRightDock")}
        >
          <ChevronLeft className="w-5 h-5" />
        </Button>
        <Button
          variant="primary"
          size="icon"
          type="button"
          onClick={() => onModeChange('catalog')}
          title={t("rightDock.addNode")}
          aria-label={t("rightDock.addNode")}
        >
          <Plus className="w-5 h-5" />
        </Button>
      </aside>
    );
  }

  // 2. Chế độ Chi tiết Node (Details Mode)
  if (safeMode === 'details' && workflowNode) {
    const matchingDescriptor = descriptors.find((d) => d.type === workflowNode.type);
    return (
      <aside
        className="w-80 sm:w-96 flex-shrink-0 h-full border-l border-slate-800 bg-slate-900/95 shadow-2xl backdrop-blur-md flex flex-col z-20 select-none transition-all duration-300"
        aria-label={t("rightDock.rightDockNodeDetails")}
      >
        <PropertyPanel
          node={workflowNode}
          descriptor={matchingDescriptor}
          nodeResult={nodeResult}
          onClose={onCloseDetails}
          onUpdate={onUpdateNode || (() => {})}
        />
      </aside>
    );
  }

  // 3. Chế độ Danh mục Node (Catalog Mode - Mặc định)
  return (
    <aside
      className="w-80 flex-shrink-0 h-full border-l border-slate-800 bg-slate-950/80 backdrop-blur-md flex flex-col z-20 select-none transition-all duration-300"
      aria-label={t("rightDock.rightDockNodeCatalog")}
    >
      <Sidebar
        descriptors={descriptors}
        onAddNode={onAddNode}
        onClose={() => onModeChange('collapsed')}
      />
    </aside>
  );
};

export default RightDock;
