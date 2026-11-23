import { useState } from 'react';
import type { AppView, DashboardTab } from './types/workflow';
import { useWorkflowEditor } from './hooks/useWorkflowEditor';
import { useExecution } from './hooks/useExecution';
import { useWorkflows } from './hooks/useWorkflows';
import { Header } from './components/Header';
import { Canvas } from './components/Canvas';
import { RightDock } from './components/editor/RightDock';
import { DashboardLayout } from './components/dashboard/DashboardLayout';
import { NodeEditor } from './components/editor/NodeEditor';
import { Button } from './components/ui/Button';
import { t } from './i18n';
import { WorkflowHistory } from './components/WorkflowHistory';
import { ExecutionPause } from './components/ExecutionPause';

export default function App() {
	const [currentView, setCurrentView] = useState<AppView>('dashboard');
	const [activeDashboardTab, setActiveDashboardTab] = useState<DashboardTab>('workflows');
	const [historyOpen, setHistoryOpen] = useState(false);
	const editor = useWorkflowEditor(currentView === 'editor');
	const execution = useExecution(editor);
	const saved = useWorkflows(editor, execution, currentView, setCurrentView);
	const {
		workflow,
		workflowNodes,
		setWorkflow,
		nodes,
		edges,
		descriptors,
		selectedNode,
		rightDockMode,
		setRightDockMode,
		nodeEditorOpen,
		nodeError,
		switchUndo,
		canvasRef,
		flowRef,
		workflowRevision,
		selectedResultSignature,
		setPendingConnection,
		onBeforeDelete,
		onNodesChange,
		onEdgesChange,
		onConnect,
		onNodeClick,
		handlePaneClick,
		handleOpenNode,
		handleConnectToCreate,
		handleUpdateNode,
		handleUpgradeSwitch,
		handleUndoSwitch,
		handleAddNode,
	} = editor;
	const {
		isRunning,
		executionResult,
		setExecutionResult,
		resultSignatures,
		handleCancelWorkflow,
		handleRunWorkflow,
		handleRunNode,
		handleExecuteNode,
		handleCloseDetails,
	} = execution;
	const {
		workflows,
		isPersisting,
		startupError,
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
	} = saved;
	const { getSerializedWorkflow } = editor;
	const waitingUntil = nodes.find((node) => node.id === selectedNode?.id)?.data.waitingUntil;
	const executionPending =
		isRunning || executionResult?.status === 'waiting' || executionResult?.status === 'running';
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
				onLoadExecution={saved.handleLoadExecution}
				onConnectionsChange={execution.reset}
			/>
		);
	}

	// Render Canvas Editor View
	return (
		<div className="flex flex-col w-screen h-screen bg-slate-950 text-slate-100 overflow-hidden font-sans">
			<Header
				onPublish={window.go?.main?.App?.PublishWorkflow ? saved.handlePublishWorkflow : undefined}
				onHistory={
					window.go?.main?.App?.ListWorkflowVersions ? () => setHistoryOpen(true) : undefined
				}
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
				isRunning={executionPending}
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

							<ExecutionPause result={executionResult} onCancel={handleCancelWorkflow} />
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
			{historyOpen && (
				<WorkflowHistory
					workflowId={workflow.id}
					onClose={() => setHistoryOpen(false)}
					onRestore={saved.handleRestoreVersion}
				/>
			)}
			{nodeEditorOpen && selectedNode && (
				<NodeEditor
					workflow={getSerializedWorkflow()}
					execution={executionResult}
					key={selectedNode.id}
					node={selectedNode}
					descriptor={descriptors.find((item) => item.type === selectedNode.type)}
					result={executionResult?.nodeResults[selectedNode.id]}
					running={executionPending}
					waitingUntil={typeof waitingUntil === 'string' ? waitingUntil : undefined}
					stale={
						!!executionResult?.nodeResults[selectedNode.id] &&
						resultSignatures[selectedNode.id] !== selectedResultSignature
					}
					externalError={nodeError}
					workflowNodes={workflowNodes}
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
