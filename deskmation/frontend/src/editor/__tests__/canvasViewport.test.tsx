import React, { useEffect } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import type { ControlProps, ReactFlowProps, Viewport } from '@xyflow/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Canvas } from '../../components/Canvas';
import { getWorkflowViewport, saveWorkflowViewport } from '../viewportStorage';
import { MockLocalStorage } from '../../__tests__/e2e/test-helpers';

const captured = vi.hoisted(() => ({
	flow: null as ReactFlowProps | null,
	controls: null as ControlProps | null,
	getViewport: vi.fn<() => Viewport>(),
}));

vi.mock('react', async (importOriginal) => ({
	...(await importOriginal<typeof import('react')>()),
	useEffect: vi.fn(),
}));

vi.mock('@xyflow/react', () => ({
	ReactFlowProvider: ({ children }: React.PropsWithChildren) => children,
	ReactFlow: (props: ReactFlowProps) => {
		captured.flow = props;
		return props.children;
	},
	Controls: (props: ControlProps) => {
		captured.controls = props;
		return null;
	},
	Background: () => null,
	MiniMap: () => null,
	BackgroundVariant: { Dots: 'dots' },
	useReactFlow: () => ({ getViewport: captured.getViewport, screenToFlowPosition: vi.fn() }),
}));

vi.mock('../../nodes/CustomNode', () => ({
	CustomNode: () => null,
	NodeActionsContext: React.createContext({}),
}));

function renderCanvas(workflowId = 'wf') {
	renderToStaticMarkup(
		<Canvas
			workflowId={workflowId}
			nodes={[]}
			edges={[]}
			onNodesChange={vi.fn()}
			onEdgesChange={vi.fn()}
			onConnect={vi.fn()}
			onNodeClick={vi.fn()}
		/>,
	);
	if (!captured.flow) throw new Error('Canvas did not render');
	return captured.flow;
}

describe('canvas viewport lifecycle', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		vi.stubGlobal('localStorage', new MockLocalStorage());
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('fits a new workflow and the Controls action within the same zoom bounds', () => {
		const flow = renderCanvas();
		expect(flow.fitView).toBe(true);
		expect(flow.fitViewOptions).toEqual({ minZoom: 0.2, maxZoom: 0.9, padding: 0.2 });
		expect(captured.controls?.fitViewOptions).toEqual(flow.fitViewOptions);
		expect(flow.deleteKeyCode).toEqual(['Backspace', 'Delete']);
	});

	it('restores the saved viewport without fitting over it', () => {
		const viewport = { x: 123, y: -45, zoom: 0.6 };
		saveWorkflowViewport('wf', viewport);
		const flow = renderCanvas();
		expect(flow.defaultViewport).toEqual(viewport);
		expect(flow.fitView).toBe(false);
	});

	it('saves the viewport when a movement ends', () => {
		const viewport = { x: -200, y: 50, zoom: 0.4 };
		renderCanvas().onMoveEnd?.(null, viewport);
		expect(getWorkflowViewport('wf')).toEqual(viewport);
	});

	it('captures the current transform when the initialized canvas unmounts', () => {
		const viewport = { x: 380, y: -80, zoom: 0.5 };
		captured.getViewport.mockReturnValue(viewport);
		renderCanvas().onInit?.({} as Parameters<NonNullable<ReactFlowProps['onInit']>>[0]);
		const cleanup = vi.mocked(useEffect).mock.calls[0][0]();
		if (typeof cleanup !== 'function') throw new Error('Canvas did not register cleanup');
		cleanup();
		expect(getWorkflowViewport('wf')).toEqual(viewport);
	});

	it('does not replace a saved viewport during cleanup before initialization', () => {
		const viewport = { x: 123, y: -45, zoom: 0.6 };
		saveWorkflowViewport('wf', viewport);
		renderCanvas();
		const cleanup = vi.mocked(useEffect).mock.calls[0][0]();
		if (typeof cleanup !== 'function') throw new Error('Canvas did not register cleanup');
		cleanup();
		expect(captured.getViewport).not.toHaveBeenCalled();
		expect(getWorkflowViewport('wf')).toEqual(viewport);
	});
});
