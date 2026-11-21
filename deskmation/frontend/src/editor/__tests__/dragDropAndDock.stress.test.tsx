import { describe, it, expect, vi } from 'vitest';
import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { Canvas, FlowCanvas } from '../../components/Canvas';

describe('canvas provider', () => {
	it('renders the real canvas with its provider', () => {
		const html = renderToStaticMarkup(
			<Canvas
				nodes={[]}
				edges={[]}
				descriptors={[]}
				onNodesChange={() => {}}
				onEdgesChange={() => {}}
				onConnect={() => {}}
				onNodeClick={() => {}}
			/>,
		);
		expect(html).toContain('react-flow');
	});
	it('requires the provider for canvas hooks', () => {
		expect(() =>
			renderToStaticMarkup(
				<FlowCanvas
					nodes={[]}
					edges={[]}
					onNodesChange={() => {}}
					onEdgesChange={() => {}}
					onConnect={() => {}}
					onNodeClick={() => {}}
				/>,
			),
		).toThrow();
	});
});
