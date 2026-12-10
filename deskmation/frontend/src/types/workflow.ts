export interface BinaryData {
	fileName: string;
	mimeType: string;
	filePath: string;
	fileSize: number;
	temporary?: boolean;
}

export interface DataTable {
	id: string;
	name: string;
	columns: { name: string; type: string }[];
}
export interface DataRow {
	id: string;
	values: Record<string, unknown>;
}

export interface Item {
	json: Record<string, unknown>;
	binary?: Record<string, BinaryData>;
	pairedItem?: { nodeId: string; outputIndex: number; itemIndex: number; runIndex: number }[];
}

export interface NodePosition {
	x: number;
	y: number;
}

export interface WorkflowNode {
	id: string;
	name: string;
	type: string;
	typeVersion: number;
	position: NodePosition;
	parameters: Record<string, unknown>;
	credentials?: Record<string, string>;
	disabled?: boolean;
	executeOnce?: boolean;
	retryOnFail?: boolean;
	maxTries?: number;
	waitBetweenTries?: number;
	onError?: string;
}

export interface ConnectionTarget {
	node: string;
	type: string;
	index: number;
}

// Cấu trúc connections chuẩn n8n:
// [sourceNodeId][connectionType][outputIndex] -> Array of ConnectionTarget
export type Connections = Record<string, Record<string, ConnectionTarget[][]>>;

export interface Workflow {
	versionId?: string;
	publishedVersionId?: string;
	id: string;
	name: string;
	active: boolean;
	nodes: WorkflowNode[];
	connections: Connections;
	settings?: Record<string, unknown>;
	pinData?: Record<string, Item[][]>;
	createdAt?: string;
	updatedAt?: string;
}

export interface WorkflowVersion {
	versionId: string;
	workflowId: string;
	name: string;
	createdAt: string;
	published: boolean;
}

export interface ExpressionPreviewRequest {
	inputSources?: NodeExecutionResult['inputSources'];
	expression: string;
	workflow: Workflow;
	nodeId: string;
	itemIndex: number;
	items: Item[];
	outputs: Record<string, Item[][]>;
	runOutputs?: Record<string, Item[][][]>;
	executionId?: string;
	manual?: boolean;
	resumeUrl?: string;
}

export interface NodeExecutionResult {
	runCount?: number;
	subExecutionId?: string;
	nodeId: string;
	nodeName: string;
	status: 'success' | 'error' | 'running' | 'waiting' | 'skipped' | 'ready' | 'cancelled';
	executionTime: number; // in nanoseconds
	data?: Item[][]; // Mảng 2 chiều theo từng output port
	logs?: string[];
	error?: string;
	errorData?: Record<string, unknown>;
	waitingUntil?: string;
	inputData?: Item[] | null;
	outputNames?: string[];
	inputSources?: { nodeId: string; outputIndex: number; inputIndex: number; data: Item[] | null }[];
	pinned?: boolean;
}

export interface ExecutionResult {
	workflow?: Workflow;
	triggerId?: string;
	triggerData?: Item[];
	manual?: boolean;
	retryOf?: string;
	runOutputs?: Record<string, Item[][][]>;
	checkpoint?: {
		wait?: {
			nodeId: string;
			mode: string;
			until?: string;
			resumeUrl?: string;
			childExecutionId?: string;
		};
	};
	parentExecutionId?: string;
	executionId: string;
	workflowId: string;
	status: 'running' | 'waiting' | 'success' | 'error' | 'cancelled';
	startedAt: string;
	finishedAt: string;
	nodeResults: Record<string, NodeExecutionResult>;
	error?: string;
}

export interface ExecutionSummary {
	executionId: string;
	workflowId: string;
	workflowName?: string;
	status: 'running' | 'waiting' | 'success' | 'error' | 'cancelled';
	startedAt: string;
	finishedAt: string;
	durationMs: number;
	error?: string;
}

export type DashboardTab = 'workflows' | 'executions' | 'credentials' | 'databases' | 'settings';

export type AppView = 'dashboard' | 'editor';

export interface PropertyOption {
	name: string;
	value: unknown;
	description?: string;
}

export interface DisplayOptions {
	show?: Record<string, unknown[]>;
	hide?: Record<string, unknown[]>;
}

export interface PropertyDefinition {
	name: string;
	displayName: string;
	type: string;
	default?: unknown;
	placeholder?: string;
	description?: string;
	required?: boolean;
	options?: PropertyOption[];
	displayOptions?: DisplayOptions;
	properties?: PropertyDefinition[];
	min?: number;
	max?: number;
	section?: string;
	row?: string;
	noExpression?: boolean;
}

export interface NodeDescriptor {
	inputs?: string[];
	defaultVersion?: number;
	type: string;
	name: string;
	category: 'trigger' | 'action' | 'logic';
	description: string;
	icon: string;
	outputs?: string[];
	supportedCredentials?: string[];
	properties?: PropertyDefinition[];
}

export interface CredentialSummary {
	id: string;
	name: string;
	type: string;
	createdAt: string;
	updatedAt: string;
}

export interface CredentialTypeDescriptor {
	type: string;
	displayName: string;
	description: string;
	properties: PropertyDefinition[];
}

export interface Credential {
	id: string;
	name: string;
	type: string;
	data?: Record<string, unknown>;
	createdAt?: string;
	updatedAt?: string;
}
