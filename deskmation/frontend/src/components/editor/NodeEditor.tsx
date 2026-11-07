import React, { useEffect, useRef, useState } from 'react';
import { Pin, Play, Square, X } from 'lucide-react';
import type { Item, NodeDescriptor, NodeExecutionResult, WorkflowNode } from '../../types/workflow';
import { validateParameters } from '../../editor/formUtils';
import { PropertyPanel } from '../PropertyPanel';
import { Button } from '../ui/Button';
import { DataPane } from './DataPane';

interface NodeEditorProps {
 node: WorkflowNode;
 descriptor?: NodeDescriptor;
 result?: NodeExecutionResult;
 running: boolean;
 stale: boolean;
 pinned: boolean;
 onClose: () => void;
 onUpdate: (node: WorkflowNode) => void;
 onRun: (node: WorkflowNode, previous: boolean, listen?: boolean) => Promise<void>;
 onCancel: () => Promise<void>;
 onPin: (data?: Item[][]) => void;
}

export function NodeEditor({ node, descriptor, result, running, stale, pinned, onClose, onUpdate, onRun, onCancel, onPin }: NodeEditorProps) {
 const root = useRef<HTMLDivElement>(null);
 const [port, setPort] = useState(0);
 const [source, setSource] = useState(-1);
 const [error, setError] = useState('');
 const [left, setLeft] = useState(30);
 const [right, setRight] = useState(30);
 const [drag, setDrag] = useState<'left' | 'right' | null>(null);
 const [mobilePane, setMobilePane] = useState<'input' | 'output'>('output');
 const closeRef = useRef(onClose);
 closeRef.current = onClose;
 useEffect(() => {
  const prior = document.activeElement;
  const element = root.current;
  element?.querySelector<HTMLButtonElement>('button')?.focus();
  const keyboard = (event: KeyboardEvent) => {
   if (event.key === 'Escape') { event.preventDefault(); closeRef.current(); }
   if (event.key !== 'Tab') return;
   const controls = element?.querySelectorAll<HTMLElement>('button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex="0"]');
   if (!controls?.length) return;
   if (event.shiftKey && document.activeElement === controls[0]) { event.preventDefault(); controls[controls.length - 1].focus(); }
   else if (!event.shiftKey && document.activeElement === controls[controls.length - 1]) { event.preventDefault(); controls[0].focus(); }
  };
  element?.addEventListener('keydown', keyboard);
  return () => { element?.removeEventListener('keydown', keyboard); if (prior instanceof HTMLElement) prior.focus(); };
 }, []);
 useEffect(() => {
  if (!drag) return;
  const move = (event: PointerEvent) => {
   const bounds = root.current?.getBoundingClientRect();
   if (!bounds) return;
   const percent = Math.max(20, Math.min(40, (drag === 'left' ? event.clientX - bounds.left : bounds.right - event.clientX) / bounds.width * 100));
   if (drag === 'left') setLeft(percent); else setRight(percent);
  };
  const stop = () => setDrag(null);
  window.addEventListener('pointermove', move);
  window.addEventListener('pointerup', stop, { once: true });
  return () => { window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', stop); };
 }, [drag]);
 const execute = async (previous: boolean, listen = false) => {
  const hasCredential = descriptor?.supportedCredentials?.some((type) => node.credentials?.[type]);
  const credentialFields = new Set(['host', 'port', 'database', 'user', 'password', 'botToken', 'webhookUrl']);
  const properties = (descriptor?.properties ?? []).filter((property) => !hasCredential || !credentialFields.has(property.name));
  const errors = previous ? [] : validateParameters(properties, node.parameters);
  if (!node.name.trim()) errors.push('Node name is required');
  if (errors.length) { setError(errors.join('. ')); return; }
  setError('');
  try { await onRun(node, previous, listen); } catch (failure) { setError(failure instanceof Error ? failure.message : 'Node execution failed. Try again.'); }
 };
 const currentPort = Math.min(port, Math.max(0, (result?.data?.length ?? 1) - 1));
 const output = result?.data?.[currentPort];
 const input = source < 0 ? result?.inputData : result?.inputSources?.[source]?.data;
 const canPin = !!result?.data && !result.data.some((items) => items.some((item) => !!item.binary && Object.keys(item.binary).length > 0));
 const trigger = descriptor?.category === 'trigger' && node.type !== 'deskmation.manualTrigger' && node.type !== 'deskmation.scheduleTrigger';
 return <div className="node-editor-backdrop"><div ref={root} role="dialog" aria-modal="true" aria-label={`${node.name} node editor`} className={`node-editor mobile-${mobilePane}`}>
  <header className="node-editor-header"><strong>{node.name}</strong><div className="node-editor-actions">
   <Button size="sm" variant="secondary" disabled={running} onClick={() => void execute(true)}>Run previous nodes</Button>
   {running ? <Button size="sm" variant="danger" onClick={() => void onCancel()}><Square className="w-4 h-4" />Stop</Button> : <Button size="sm" onClick={() => void execute(false, trigger)}><Play className="w-4 h-4" />{trigger ? 'Listen for test event' : 'Execute step'}</Button>}
   <Button size="icon" variant="ghost" aria-label="Close node editor" onClick={onClose}><X className="w-4 h-4" /></Button>
  </div></header>
  {error && <p role="alert" className="editor-error">{error}</p>}
  {stale && <p className="editor-notice">This data belongs to an earlier configuration. Execute the node to refresh it.</p>}
  <nav className="mobile-data-tabs"><Button size="sm" variant="ghost" aria-pressed={mobilePane === 'input'} onClick={() => setMobilePane('input')}>Input</Button><Button size="sm" variant="ghost" aria-pressed={mobilePane === 'output'} onClick={() => setMobilePane('output')}>Output</Button></nav>
  <div className="node-editor-grid" style={{ gridTemplateColumns: `${left}% var(--editor-divider) minmax(0, 1fr) var(--editor-divider) ${right}%` }}>
   <div className="editor-input"><DataPane title="Input" items={input}>{!!result?.inputSources?.length && <select className="form-input" aria-label="Input source" value={source} onChange={(event) => setSource(Number(event.target.value))}><option value={-1}>All connected inputs</option>{result.inputSources.map((item, index) => <option value={index} key={`${item.nodeId}-${item.outputIndex}-${index}`}>{item.nodeId} · output {item.outputIndex}</option>)}</select>}</DataPane></div>
   <div className="editor-divider" role="separator" aria-orientation="vertical" aria-label="Resize input pane" tabIndex={0} onPointerDown={() => setDrag('left')} onKeyDown={(event) => { if (event.key.startsWith('Arrow')) setLeft(Math.max(20, Math.min(40, left + (event.key === 'ArrowRight' ? 1 : -1)))); }} />
   <PropertyPanel node={node} descriptor={descriptor} nodeResult={result} onClose={onClose} onUpdate={onUpdate} />
   <div className="editor-divider" role="separator" aria-orientation="vertical" aria-label="Resize output pane" tabIndex={0} onPointerDown={() => setDrag('right')} onKeyDown={(event) => { if (event.key.startsWith('Arrow')) setRight(Math.max(20, Math.min(40, right + (event.key === 'ArrowLeft' ? 1 : -1)))); }} />
   <div className="editor-output"><DataPane title="Output" items={output ?? (result ? [] : undefined)} emptyText={running ? 'Waiting for this execution to finish…' : result?.status === 'skipped' ? 'This node was skipped' : 'No output items. Execute the node to see data.'}>
    <div className="output-controls"><select className="form-input" aria-label="Output branch" value={currentPort} onChange={(event) => setPort(Number(event.target.value))}>{(result?.data?.length ? result.data : descriptor?.outputs ?? ['main']).map((_, index) => <option value={index} key={index}>{descriptor?.outputs?.[index] ?? `Output ${index}`} · {result?.data?.[index]?.length ?? 0} items</option>)}</select><Button size="sm" variant={pinned ? 'secondary' : 'ghost'} disabled={!pinned && !canPin} onClick={() => onPin(pinned ? undefined : result?.data)}><Pin className="w-4 h-4" />{pinned ? 'Unpin' : 'Pin JSON data'}</Button></div>
    {result && <p className="execution-detail">{result.status} · {(result.executionTime / 1000000).toFixed(1)} ms</p>}
    {result?.error && <p role="alert" className="editor-error">{result.error}</p>}
    {!!result?.logs?.length && <details className="execution-logs" open><summary>Console logs ({result.logs.length})</summary><pre>{result.logs.slice(-500).join('\n')}</pre></details>}
   </DataPane></div>
  </div>
 </div></div>;
}
