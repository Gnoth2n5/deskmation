import { t } from '../i18n';
import { Button } from './ui/Button';
import React, { useEffect, useId, useRef, useState } from 'react';
import {
	ArrowLeft,
	Check,
	Copy,
	Download,
	Ellipsis,
	Pencil,
	Play,
	Save,
	Square,
	Upload,
} from 'lucide-react';

interface HeaderProps {
	onPublish?: () => Promise<void>;
	onHistory?: () => void;
	errorWorkflowId?: string;
	errorWorkflows?: { id: string; name: string }[];
	onErrorWorkflowChange?: (id: string) => void;
	workflowName: string;
	workflowRevision: object;
	isActive: boolean;
	isPersisting: boolean;
	onNameChange: (name: string) => void;
	onToggleActive: () => void | Promise<void>;
	onRun: () => void | Promise<void>;
	onCancelRun?: () => void | Promise<void>;
	onSave: () => Promise<void>;
	onBackToDashboard?: () => void | Promise<void>;
	isRunning: boolean;
	onExport: () => void;
	onImport: (content: string) => Promise<void>;
	onDuplicate: () => Promise<void>;
}

export const Header: React.FC<HeaderProps> = ({
	onPublish,
	onHistory,
	errorWorkflowId = '',
	errorWorkflows = [],
	onErrorWorkflowChange,
	workflowName,
	workflowRevision,
	isActive,
	isPersisting,
	onNameChange,
	onToggleActive,
	onRun,
	onCancelRun,
	onSave,
	onBackToDashboard,
	isRunning,
	onExport,
	onImport,
	onDuplicate,
}) => {
	const importRef = useRef(onImport);
	importRef.current = onImport;
	const revisionRef = useRef(workflowRevision);
	revisionRef.current = workflowRevision;
	const menuId = useId();
	const nameRef = useRef<HTMLInputElement>(null);
	const fileInputRef = useRef<HTMLInputElement>(null);
	const menuRef = useRef<HTMLDivElement>(null);
	const menuButtonRef = useRef<HTMLButtonElement>(null);
	const menuContainerRef = useRef<HTMLDivElement>(null);
	const focusLastItem = useRef(false);
	const savingRef = useRef(false);
	const savedTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
	const [menuOpen, setMenuOpen] = useState(false);
	const [saved, setSaved] = useState(false);
	const [saving, setSaving] = useState(false);
	const [error, setError] = useState('');

	useEffect(() => () => clearTimeout(savedTimer.current), []);
	useEffect(() => setSaved(false), [workflowRevision]);

	useEffect(() => {
		if (!menuOpen) return;
		const items = menuRef.current?.querySelectorAll<HTMLButtonElement>(
			'[role="menuitem"]:not(:disabled)',
		);
		items?.[focusLastItem.current ? items.length - 1 : 0]?.focus();
		const dismissOutside = (event: PointerEvent) => {
			if (
				event.target instanceof window.Node &&
				!menuContainerRef.current?.contains(event.target)
			) {
				setMenuOpen(false);
			}
		};
		const dismissEscape = (event: KeyboardEvent) => {
			if (event.key === 'Escape') {
				event.preventDefault();
				event.stopPropagation();
				setMenuOpen(false);
				menuButtonRef.current?.focus();
			}
		};
		document.addEventListener('pointerdown', dismissOutside);
		document.addEventListener('keydown', dismissEscape, true);
		return () => {
			document.removeEventListener('pointerdown', dismissOutside);
			document.removeEventListener('keydown', dismissEscape, true);
		};
	}, [menuOpen]);

	const runAction = async (action: () => void | Promise<void>, message: string) => {
		setError('');
		try {
			await action();
		} catch {
			setError(message);
		}
	};

	const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
		const file = event.target.files?.[0];
		event.target.value = '';
		if (!file) return;
		await runAction(async () => {
			const content = await file.text();
			await importRef.current(content);
		}, "The file couldn't be imported. Check that you can read it and choose a workflow JSON file.");
	};

	const handleSave = async () => {
		if (savingRef.current) return;
		const revision = revisionRef.current;
		savingRef.current = true;
		setSaving(true);
		setSaved(false);
		setError('');
		clearTimeout(savedTimer.current);
		try {
			await onSave();
			setSaved(revisionRef.current === revision);
			savedTimer.current = setTimeout(() => setSaved(false), 2000);
		} catch {
			setError(t('header.theWorkflowCouldnTBeSavedCheckLocalStorage'));
		} finally {
			savingRef.current = false;
			setSaving(false);
		}
	};

	const selectMenuItem = (action: () => void) => {
		setMenuOpen(false);
		menuButtonRef.current?.focus();
		action();
	};

	const handleMenuKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
		if (event.key === 'Tab') {
			setMenuOpen(false);
			return;
		}
		if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return;
		event.preventDefault();
		const items = Array.from(
			menuRef.current?.querySelectorAll<HTMLButtonElement>('[role="menuitem"]:not(:disabled)') ??
				[],
		);
		if (!items.length) return;
		const current = items.findIndex((item) => item === document.activeElement);
		const next =
			event.key === 'Home'
				? 0
				: event.key === 'End'
					? items.length - 1
					: (current + (event.key === 'ArrowUp' ? -1 : 1) + items.length) % items.length;
		items[next].focus();
	};

	return (
		<header className="relative z-30 h-14 shrink-0 border-b border-slate-800 bg-slate-950/80 backdrop-blur-md px-5 flex items-center gap-3 select-none">
			{onBackToDashboard && (
				<Button
					variant="secondary"
					size="sm"
					type="button"
					disabled={isRunning || saving || isPersisting}
					onClick={() =>
						void runAction(
							onBackToDashboard,
							"The workflow couldn't be saved. Try Save again before leaving the editor.",
						)
					}
					aria-label={t('header.backToWorkflows')}
					title={t('header.backToWorkflows')}
				>
					<ArrowLeft className="w-3.5 h-3.5" aria-hidden="true" />
					<span>{t('header.workflows')}</span>
				</Button>
			)}
			<input
				ref={nameRef}
				type="text"
				value={workflowName}
				aria-label={t('header.workflowName')}
				title={workflowName}
				onChange={(event) => onNameChange(event.target.value)}
				onBlur={() => {
					if (!workflowName.trim()) onNameChange('Untitled workflow');
				}}
				className="min-w-0 flex-1 truncate bg-transparent text-slate-300 hover:text-white focus:text-white font-medium text-sm px-2 py-1 rounded hover:bg-slate-900 focus:bg-slate-900 border border-transparent focus:border-slate-700 outline-none transition-all"
			/>
			<Button
				variant="secondary"
				size="sm"
				type="button"
				role="switch"
				aria-label={t('header.activateWorkflow')}
				aria-checked={isActive}
				disabled={saving || isPersisting}
				onClick={() =>
					void runAction(
						onToggleActive,
						"The active status couldn't be saved. Check local storage and try again.",
					)
				}
				title={
					isActive
						? t('header.deactivateBackgroundTriggers')
						: t('header.activateBackgroundTriggers')
				}
			>
				<span
					aria-hidden="true"
					className={`w-2 h-2 rounded-full ${isActive ? 'bg-emerald-400' : 'bg-slate-600'}`}
				/>
				<span>{isActive ? t('header.active') : t('header.inactive')}</span>
			</Button>
			<div className="shrink-0 flex items-center gap-2">
				{onErrorWorkflowChange && (
					<select
						className="form-input workflow-error-select"
						aria-label={t('header.errorWorkflow')}
						title={t('header.errorWorkflowHelp')}
						value={errorWorkflowId}
						disabled={isRunning || isPersisting}
						onChange={(event) => onErrorWorkflowChange(event.target.value)}
					>
						<option value="">{t('header.noErrorWorkflow')}</option>
						{errorWorkflows.map((item) => (
							<option value={item.id} key={item.id}>
								{item.name}
							</option>
						))}
						{errorWorkflowId && !errorWorkflows.some((item) => item.id === errorWorkflowId) && (
							<option value={errorWorkflowId}>{errorWorkflowId}</option>
						)}
					</select>
				)}
				<input
					type="file"
					ref={fileInputRef}
					onChange={handleFileChange}
					accept=".json,application/json"
					aria-label={t('header.importWorkflowJsonFile')}
					className="hidden"
				/>
				<Button
					variant="primary"
					size="sm"
					loading={saving}
					type="button"
					onClick={() => void handleSave()}
					disabled={saving || isPersisting}
					aria-label={t('header.saveWorkflow')}
				>
					{saved ? (
						<Check className="w-3.5 h-3.5" aria-hidden="true" />
					) : (
						<Save className="w-3.5 h-3.5" aria-hidden="true" />
					)}
					<span aria-live="polite">
						{saving ? t('header.saving') : saved ? t('header.saved') : t('header.save')}
					</span>
				</Button>
				{onHistory && (
					<Button size="sm" variant="ghost" disabled={isPersisting} onClick={onHistory}>
						{t('versions.title')}
					</Button>
				)}
				{onPublish && (
					<Button
						size="sm"
						variant="secondary"
						disabled={isPersisting || saving}
						onClick={() => void runAction(onPublish, t('versions.publishFailed'))}
					>
						{t('versions.publish')}
					</Button>
				)}
				{isRunning ? (
					<Button
						variant="danger"
						size="sm"
						type="button"
						onClick={() =>
							onCancelRun &&
							void runAction(onCancelRun, "The workflow couldn't be stopped. Try Stop again.")
						}
						aria-label={t('header.stopWorkflow')}
					>
						<Square className="w-3.5 h-3.5 fill-current" aria-hidden="true" />
						<span>{t('header.stopWorkflow')}</span>
					</Button>
				) : (
					<Button
						variant="primary"
						size="sm"
						type="button"
						onClick={() =>
							void runAction(
								onRun,
								"The workflow couldn't be tested. Check the connection and try again.",
							)
						}
						aria-label={t('header.testWorkflow')}
					>
						<Play className="w-3.5 h-3.5 fill-current" aria-hidden="true" />
						<span>{t('header.testWorkflow')}</span>
					</Button>
				)}
				<div ref={menuContainerRef} className="relative">
					<Button
						variant="ghost"
						size="icon"
						ref={menuButtonRef}
						type="button"
						aria-label={t('header.workflowMenu')}
						title={t('header.workflowMenu')}
						aria-haspopup="menu"
						aria-expanded={menuOpen}
						aria-controls={menuOpen ? menuId : undefined}
						onClick={() => {
							focusLastItem.current = false;
							setMenuOpen((open) => !open);
						}}
						onKeyDown={(event) => {
							if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
								event.preventDefault();
								focusLastItem.current = event.key === 'ArrowUp';
								setMenuOpen(true);
							}
						}}
					>
						<Ellipsis className="w-4 h-4" aria-hidden="true" />
					</Button>
					{menuOpen && (
						<div
							ref={menuRef}
							id={menuId}
							role="menu"
							aria-label={t('header.workflowActions')}
							onKeyDown={handleMenuKeyDown}
							className="absolute right-0 top-full mt-2 w-56 rounded-lg border border-slate-700 bg-slate-900 p-1 shadow-xl"
						>
							<Button
								variant="ghost"
								size="sm"
								className="w-full justify-start text-left"
								type="button"
								role="menuitem"
								tabIndex={-1}
								disabled={isRunning || saving || isPersisting}
								onClick={() => selectMenuItem(() => fileInputRef.current?.click())}
							>
								<Upload className="w-3.5 h-3.5" aria-hidden="true" />
								{t('header.importWorkflowJson')}
							</Button>
							<Button
								variant="ghost"
								size="sm"
								className="w-full justify-start text-left"
								type="button"
								role="menuitem"
								tabIndex={-1}
								onClick={() =>
									selectMenuItem(
										() =>
											void runAction(
												onExport,
												"The workflow couldn't be exported. Try Export again.",
											),
									)
								}
							>
								<Download className="w-3.5 h-3.5" aria-hidden="true" />
								{t('header.exportWorkflowJson')}
							</Button>
							<Button
								variant="ghost"
								size="sm"
								className="w-full justify-start text-left"
								type="button"
								role="menuitem"
								tabIndex={-1}
								onClick={() =>
									selectMenuItem(() => {
										nameRef.current?.focus();
										nameRef.current?.select();
									})
								}
							>
								<Pencil className="w-3.5 h-3.5" aria-hidden="true" />
								{t('header.renameWorkflow')}
							</Button>
							<Button
								variant="ghost"
								size="sm"
								className="w-full justify-start text-left"
								type="button"
								role="menuitem"
								tabIndex={-1}
								disabled={isRunning || saving || isPersisting}
								onClick={() =>
									selectMenuItem(
										() =>
											void runAction(
												onDuplicate,
												"The workflow couldn't be duplicated. Check local storage and try again.",
											),
									)
								}
							>
								<Copy className="w-3.5 h-3.5" aria-hidden="true" />
								{t('header.duplicateWorkflow')}
							</Button>
						</div>
					)}
				</div>
			</div>
			{error && (
				<div
					role="alert"
					className="absolute top-full inset-x-0 flex items-center justify-between gap-3 border-b border-rose-800 bg-slate-950 px-5 py-2 text-xs text-rose-300"
				>
					<span>{error}</span>
					<Button
						variant="ghost"
						size="sm"
						type="button"
						aria-label={t('header.dismissError')}
						onClick={() => setError('')}
					>
						{t('header.close')}
					</Button>
				</div>
			)}
		</header>
	);
};
