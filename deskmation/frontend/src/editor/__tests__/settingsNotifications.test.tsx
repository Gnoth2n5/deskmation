// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { beforeEach, afterEach, it, expect, vi } from 'vitest';
import { SettingsTab } from '../../components/dashboard/SettingsTab';

let root: Root;
let host: HTMLDivElement;
const notify = vi.fn(),
	tables = vi.fn();
function button() {
	const button = [...host.querySelectorAll('button')].find((button) =>
		button.textContent?.trim().startsWith('Test notification'),
	);
	if (!button) throw new Error('Missing notification test action');
	return button;
}
beforeEach(async () => {
	vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
	notify.mockReset().mockResolvedValue(undefined);
	tables.mockReset().mockResolvedValue([]);
	Object.defineProperty(window, 'go', {
		configurable: true,
		value: { main: { App: { Notify: notify, ListDataTables: tables } } },
	});
	host = document.createElement('div');
	document.body.append(host);
	root = createRoot(host);
	await act(async () => root.render(<SettingsTab workflows={[]} />));
});
afterEach(async () => {
	await act(async () => root.unmount());
	host.remove();
	vi.unstubAllGlobals();
});

it('shows delivery failures and restores the test action', async () => {
	notify.mockRejectedValue(new Error('Notifications are disabled'));
	await act(async () => button().click());
	expect(host.querySelector('[role="alert"]')?.textContent).toBe('Notifications are disabled');
	expect(button().disabled).toBe(false);
	expect(host.textContent).not.toContain('Notification sent.');
});
it('blocks repeated tests until the native call completes', async () => {
	let finish!: () => void;
	notify.mockReturnValue(
		new Promise<void>((resolve) => {
			finish = resolve;
		}),
	);
	await act(async () => button().click());
	expect(button().disabled).toBe(true);
	await act(async () => button().click());
	expect(notify).toHaveBeenCalledOnce();
	await act(async () => finish());
	expect(host.textContent).toContain('Notification sent.');
	expect(button().disabled).toBe(false);
});
it('explains a missing native bridge instead of silently doing nothing', async () => {
	Object.defineProperty(window.go.main.App, 'Notify', { configurable: true, value: undefined });
	await act(async () => button().click());
	expect(host.querySelector('[role="alert"]')?.textContent).toContain('Open the desktop app');
});
it('keeps the optional table editor collapsed and does not load its data', () => {
	expect(host.textContent).toContain('Optional local storage');
	expect(host.querySelector('details')?.open).toBe(false);
	expect(host.textContent).not.toContain('Create table');
	expect(tables).not.toHaveBeenCalled();
});
