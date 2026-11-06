import { Button } from './ui/Button';
import React from 'react';
import { Plus, Trash2 } from 'lucide-react';

export interface KeyValuePair {
  name: string;
  value: string;
}

interface FixedCollectionProps {
  displayName?: string;
  placeholderName?: string;
  placeholderValue?: string;
  values?: KeyValuePair[];
  onChange: (items: KeyValuePair[]) => void;
}

export const FixedCollection: React.FC<FixedCollectionProps> = ({
  placeholderName = 'Header Name',
  placeholderValue = 'Value (hỗ trợ {{ $json }})',
  values = [],
  onChange,
}) => {
  const items = Array.isArray(values) ? values : [];

  const handleAdd = () => {
    onChange([...items, { name: '', value: '' }]);
  };

  const handleRemove = (index: number) => {
    const next = [...items];
    next.splice(index, 1);
    onChange(next);
  };

  const handleUpdate = (index: number, field: 'name' | 'value', val: string) => {
    const next = [...items];
    next[index] = { ...next[index], [field]: val };
    onChange(next);
  };

  return (
    <div className="flex flex-col gap-2 p-2.5 rounded-lg bg-slate-950/60 border border-slate-800">
      <div className="flex flex-col gap-2">
        {items.map((item, index) => (
          <div key={index} className="flex items-center gap-1.5">
            <input
              type="text"
              value={item.name}
              placeholder={placeholderName}
              onChange={(e) => handleUpdate(index, 'name', e.target.value)}
              className="flex-1 bg-slate-900 border border-slate-700/80 rounded px-2.5 py-1.5 text-slate-100 text-[11px] focus:outline-none focus:border-sky-500 font-mono"
            />
            <input
              type="text"
              value={item.value}
              placeholder={placeholderValue}
              onChange={(e) => handleUpdate(index, 'value', e.target.value)}
              className="flex-1 bg-slate-900 border border-slate-700/80 rounded px-2.5 py-1.5 text-slate-100 text-[11px] focus:outline-none focus:border-sky-500 font-mono"
            />
            <Button
              variant="danger"
              size="icon"
              aria-label={`Delete row ${index + 1}`}
              type="button"
              onClick={() => handleRemove(index)}
              title="Xóa dòng"
            >
              <Trash2 className="w-3.5 h-3.5" />
            </Button>
          </div>
        ))}
      </div>

      <Button variant="secondary" size="sm" className="mt-0.5" type="button" onClick={handleAdd}>
        <Plus className="w-3.5 h-3.5" />
        <span>Thêm dòng mới (Key - Value)</span>
      </Button>
    </div>
  );
};
