import React, { useEffect, useState } from 'react';
import { Key, Plus, Save } from 'lucide-react';
import type { CredentialSummary, NodeDescriptor, NodeExecutionResult, WorkflowNode } from '../types/workflow';
import { getDefaultParameters } from '../editor/formUtils';
import { DynamicForm } from './DynamicForm';
import { CredentialsModal } from './CredentialsModal';
import { Button } from './ui/Button';

interface PropertyPanelProps {
 node: WorkflowNode | null;
 descriptor?: NodeDescriptor;
 nodeResult?: NodeExecutionResult;
 onClose: () => void;
 onUpdate: (node: WorkflowNode) => void;
}

function NodeConfiguration({ node, descriptor, onUpdate }: Omit<PropertyPanelProps, 'node'> & { node: WorkflowNode }) {
 const [tab, setTab] = useState<'parameters' | 'settings'>('parameters');
 const [credentials, setCredentials] = useState<CredentialSummary[]>([]);
 const [creatingCredential, setCreatingCredential] = useState(false);
 const [credentialError, setCredentialError] = useState('');
 const loadCredentials = async () => {
  try { setCredentials(await window.go?.main?.App?.ListCredentials() ?? []); }
  catch { setCredentialError('Credentials could not be loaded. Try again.'); }
 };
 useEffect(() => { void loadCredentials(); }, []);
 const parameters = getDefaultParameters(descriptor?.properties ?? [], node.parameters);
 const update = (patch: Partial<WorkflowNode>) => onUpdate({ ...node, ...patch });
 return <div className="node-configuration">
  <nav className="editor-tabs" aria-label="Node configuration tabs">
   <Button variant={tab === 'parameters' ? 'secondary' : 'ghost'} size="sm" aria-pressed={tab === 'parameters'} onClick={() => setTab('parameters')}>Parameters</Button>
   <Button variant={tab === 'settings' ? 'secondary' : 'ghost'} size="sm" aria-pressed={tab === 'settings'} onClick={() => setTab('settings')}>Settings</Button>
  </nav>
  <div className="configuration-scroll custom-scrollbar">
   <div className="form-field"><label htmlFor={`node-name-${node.id}`}>Node name</label><input id={`node-name-${node.id}`} className="form-input" value={node.name} onChange={(event) => update({ name: event.target.value })} /></div>
   {tab === 'parameters' ? <>
    {descriptor?.description && <p className="form-help">{descriptor.description}</p>}
    {!!descriptor?.supportedCredentials?.length && <section className="form-credentials">
     <div className="form-row-heading"><span><Key className="inline w-4 h-4" /> Credentials</span><Button variant="ghost" size="sm" onClick={() => setCreatingCredential(true)}><Plus className="w-4 h-4" />Create credential</Button></div>
     {descriptor.supportedCredentials.map((type) => <div className="form-field" key={type}><label htmlFor={`credential-${type}`}>{type.replace(/Auth$|Webhook$|Api$/g, '')}</label><select id={`credential-${type}`} className="form-input" value={node.credentials?.[type] ?? ''} onChange={(event) => update({ credentials: { ...node.credentials, [type]: event.target.value } })}><option value="">No credential</option>{credentials.filter((credential) => credential.type === type).map((credential) => <option value={credential.id} key={credential.id}>{credential.name}</option>)}</select></div>)}
     {credentialError && <p role="alert" className="editor-error">{credentialError}</p>}
    </section>}
    <DynamicForm properties={descriptor?.properties ?? []} values={parameters} onChange={(key, value) => update({ parameters: { ...parameters, [key]: value } })} />
   </> : <DynamicForm properties={[
    { name: 'disabled', displayName: 'Disable node', type: 'boolean' },
    { name: 'executeOnce', displayName: 'Execute once', type: 'boolean', description: 'Use only the first input item' },
    { name: 'retryOnFail', displayName: 'Retry on failure', type: 'boolean' },
    { name: 'maxTries', displayName: 'Maximum attempts', type: 'number', default: 3, min: 1, max: 10, displayOptions: { show: { retryOnFail: [true] } } },
    { name: 'waitBetweenTries', displayName: 'Retry delay (ms)', type: 'number', default: 1000, min: 0, max: 60000, displayOptions: { show: { retryOnFail: [true] } } },
    { name: 'onError', displayName: 'On error', type: 'options', default: 'stop', options: [{ name: 'Stop workflow', value: 'stop' }, { name: 'Continue with error data', value: 'continue' }] },
   ]} values={{ disabled: node.disabled, executeOnce: node.executeOnce, retryOnFail: node.retryOnFail, maxTries: node.maxTries, waitBetweenTries: node.waitBetweenTries, onError: node.onError }} onChange={(key, value) => {
    if (key === 'disabled' || key === 'executeOnce' || key === 'retryOnFail') update({ [key]: value === true });
    else if ((key === 'maxTries' || key === 'waitBetweenTries') && typeof value === 'number') update({ [key]: value });
    else if (key === 'onError' && typeof value === 'string') update({ onError: value });
   }} />}
  </div>
  <p className="configuration-footer"><Save className="w-4 h-4" />Changes stay in this workflow. Save workflow to store them.</p>
  <CredentialsModal isOpen={creatingCredential} onClose={() => setCreatingCredential(false)} onCredentialsChange={() => { void loadCredentials(); }} />
 </div>;
}

export function PropertyPanel(props: PropertyPanelProps) {
 return props.node ? <NodeConfiguration key={props.node.id} {...props} node={props.node} /> : null;
}
