import { t } from '../i18n';
import React, { createContext, memo, useContext, useEffect } from 'react';
import { Handle, Position, NodeProps, useUpdateNodeInternals } from '@xyflow/react';
import {
	Play,
	Globe,
	GitBranch,
	FileText,
	Edit,
	Code,
	Clock,
	Radio,
	CheckCircle2,
	XCircle,
	Loader2,
	Plus,
	Settings,
	Terminal,
	FolderSync,
	Archive,
	Key,
	Bell,
	Shuffle,
	Filter,
	ListOrdered,
	Hourglass,
	AlertOctagon,
	FileSpreadsheet,
	CodeXml,
	Calendar,
	Database,
	Send,
	MessageCircle,
	Hash,
	Mail,
	Repeat,
	Workflow,
} from 'lucide-react';
import { WorkflowNode, NodeDescriptor, NodeExecutionResult } from '../types/workflow';
import { Button } from '../components/ui/Button';
import { isWorkflowNode } from '../editor/workflowImport';
import { getNodeInputs, getNodeOutputs, isNodeDescriptor } from '../editor/nodePorts';

const ICON_MAP: Record<
	string,
	{ icon: React.ComponentType<{ className?: string }>; color: string }
> = {
	'deskmation.manualTrigger': { icon: Play, color: 'text-emerald-400' },
	'deskmation.scheduleTrigger': { icon: Clock, color: 'text-emerald-400' },
	'deskmation.webhookTrigger': { icon: Radio, color: 'text-emerald-400' },
	'deskmation.localFileTrigger': { icon: FolderSync, color: 'text-emerald-400' },
	'deskmation.httpRequest': { icon: Globe, color: 'text-sky-400' },
	'deskmation.if': { icon: GitBranch, color: 'text-amber-400' },
	'deskmation.fileSystem': { icon: FileText, color: 'text-purple-400' },
	'deskmation.set': { icon: Edit, color: 'text-teal-400' },
	'deskmation.code': { icon: Code, color: 'text-orange-400' },
	'deskmation.executeCommand': { icon: Terminal, color: 'text-lime-400' },
	'deskmation.compression': { icon: Archive, color: 'text-cyan-400' },
	'deskmation.crypto': { icon: Key, color: 'text-yellow-400' },
	'deskmation.desktopNotification': { icon: Bell, color: 'text-pink-400' },
	'deskmation.switch': { icon: Shuffle, color: 'text-amber-400' },
	'deskmation.filter': { icon: Filter, color: 'text-violet-400' },
	'deskmation.itemLists': { icon: ListOrdered, color: 'text-blue-400' },
	'deskmation.wait': { icon: Hourglass, color: 'text-yellow-400' },
	'deskmation.stopAndError': { icon: AlertOctagon, color: 'text-rose-500' },
	'deskmation.spreadsheet': { icon: FileSpreadsheet, color: 'text-emerald-500' },
	'deskmation.htmlExtract': { icon: CodeXml, color: 'text-blue-500' },
	'deskmation.dateTime': { icon: Calendar, color: 'text-teal-400' },
	'deskmation.sqlite': { icon: Database, color: 'text-blue-400' },
	'deskmation.postgres': { icon: Database, color: 'text-indigo-400' },
	'deskmation.mysql': { icon: Database, color: 'text-amber-500' },
	'deskmation.telegram': { icon: Send, color: 'text-sky-400' },
	'deskmation.discord': { icon: MessageCircle, color: 'text-indigo-400' },
	'deskmation.slack': { icon: Hash, color: 'text-emerald-400' },
	'deskmation.emailSend': { icon: Mail, color: 'text-rose-400' },
};

const DESCRIPTOR_ICONS: Record<string, React.ComponentType<{ className?: string }>> = {
	Play,
	Globe,
	GitBranch,
	GitFork: GitBranch,
	FileText,
	Edit,
	Layers: Edit,
	Code,
	Clock,
	Radio,
	Terminal,
	FolderSync,
	Archive,
	Key,
	Bell,
	Shuffle,
	Filter,
	ListOrdered,
	Hourglass,
	AlertOctagon,
	FileSpreadsheet,
	CodeXml,
	Calendar,
	Database,
	Send,
	MessageCircle,
	Hash,
	Mail,
	Repeat,
	Workflow,
};

export const renderNodeIcon = (type: string, size = 'w-5 h-5', iconName?: string) => {
	const meta = ICON_MAP[type] || { icon: Play, color: 'text-indigo-400' };
	const Icon = iconName && DESCRIPTOR_ICONS[iconName] ? DESCRIPTOR_ICONS[iconName] : meta.icon;
	return <Icon className={`${size} ${meta.color}`} />;
};

export interface CustomNodeData {
	nodeData: WorkflowNode;
	descriptor?: NodeDescriptor;
	status?: NodeExecutionResult['status'];
	outputCounts?: number[];
}

export const NodeActionsContext = createContext<{
	open?: (id: string) => void;
	execute?: (id: string) => void;
	add?: (id: string, handle: string) => void;
	connected: ReadonlySet<string>;
}>({ connected: new Set() });

export const CustomNode = memo(({ id, data, selected }: NodeProps) => {
	const actions = useContext(NodeActionsContext);
	const updateInternals = useUpdateNodeInternals();
	const node = isWorkflowNode(data.nodeData) ? data.nodeData : undefined;
	const descriptor = isNodeDescriptor(data.descriptor) ? data.descriptor : undefined;
	const outputs = node ? getNodeOutputs(node, descriptor) : ['main'];
	const inputs = getNodeInputs(descriptor, node);
	const signature = [...inputs, ...outputs].join('|');
	useEffect(() => {
		updateInternals(id);
	}, [id, signature, updateInternals]);
	const isTrigger = descriptor?.category === 'trigger';
	const counts = Array.isArray(data.outputCounts) ? data.outputCounts : [];
	return (
		<div
			className={`compact-node ${selected ? 'is-selected' : ''} ${node?.disabled ? 'is-disabled' : ''}`}
			style={{
				height: `calc(max(var(--node-size), var(--node-port-row) * ${Math.max(inputs.length, outputs.length)}) + var(--node-name-height) + var(--node-toolbar-height))`,
			}}
		>
			<div className="node-toolbar nodrag">
				<Button
					variant="ghost"
					size="icon"
					aria-label={t('editor.executeStep')}
					onClick={(event) => {
						event.stopPropagation();
						actions.execute?.(id);
					}}
				>
					<Play className="w-4 h-4" />
				</Button>
				<Button
					variant="ghost"
					size="icon"
					aria-label={t('editor.openNode')}
					onClick={(event) => {
						event.stopPropagation();
						actions.open?.(id);
					}}
				>
					<Settings className="w-4 h-4" />
				</Button>
			</div>
			<div
				className="node-body"
				role="button"
				tabIndex={0}
				aria-label={node?.name ?? 'Node'}
				onKeyDown={(event) => {
					if (event.key === 'Enter') {
						event.stopPropagation();
						actions.open?.(id);
					}
				}}
			>
				{inputs.map((label, index) => (
					<div
						className="node-input-port"
						key={index}
						style={{ top: `calc(var(--node-port-row) * ${index} + var(--node-size) / 2)` }}
					>
						<span className="node-input-line" />
						<Handle
							type="target"
							id={inputs.length > 1 ? `input-${index}` : undefined}
							position={Position.Left}
							className="node-input-handle"
							aria-label={inputs.length > 1 ? label : t('customNode.nodeInput')}
						/>
					</div>
				))}
				{renderNodeIcon(node?.type ?? '', 'node-icon', descriptor?.icon)}
				{isTrigger && <Play className="node-trigger-mark" aria-label={t('customNode.trigger')} />}
				{data.status === 'running' || data.status === 'waiting' ? (
					<Loader2
						className="node-status text-amber-400 animate-spin"
						aria-label={t('customNode.running')}
					/>
				) : data.status === 'success' ? (
					<CheckCircle2
						className="node-status text-emerald-400"
						aria-label={t('customNode.success')}
					/>
				) : data.status === 'error' || data.status === 'cancelled' ? (
					<XCircle className="node-status text-rose-400" aria-label={t('customNode.error')} />
				) : null}
			</div>
			<div className="node-name" title={node?.name}>
				{node?.name ?? 'Node'}
			</div>
			<div className="node-ports">
				{outputs.map((label, index) => {
					const handle = `output-${index}`;
					const connected = actions.connected.has(`${id}:${handle}`);
					return (
						<div
							className={`node-port ${node?.type === 'deskmation.if' && index === 1 ? 'is-false' : ''}`}
							key={handle}
						>
							<Handle
								type="source"
								position={Position.Right}
								id={handle}
								className="node-output-handle"
								aria-label={t('customNode.connectOutput', { p0: label })}
							/>
							<span className="node-port-label" title={label}>
								{label === 'main' ? '' : label}
								{typeof counts[index] === 'number'
									? t('customNode.items', { p0: counts[index] })
									: ''}
							</span>
							{!connected && (
								<>
									<span className="node-port-line" />
									<Button
										variant="ghost"
										size="icon"
										className="node-port-add nodrag"
										aria-label={t('customNode.addNodeFromOutput', { p0: label })}
										onClick={(event) => {
											event.stopPropagation();
											actions.add?.(id, handle);
										}}
									>
										<Plus className="w-4 h-4" />
									</Button>
								</>
							)}
						</div>
					);
				})}
			</div>
		</div>
	);
});
CustomNode.displayName = 'CustomNode';
