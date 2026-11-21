import { useCallback, useEffect, useRef, useState } from 'react';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import type { ExecutionResult, WorkflowNode } from '../types/workflow';
import type { useWorkflowEditor } from './useWorkflowEditor';
import { getNodeInputSignature, getNodeResultSignature } from '../editor/executionData';
import { isWorkflowNode } from '../editor/workflowImport';
import { t } from '../i18n';

export function useExecution(editor: ReturnType<typeof useWorkflowEditor>) {
	const {
		getSerializedWorkflow,
		workflowRevisionRef,
		setNodes,
		setNodeError,
		handleOpenNode,
		nodesRef,
	} = editor;
	const [isRunning, setIsRunning] = useState(false);
	const [executionResult, setExecutionResult] = useState<ExecutionResult | null>(null);
	const [resultSignatures, setResultSignatures] = useState<Record<string, string>>({});
	const inputSignatures = useRef<Record<string, string>>({});
	const activeRequest = useRef<string | null>(null);
	const listeningRequest = useRef(false);
	const stepAction = useRef<(id: string) => void>(() => {});
	const handleCancelWorkflow = async () => {
		try {
			if (window.go?.main?.App?.CancelExecution) {
				await window.go.main.App.CancelExecution();
				if (
					(executionResult?.status === 'waiting' || executionResult?.status === 'running') &&
					window.go.main.App.GetExecution
				)
					loadData(await window.go.main.App.GetExecution(executionResult.executionId));
			}
		} catch (err) {
			console.error('Error cancelling workflow:', err);
			throw err;
		}
	};

	const handleRunWorkflow = async () => {
		let paused = false;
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
			if (!window.go?.main?.App) {
				throw new Error(t('app.theExecutionServiceIsUnavailable'));
			}
			const result: ExecutionResult = await (window.go.main.App.RunWorkflowWithRequest
				? window.go.main.App.RunWorkflowWithRequest(currentWf, requestId)
				: window.go.main.App.RunWorkflow(currentWf));
			if (workflowRevisionRef.current !== revision) return;
			paused = result.status === 'waiting';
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
							waitingUntil: nodeRes.waitingUntil,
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
					node.data.status === 'running' || (!paused && node.data.status === 'waiting')
						? { ...node, data: { ...node.data, status: undefined } }
						: node,
				),
			);
		}
	};

	const handleRunNode = async (selected: WorkflowNode, previous: boolean, listen = false) => {
		let paused = false;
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
			paused = next.status === 'waiting';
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
									waitingUntil: next.nodeResults[node.id].waitingUntil,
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
					node.data.status === 'running' || (!paused && node.data.status === 'waiting')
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

	const handleExecuteNode = useCallback((id: string) => stepAction.current(id), []);
	const handleCloseDetails = useCallback(() => {
		editor.handleCloseDetails();
		if (listeningRequest.current) void window.go?.main?.App?.CancelExecution().catch(() => {});
	}, [editor.handleCloseDetails]);
	const reset = useCallback(() => {
		setExecutionResult(null);
		setResultSignatures({});
		inputSignatures.current = {};
	}, []);
	const loadData = useCallback(
		(result: ExecutionResult) => {
			const snapshot = result.workflow;
			if (!snapshot) return;
			setExecutionResult(result);
			setResultSignatures(
				Object.fromEntries(
					Object.keys(result.nodeResults).map((id) => [id, getNodeResultSignature(snapshot, id)]),
				),
			);
			inputSignatures.current = Object.fromEntries(
				Object.keys(result.nodeResults).map((id) => [id, getNodeInputSignature(snapshot, id)]),
			);
			setNodes((prior) =>
				prior.map((node) => ({
					...node,
					data: {
						...node.data,
						status: result.nodeResults[node.id]?.status,
						outputCounts: result.nodeResults[node.id]?.data?.map((items) => items.length),
						waitingUntil: result.nodeResults[node.id]?.waitingUntil,
					},
				})),
			);
		},
		[setNodes],
	);
	useEffect(() => {
		if (
			(executionResult?.status !== 'waiting' && executionResult?.status !== 'running') ||
			!window.go?.main?.App?.GetExecution
		)
			return;
		let cancelled = false;
		const id = executionResult.executionId;
		const timer = setInterval(async () => {
			try {
				if (window.go.main.App.GetExecutionState) {
					const state = await window.go.main.App.GetExecutionState(id);
					if (
						state.status === executionResult.status &&
						state.wait?.resumeUrl === executionResult.checkpoint?.wait?.resumeUrl &&
						state.wait?.childExecutionId === executionResult.checkpoint?.wait?.childExecutionId
					)
						return;
				}
				const next = await window.go.main.App.GetExecution(id);
				if (
					!cancelled &&
					(next.status !== executionResult.status ||
						next.checkpoint?.wait?.resumeUrl !== executionResult.checkpoint?.wait?.resumeUrl ||
						next.checkpoint?.wait?.childExecutionId !==
							executionResult.checkpoint?.wait?.childExecutionId)
				)
					loadData(next);
			} catch (error) {
				if (!cancelled)
					setNodeError(error instanceof Error ? error.message : t('executionsTab.refreshFailed'));
			}
		}, 1000);
		return () => {
			cancelled = true;
			clearInterval(timer);
		};
	}, [
		executionResult?.executionId,
		executionResult?.status,
		executionResult?.checkpoint?.wait?.resumeUrl,
		executionResult?.checkpoint?.wait?.childExecutionId,
		loadData,
	]);
	return {
		isRunning,
		executionResult,
		setExecutionResult,
		resultSignatures,
		handleCancelWorkflow,
		handleRunWorkflow,
		handleRunNode,
		handleExecuteNode,
		handleCloseDetails,
		reset,
		loadData,
	};
}
