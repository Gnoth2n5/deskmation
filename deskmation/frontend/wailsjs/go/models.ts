export namespace model {
	
	export class BinaryData {
	    fileName: string;
	    mimeType: string;
	    filePath: string;
	    fileSize: number;
	    temporary?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BinaryData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.mimeType = source["mimeType"];
	        this.filePath = source["filePath"];
	        this.fileSize = source["fileSize"];
	        this.temporary = source["temporary"];
	    }
	}
	export class ConnectionTarget {
	    node: string;
	    type: string;
	    index: number;
	
	    static createFrom(source: any = {}) {
	        return new ConnectionTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.node = source["node"];
	        this.type = source["type"];
	        this.index = source["index"];
	    }
	}
	export class Credential {
	    id: string;
	    name: string;
	    type: string;
	    data?: Record<string, any>;
	    dataEncrypted?: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Credential(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.data = source["data"];
	        this.dataEncrypted = source["dataEncrypted"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CredentialSummary {
	    id: string;
	    name: string;
	    type: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new CredentialSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DisplayOptions {
	    show?: Record<string, Array<any>>;
	    hide?: Record<string, Array<any>>;
	
	    static createFrom(source: any = {}) {
	        return new DisplayOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.show = source["show"];
	        this.hide = source["hide"];
	    }
	}
	export class PropertyOption {
	    name: string;
	    value: any;
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new PropertyOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.description = source["description"];
	    }
	}
	export class PropertyDefinition {
	    name: string;
	    displayName: string;
	    type: string;
	    default?: any;
	    placeholder?: string;
	    description?: string;
	    required?: boolean;
	    options?: PropertyOption[];
	    displayOptions?: DisplayOptions;
	    properties?: PropertyDefinition[];
	    min?: number;
	    max?: number;
	
	    static createFrom(source: any = {}) {
	        return new PropertyDefinition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.displayName = source["displayName"];
	        this.type = source["type"];
	        this.default = source["default"];
	        this.placeholder = source["placeholder"];
	        this.description = source["description"];
	        this.required = source["required"];
	        this.options = this.convertValues(source["options"], PropertyOption);
	        this.displayOptions = this.convertValues(source["displayOptions"], DisplayOptions);
	        this.properties = this.convertValues(source["properties"], PropertyDefinition);
	        this.min = source["min"];
	        this.max = source["max"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CredentialTypeDescriptor {
	    type: string;
	    displayName: string;
	    description: string;
	    properties: PropertyDefinition[];
	
	    static createFrom(source: any = {}) {
	        return new CredentialTypeDescriptor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.displayName = source["displayName"];
	        this.description = source["description"];
	        this.properties = this.convertValues(source["properties"], PropertyDefinition);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class InputSource {
	    nodeId: string;
	    outputIndex: number;
	    inputIndex: number;
	    data: Item[];
	
	    static createFrom(source: any = {}) {
	        return new InputSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodeId = source["nodeId"];
	        this.outputIndex = source["outputIndex"];
	        this.inputIndex = source["inputIndex"];
	        this.data = this.convertValues(source["data"], Item);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Item {
	    json: Record<string, any>;
	    binary?: Record<string, BinaryData>;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.json = source["json"];
	        this.binary = this.convertValues(source["binary"], BinaryData, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NodeExecutionResult {
	    runCount?: number;
	    subExecutionId?: string;
	    nodeId: string;
	    nodeName: string;
	    status: string;
	    executionTime: number;
	    data: Item[][];
	    errorData?: Record<string, any>;
	    logs?: string[];
	    error?: string;
	    outputNames?: string[];
	    inputData: Item[];
	    inputSources?: InputSource[];
	    pinned?: boolean;
	    waitingUntil?: string;
	
	    static createFrom(source: any = {}) {
	        return new NodeExecutionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runCount = source["runCount"];
	        this.subExecutionId = source["subExecutionId"];
	        this.nodeId = source["nodeId"];
	        this.nodeName = source["nodeName"];
	        this.status = source["status"];
	        this.executionTime = source["executionTime"];
	        this.data = this.convertValues(source["data"], Item);
	        this.errorData = source["errorData"];
	        this.logs = source["logs"];
	        this.error = source["error"];
	        this.outputNames = source["outputNames"];
	        this.inputData = this.convertValues(source["inputData"], Item);
	        this.inputSources = this.convertValues(source["inputSources"], InputSource);
	        this.pinned = source["pinned"];
	        this.waitingUntil = source["waitingUntil"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExecutionResult {
	    parentExecutionId?: string;
	    executionId: string;
	    workflowId: string;
	    status: string;
	    // Go type: time
	    startedAt: any;
	    // Go type: time
	    finishedAt: any;
	    nodeResults: Record<string, NodeExecutionResult>;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExecutionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.parentExecutionId = source["parentExecutionId"];
	        this.executionId = source["executionId"];
	        this.workflowId = source["workflowId"];
	        this.status = source["status"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.finishedAt = this.convertValues(source["finishedAt"], null);
	        this.nodeResults = this.convertValues(source["nodeResults"], NodeExecutionResult, true);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExecutionSummary {
	    executionId: string;
	    workflowId: string;
	    workflowName?: string;
	    status: string;
	    // Go type: time
	    startedAt: any;
	    // Go type: time
	    finishedAt: any;
	    durationMs: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExecutionSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.executionId = source["executionId"];
	        this.workflowId = source["workflowId"];
	        this.workflowName = source["workflowName"];
	        this.status = source["status"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.finishedAt = this.convertValues(source["finishedAt"], null);
	        this.durationMs = source["durationMs"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class Position {
	    x: number;
	    y: number;
	
	    static createFrom(source: any = {}) {
	        return new Position(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	    }
	}
	export class Node {
	    id: string;
	    name: string;
	    type: string;
	    typeVersion: number;
	    position: Position;
	    parameters: Record<string, any>;
	    credentials?: Record<string, string>;
	    disabled?: boolean;
	    executeOnce?: boolean;
	    retryOnFail?: boolean;
	    maxTries?: number;
	    waitBetweenTries?: number;
	    onError?: string;
	
	    static createFrom(source: any = {}) {
	        return new Node(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.typeVersion = source["typeVersion"];
	        this.position = this.convertValues(source["position"], Position);
	        this.parameters = source["parameters"];
	        this.credentials = source["credentials"];
	        this.disabled = source["disabled"];
	        this.executeOnce = source["executeOnce"];
	        this.retryOnFail = source["retryOnFail"];
	        this.maxTries = source["maxTries"];
	        this.waitBetweenTries = source["waitBetweenTries"];
	        this.onError = source["onError"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Workflow {
	    id: string;
	    name: string;
	    active: boolean;
	    nodes: Node[];
	    connections: Record<string, any>;
	    settings?: Record<string, any>;
	    pinData?: Record<string, Array<Array<Item>>>;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Workflow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.active = source["active"];
	        this.nodes = this.convertValues(source["nodes"], Node);
	        this.connections = source["connections"];
	        this.settings = source["settings"];
	        this.pinData = this.convertValues(source["pinData"], Array<Array<Item>>, true);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NodeExecutionRequest {
	    workflow?: Workflow;
	    nodeId: string;
	    inputData: Item[];
	    runPrevious: boolean;
	    requestId: string;
	    sourceExecutionId?: string;
	    previousOutputs?: Record<string, Array<Array<Item>>>;
	    inputSources?: InputSource[];
	
	    static createFrom(source: any = {}) {
	        return new NodeExecutionRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workflow = this.convertValues(source["workflow"], Workflow);
	        this.nodeId = source["nodeId"];
	        this.inputData = this.convertValues(source["inputData"], Item);
	        this.runPrevious = source["runPrevious"];
	        this.requestId = source["requestId"];
	        this.sourceExecutionId = source["sourceExecutionId"];
	        this.previousOutputs = this.convertValues(source["previousOutputs"], Array<Array<Item>>, true);
	        this.inputSources = this.convertValues(source["inputSources"], InputSource);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	

}

export namespace node {
	
	export class NodeDescriptor {
	    type: string;
	    name: string;
	    category: string;
	    description: string;
	    icon: string;
	    outputs: string[];
	    inputs?: string[];
	    supportedCredentials: string[];
	    defaultVersion?: number;
	    properties: model.PropertyDefinition[];
	
	    static createFrom(source: any = {}) {
	        return new NodeDescriptor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.icon = source["icon"];
	        this.outputs = source["outputs"];
	        this.inputs = source["inputs"];
	        this.supportedCredentials = source["supportedCredentials"];
	        this.defaultVersion = source["defaultVersion"];
	        this.properties = this.convertValues(source["properties"], model.PropertyDefinition);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

