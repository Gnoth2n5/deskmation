import React, { type ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { CredentialsModal } from '../../components/CredentialsModal';
import { Button, type ButtonProps } from '../../components/ui/Button';
import type { Credential } from '../../types/workflow';

const hooks = vi.hoisted(() => ({ values: [] as unknown[], index: 0 }));
vi.mock('react', async (importOriginal) => {
	const actual = await importOriginal<typeof import('react')>();
	return {
		...actual,
		useEffect: () => {},
		useRef: (initial: unknown) => ({ current: initial }),
		useState: (initial: unknown) => {
			const index = hooks.index++;
			if (!(index in hooks.values)) hooks.values[index] = initial;
			return [
				hooks.values[index],
				(value: unknown) => {
					hooks.values[index] = typeof value === 'function' ? value(hooks.values[index]) : value;
				},
			];
		},
	};
});

const credential: Credential = {
	id: 'test-credential',
	name: 'Test credential',
	type: 'httpBearerAuth',
	data: { token: 'fixture-token' },
};
const save = vi.fn();
const changed = vi.fn();
function findEditControls(tree: ReactNode): { disabled?: boolean }[] {
	if (!React.isValidElement<{ children?: ReactNode; disabled?: boolean }>(tree)) return [];
	const controls =
		tree.type === Button || tree.type === 'input' || tree.type === 'select' ? [tree.props] : [];
	for (const child of React.Children.toArray(tree.props.children))
		controls.push(...findEditControls(child));
	return controls;
}
function renderModal() {
	hooks.index = 0;
	const tree = CredentialsModal({ isOpen: true, onClose: vi.fn(), onCredentialsChange: changed });
	if (!React.isValidElement(tree)) throw new Error('The test credential modal did not render.');
	return tree;
}
function findSave(tree: ReactNode): ButtonProps | undefined {
	if (!React.isValidElement<{ children?: ReactNode }>(tree)) return;
	if (tree.type === Button && tree.props.children === 'Save credential') return tree.props;
	for (const child of React.Children.toArray(tree.props.children)) {
		const found = findSave(child);
		if (found) return found;
	}
}
function renderSave() {
	const props = findSave(renderModal());
	if (!props) throw new Error('The credential Save action did not render.');
	return props;
}
async function clickSave(props: ButtonProps) {
	await props.onClick?.({} as React.MouseEvent<HTMLButtonElement>);
}

beforeEach(() => {
	hooks.values = [[], [], credential, false, false, ''];
	hooks.index = 0;
	save.mockReset();
	changed.mockReset();
	vi.stubGlobal('window', { go: { main: { App: { SaveCredential: save } } } });
	vi.spyOn(console, 'error').mockImplementation(() => {});
	vi.useFakeTimers();
});
afterEach(() => {
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
	vi.useRealTimers();
});

describe('credential Save loading integration', () => {
	it('blocks repeat saves while pending and restores the action after success', async () => {
		let finish!: () => void;
		save.mockImplementation(
			() =>
				new Promise<void>((resolve) => {
					finish = resolve;
				}),
		);
		const pending = clickSave(renderSave());
		expect(save).toHaveBeenCalledWith(credential);
		const waiting = renderSave();
		expect(Button(waiting).props.disabled).toBe(true);
		expect(Button(waiting).props['aria-busy']).toBe(true);
		await clickSave(waiting);
		expect(save).toHaveBeenCalledOnce();
		finish();
		await pending;
		expect(hooks.values[4]).toBe(false);
		expect(hooks.values[2]).toBeNull();
		expect(changed).toHaveBeenCalledOnce();
	});

	it('restores Save after failure and retains the current credential and error feedback', async () => {
		save.mockRejectedValueOnce(new Error('Test storage failure'));
		await clickSave(renderSave());
		expect(hooks.values[2]).toBe(credential);
		expect(hooks.values[5]).toBe('Credential could not be saved. Try again.');
		expect(Button(renderSave()).props.disabled).toBe(false);
		expect(changed).not.toHaveBeenCalled();
		save.mockResolvedValueOnce(undefined);
		await clickSave(renderSave());
		expect(save).toHaveBeenCalledTimes(2);
		expect(hooks.values[2]).toBeNull();
	});

	it('keeps the name validation before setting saving state or calling persistence', async () => {
		hooks.values[2] = { ...credential, name: ' ' };
		await clickSave(renderSave());
		expect(save).not.toHaveBeenCalled();
		expect(hooks.values[4]).toBe(false);
	});

	it('disables dismissal and edit controls during Save and restores them after failure', async () => {
		hooks.values[1] = [
			{
				type: credential.type,
				displayName: 'Bearer authentication',
				description: 'Test authentication',
				properties: [{ name: 'token', displayName: 'Token', type: 'string' }],
			},
		];
		let fail!: (error: Error) => void;
		save.mockImplementation(
			() =>
				new Promise<void>((_resolve, reject) => {
					fail = reject;
				}),
		);
		const pending = clickSave(renderSave());
		const controls = findEditControls(renderModal());
		expect(controls.length).toBeGreaterThan(0);
		expect(controls.every((control) => control.disabled)).toBe(true);
		fail(new Error('Test storage failure'));
		await pending;
		expect(findEditControls(renderModal()).every((control) => !control.disabled)).toBe(true);
		expect(hooks.values[2]).toBe(credential);
	});
});
