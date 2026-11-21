import { useCallback, useEffect, useRef, useState } from 'react';
import type { Dispatch, SetStateAction } from 'react';
import type { Workflow, AppView } from '../types/workflow';
import type { useWorkflowEditor } from './useWorkflowEditor';
import type { useExecution } from './useExecution';
import { defaultWorkflow } from '../editor/defaultWorkflow';
import { parseWorkflowImport } from '../editor/workflowImport';
import { clearWorkflowViewport } from '../editor/viewportStorage';
import { localizeNode, t } from '../i18n';

export function useWorkflows(
	editor: ReturnType<typeof useWorkflowEditor>,
	execution: ReturnType<typeof useExecution>,
	currentView: AppView,
	setCurrentView: Dispatch<SetStateAction<AppView>>,
) {
	const { workflow, setWorkflow, getSerializedWorkflow, workflowRevisionRef, setDescriptors } =
		editor;
	const [workflows, setWorkflows] = useState<Workflow[]>([]);
	const workflowsRef = useRef(workflows);
	const persistencePending = useRef(false);
	const [isPersisting, setIsPersisting] = useState(false);
	const [startupError, setStartupError] = useState('');
	useEffect(() => {
		workflowsRef.current = workflows;
	}, [workflows]);
	const refreshWorkflowsList = useCallback(async () => {
		try {
			if (window.go?.main?.App?.ListWorkflows) {
				const list = await window.go.main.App.ListWorkflows();
				if (list && list.length > 0) {
					setWorkflows(list);
					return list;
				} else {
					const def = await window.go.main.App.GetDefaultWorkflow();
					if (def) {
						setWorkflows([def]);
						return [def];
					}
				}
			} else {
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

	useEffect(() => {
		async function initData() {
			try {
				if (window.go?.main?.App) {
					const error = await window.go.main.App.GetStartupError?.();
					if (error) {
						setStartupError(error);
						return;
					}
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

	const persistWorkflow = async (
		savedWorkflow: Workflow,
		afterSave?: (stored: Workflow) => Promise<Workflow>,
	) => {
		if (persistencePending.current) {
			throw new Error(t('app.waitForTheCurrentSaveAndTryAgain'));
		}
		persistencePending.current = true;
		setIsPersisting(true);
		try {
			let stored = savedWorkflow;
			if (window.go?.main?.App?.SaveDraft) {
				stored = await window.go.main.App.SaveDraft(savedWorkflow);
			} else if (window.go?.main?.App?.SaveWorkflow) {
				await window.go.main.App.SaveWorkflow(savedWorkflow);
			}
			if (afterSave) stored = await afterSave(stored);
			const next = [stored, ...workflowsRef.current.filter((item) => item.id !== savedWorkflow.id)];
			if (!window.go?.main?.App?.SaveWorkflow) {
				localStorage.setItem('deskmation_workflows', JSON.stringify(next));
			}
			workflowsRef.current = next;
			setWorkflows(next);
			return stored;
		} finally {
			persistencePending.current = false;
			setIsPersisting(false);
		}
	};

	const handleOpenWorkflow = useCallback(
		(wf: Workflow) => {
			editor.loadWorkflow(wf);
			execution.reset();
			setCurrentView('editor');
		},
		[editor.loadWorkflow, execution.reset, setCurrentView],
	);
	const handleOpenWorkflowById = async (workflowId: string) => {
		const found = workflows.find((w) => w.id === workflowId);
		if (found) {
			handleOpenWorkflow(found);
			return;
		}
		try {
			if (window.go?.main?.App?.GetWorkflow) {
				const wf = await window.go.main.App.GetWorkflow(workflowId);
				if (wf) {
					handleOpenWorkflow(wf);
				}
			}
		} catch (err) {
			console.error('Failed to open workflow by ID:', err);
		}
	};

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
			if (window.go?.main?.App?.SaveWorkflow) {
				await window.go.main.App.SaveWorkflow(newWf);
			}
			setWorkflows((prev) => [newWf, ...prev]);
			handleOpenWorkflow(newWf);
		} catch (err) {
			console.error('Failed to create workflow:', err);
		}
	};

	const handleDeleteWorkflow = async (id: string) => {
		try {
			if (window.go?.main?.App?.DeleteWorkflow) {
				await window.go.main.App.DeleteWorkflow(id);
			}
			setWorkflows((prev) => prev.filter((w) => w.id !== id));
			clearWorkflowViewport(id);
		} catch (err) {
			console.error('Failed to delete workflow:', err);
		}
	};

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

	const handleToggleWorkflowActive = async (wf: Workflow) => {
		const updated: Workflow = {
			...wf,
			active: !wf.active,
			updatedAt: new Date().toISOString(),
		};

		try {
			if (window.go?.main?.App?.SaveWorkflow) {
				await window.go.main.App.SaveWorkflow(updated);
			}
			setWorkflows((prev) => prev.map((w) => (w.id === updated.id ? updated : w)));
			if (workflow.id === updated.id) {
				setWorkflow((previous) => ({
					...previous,
					active: updated.active,
					updatedAt: updated.updatedAt,
				}));
			}
		} catch (err) {
			console.error('Failed to toggle workflow active:', err);
		}
	};

	const handleSaveWorkflow = async () => {
		const currentWf = getSerializedWorkflow();
		const stored = await persistWorkflow(currentWf);
		setWorkflow((previous) =>
			previous.id === stored.id
				? {
						...previous,
						active: stored.active,
						updatedAt: stored.updatedAt,
						versionId: stored.versionId,
						publishedVersionId: stored.publishedVersionId,
					}
				: previous,
		);
	};

	const handlePublishWorkflow = async () => {
		const stored = await persistWorkflow(
			{ ...getSerializedWorkflow(), active: true },
			async (snapshot) => {
				return (
					(await window.go?.main?.App?.PublishWorkflow?.(snapshot.id, snapshot.versionId ?? '')) ??
					snapshot
				);
			},
		);
		setWorkflow((previous) =>
			previous.id === stored.id
				? {
						...previous,
						active: stored.active,
						versionId: stored.versionId,
						publishedVersionId: stored.publishedVersionId,
						updatedAt: stored.updatedAt,
					}
				: previous,
		);
	};

	const handleRestoreVersion = async (version: string) => {
		const revision = workflowRevisionRef.current;
		const restored = await persistWorkflow(getSerializedWorkflow(), async (snapshot) => {
			if (!window.go?.main?.App?.RestoreWorkflowVersion) throw new Error(t('versions.unavailable'));
			return window.go.main.App.RestoreWorkflowVersion(snapshot.id, version);
		});
		if (revision !== workflowRevisionRef.current) throw new Error(t('versions.editsChanged'));
		handleOpenWorkflow(restored);
	};

	const handleLoadExecution = async (id: string) => {
		const revision = workflowRevisionRef.current;
		if (currentView === 'editor') await handleSaveWorkflow();
		if (!window.go?.main?.App?.LoadExecution) throw new Error(t('executionsTab.loadUnavailable'));
		const result = await window.go.main.App.LoadExecution(id);
		if (revision !== workflowRevisionRef.current) throw new Error(t('versions.editsChanged'));
		if (!result.workflow) throw new Error(t('executionsTab.noSnapshot'));
		editor.loadWorkflow(result.workflow);
		execution.loadData(result);
		setCurrentView('editor');
	};

	const handleBackToDashboard = async () => {
		const revision = workflowRevisionRef.current;
		await handleSaveWorkflow();
		await refreshWorkflowsList();
		if (revision !== workflowRevisionRef.current) {
			throw new Error(t('app.theWorkflowChangedDuringSaveSaveYourCurrentWork'));
		}
		setCurrentView('dashboard');
	};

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
			const savedImport = await persistWorkflow(imported);
			if (currentView === 'editor' && revision !== workflowRevisionRef.current) {
				alert(t('app.theWorkflowChangedDuringImportSaveYourCurrentWork'));
				return;
			}
			handleOpenWorkflow(savedImport);
		} catch {
			alert(t('app.theWorkflowCouldnTBeImportedYourCurrentWorkflow'));
		}
	};

	const handleToggleActiveInEditor = async () => {
		const updated = { ...getSerializedWorkflow(), active: !workflow.active };
		const stored = await persistWorkflow(updated, async (snapshot) => {
			if (updated.active)
				return (
					(await window.go?.main?.App?.PublishWorkflow?.(snapshot.id, snapshot.versionId ?? '')) ??
					snapshot
				);
			return (await window.go?.main?.App?.SetWorkflowActive?.(snapshot.id, false)) ?? snapshot;
		});
		setWorkflow((previous) => ({
			...previous,
			active: stored.active,
			updatedAt: stored.updatedAt,
			versionId: stored.versionId,
			publishedVersionId: stored.publishedVersionId,
		}));
	};

	return {
		workflows,
		isPersisting,
		startupError,
		refreshWorkflowsList,
		handleOpenWorkflow,
		handleOpenWorkflowById,
		handleCreateWorkflow,
		handleDeleteWorkflow,
		handleDuplicateWorkflow,
		handleToggleWorkflowActive,
		handleSaveWorkflow,
		handleBackToDashboard,
		handleExportWorkflow,
		handleImportWorkflow,
		handleToggleActiveInEditor,
		handlePublishWorkflow,
		handleRestoreVersion,
		handleLoadExecution,
	};
}
