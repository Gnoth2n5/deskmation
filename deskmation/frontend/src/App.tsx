import { localizeNode, t } from './i18n';
import { EventsOn } from '../wailsjs/runtime/runtime';
import { NodeEditor } from './components/editor/NodeEditor';
import { getDefaultParameters } from './editor/formUtils';
import { CanvasHistory, isSameCanvasSnapshot, type CanvasSnapshot } from './editor/canvasHistory';
import { getNodeInputSignature, getNodeResultSignature } from './editor/executionData';
import nodeCatalog from './generated/nodeCatalog.json';
import { isNodeDescriptor } from './editor/nodePorts';
import { upgradeSwitch, remapSwitchRules } from './editor/switchRules';
import { Button } from './components/ui/Button';
import React, { useState, useEffect, useCallback, useRef, useMemo } from 'react';
import {
	Node,
	Edge,
	applyNodeChanges,
	applyEdgeChanges,
	addEdge,
	OnNodesChange,
	OnEdgesChange,
	OnConnect,
	OnBeforeDelete,
	NodeMouseHandler,
	ReactFlowInstance,
} from '@xyflow/react';
import { Header } from './components/Header';
import { Canvas, ConnectToCreateParams } from './components/Canvas';
import { RightDock, RightDockMode } from './components/editor/RightDock';
import { DashboardLayout } from './components/dashboard/DashboardLayout';
import {
	NodeDescriptor,
	Workflow,
	WorkflowNode,
	ExecutionResult,
	DashboardTab,
	AppView,
} from './types/workflow';
import {
	serializeConnections,
	deserializeConnections,
	getEdgeStrokeColor,
	getOutputIndex,
} from './editor/connectionUtils';
import { generateUniqueNodeId, calculateClickPosition } from './editor/nodePlacement';
import { clearWorkflowViewport } from './editor/viewportStorage';
import { isWorkflowNode, parseWorkflowImport } from './editor/workflowImport';

const defaultWorkflow: Workflow = {
	id: 'wf_default',
	name: 'My Workflow',
	active: false,
	nodes: [
		{
			id: 'node_1',
			name: 'Manual Trigger',
			type: 'deskmation.manualTrigger',
			typeVersion: 1,
			position: { x: 120, y: 220 },
			parameters: {},
		},
		{
			id: 'node_2',
			name: 'HTTP Request',
			type: 'deskmation.httpRequest',
			typeVersion: 1,
			position: { x: 440, y: 220 },
			parameters: { url: 'https://httpbin.org/json', method: 'GET' },
		},
	],
	connections: {
		node_1: { main: [[{ node: 'node_2', type: 'main', index: 0 }]] },
	},
};

export default function App() {
	const [currentView, setCurrentView] = useState<AppView>('dashboard');
	const [activeDashboardTab, setActiveDashboardTab] = useState<DashboardTab>('workflows');
	const [workflows, setWorkflows] = useState<Workflow[]>([]);
	const workflowsRef = useRef(workflows);
	const persistencePending = useRef(false);
	const [isPersisting, setIsPersisting] = useState(false);
	useEffect(() => {
		workflowsRef.current = workflows;
	}, [workflows]);
	const [workflow, setWorkflow] = useState<Workflow>(defaultWorkflow);
	const candidates: unknown[] = nodeCatalog;
	const [descriptors, setDescriptors] = useState<NodeDescriptor[]>(() =>
		candidates.filter(isNodeDescriptor).map(localizeNode),
	);
	const [nodes, setNodes] = useState<Node[]>([]);
	const [edges, setEdges] = useState<Edge[]>([]);
	const workflowRevisionRef = useRef({});
	const [isRunning, setIsRunning] = useState(false);
	const [executionResult, setExecutionResult] = useState<ExecutionResult | null>(null);
	const [selectedNode, setSelectedNode] = useState<WorkflowNode | null>(null);
	const [rightDockMode, setRightDockMode] = useState<RightDockMode>('catalog');
	const [nodeEditorOpen, setNodeEditorOpen] = useState(false);
	const [nodeError, setNodeError] = useState('');
	const [switchUndo, setSwitchUndo] = useState<{ node: WorkflowNode; edges: Edge[] } | null>(null);
	const [resultSignatures, setResultSignatures] = useState<Record<string, string>>({});
	const inputSignatures = useRef<Record<string, string>>({});
	const activeRequest = useRef<string | null>(null);
	const listeningRequest = useRef(false);
	const nodesRef = useRef(nodes);
	nodesRef.current = nodes;
	const stepAction = useRef<(id: string) => void>(() => {});
	const [pendingConnection, setPendingConnection] = useState<ConnectToCreateParams | null>(null);
	const [startupError, setStartupError] = useState('');
	const canvasRef = useRef<HTMLDivElement>(null);
	const flowRef = useRef<ReactFlowInstance | null>(null);
	const canvasHistory = useRef(new CanvasHistory());
	const previousCanvas = useRef<CanvasSnapshot | null>(null);
	const deleting = useRef<{ nodes: Set<string>; edges: Set<string> } | null>(null);
	const canvasSnapshot = useMemo(
		() => ({ nodes, edges, pinData: workflow.pinData }),
		[nodes, edges, workflow.pinData],
	);
	const previousWorkflow = useRef({
		id: workflow.id,
		name: workflow.name,
		active: workflow.active,
		settings: workflow.settings,
		snapshot: canvasSnapshot,
	});
	if (
		previousWorkflow.current.id !== workflow.id ||
		previousWorkflow.current.name !== workflow.name ||
		previousWorkflow.current.active !== workflow.active ||
		previousWorkflow.current.settings !== workflow.settings ||
		!isSameCanvasSnapshot(previousWorkflow.current.snapshot, canvasSnapshot)
	) {
		previousWorkflow.current = {
			id: workflow.id,
			name: workflow.name,
			active: workflow.active,
			settings: workflow.settings,
			snapshot: canvasSnapshot,
		};
		workflowRevisionRef.current = {};
	}
	const workflowRevision = workflowRevisionRef.current;
	const dragging = nodes.some((node) => node.dragging);
	const syncCanvasHistory = useCallback(() => {
		if (dragging) return;
		if (deleting.current) {
			if (
				nodes.some((node) => deleting.current?.nodes.has(node.id)) ||
				edges.some((edge) => deleting.current?.edges.has(edge.id))
			)
				return;
			deleting.current = null;
			previousCanvas.current = canvasSnapshot;
			return;
		}
		if (previousCanvas.current && !isSameCanvasSnapshot(previousCanvas.current, canvasSnapshot)) {
			canvasHistory.current.record(previousCanvas.current);
		}
		previousCanvas.current = canvasSnapshot;
	}, [canvasSnapshot, dragging, nodes, edges]);
	useEffect(syncCanvasHistory, [syncCanvasHistory]);
	useEffect(() => {
		const keyboard = (event: KeyboardEvent) => {
			if (
				currentView !== 'editor' ||
				dragging ||
				event.defaultPrevented ||
				event.altKey ||
				event.isComposing ||
				!(event.ctrlKey || event.metaKey)
			)
				return;
			const key = event.key.toLowerCase();
			if (key !== 'z' && key !== 'y') return;
			const target = event.target;
			if (
				target instanceof HTMLElement &&
				target.closest(
					'input:not([type="checkbox"]):not([type="radio"]), textarea, select, [contenteditable]:not([contenteditable="false"])',
				)
			)
				return;
			const dialog = target instanceof HTMLElement ? target.closest('[role="dialog"]') : null;
			if (dialog && !dialog.classList.contains('node-editor')) return;
			syncCanvasHistory();
			if (deleting.current) return;
			const next =
				key === 'y' || event.shiftKey
					? canvasHistory.current.redo(canvasSnapshot)
					: canvasHistory.current.undo(canvasSnapshot);
			if (!next) return;
			event.preventDefault();
			previousCanvas.current = next;
			const restoredNodes: Node[] = next.nodes.map((node) => ({
				...node,
				data: { ...node.data, status: undefined, outputCounts: undefined, waitingUntil: undefined },
			}));
			setNodes(restoredNodes);
			setEdges(next.edges);
			setWorkflow((prior) => ({
				...prior,
				pinData: next.pinData,
				nodes: restoredNodes.flatMap((node) =>
					isWorkflowNode(node.data.nodeData)
						? [{ ...node.data.nodeData, position: node.position }]
						: [],
				),
			}));
			const selected =
				restoredNodes.find((node) => node.id === selectedNode?.id) ??
				restoredNodes.find((node) => node.selected);
			setSelectedNode(
				selected && isWorkflowNode(selected.data.nodeData) ? selected.data.nodeData : null,
			);
			if (!selected) setNodeEditorOpen(false);
			setPendingConnection(null);
			setSwitchUndo(null);
			setNodeError('');
		};
		window.addEventListener('keydown', keyboard);
		return () => window.removeEventListener('keydown', keyboard);
	}, [currentView, dragging, canvasSnapshot, selectedNode, syncCanvasHistory]);

	// Escape key cancels pending connect-to-create (TC-T2-F1.8-1)
	useEffect(() => {
		const handleKeyDown = (e: KeyboardEvent) => {
			if (e.key === 'Escape') {
				if (pendingConnection) {
					setPendingConnection(null);
				}
			}
		};
		window.addEventListener('keydown', handleKeyDown);
		return () => window.removeEventListener('keydown', handleKeyDown);
	}, [pendingConnection]);

	// Load workflows list from Wails backend
	const refreshWorkflowsList = useCallback(async () => {
		try {
			// @ts-ignore
			if (window.go?.main?.App?.ListWorkflows) {
				// @ts-ignore
				const list = await window.go.main.App.ListWorkflows();
				if (list && list.length > 0) {
					setWorkflows(list);
					return list;
				} else {
					// @ts-ignore
					const def = await window.go.main.App.GetDefaultWorkflow();
					if (def) {
						setWorkflows([def]);
						return [def];
					}
				}
			} else {
				// Fallback for web browser dev mode
				const saved = localStorage.getItem('deskmation_workflows');
				if (saved) {
					const parsed = JSON.parse(saved);
					setWorkflows(parsed);
					return parsed;
				} else {
					setWorkflows([defaultWorkflow]);
					return [defaultWorkflow];
				}
			}
		} catch (err) {
			console.warn('Failed to load workflows:', err);
			throw err;
		}
		return [];
	}, []);

	// Initialize and load descriptors and workflows
	useEffect(() => {
		async function initData() {
			try {
				// @ts-ignore
				if (window.go?.main?.App) {
					const error = await window.go.main.App.GetStartupError?.();
					if (error) {
						setStartupError(error);
						return;
					}
					// @ts-ignore
					const availableNodes = await window.go.main.App.GetAvailableNodes();
					if (availableNodes?.length) setDescriptors(availableNodes.map(localizeNode));
				}
				await refreshWorkflowsList();
			} catch (err) {
				setStartupError(
					err instanceof Error
						? err.message
						: typeof err === 'string'
							? err
							: t('app.startupFailed'),
				);
			}
		}
		initData();
	}, [refreshWorkflowsList]);

	// Re-hydrate descriptors into existing canvas nodes if descriptors load after canvas
	useEffect(() => {
		if (descriptors.length > 0) {
			setNodes((prevNodes) =>
				prevNodes.map((n) => {
					const nodeData = (n.data as any)?.nodeData;
					if (!nodeData) return n;
					const currentDesc = (n.data as any)?.descriptor;
					if (currentDesc) return n;
					const matchingDesc = descriptors.find((d) => d.type === nodeData.type);
					return matchingDesc ? { ...n, data: { ...n.data, descriptor: matchingDesc } } : n;
				}),
			);
		}
	}, [descriptors]);

	// Convert Workflow Model to React Flow Nodes & Edges
	const loadWorkflowToCanvas = useCallback(
		(wf: Workflow) => {
			canvasHistory.current.clear();
			previousCanvas.current = null;
			deleting.current = null;
			const flowNodes: Node[] = (wf.nodes || []).map((n) => ({
				id: n.id,
				type: 'custom',
				position: { x: n.position.x, y: n.position.y },
				data: {
					nodeData: n,
					descriptor: descriptors.find((d) => d.type === n.type),
					status: undefined,
				},
			}));

			const flowEdges: Edge[] = deserializeConnections(wf.connections, wf.nodes);

			setNodes(flowNodes);
			setEdges(flowEdges);
			setSelectedNode(null);
			setNodeEditorOpen(false);
			setExecutionResult(null);
		},
		[descriptors],
	);

	// Serialize current canvas state to Workflow object
	const getSerializedWorkflow = useCallback((): Workflow => {
		return {
			...workflow,
			nodes: nodes.map((n) => {
				if (!isWorkflowNode(n.data.nodeData)) {
					throw new Error(t('app.theNodeDataIsInvalidCheckTheWorkflowBefore'));
				}
				return { ...n.data.nodeData, position: n.position };
			}),
			connections: serializeConnections(edges),
			updatedAt: new Date().toISOString(),
		};
	}, [edges, nodes, workflow]);
	const selectedResultSignature = useMemo(
		() =>
			nodeEditorOpen && selectedNode
				? getNodeResultSignature(getSerializedWorkflow(), selectedNode.id)
				: '',
		[workflowRevision, nodeEditorOpen, selectedNode, workflow.settings],
	);

	const persistWorkflow = async (savedWorkflow: Workflow) => {
		if (persistencePending.current) {
			throw new Error(t('app.waitForTheCurrentSaveAndTryAgain'));
		}
		persistencePending.current = true;
		setIsPersisting(true);
		try {
			// @ts-ignore
			if (window.go?.main?.App?.SaveWorkflow) {
				// @ts-ignore
				await window.go.main.App.SaveWorkflow(savedWorkflow);
			}
			const next = [
				savedWorkflow,
				...workflowsRef.current.filter((item) => item.id !== savedWorkflow.id),
			];
			// @ts-ignore
			if (!window.go?.main?.App?.SaveWorkflow) {
				localStorage.setItem('deskmation_workflows', JSON.stringify(next));
			}
			workflowsRef.current = next;
			setWorkflows(next);
		} finally {
			persistencePending.current = false;
			setIsPersisting(false);
		}
	};

	// Open a specific workflow in Canvas Editor
	const handleOpenWorkflow = (wf: Workflow) => {
		flowRef.current = null;
		setWorkflow(wf);
		loadWorkflowToCanvas(wf);
		setSelectedNode(null);
		setRightDockMode('catalog');
		setPendingConnection(null);
		setCurrentView('editor');
	};

	// Open a workflow by its ID (e.g. from Executions tab)
	const handleOpenWorkflowById = async (workflowId: string) => {
		const found = workflows.find((w) => w.id === workflowId);
		if (found) {
			handleOpenWorkflow(found);
			return;
		}
		try {
			// @ts-ignore
			if (window.go?.main?.App?.GetWorkflow) {
				// @ts-ignore
				const wf = await window.go.main.App.GetWorkflow(workflowId);
				if (wf) {
					handleOpenWorkflow(wf);
				}
			}
		} catch (err) {
			console.error('Failed to open workflow by ID:', err);
		}
	};

	// Create a brand new workflow and open in Editor
	const handleCreateWorkflow = async () => {
		const newId = `wf_${Date.now()}`;
		const newWf: Workflow = {
			id: newId,
			name: 'Untitled Workflow',
			active: false,
			nodes: [
				{
					id: 'node_1',
					name: 'Manual Trigger',
					type: 'deskmation.manualTrigger',
					typeVersion: 1,
					position: { x: 200, y: 220 },
					parameters: {},
				},
			],
			connections: {},
			createdAt: new Date().toISOString(),
			updatedAt: new Date().toISOString(),
		};

		try {
			// @ts-ignore
			if (window.go?.main?.App?.SaveWorkflow) {
				// @ts-ignore
				await window.go.main.App.SaveWorkflow(newWf);
			}
			setWorkflows((prev) => [newWf, ...prev]);
			handleOpenWorkflow(newWf);
		} catch (err) {
			console.error('Failed to create workflow:', err);
		}
	};

	// Delete workflow
	const handleDeleteWorkflow = async (id: string) => {
		try {
			// @ts-ignore
			if (window.go?.main?.App?.DeleteWorkflow) {
				// @ts-ignore
				await window.go.main.App.DeleteWorkflow(id);
			}
			setWorkflows((prev) => prev.filter((w) => w.id !== id));
			clearWorkflowViewport(id);
		} catch (err) {
			console.error('Failed to delete workflow:', err);
		}
	};

	// Duplicate workflow
	const handleDuplicateWorkflow = async (wf: Workflow) => {
		const cloneId = `wf_${crypto.randomUUID()}`;
		const clone: Workflow = {
			...wf,
			id: cloneId,
			name: `${wf.name} (Copy)`,
			active: false,
			createdAt: new Date().toISOString(),
			updatedAt: new Date().toISOString(),
		};

		try {
			await persistWorkflow(clone);
		} catch {
			alert(t('app.theWorkflowCouldnTBeDuplicatedCheckLocalStorage'));
		}
	};

	// Toggle active directly from Dashboard
	const handleToggleWorkflowActive = async (wf: Workflow) => {
		const updated: Workflow = {
			...wf,
			active: !wf.active,
			updatedAt: new Date().toISOString(),
		};

		try {
			// @ts-ignore
			if (window.go?.main?.App?.SaveWorkflow) {
				// @ts-ignore
				await window.go.main.App.SaveWorkflow(updated);
			}
			setWorkflows((prev) => prev.map((w) => (w.id === updated.id ? updated : w)));
			if (workflow.id === updated.id) {
				setWorkflow(updated);
			}
		} catch (err) {
			console.error('Failed to toggle workflow active:', err);
		}
	};

	// Save the live canvas before updating its saved metadata.
	const handleSaveWorkflow = async () => {
		const currentWf = getSerializedWorkflow();
		await persistWorkflow(currentWf);
		setWorkflow((previous) => ({ ...previous, updatedAt: currentWf.updatedAt }));
	};

	// Return to Dashboard from Canvas Editor
	const handleBackToDashboard = async () => {
		const revision = workflowRevisionRef.current;
		await handleSaveWorkflow();
		await refreshWorkflowsList();
		if (revision !== workflowRevisionRef.current) {
			throw new Error(t('app.theWorkflowChangedDuringSaveSaveYourCurrentWork'));
		}
		setCurrentView('dashboard');
	};

	// Export workflow to JSON
	const handleExportWorkflow = (targetWf?: Workflow) => {
		const exportData = targetWf || getSerializedWorkflow();
		const dataStr =
			'data:text/json;charset=utf-8,' + encodeURIComponent(JSON.stringify(exportData, null, 2));
		const downloadAnchor = document.createElement('a');
		downloadAnchor.setAttribute('href', dataStr);
		downloadAnchor.setAttribute(
			'download',
			`${(exportData.name || 'workflow').toLowerCase().replace(/[<>:"/\\|?*\s]+/g, '_')}.json`,
		);
		document.body.appendChild(downloadAnchor);
		downloadAnchor.click();
		downloadAnchor.remove();
	};

	// Validate the file before saving or replacing the current canvas.
	const handleImportWorkflow = async (jsonText: string) => {
		let imported: Workflow;
		try {
			imported = parseWorkflowImport(jsonText);
		} catch (error) {
			alert(
				error instanceof Error
					? error.message
					: 'The file is invalid. Choose a workflow JSON file.',
			);
			return;
		}
		// Keep both workflows when a file uses an existing ID.
		if (imported.id === workflow.id || workflows.some((item) => item.id === imported.id)) {
			imported = { ...imported, id: `wf_${crypto.randomUUID()}` };
		}
		const revision = workflowRevisionRef.current;
		try {
			if (currentView === 'editor') {
				await persistWorkflow(getSerializedWorkflow());
				if (revision !== workflowRevisionRef.current) {
					alert(t('app.theWorkflowChangedDuringImportSaveYourCurrentWork'));
					return;
				}
			}
			await persistWorkflow(imported);
			if (currentView === 'editor' && revision !== workflowRevisionRef.current) {
				alert(t('app.theWorkflowChangedDuringImportSaveYourCurrentWork'));
				return;
			}
			handleOpenWorkflow(imported);
		} catch {
			alert(t('app.theWorkflowCouldnTBeImportedYourCurrentWorkflow'));
		}
	};

	// Canvas change handlers
	const onBeforeDelete: OnBeforeDelete = useCallback(
		async ({ nodes: removedNodes, edges: removedEdges }) => {
			if (!removedNodes.length && !removedEdges.length) return true;
			syncCanvasHistory();
			canvasHistory.current.record(canvasSnapshot);
			deleting.current = {
				nodes: new Set(removedNodes.map((node) => node.id)),
				edges: new Set(removedEdges.map((edge) => edge.id)),
			};
			return true;
		},
		[canvasSnapshot, syncCanvasHistory],
	);
	const onNodesChange: OnNodesChange = useCallback(
		(changes) => {
			setNodes((nds) => applyNodeChanges(changes, nds));
			if (changes.some((change) => change.type === 'remove' && change.id === selectedNode?.id)) {
				setSelectedNode(null);
				setNodeEditorOpen(false);
			}
			if (
				changes.some(
					(change) => change.type === 'remove' && change.id === pendingConnection?.sourceNodeId,
				)
			) {
				setPendingConnection(null);
			}
		},
		[selectedNode, pendingConnection],
	);

	const onEdgesChange: OnEdgesChange = useCallback(
		(changes) => setEdges((eds) => applyEdgeChanges(changes, eds)),
		[],
	);

	const onConnect: OnConnect = useCallback((connection) => {
		const outputIndex = getOutputIndex(connection.sourceHandle);
		const sourceData = nodesRef.current.find((node) => node.id === connection.source)?.data
			.nodeData;
		setEdges((eds) =>
			addEdge(
				{
					...connection,
					animated: false,
					style: {
						stroke: getEdgeStrokeColor(
							outputIndex,
							isWorkflowNode(sourceData) ? sourceData.type : undefined,
						),
						strokeWidth: 2,
					},
				},
				eds,
			),
		);
	}, []);

	const onNodeClick: NodeMouseHandler = useCallback((_event, node) => {
		const nodeData = node.data.nodeData;
		if (isWorkflowNode(nodeData)) {
			setPendingConnection(null);
			setSelectedNode(nodeData);
			setRightDockMode('collapsed');
		}
	}, []);

	const handlePaneClick = useCallback(() => {
		if (selectedNode) {
			setSelectedNode(null);
			if (rightDockMode === 'details') {
				setRightDockMode('catalog');
			}
		}
	}, [selectedNode, rightDockMode]);

	const handleCloseDetails = useCallback(() => {
		setNodeEditorOpen(false);
		if (listeningRequest.current) void window.go?.main?.App?.CancelExecution().catch(() => {});
	}, []);

	const handleOpenNode = useCallback((id: string) => {
		const current = nodesRef.current.find((node) => node.id === id);
		if (current && isWorkflowNode(current.data.nodeData)) {
			setSelectedNode(current.data.nodeData);
			setPendingConnection(null);
			setNodeEditorOpen(true);
		}
	}, []);
	const handleExecuteNode = useCallback((id: string) => stepAction.current(id), []);

	const handleConnectToCreate = useCallback((params: ConnectToCreateParams) => {
		setPendingConnection(params);
		setRightDockMode('catalog');
	}, []);

	const handleUpdateNode = (updatedNode: WorkflowNode) => {
		const originalData = nodesRef.current.find((item) => item.id === updatedNode.id)?.data.nodeData;
		if (
			isWorkflowNode(originalData) &&
			originalData.type === 'deskmation.switch' &&
			originalData.typeVersion >= 2 &&
			updatedNode.typeVersion >= 2 &&
			JSON.stringify(originalData.parameters.rules) !== JSON.stringify(updatedNode.parameters.rules)
		) {
			try {
				const remapped = remapSwitchRules(originalData, updatedNode, edges);
				setSwitchUndo({
					node: originalData,
					edges: edges.filter((edge) => edge.source === originalData.id),
				});
				setEdges(remapped);
			} catch (error) {
				setNodeError(
					error instanceof Error ? error.message : 'The branch change could not be applied',
				);
				return;
			}
		}
		setNodeError('');
		setNodes((nds) =>
			nds.map((n) => {
				if (n.id === updatedNode.id) {
					return {
						...n,
						data: {
							...n.data,
							nodeData: updatedNode,
							status: undefined,
							outputCounts: undefined,
						},
					};
				}
				return n;
			}),
		);

		setWorkflow((prev) => ({
			...prev,
			nodes: prev.nodes.map((n) => (n.id === updatedNode.id ? updatedNode : n)),
		}));

		setSelectedNode(updatedNode);
	};

	const handleUpgradeSwitch = () => {
		if (!selectedNode) return;
		try {
			const next = upgradeSwitch(selectedNode, edges);
			setSwitchUndo({
				node: selectedNode,
				edges: edges.filter((edge) => edge.source === selectedNode.id),
			});
			handleUpdateNode(next.node);
			setEdges(next.edges);
		} catch (error) {
			setNodeError(
				error instanceof Error ? error.message : 'The branch change could not be applied',
			);
		}
	};
	const handleUndoSwitch = () => {
		if (!switchUndo || !selectedNode || switchUndo.node.id !== selectedNode.id) return;
		const restored = {
			...selectedNode,
			typeVersion: switchUndo.node.typeVersion,
			parameters: { ...selectedNode.parameters, rules: switchUndo.node.parameters.rules },
		};
		setNodes((prior) =>
			prior.map((node) =>
				node.id === restored.id
					? {
							...node,
							data: {
								...node.data,
								nodeData: restored,
								status: undefined,
								outputCounts: undefined,
							},
						}
					: node,
			),
		);
		setWorkflow((prior) => ({
			...prior,
			nodes: prior.nodes.map((node) => (node.id === restored.id ? restored : node)),
		}));
		setSelectedNode(restored);
		setEdges((prior) => [
			...prior.filter((edge) => edge.source !== restored.id),
			...switchUndo.edges,
		]);
		setSwitchUndo(null);
		setNodeError('');
	};

	const handleAddNode = useCallback(
		(nodeType: string, position?: { x: number; y: number }) => {
			const desc = descriptors.find((d) => d.type === nodeType);
			const newId = generateUniqueNodeId(nodes, 'node');
			const pending =
				pendingConnection && nodes.some((node) => node.id === pendingConnection.sourceNodeId)
					? pendingConnection
					: null;

			let finalPos = position;
			if (!finalPos && pending) {
				finalPos = pending.position;
			}
			if (!finalPos) {
				const bounds = canvasRef.current?.getBoundingClientRect();
				const center =
					bounds &&
					flowRef.current?.screenToFlowPosition({
						x: bounds.left + bounds.width / 2,
						y: bounds.top + bounds.height / 2,
					});
				finalPos = calculateClickPosition(nodes, selectedNode, center || undefined);
			}

			const newNodeData: WorkflowNode = {
				id: newId,
				name: desc?.name || 'New Node',
				type: nodeType,
				typeVersion: desc?.defaultVersion ?? 1,
				position: finalPos,
				parameters: getDefaultParameters(desc?.properties ?? []),
			};

			const newFlowNode: Node = {
				id: newId,
				type: 'custom',
				position: finalPos,
				data: {
					nodeData: newNodeData,
					descriptor: desc,
				},
			};

			setNodes((prev) => [...prev, newFlowNode]);
			setWorkflow((prev) => ({
				...prev,
				nodes: [...prev.nodes, newNodeData],
			}));

			// Auto-wire edge if initiated from Connect-to-Create (F1.8)
			if (pending) {
				const sourceHandle = pending.sourceHandleId || 'output-0';
				const sourceData = nodes.find((node) => node.id === pending.sourceNodeId)?.data.nodeData;
				const outputIndex = getOutputIndex(sourceHandle);
				const newEdge: Edge = {
					id: `e-${pending.sourceNodeId}-${outputIndex}-${newId}`,
					source: pending.sourceNodeId,
					sourceHandle,
					target: newId,
					animated: false,
					style: {
						stroke: getEdgeStrokeColor(
							outputIndex,
							isWorkflowNode(sourceData) ? sourceData.type : undefined,
						),
						strokeWidth: 2,
					},
				};
				setEdges((prev) => [...prev, newEdge]);
			}
			setPendingConnection(null);
		},
		[descriptors, nodes, selectedNode, pendingConnection],
	);

	const handleCancelWorkflow = async () => {
		try {
			// @ts-ignore
			if (window.go?.main?.App?.CancelExecution) {
				// @ts-ignore
				await window.go.main.App.CancelExecution();
			}
		} catch (err) {
			console.error('Error cancelling workflow:', err);
			throw err;
		}
	};

	const handleRunWorkflow = async () => {
		setIsRunning(true);
		setExecutionResult(null);

		const currentWf = getSerializedWorkflow();

		const requestId = window.go?.main?.App?.RunWorkflowWithRequest
			? crypto.randomUUID()
			: currentWf.id;
		activeRequest.current = requestId;
		listeningRequest.current = false;
		const revision = workflowRevisionRef.current;

		try {
			// @ts-ignore
			if (!window.go?.main?.App) {
				throw new Error(t('app.theExecutionServiceIsUnavailable'));
			}
			// @ts-ignore
			const result: ExecutionResult = await (window.go.main.App.RunWorkflowWithRequest
				? window.go.main.App.RunWorkflowWithRequest(currentWf, requestId)
				: window.go.main.App.RunWorkflow(currentWf));
			if (workflowRevisionRef.current !== revision) return;
			setResultSignatures(
				Object.fromEntries(
					Object.keys(result.nodeResults).map((id) => [id, getNodeResultSignature(currentWf, id)]),
				),
			);
			inputSignatures.current = Object.fromEntries(
				Object.keys(result.nodeResults).map((id) => [id, getNodeInputSignature(currentWf, id)]),
			);
			setExecutionResult(result);

			setNodes((nds) =>
				nds.map((n) => {
					const nodeRes = result.nodeResults?.[n.id];
					if (!nodeRes)
						return n.data.status
							? { ...n, data: { ...n.data, status: undefined, outputCounts: undefined } }
							: n;
					return {
						...n,
						data: {
							...n.data,
							status: nodeRes ? nodeRes.status : undefined,
							outputCounts: nodeRes?.data?.map((items) => items.length),
						},
					};
				}),
			);
		} catch (err) {
			setNodes((previous) =>
				previous.map((node) => ({ ...node, data: { ...node.data, status: undefined } })),
			);
			throw err;
		} finally {
			setIsRunning(false);
			activeRequest.current = null;
			setNodes((prior) =>
				prior.map((node) =>
					node.data.status === 'running' || node.data.status === 'waiting'
						? { ...node, data: { ...node.data, status: undefined } }
						: node,
				),
			);
		}
	};

	const handleRunNode = async (selected: WorkflowNode, previous: boolean, listen = false) => {
		if (isRunning) return;
		setNodeError('');
		const currentWf = getSerializedWorkflow();
		currentWf.nodes = currentWf.nodes.map((node) =>
			node.id === selected.id ? { ...selected, position: node.position } : node,
		);
		const result = executionResult?.nodeResults[selected.id];
		const hasParents = Object.values(currentWf.connections).some((types) =>
			Object.values(types).some((ports) =>
				ports.some((targets) => targets.some((target) => target.node === selected.id)),
			),
		);
		const validInput =
			inputSignatures.current[selected.id] === getNodeInputSignature(currentWf, selected.id) &&
			(result?.inputSources ?? []).every(
				(source) =>
					resultSignatures[source.nodeId] === getNodeResultSignature(currentWf, source.nodeId) &&
					JSON.stringify(source.data ?? []) ===
						JSON.stringify(
							executionResult?.nodeResults[source.nodeId]?.data?.[source.outputIndex] ?? [],
						),
			);
		if (!previous && !listen && hasParents && (!validInput || !result?.inputData))
			throw new Error(t('app.runPreviousNodesToLoadCurrentInputBeforeExecuting'));
		const requestId = crypto.randomUUID();
		activeRequest.current = requestId;
		listeningRequest.current = listen;
		const revision = workflowRevisionRef.current;
		setIsRunning(true);
		try {
			if (!window.go?.main?.App) throw new Error(t('app.theExecutionServiceIsUnavailable'));
			const request = {
				workflow: currentWf,
				nodeId: selected.id,
				inputData: executionResult?.executionId ? [] : (result?.inputData ?? []),
				runPrevious: previous,
				requestId,
				sourceExecutionId: executionResult?.executionId,
			};
			const next = listen
				? await window.go.main.App.ListenForTrigger(request)
				: await window.go.main.App.RunNode(request);
			if (workflowRevisionRef.current !== revision) return;
			const signatures = Object.fromEntries(
				Object.keys(next.nodeResults).map((id) => [id, getNodeResultSignature(currentWf, id)]),
			);
			setResultSignatures((prior) => ({ ...prior, ...signatures }));
			for (const id of Object.keys(next.nodeResults))
				inputSignatures.current[id] = getNodeInputSignature(currentWf, id);
			if (next.error && !next.nodeResults[selected.id]) setNodeError(next.error);
			setExecutionResult((prior) => ({
				...next,
				nodeResults: { ...prior?.nodeResults, ...next.nodeResults },
			}));
			setNodes((prior) =>
				prior.map((node) =>
					next.nodeResults[node.id]
						? {
								...node,
								data: {
									...node.data,
									status: next.nodeResults[node.id].status,
									outputCounts: next.nodeResults[node.id].data?.map((items) => items.length),
								},
							}
						: node,
				),
			);
		} finally {
			setIsRunning(false);
			activeRequest.current = null;
			listeningRequest.current = false;
			setNodes((prior) =>
				prior.map((node) =>
					node.data.status === 'running' || node.data.status === 'waiting'
						? { ...node, data: { ...node.data, status: undefined } }
						: node,
				),
			);
		}
	};
	stepAction.current = (id) => {
		handleOpenNode(id);
		const node = nodesRef.current.find((item) => item.id === id);
		if (node && isWorkflowNode(node.data.nodeData))
			void handleRunNode(node.data.nodeData, false).catch((error: unknown) =>
				setNodeError(error instanceof Error ? error.message : 'Node execution failed. Try again.'),
			);
	};

	useEffect(() => {
		if (!window.go?.main?.App) return;
		return EventsOn(
			'execution:node',
			(
				requestId: string,
				id: string,
				status: string,
				outputCounts?: number[],
				waitingUntil?: string,
			) => {
				if (requestId !== activeRequest.current) return;
				setNodes((prior) =>
					prior.map((node) =>
						node.id === id
							? {
									...node,
									data: {
										...node.data,
										status,
										outputCounts: outputCounts?.length ? outputCounts : node.data.outputCounts,
										waitingUntil,
									},
								}
							: node,
					),
				);
			},
		);
	}, []);

	const handleToggleActiveInEditor = async () => {
		const updated = { ...getSerializedWorkflow(), active: !workflow.active };
		await persistWorkflow(updated);
		setWorkflow((previous) => ({
			...previous,
			active: updated.active,
			updatedAt: updated.updatedAt,
		}));
	};

	const waitingUntil = nodes.find((node) => node.id === selectedNode?.id)?.data.waitingUntil;
	if (startupError) {
		return (
			<main className="flex flex-col items-center justify-center w-screen h-screen bg-slate-950 text-slate-100">
				<div role="alert" className="flex flex-col gap-4 max-w-lg">
					<h1 className="text-xl font-semibold">{t('app.startupFailed')}</h1>
					<p>{startupError}</p>
					<p>{t('app.startupRecovery')}</p>
					<Button onClick={() => void window.go.main.App.QuitApp()}>
						{t('app.closeDeskmation')}
					</Button>
				</div>
			</main>
		);
	}
	// Render Dashboard View (Default entry screen)
	if (currentView === 'dashboard') {
		return (
			<DashboardLayout
				activeTab={activeDashboardTab}
				onTabChange={setActiveDashboardTab}
				workflows={workflows}
				onOpenWorkflow={handleOpenWorkflow}
				onCreateWorkflow={handleCreateWorkflow}
				onDeleteWorkflow={handleDeleteWorkflow}
				onDuplicateWorkflow={handleDuplicateWorkflow}
				onToggleActive={handleToggleWorkflowActive}
				onImportWorkflow={handleImportWorkflow}
				onExportWorkflow={handleExportWorkflow}
				onOpenWorkflowById={handleOpenWorkflowById}
			/>
		);
	}

	// Render Canvas Editor View
	return (
		<div className="flex flex-col w-screen h-screen bg-slate-950 text-slate-100 overflow-hidden font-sans">
			<Header
				errorWorkflowId={
					typeof workflow.settings?.errorWorkflowId === 'string'
						? workflow.settings.errorWorkflowId
						: ''
				}
				errorWorkflows={workflows
					.filter((item) =>
						item.nodes.some((node) => node.type === 'deskmation.errorTrigger' && !node.disabled),
					)
					.map((item) => ({ id: item.id, name: item.name }))}
				onErrorWorkflowChange={(id) =>
					setWorkflow((previous) => ({
						...previous,
						settings: { ...previous.settings, errorWorkflowId: id },
					}))
				}
				workflowName={workflow.name}
				workflowRevision={workflowRevision}
				isActive={workflow.active}
				isPersisting={isPersisting}
				onNameChange={(name) => setWorkflow((w) => ({ ...w, name }))}
				onToggleActive={handleToggleActiveInEditor}
				onRun={handleRunWorkflow}
				onCancelRun={handleCancelWorkflow}
				onSave={handleSaveWorkflow}
				onBackToDashboard={handleBackToDashboard}
				isRunning={isRunning}
				onExport={() => handleExportWorkflow()}
				onImport={handleImportWorkflow}
				onDuplicate={() => handleDuplicateWorkflow(getSerializedWorkflow())}
			/>

			<div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
				{/* Canvas Area: flex-1 expands to fill 100% of remaining width */}
				<div ref={canvasRef} className="flex-1 flex flex-col relative h-full overflow-hidden">
					<Canvas
						key={workflow.id}
						workflowId={workflow.id}
						nodes={nodes}
						edges={edges}
						descriptors={descriptors}
						onNodesChange={onNodesChange}
						onEdgesChange={onEdgesChange}
						onBeforeDelete={onBeforeDelete}
						onConnect={onConnect}
						onNodeClick={onNodeClick}
						onOpenNode={handleOpenNode}
						onExecuteNode={handleExecuteNode}
						onPaneClick={handlePaneClick}
						onAddNode={handleAddNode}
						onConnectToCreate={handleConnectToCreate}
						onInit={(instance) => {
							flowRef.current = instance;
						}}
					/>

					{/* Execution Output Panel */}
					{executionResult && (
						<div className="absolute bottom-4 left-4 max-w-lg max-h-72 w-full bg-slate-900/95 border border-slate-700/80 rounded-xl shadow-2xl backdrop-blur-md p-4 flex flex-col gap-2 z-20">
							<div className="flex items-center justify-between border-b border-slate-800 pb-2">
								<div className="flex items-center gap-2">
									<span className="text-xs font-bold uppercase tracking-wider text-slate-400">
										{t('app.executionOutput')}
									</span>
									<span
										className={`px-2 py-0.5 text-xs font-semibold rounded ${
											executionResult.status === 'success'
												? 'bg-emerald-500/20 text-emerald-400'
												: 'bg-rose-500/20 text-rose-400'
										}`}
									>
										{executionResult.status}
									</span>
								</div>
								<Button
									variant="ghost"
									size="icon"
									aria-label={t('app.closeExecutionOutput')}
									onClick={() => setExecutionResult(null)}
								>
									✕
								</Button>
							</div>

							<pre
								role="region"
								aria-label={t('app.executionOutputJson')}
								tabIndex={0}
								className="text-xs text-emerald-300 font-mono overflow-auto custom-scrollbar bg-slate-950 p-3 rounded-lg border border-slate-800/80 max-h-48"
							>
								{executionResult.error ||
									`${Object.keys(executionResult.nodeResults).length} nodes inspected. Open a node to see its data.`}
							</pre>
						</div>
					)}
				</div>

				{/* Unified Right Dock: side-by-side with Canvas */}
				<RightDock
					mode={rightDockMode}
					selectedNode={selectedNode}
					descriptors={descriptors}
					nodeResult={executionResult?.nodeResults?.[selectedNode?.id || '']}
					onModeChange={(mode) => {
						setRightDockMode(mode);
						if (mode !== 'catalog') setPendingConnection(null);
					}}
					onAddNode={handleAddNode}
					onCloseDetails={handleCloseDetails}
					onUpdateNode={handleUpdateNode}
				/>
			</div>
			{nodeEditorOpen && selectedNode && (
				<NodeEditor
					key={selectedNode.id}
					node={selectedNode}
					descriptor={descriptors.find((item) => item.type === selectedNode.type)}
					result={executionResult?.nodeResults[selectedNode.id]}
					running={isRunning}
					waitingUntil={typeof waitingUntil === 'string' ? waitingUntil : undefined}
					stale={
						!!executionResult?.nodeResults[selectedNode.id] &&
						resultSignatures[selectedNode.id] !== selectedResultSignature
					}
					externalError={nodeError}
					workflowNodes={workflow.nodes}
					onUpgradeSwitch={handleUpgradeSwitch}
					onUndoSwitch={switchUndo?.node.id === selectedNode.id ? handleUndoSwitch : undefined}
					pinned={!!workflow.pinData?.[selectedNode.id]}
					onClose={handleCloseDetails}
					onUpdate={handleUpdateNode}
					onRun={handleRunNode}
					onCancel={handleCancelWorkflow}
					onPin={(data) => {
						const pins = { ...workflow.pinData };
						if (data) pins[selectedNode.id] = data;
						else delete pins[selectedNode.id];
						setWorkflow((prior) => ({ ...prior, pinData: pins }));
					}}
				/>
			)}
		</div>
	);
}
