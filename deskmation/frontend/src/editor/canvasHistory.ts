import type { Edge, Node } from '@xyflow/react';
import type { Workflow } from '../types/workflow';

export interface CanvasSnapshot {
	nodes: Node[];
	edges: Edge[];
	pinData: Workflow['pinData'];
}

function sameJSON(left: unknown, right: unknown): boolean {
	return left === right || JSON.stringify([left]) === JSON.stringify([right]);
}

export function isSameCanvasSnapshot(left: CanvasSnapshot, right: CanvasSnapshot): boolean {
	return (
		left === right ||
		(sameJSON(left.pinData, right.pinData) &&
			left.nodes.length === right.nodes.length &&
			left.edges.length === right.edges.length &&
			left.nodes.every((node, index) => {
				const previous = right.nodes[index];
				return (
					node.id === previous.id &&
					node.position.x === previous.position.x &&
					node.position.y === previous.position.y &&
					sameJSON(node.data.nodeData, previous.data.nodeData)
				);
			}) &&
			left.edges.every((edge, index) => {
				const previous = right.edges[index];
				return (
					edge.id === previous.id &&
					edge.source === previous.source &&
					edge.target === previous.target &&
					edge.sourceHandle === previous.sourceHandle &&
					edge.targetHandle === previous.targetHandle &&
					sameJSON(edge.data, previous.data)
				);
			}))
	);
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
