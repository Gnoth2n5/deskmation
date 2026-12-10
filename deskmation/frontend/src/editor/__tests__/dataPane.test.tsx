// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';
import { DataPane } from '../../components/editor/DataPane';

describe('execution data preview', () => {
	it('uses the output guidance when output is unavailable', () => {
		const html = renderToStaticMarkup(
			<DataPane title="Output" unknownText="Execute the node to see output" />,
		);
		expect(html).toContain('Execute the node to see output');
		expect(html).not.toContain('Input was not captured');
	});
	it('renders one page from 10,000 items', () => {
		const html = renderToStaticMarkup(
			<DataPane
				title="Input"
				items={Array.from({ length: 10000 }, (_, id) => ({ json: { id } }))}
			/>,
		);
		expect(html.match(/<tr>/g)).toHaveLength(51);
		expect(html).toContain('1 / 200');
	});
	it('uses read-only output paths and keeps input mapping actions', async () => {
		vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
		const container = document.createElement('div');
		document.body.append(container);
		const root = createRoot(container);
		const insert = vi.fn();
		try {
			await act(async () =>
				root.render(
					<>
						<DataPane title="Output" items={[{ json: { id: 1 } }]} />
						<DataPane title="Input" items={[{ json: { id: 1 } }]} onInsertField={insert} />
					</>,
				),
			);
			const output = container.querySelector('[aria-label="Output"]');
			const button = Array.from(output?.querySelectorAll('button') ?? []).find(
				(button) => button.textContent === 'Schema',
			);
			if (!button) throw new Error('Missing Schema control');
			await act(async () => button.click());
			expect(output?.querySelector('.schema-path')?.tagName).toBe('CODE');
			expect(output?.querySelector('button.schema-path')).toBeNull();
			const input = container.querySelector<HTMLButtonElement>(
				'[aria-label="Input"] button.schema-path',
			);
			if (!input) throw new Error('Missing input mapping action');
			await act(async () => input.click());
			expect(insert).toHaveBeenCalledWith('$json.id');
		} finally {
			await act(async () => root.unmount());
			container.remove();
			vi.unstubAllGlobals();
		}
	});
});
