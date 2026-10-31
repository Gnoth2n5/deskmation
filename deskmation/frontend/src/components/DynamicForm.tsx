import React from 'react';
import { PropertyDefinition } from '../types/workflow';
import { FixedCollection, KeyValuePair } from './FixedCollection';

interface DynamicFormProps {
  properties: PropertyDefinition[];
  values: Record<string, any>;
  onChange: (key: string, value: any) => void;
}

export const DynamicForm: React.FC<DynamicFormProps> = ({
  properties,
  values,
  onChange,
}) => {
  // Hàm kiểm tra xem property có thỏa mãn điều kiện hiển thị (DisplayOptions) không
  const isVisible = (prop: PropertyDefinition): boolean => {
    if (!prop.displayOptions) return true;

    // 1. Kiểm tra show condition: nếu có thì field liên quan phải trùng với một trong các giá trị cho phép
    if (prop.displayOptions.show) {
      for (const [targetField, expectedValues] of Object.entries(prop.displayOptions.show)) {
        const currentVal = values[targetField];
        const match = expectedValues.some((v) => String(v) === String(currentVal));
        if (!match) return false;
      }
    }

    // 2. Kiểm tra hide condition: nếu trùng thì ẩn đi
    if (prop.displayOptions.hide) {
      for (const [targetField, forbiddenValues] of Object.entries(prop.displayOptions.hide)) {
        const currentVal = values[targetField];
        const match = forbiddenValues.some((v) => String(v) === String(currentVal));
        if (match) return false;
      }
    }

    return true;
  };

  if (!properties || properties.length === 0) {
    return (
      <div className="py-4 text-center text-slate-500 italic">
        Node này không có tham số cấu hình bổ sung.
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {properties.map((prop) => {
        if (!isVisible(prop)) return null;

        const val = values[prop.name] !== undefined ? values[prop.name] : (prop.default ?? '');

        return (
          <div key={prop.name} className="flex flex-col gap-1.5 transition-all">
            <div className="flex items-center justify-between">
              <label className="text-slate-300 font-medium text-xs flex items-center gap-1">
                <span>{prop.displayName || prop.name}</span>
                {prop.required && <span className="text-rose-400 font-bold">*</span>}
              </label>
            </div>

            {/* Render input dựa trên type của PropertyDefinition */}
            {prop.type === 'options' && (
              <select
                value={val}
                onChange={(e) => onChange(prop.name, e.target.value)}
                className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500 transition-colors"
              >
                {prop.options?.map((opt) => (
                  <option key={String(opt.value)} value={String(opt.value)}>
                    {opt.name}
                  </option>
                ))}
              </select>
            )}

            {prop.type === 'fixedCollection' && (
              <FixedCollection
                displayName={prop.displayName}
                placeholderName={prop.placeholder || 'Name'}
                placeholderValue="Value (hỗ trợ {{ $json }})"
                values={val as KeyValuePair[]}
                onChange={(newItems) => onChange(prop.name, newItems)}
              />
            )}

            {prop.type === 'textarea' && (
              <textarea
                rows={prop.name === 'jsCode' ? 10 : 4}
                value={val}
                placeholder={prop.placeholder}
                onChange={(e) => onChange(prop.name, e.target.value)}
                className={`w-full bg-slate-950 border border-slate-700/80 rounded-lg p-3 text-xs focus:outline-none focus:border-sky-500 font-mono transition-colors ${
                  prop.name === 'jsCode' ? 'text-emerald-400' : 'text-slate-100'
                }`}
              />
            )}

            {prop.type === 'boolean' && (
              <label className="flex items-center gap-2 cursor-pointer mt-1">
                <input
                  type="checkbox"
                  checked={Boolean(val)}
                  onChange={(e) => onChange(prop.name, e.target.checked)}
                  className="w-4 h-4 rounded bg-slate-950 border-slate-700 text-sky-500 focus:ring-0"
                />
                <span className="text-xs text-slate-300 select-none">{prop.description || 'Enable'}</span>
              </label>
            )}

            {(prop.type === 'string' || !prop.type) && (
              <input
                type="text"
                value={val}
                placeholder={prop.placeholder}
                onChange={(e) => onChange(prop.name, e.target.value)}
                className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500 transition-colors"
              />
            )}

            {prop.type === 'number' && (
              <input
                type="number"
                value={val}
                placeholder={prop.placeholder}
                onChange={(e) => onChange(prop.name, Number(e.target.value))}
                className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500 transition-colors"
              />
            )}

            {prop.description && prop.type !== 'boolean' && (
              <p className="text-[11px] text-slate-500">{prop.description}</p>
            )}
          </div>
        );
      })}
    </div>
  );
};
