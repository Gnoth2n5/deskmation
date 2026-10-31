export namespace model {
	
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
	export class Item {
	    json: Record<string, any>;
	    binary?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.json = source["json"];
	        this.binary = source["binary"];
	    }
	}
	export class NodeExecutionResult {
	    nodeId: string;
	    nodeName: string;
	    status: string;
	    executionTime: number;
	    data: Item[][];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new NodeExecutionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodeId = source["nodeId"];
	        this.nodeName = source["nodeName"];
	        this.status = source["status"];
	        this.executionTime = source["executionTime"];
	        this.data = this.convertValues(source["data"], Item);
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
	export class ExecutionResult {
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
	    disabled?: boolean;
	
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
	        this.disabled = source["disabled"];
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

}

export namespace nodes {
	
	export class NodeDescriptor {
	    type: string;
	    name: string;
	    category: string;
	    description: string;
	    icon: string;
	    outputs: string[];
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

