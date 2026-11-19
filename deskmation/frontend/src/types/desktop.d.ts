/// <reference path="../../../../packages/workflow/src/types.d.ts" />
import type {
	Credential,
	CredentialSummary,
	CredentialTypeDescriptor,
	ExecutionResult,
	ExecutionSummary,
	Item,
	NodeDescriptor,
	Workflow,
} from './workflow';

declare global {
	interface Window {
		go: {
			main: {
				App: {
					GetStartupError?(): Promise<string>;
					GetAvailableNodes(): Promise<NodeDescriptor[]>;
					GetCredentialTypes(): Promise<CredentialTypeDescriptor[]>;
					ListCredentials(): Promise<CredentialSummary[]>;
					GetCredential(id: string): Promise<Credential>;
					SaveCredential(credential: Credential): Promise<void>;
					DeleteCredential(id: string): Promise<void>;
					GetDefaultWorkflow(): Promise<Workflow>;
					ListWorkflows(): Promise<Workflow[]>;
					GetWorkflow(id: string): Promise<Workflow>;
					SaveWorkflow(workflow: Workflow): Promise<void>;
					DeleteWorkflow(id: string): Promise<void>;
					ListExecutions(limit: number): Promise<ExecutionSummary[]>;
					GetExecution(id: string): Promise<ExecutionResult>;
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
