import { t } from "../i18n";
import { Button } from './ui/Button';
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
    label: t("sidebar.triggerNodes"),
    badgeText: 'Trigger',
    badgeStyle: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
  },
  action: {
    label: t("sidebar.actionNodes"),
    badgeText: 'Action',
    badgeStyle: 'bg-sky-500/10 text-sky-400 border-sky-500/20',
  },
  logic: {
    label: t("sidebar.logicNodes"),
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
    <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-indigo-500/10 text-indigo-400 border border-indigo-500/20">{t("generic.node")}</span>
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

  // Lọc descriptor an toàn theo name, type, và description (F1.2) mà không mutate source array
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
        label: t("sidebar.otherNodes"),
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
      targetEl.scrollIntoView({ block: 'nearest' });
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
    e.dataTransfer.setData('application/deskmation-node', desc.type);
    e.dataTransfer.setData('application/reactflow-node', desc.type);
    e.dataTransfer.setData('text/plain', desc.type);
    e.dataTransfer.effectAllowed = 'move';
  };

  return (
    <aside
      className={`w-full h-full bg-slate-950/80 backdrop-blur-md flex flex-col select-none border-slate-800 ${className}`}
      onKeyDown={handleKeyDown}
      tabIndex={0}
      aria-label={t("sidebar.nodeCreatorCatalog")}
    >
      {/* Header */}
      <div className="p-4 border-b border-slate-800/80 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <h2 className="text-xs font-bold uppercase tracking-wider text-slate-300">{t("sidebar.nodesCatalog")}</h2>
          <span className="text-[10px] font-mono px-1.5 py-0.5 rounded-full bg-slate-800 text-slate-400">
            {descriptors.length}{t("sidebar.available")}</span>
        </div>
        {onClose && (
          <Button
            variant="ghost"
            size="icon"
            type="button"
            onClick={onClose}
            aria-label={t("sidebar.closeCatalog")}
          >
            <X className="w-4 h-4" />
          </Button>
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
            placeholder={t("sidebar.searchNodesEGWebhookIf")}
            aria-label={t("sidebar.searchNodesCatalog")}
            className="w-full bg-slate-900 border border-slate-800 rounded-lg pl-9 pr-10 py-2 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500 focus:ring-1 focus:ring-sky-500 transition-colors"
          />
          {searchQuery && (
            <Button
              variant="ghost"
              size="icon"
              className="absolute right-1 top-1/2 -translate-y-1/2"
              type="button"
              onClick={() => setSearchQuery('')}
              aria-label={t("sidebar.clearSearchQuery")}
            >
              <X className="w-3.5 h-3.5" />
            </Button>
          )}
        </div>
      </div>

      {/* Catalog List / Content Area */}
      <div role="region" aria-label={t("sidebar.nodeCatalogList")} tabIndex={0} className="flex-1 min-h-0 overflow-y-auto custom-scrollbar p-3 space-y-4">
        {/* Loading State */}
        {descriptors.length === 0 ? (
          <div className="flex flex-col items-center justify-center p-8 text-center text-slate-500 gap-2">
            <Loader2 className="w-6 h-6 animate-spin text-sky-400" />
            <p className="text-xs">{t("sidebar.loadingNodeCatalog")}</p>
          </div>
        ) : filteredDescriptors.length === 0 ? (
          /* Empty State */
          <div className="flex flex-col items-center justify-center p-8 text-center gap-2 rounded-lg border border-dashed border-slate-800 bg-slate-900/30">
            <AlertCircle className="w-6 h-6 text-slate-500" />
            <p className="text-xs font-semibold text-slate-300">{t("sidebar.noNodesFound")}</p>
            <p className="text-[11px] text-slate-500 max-w-[200px]">{t("sidebar.noNodesMatchingLdquo")}{searchQuery}{t("sidebar.rdquoTryAnotherSearchTerm")}</p>
            <Button
              variant="secondary"
              size="sm"
              className="mt-2"
              type="button"
              onClick={() => setSearchQuery('')}
            >{t("sidebar.clearSearch")}</Button>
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
