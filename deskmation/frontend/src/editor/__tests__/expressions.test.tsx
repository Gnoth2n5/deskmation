// @vitest-environment jsdom
import { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { DynamicForm } from '../../components/DynamicForm';
import { ExpressionContext } from '../../components/ExpressionField';
import type { ExpressionPreviewRequest } from '../../types/workflow';

let root: Root;
let container: HTMLDivElement;
const preview = vi.fn();
const context: Omit<ExpressionPreviewRequest, 'expression' | 'itemIndex'> = {
	workflow: { id: 'wf', name: 'Example', active: false, nodes: [], connections: {} },
	nodeId: 'target',
	items: [{ json: { count: 2 } }, { json: { count: 4 } }],
	outputs: {},
};
function Harness() {
	const [values, setValues] = useState<Record<string, unknown>>({ limit: 1 });
	return (
		<ExpressionContext.Provider value={context}>
			<DynamicForm
				properties={[{ name: 'limit', displayName: 'Limit', type: 'number', default: 1 }]}
				values={values}
				onChange={(key, value) => setValues((previous) => ({ ...previous, [key]: value }))}
			/>
		</ExpressionContext.Provider>
	);
}
function click(text: string) {
	const button = Array.from(container.querySelectorAll('button')).find(
		(button) => button.textContent === text,
	);
	if (!button) throw new Error(`Missing button ${text}`);
	button.click();
}
beforeEach(async () => {
	vi.useFakeTimers();
	preview.mockReset().mockResolvedValue({ value: 3 });
	vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
	Object.defineProperty(window, 'go', {
		configurable: true,
		value: { main: { App: { PreviewExpression: preview } } },
	});
	container = document.createElement('div');
	document.body.appendChild(container);
	root = createRoot(container);
	await act(async () => root.render(<Harness />));
});
afterEach(async () => {
	await act(async () => root.unmount());
	container.remove();
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

it('inserts an input field into a typed expression and requests its preview', async () => {
	await act(async () => click('Expression'));
	await act(async () => click('Insert field'));
	await act(async () => click('$json.count'));
	const input = container.querySelector('textarea');
	expect(input?.value).toBe('{{ $json.count }}');
	await act(async () => vi.advanceTimersByTimeAsync(300));
	expect(preview).toHaveBeenLastCalledWith(
		expect.objectContaining({
			expression: '{{ $json.count }}',
			itemIndex: 0,
			items: context.items,
		}),
	);
	expect(container.querySelector('.expression-preview')?.textContent).toBe('3');
	await act(async () => {
		const select = container.querySelector('select');
		if (!select) throw new Error('Missing item selector');
		select.value = '1';
		select.dispatchEvent(new Event('change', { bubbles: true }));
	});
	await act(async () => vi.advanceTimersByTimeAsync(300));
	expect(preview).toHaveBeenLastCalledWith(expect.objectContaining({ itemIndex: 1 }));
	await act(async () => click('Fixed'));
	expect(container.querySelector<HTMLInputElement>('input[type="number"]')?.value).toBe('1');
});

it('keeps the latest preview when an older request finishes later', async () => {
	let resolve!: (value: { value: number }) => void;
	preview
		.mockImplementationOnce(
			() =>
				new Promise((done) => {
					resolve = done;
				}),
		)
		.mockResolvedValue({ value: 20 });
	await act(async () => click('Expression'));
	await act(async () => vi.advanceTimersByTimeAsync(300));
	await act(async () => click('Insert field'));
	await act(async () => click('$json.count'));
	await act(async () => vi.advanceTimersByTimeAsync(300));
	await act(async () => resolve({ value: 999 }));
	expect(container.querySelector('.expression-preview')?.textContent).toBe('20');
});

it('focuses the new input after pointer activation and restores the fixed value', async () => {
	const expression = container.querySelector<HTMLButtonElement>(
		'[role="radio"][aria-checked="false"]',
	);
	if (!expression) throw new Error('Missing expression control');
	await act(async () =>
		expression.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 })),
	);
	await act(async () => vi.advanceTimersByTimeAsync(20));
	expect(document.activeElement).toBe(container.querySelector('textarea'));
	const fixed = container.querySelector<HTMLButtonElement>('[role="radio"][aria-checked="false"]');
	if (!fixed) throw new Error('Missing fixed control');
	await act(async () => fixed.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 })));
	await act(async () => vi.advanceTimersByTimeAsync(20));
	expect(document.activeElement).toBe(container.querySelector('input'));
	expect(container.querySelector('input')?.value).toBe('1');
});

it('keeps keyboard focus in the mode selector while changing the selected mode', async () => {
	const fixed = container.querySelector<HTMLButtonElement>('[role="radio"][aria-checked="true"]');
	if (!fixed) throw new Error('Missing mode control');
	await act(async () => {
		fixed.focus();
		fixed.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }));
	});
	await act(async () => vi.advanceTimersByTimeAsync(20));
	const selected = container.querySelector('[role="radio"][aria-checked="true"]');
	expect(selected?.textContent).toBe('Expression');
	expect(document.activeElement).toBe(selected);
	expect(selected?.getAttribute('tabindex')).toBe('0');
	expect(fixed.tabIndex).toBe(-1);
});
