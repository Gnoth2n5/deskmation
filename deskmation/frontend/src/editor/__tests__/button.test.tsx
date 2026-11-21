import { createRef } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';
import { Button } from '../../components/ui/Button';

describe('shared native Button', () => {
	it('defaults to a native button without submitting a form', () => {
		const control = Button({ children: 'Save' });
		expect(control.type).toBe('button');
		expect(control.props.type).toBe('button');
		expect(control.props.disabled).toBe(false);
		expect(renderToStaticMarkup(control)).toContain('type="button"');
	});

	it.each(['submit', 'reset', 'button'] as const)('preserves explicit %s form behavior', (type) => {
		const control = Button({ type, form: 'workflow-form', name: 'action', value: 'save' });
		expect(control.props).toMatchObject({
			type,
			form: 'workflow-form',
			name: 'action',
			value: 'save',
		});
	});

	it('passes native events and the React 19 ref to the intrinsic button', () => {
		const ref = createRef<HTMLButtonElement>();
		const onClick = vi.fn();
		const onKeyDown = vi.fn();
		const onFocus = vi.fn();
		const control = Button({
			ref,
			onClick,
			onKeyDown,
			onFocus,
			id: 'menu',
			title: 'Workflow menu',
			tabIndex: -1,
			role: 'menuitem',
			'aria-label': 'Export workflow',
			'aria-controls': 'workflow-menu',
		});
		expect(control.props).toMatchObject({
			ref,
			onClick,
			onKeyDown,
			onFocus,
			id: 'menu',
			title: 'Workflow menu',
			tabIndex: -1,
			role: 'menuitem',
			'aria-label': 'Export workflow',
			'aria-controls': 'workflow-menu',
		});
	});

	it.each([false, true])(
		'disables loading actions with disabled=%s and announces progress',
		(disabled) => {
			const control = Button({
				loading: true,
				disabled,
				children: 'Save',
				variant: 'danger',
				size: 'sm',
			});
			expect(control.props.disabled).toBe(true);
			expect(control.props['aria-busy']).toBe(true);
			const html = renderToStaticMarkup(control);
			expect(html).toContain('disabled=""');
			expect(html).toContain('aria-busy="true"');
			expect(html).toContain('role="status">Loading…');
			expect(html).toContain('aria-hidden="true"');
			expect(html).not.toMatch(/\s(?:loading|variant|size)=/);
		},
	);

	it('keeps native disabled and aria-busy values when loading ends', () => {
		expect(Button({ disabled: true, loading: false }).props.disabled).toBe(true);
		expect(Button({ loading: false, 'aria-busy': true }).props['aria-busy']).toBe(true);
		expect(renderToStaticMarkup(<Button loading={false}>Save</Button>)).not.toContain(
			'role="status"',
		);
	});

	it.each(['primary', 'secondary', 'danger', 'ghost'] as const)(
		'shares focus, disabled, and height tokens for %s',
		(variant) => {
			const control = Button({ variant, size: 'sm', className: 'w-full' });
			expect(control.props.className).toContain('h-8 px-3');
			expect(control.props.className).toContain('focus-visible:outline-indigo-400');
			expect(control.props.className).toContain('disabled:opacity-50');
			expect(control.props.className).toContain('enabled:hover:');
			expect(control.props.className).toContain('w-full');
		},
	);

	it('uses the requested token sizes and keeps icon actions labeled', () => {
		expect(Button({ size: 'md' }).props.className).toContain('h-9 px-4');
		const icon = Button({ size: 'icon', 'aria-label': 'Close' });
		expect(icon.props.className).toContain('h-8 w-8 p-0');
		expect(icon.props['aria-label']).toBe('Close');
	});

	it('replaces icon content during loading so the spinner fits the hit area', () => {
		const html = renderToStaticMarkup(
			<Button size="icon" loading aria-label="Edit credential">
				<svg data-testid="edit-icon" />
			</Button>,
		);
		expect(html).not.toContain('data-testid="edit-icon"');
		expect(html).toContain('aria-label="Edit credential"');
		expect(html).toContain('role="status">Loading…');
		expect(html.match(/<svg/g)).toHaveLength(1);
	});
});
