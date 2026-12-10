/// <reference path="../../../../packages/workflow/src/types.d.ts" />
import type {
	Credential,
	CredentialSummary,
	CredentialTypeDescriptor,
	ExecutionResult,
	ExecutionSummary,
	Item,
	NodeDescriptor,
	WorkflowNode,
	Workflow,
	DataTable,
	DataRow,
	WorkflowVersion,
	ExpressionPreviewRequest,
} from './workflow';

declare global {
	interface Window {
		go: {
			main: {
				App: {
					GetStartupError?(): Promise<string>;
					GetWebhookBaseURL?(): Promise<string>;
					ListDataTables?(): Promise<DataTable[]>;
					SaveDataTable(table: DataTable): Promise<DataTable>;
					DeleteDataTable(id: string): Promise<void>;
					RunDataTable(request: {
						tableId: string;
						operation: string;
						rowId: string;
						values: Record<string, unknown>;
						filter: Record<string, unknown>;
						limit: number;
					}): Promise<DataRow[]>;
					CleanupBinaryFiles(days: number): Promise<number>;
					GetAvailableNodes(): Promise<NodeDescriptor[]>;
					GetCredentialTypes(): Promise<CredentialTypeDescriptor[]>;
					ListCredentials(): Promise<CredentialSummary[]>;
					GetCredential(id: string): Promise<Credential>;
					SaveCredential(credential: Credential): Promise<void>;
					TestDatabaseConnection?(credential: Credential): Promise<void>;
					GetNodeDatabaseConnection?(node: WorkflowNode): Promise<Credential>;
					DeleteCredential(id: string): Promise<void>;
					GetDefaultWorkflow(): Promise<Workflow>;
					ListWorkflows(): Promise<Workflow[]>;
					GetWorkflow(id: string): Promise<Workflow>;
					SaveWorkflow(workflow: Workflow): Promise<void>;
					SaveDraft?(workflow: Workflow): Promise<Workflow>;
					PublishWorkflow?(id: string, version: string): Promise<Workflow>;
					SetWorkflowActive?(id: string, active: boolean): Promise<Workflow>;
					ListWorkflowVersions?(id: string): Promise<WorkflowVersion[]>;
					GetWorkflowVersion?(id: string, version: string): Promise<Workflow>;
					RestoreWorkflowVersion?(id: string, version: string): Promise<Workflow>;
					DeleteWorkflow(id: string): Promise<void>;
					ListExecutions(limit: number): Promise<ExecutionSummary[]>;
					GetExecution(id: string): Promise<ExecutionResult>;
					GetExecutionState?(id: string): Promise<{
						executionId: string;
						status: ExecutionResult['status'];
						wait?: {
							nodeId: string;
							mode: string;
							until?: string;
							resumeUrl?: string;
							childExecutionId?: string;
						};
					}>;
					LoadExecution?(id: string): Promise<ExecutionResult>;
					RetryExecution?(
						id: string,
						useCurrent: boolean,
						requestId: string,
					): Promise<ExecutionResult>;
					CancelSavedExecution?(id: string): Promise<void>;
					PreviewExpression?(
						request: ExpressionPreviewRequest,
					): Promise<{ value: unknown; error?: string }>;
					ClearExecutions(): Promise<void>;
					RunWorkflow(workflow: Workflow): Promise<ExecutionResult>;
					RunWorkflowWithRequest?(workflow: Workflow, requestId: string): Promise<ExecutionResult>;
					RunNode(request: {
						workflow: Workflow;
						nodeId: string;
						inputData: Item[];
						runPrevious: boolean;
						requestId: string;
						sourceExecutionId?: string;
						previousOutputs?: Record<string, Item[][]>;
						inputSources?: {
							nodeId: string;
							outputIndex: number;
							inputIndex: number;
							data: Item[] | null;
						}[];
					}): Promise<ExecutionResult>;
					ListenForTrigger(request: {
						workflow: Workflow;
						nodeId: string;
						requestId: string;
					}): Promise<ExecutionResult>;
					CancelExecution(): Promise<void>;
					ChoosePath(kind: string): Promise<string>;
					OpenBinaryFile(path: string): Promise<void>;
					IsAutoStartEnabled(): Promise<boolean>;
					SetAutoStart(enabled: boolean): Promise<void>;
					Notify(title: string, message: string): Promise<void>;
					HideWindow(): Promise<void>;
					ShowWindow(): Promise<void>;
					QuitApp(): Promise<void>;
				};
			};
		};
	}
}
