import type { Edge, Node } from '@xyflow/react';
import type { Workflow } from '../types/workflow';

export interface CanvasSnapshot {
	nodes: Node[];
	edges: Edge[];
	pinData: Workflow['pinData'];
}

export function getCanvasSnapshotKey(snapshot: CanvasSnapshot): string {
	return JSON.stringify([
		snapshot.pinData,
		snapshot.nodes.map((node) => [node.id, node.data.nodeData, node.position]),
		snapshot.edges.map((edge) => [
			edge.id,
			edge.source,
			edge.sourceHandle,
			edge.target,
			edge.targetHandle,
			edge.data,
		]),
	]);
}

// shortcut: History keeps 100 edits in memory, add persistence if undo must survive restart.
export class CanvasHistory {
	private past: CanvasSnapshot[] = [];
	private future: CanvasSnapshot[] = [];

	record(snapshot: CanvasSnapshot) {
		this.past.push(snapshot);
		if (this.past.length > 100) this.past.shift();
		this.future = [];
	}

	undo(current: CanvasSnapshot): CanvasSnapshot | undefined {
		const previous = this.past.pop();
		if (previous) this.future.push(current);
		return previous;
	}

	redo(current: CanvasSnapshot): CanvasSnapshot | undefined {
		const next = this.future.pop();
		if (next) this.past.push(current);
		return next;
	}

	clear() {
		this.past = [];
		this.future = [];
	}
}
