export interface BinaryData {
  fileName: string;
  mimeType: string;
  filePath: string;
  fileSize: number;
}

export interface Item {
  json: Record<string, any>;
  binary?: Record<string, BinaryData>;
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
  parameters: Record<string, any>;
  credentials?: Record<string, string>;
  disabled?: boolean;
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
  id: string;
  name: string;
  active: boolean;
  nodes: WorkflowNode[];
  connections: Connections;
  settings?: Record<string, any>;
  createdAt?: string;
  updatedAt?: string;
}

export interface NodeExecutionResult {
  nodeId: string;
  nodeName: string;
  status: 'success' | 'error' | 'running';
  executionTime: number; // in nanoseconds
  data?: Item[][]; // Mảng 2 chiều theo từng output port
  logs?: string[];
  error?: string;
}

export interface ExecutionResult {
  executionId: string;
  workflowId: string;
  status: 'running' | 'success' | 'error' | 'cancelled';
  startedAt: string;
  finishedAt: string;
  nodeResults: Record<string, NodeExecutionResult>;
  error?: string;
}

export interface ExecutionSummary {
  executionId: string;
  workflowId: string;
  workflowName?: string;
  status: 'running' | 'success' | 'error' | 'cancelled';
  startedAt: string;
  finishedAt: string;
  durationMs: number;
  error?: string;
}

export type DashboardTab = 'workflows' | 'executions' | 'credentials' | 'settings';

export type AppView = 'dashboard' | 'editor';

export interface PropertyOption {
  name: string;
  value: any;
  description?: string;
}

export interface DisplayOptions {
  show?: Record<string, any[]>;
  hide?: Record<string, any[]>;
}

export interface PropertyDefinition {
  name: string;
  displayName: string;
  type: string;
  default?: any;
  placeholder?: string;
  description?: string;
  required?: boolean;
  options?: PropertyOption[];
  displayOptions?: DisplayOptions;
}

export interface NodeDescriptor {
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
  data?: Record<string, any>;
  createdAt?: string;
  updatedAt?: string;
}
