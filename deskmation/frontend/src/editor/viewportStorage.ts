import type { Viewport } from '@xyflow/react';

export type ViewportState = Viewport;

export const DEFAULT_FIT_VIEW_OPTIONS = { minZoom: 0.2, maxZoom: 0.9, padding: 0.2 };

function isValidViewport(value: unknown): value is ViewportState {
	return (
		typeof value === 'object' &&
		value !== null &&
		'x' in value &&
		typeof value.x === 'number' &&
		Number.isFinite(value.x) &&
		'y' in value &&
		typeof value.y === 'number' &&
		Number.isFinite(value.y) &&
		'zoom' in value &&
		typeof value.zoom === 'number' &&
		Number.isFinite(value.zoom) &&
		value.zoom >= DEFAULT_FIT_VIEW_OPTIONS.minZoom &&
		value.zoom <= DEFAULT_FIT_VIEW_OPTIONS.maxZoom
	);
}

export function getWorkflowViewport(workflowId: string): ViewportState | null {
	if (!workflowId) return null;
	try {
		const value: unknown = JSON.parse(
			localStorage.getItem(`deskmation_viewport_${workflowId}`) ?? 'null',
		);
		return isValidViewport(value) ? { x: value.x, y: value.y, zoom: value.zoom } : null;
	} catch {
		return null;
	}
}

export function saveWorkflowViewport(workflowId: string, viewport: ViewportState): void {
	if (!workflowId || !isValidViewport(viewport)) return;
	try {
		localStorage.setItem(
			`deskmation_viewport_${workflowId}`,
			JSON.stringify({ x: viewport.x, y: viewport.y, zoom: viewport.zoom }),
		);
	} catch {
		// Viewport preferences must not interrupt editing when storage is unavailable.
	}
}

export function clearWorkflowViewport(workflowId: string): void {
	if (!workflowId) return;
	try {
		localStorage.removeItem(`deskmation_viewport_${workflowId}`);
	} catch {
		// Workflow deletion must still finish when storage is unavailable.
	}
}
