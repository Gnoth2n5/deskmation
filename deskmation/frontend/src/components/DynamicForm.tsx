import React, { useId } from 'react';
import { Plus, Trash2 } from 'lucide-react';
import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import type { PropertyDefinition } from '../types/workflow';
import { collectionRows, getDefaultParameters, isPropertyVisible } from '../editor/formUtils';
import { FixedCollection } from './FixedCollection';
import { Button } from './ui/Button';

interface DynamicFormProps {
 properties: PropertyDefinition[];
 values: Record<string, unknown>;
 onChange: (key: string, value: unknown) => void;
}

function displayValue(value: unknown): string {
 if (value === null || value === undefined) return '';
 return typeof value === 'string' ? value : typeof value === 'object' ? JSON.stringify(value, null, 2) : String(value);
}

export function DynamicForm({ properties, values: saved, onChange }: DynamicFormProps) {
 const prefix = useId();
 const values = getDefaultParameters(properties, saved);
 if (!properties.length) return <p className="form-empty">This node has no additional parameters</p>;
 return <div className="dynamic-form">{properties.filter((property) => isPropertyVisible(property, values)).map((property) => {
  const value = values[property.name];
  const id = `${prefix}-${property.name}`;
  const rows = collectionRows(value);
  return <div className="form-field" key={property.name}>
   <label htmlFor={id}>{property.displayName}{property.required && <span aria-hidden="true"> *</span>}</label>
   {property.type === 'collection' ? <div className="form-collection" id={id}>
    {rows.map((row, index) => <div className="form-row" key={index}>
     <div className="form-row-heading"><span>Rule {index + 1}</span><Button variant="ghost" size="icon" aria-label={`Delete rule ${index + 1}`} onClick={() => onChange(property.name, rows.filter((_, current) => current !== index))}><Trash2 size={16} /></Button></div>
     <DynamicForm properties={property.properties ?? []} values={row} onChange={(key, next) => onChange(property.name, rows.map((item, current) => current === index ? { ...item, [key]: next } : item))} />
    </div>)}
    <Button variant="secondary" size="sm" onClick={() => onChange(property.name, [...rows, getDefaultParameters(property.properties ?? [])])}><Plus size={16} />Add rule</Button>
   </div> : property.type === 'fixedCollection' ? <FixedCollection values={Array.isArray(value) ? value.filter(isRecord).map((row) => ({ name: displayValue(row.name), value: displayValue(row.value) })) : []} placeholderName={property.placeholder} onChange={(next) => onChange(property.name, next)} />
   : property.type === 'boolean' ? <input id={id} type="checkbox" checked={value === true} onChange={(event) => onChange(property.name, event.target.checked)} />
   : property.type === 'options' ? <select id={id} className="form-input" value={displayValue(value)} onChange={(event) => onChange(property.name, property.options?.find((option) => String(option.value) === event.target.value)?.value ?? event.target.value)}>{property.options?.map((option) => <option key={String(option.value)} value={String(option.value)}>{option.name}</option>)}</select>
   : property.type === 'textarea' || property.type === 'json' ? <textarea id={id} className="form-input form-code" rows={property.name === 'jsCode' ? 12 : 4} value={displayValue(value)} placeholder={property.placeholder} required={property.required} spellCheck={false} onChange={(event) => onChange(property.name, event.target.value)} />
   : <input id={id} className="form-input" type={property.type === 'number' ? 'number' : property.type === 'password' ? 'password' : 'text'} value={displayValue(value)} placeholder={property.placeholder} required={property.required} min={property.min} max={property.max} step={property.type === 'number' ? 'any' : undefined} autoComplete={property.type === 'password' ? 'new-password' : 'off'} onChange={(event) => onChange(property.name, property.type === 'number' && event.target.value !== '' ? Number(event.target.value) : event.target.value)} />}
   {property.description && <p className="form-help">{property.description}</p>}
  </div>;
 })}</div>;
}
