import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
	type Node,
	type Edge,
	type OnBeforeDelete,
	type OnNodesChange,
	type OnEdgesChange,
	type OnConnect,
	type NodeMouseHandler,
	type ReactFlowInstance,
	applyNodeChanges,
	applyEdgeChanges,
	addEdge,
} from '@xyflow/react';
import type { Workflow, WorkflowNode, NodeDescriptor } from '../types/workflow';
import type { ConnectToCreateParams } from '../components/Canvas';
import type { RightDockMode } from '../components/editor/RightDock';
import { CanvasHistory, isSameCanvasSnapshot, type CanvasSnapshot } from '../editor/canvasHistory';
import { defaultWorkflow } from '../editor/defaultWorkflow';
import { getDefaultParameters } from '../editor/formUtils';
import { databaseTypeForNode, useDatabaseConnection } from '../editor/databaseConnections';
import { getNodeResultSignature } from '../editor/executionData';
import {
	serializeConnections,
	deserializeConnections,
	getEdgeStrokeColor,
	getOutputIndex,
} from '../editor/connectionUtils';
import { generateUniqueNodeId, calculateClickPosition } from '../editor/nodePlacement';
import { isWorkflowNode } from '../editor/workflowImport';
import { getNodeInputs, isNodeDescriptor } from '../editor/nodePorts';
import { upgradeSwitch, remapSwitchRules } from '../editor/switchRules';
import { localizeNode, t } from '../i18n';
import nodeCatalog from '../generated/nodeCatalog.json';

type Metadata = Omit<Workflow, 'nodes' | 'connections'>;
function metadata({ nodes, connections, ...value }: Workflow): Metadata {
	return value;
}

export function useWorkflowEditor(active: boolean) {
	const [workflow, setWorkflow] = useState<Metadata>(() => metadata(defaultWorkflow));
	const candidates: unknown[] = nodeCatalog;
	const [descriptors, setDescriptors] = useState<NodeDescriptor[]>(() =>
		candidates.filter(isNodeDescriptor).map(localizeNode),
	);
	const [nodes, setNodes] = useState<Node[]>([]);
	const [edges, setEdges] = useState<Edge[]>([]);
	const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null);
	const selectedData = nodes.find((node) => node.id === selectedNodeId)?.data.nodeData;
	const selectedNode = isWorkflowNode(selectedData) ? selectedData : null;
	const [rightDockMode, setRightDockMode] = useState<RightDockMode>('catalog');
	const [nodeEditorOpen, setNodeEditorOpen] = useState(false);
	const [nodeError, setNodeError] = useState('');
	const [switchUndo, setSwitchUndo] = useState<{ node: WorkflowNode; edges: Edge[] } | null>(null);
	const [pendingConnection, setPendingConnection] = useState<ConnectToCreateParams | null>(null);
	const nodesRef = useRef(nodes);
	nodesRef.current = nodes;
	const canvasRef = useRef<HTMLDivElement>(null);
	const flowRef = useRef<ReactFlowInstance | null>(null);
	const canvasHistory = useRef(new CanvasHistory());
	const previousCanvas = useRef<CanvasSnapshot | null>(null);
	const deleting = useRef<{ nodes: Set<string>; edges: Set<string> } | null>(null);
	const workflowRevisionRef = useRef({});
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
				!active ||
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
			setWorkflow((prior) => ({ ...prior, pinData: next.pinData }));
			const selected =
				restoredNodes.find((node) => node.id === selectedNode?.id) ??
				restoredNodes.find((node) => node.selected);
			setSelectedNodeId(selected?.id ?? null);
			if (!selected) setNodeEditorOpen(false);
			setPendingConnection(null);
			setSwitchUndo(null);
			setNodeError('');
		};
		window.addEventListener('keydown', keyboard);
		return () => window.removeEventListener('keydown', keyboard);
	}, [active, dragging, canvasSnapshot, selectedNode, syncCanvasHistory]);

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
	useEffect(() => {
		if (descriptors.length > 0) {
			setNodes((prevNodes) =>
				prevNodes.map((n) => {
					const nodeData = n.data.nodeData;
					if (!isWorkflowNode(nodeData)) return n;
					const currentDesc = n.data.descriptor;
					if (currentDesc) return n;
					const matchingDesc = descriptors.find((d) => d.type === nodeData.type);
					return matchingDesc ? { ...n, data: { ...n.data, descriptor: matchingDesc } } : n;
				}),
			);
		}
	}, [descriptors]);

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
			setSelectedNodeId(null);
			setNodeEditorOpen(false);
			setWorkflow(metadata(wf));
			flowRef.current = null;
			setRightDockMode('catalog');
			setPendingConnection(null);
		},
		[descriptors],
	);

	const workflowNodes = useMemo(
		() =>
			nodes.map((node) => {
				if (!isWorkflowNode(node.data.nodeData))
					throw new Error(t('app.theNodeDataIsInvalidCheckTheWorkflowBefore'));
				return { ...node.data.nodeData, position: node.position };
			}),
		[nodes],
	);
	const getSerializedWorkflow = useCallback(
		(): Workflow => ({
			...workflow,
			nodes: workflowNodes,
			connections: serializeConnections(edges),
			updatedAt: new Date().toISOString(),
		}),
		[edges, workflowNodes, workflow],
	);
	const selectedResultSignature = useMemo(
		() =>
			nodeEditorOpen && selectedNode
				? getNodeResultSignature(getSerializedWorkflow(), selectedNode.id)
				: '',
		[workflowRevision, nodeEditorOpen, selectedNode, workflow.settings],
	);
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
				setSelectedNodeId(null);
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
			setSelectedNodeId(nodeData.id);
			setRightDockMode('collapsed');
		}
	}, []);

	const handlePaneClick = useCallback(() => {
		if (selectedNode) {
			setSelectedNodeId(null);
			if (rightDockMode === 'details') {
				setRightDockMode('catalog');
			}
		}
	}, [selectedNode, rightDockMode]);

	const handleCloseDetails = useCallback(() => setNodeEditorOpen(false), []);
	const handleOpenNode = useCallback((id: string) => {
		const current = nodesRef.current.find((node) => node.id === id);
		if (current && isWorkflowNode(current.data.nodeData)) {
			setSelectedNodeId(current.id);
			setPendingConnection(null);
			setNodeEditorOpen(true);
		}
	}, []);

	const handleConnectToCreate = useCallback((params: ConnectToCreateParams) => {
		setPendingConnection(params);
		setRightDockMode('catalog');
	}, []);

	const handleUpdateNode = (updatedNode: WorkflowNode) => {
		const originalData = nodesRef.current.find((item) => item.id === updatedNode.id)?.data.nodeData;
		if (
			updatedNode.type === 'deskmation.merge' &&
			isWorkflowNode(originalData) &&
			(getNodeInputs(undefined, updatedNode).length <
				getNodeInputs(undefined, originalData).length ||
				(updatedNode.parameters.mode ?? 'append') !== (originalData.parameters.mode ?? 'append'))
		) {
			const count = getNodeInputs(undefined, updatedNode).length;
			if (
				edges.some(
					(edge) =>
						edge.target === updatedNode.id &&
						Number(edge.targetHandle?.match(/^input-(\d+)$/)?.[1] ?? 0) >= count,
				)
			) {
				setNodeError(t('propertyPanel.disconnectMergeInputs', { count }));
				return;
			}
		}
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

		setSelectedNodeId(updatedNode.id);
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
		setSelectedNodeId(restored.id);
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

			let newNodeData: WorkflowNode = {
				id: newId,
				name: desc?.name || 'New Node',
				type: nodeType,
				typeVersion: desc?.defaultVersion ?? 1,
				position: finalPos,
				parameters: getDefaultParameters(desc?.properties ?? []),
			};
			if (databaseTypeForNode(nodeType)) newNodeData = useDatabaseConnection(newNodeData, '');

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

	return {
		workflow,
		workflowNodes,
		setWorkflow,
		descriptors,
		setDescriptors,
		nodes,
		setNodes,
		nodesRef,
		edges,
		selectedNode,
		rightDockMode,
		setRightDockMode,
		nodeEditorOpen,
		nodeError,
		setNodeError,
		switchUndo,
		pendingConnection,
		setPendingConnection,
		canvasRef,
		flowRef,
		workflowRevision,
		workflowRevisionRef,
		selectedResultSignature,
		loadWorkflow: loadWorkflowToCanvas,
		getSerializedWorkflow,
		onBeforeDelete,
		onNodesChange,
		onEdgesChange,
		onConnect,
		onNodeClick,
		handlePaneClick,
		handleCloseDetails,
		handleOpenNode,
		handleConnectToCreate,
		handleUpdateNode,
		handleUpgradeSwitch,
		handleUndoSwitch,
		handleAddNode,
	};
}
