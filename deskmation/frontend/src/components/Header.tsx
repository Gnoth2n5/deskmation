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
			setError("The workflow couldn't be saved. Check local storage and try Save again.");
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
				<button
					type="button"
					disabled={isRunning || saving || isPersisting}
					onClick={() =>
						void runAction(
							onBackToDashboard,
							"The workflow couldn't be saved. Try Save again before leaving the editor.",
						)
					}
					aria-label="Back to workflows"
					title="Back to workflows"
					className="shrink-0 flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold text-slate-300 hover:text-white bg-slate-900 hover:bg-slate-800 border border-slate-800 transition-all cursor-pointer focus-visible:outline focus-visible:outline-indigo-400 disabled:opacity-50 disabled:cursor-not-allowed"
				>
					<ArrowLeft className="w-3.5 h-3.5" aria-hidden="true" />
					<span>Workflows</span>
				</button>
			)}
			<input
				ref={nameRef}
				type="text"
				value={workflowName}
				aria-label="Workflow name"
				title={workflowName}
				onChange={(event) => onNameChange(event.target.value)}
				onBlur={() => {
					if (!workflowName.trim()) onNameChange('Untitled workflow');
				}}
				className="min-w-0 flex-1 truncate bg-transparent text-slate-300 hover:text-white focus:text-white font-medium text-sm px-2 py-1 rounded hover:bg-slate-900 focus:bg-slate-900 border border-transparent focus:border-slate-700 outline-none transition-all"
			/>
			<button
				type="button"
				role="switch"
				aria-label="Activate workflow"
				aria-checked={isActive}
				disabled={saving || isPersisting}
				onClick={() =>
					void runAction(
						onToggleActive,
						"The active status couldn't be saved. Check local storage and try again.",
					)
				}
				title={isActive ? 'Deactivate background triggers' : 'Activate background triggers'}
				className={`shrink-0 flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium border transition-all focus-visible:outline focus-visible:outline-indigo-400 disabled:opacity-50 ${isActive ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-400' : 'bg-slate-900 border-slate-800 text-slate-400 hover:text-slate-200'}`}
			>
				<span
					aria-hidden="true"
					className={`w-2 h-2 rounded-full ${isActive ? 'bg-emerald-400' : 'bg-slate-600'}`}
				/>
				<span>{isActive ? 'Active' : 'Inactive'}</span>
			</button>
			<div className="shrink-0 flex items-center gap-2">
				<input
					type="file"
					ref={fileInputRef}
					onChange={handleFileChange}
					accept=".json,application/json"
					aria-label="Import workflow JSON file"
					className="hidden"
				/>
				<button
					type="button"
					onClick={() => void handleSave()}
					disabled={saving || isPersisting}
					aria-label="Save workflow"
					className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all border focus-visible:outline focus-visible:outline-indigo-400 disabled:opacity-50 disabled:cursor-wait ${saved ? 'bg-emerald-600/20 border-emerald-500/40 text-emerald-400' : 'text-slate-300 hover:text-white hover:bg-slate-900 border-slate-800'}`}
				>
					{saved ? (
						<Check className="w-3.5 h-3.5" aria-hidden="true" />
					) : (
						<Save className="w-3.5 h-3.5" aria-hidden="true" />
					)}
					<span aria-live="polite">{saving ? 'Saving…' : saved ? 'Saved' : 'Save'}</span>
				</button>
				{isRunning ? (
					<button
						type="button"
						onClick={() =>
							onCancelRun &&
							void runAction(onCancelRun, "The workflow couldn't be stopped. Try Stop again.")
						}
						aria-label="Stop workflow"
						className="flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs font-semibold bg-rose-600 hover:bg-rose-500 text-white shadow-sm transition-all focus-visible:outline focus-visible:outline-indigo-400"
					>
						<Square className="w-3.5 h-3.5 fill-current" aria-hidden="true" />
						<span>Stop workflow</span>
					</button>
				) : (
					<button
						type="button"
						onClick={() =>
							void runAction(
								onRun,
								"The workflow couldn't be tested. Check the connection and try again.",
							)
						}
						aria-label="Test workflow"
						className="flex items-center gap-2 px-4 py-1.5 rounded-lg text-xs font-semibold shadow-sm transition-all bg-emerald-600 hover:bg-emerald-500 text-white focus-visible:outline focus-visible:outline-indigo-400"
					>
						<Play className="w-3.5 h-3.5 fill-current" aria-hidden="true" />
						<span>Test workflow</span>
					</button>
				)}
				<div ref={menuContainerRef} className="relative">
					<button
						ref={menuButtonRef}
						type="button"
						aria-label="Workflow menu"
						title="Workflow menu"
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
						className="p-2 rounded-lg border border-slate-800 text-slate-300 hover:text-white hover:bg-slate-900 transition-all focus-visible:outline focus-visible:outline-indigo-400"
					>
						<Ellipsis className="w-4 h-4" aria-hidden="true" />
					</button>
					{menuOpen && (
						<div
							ref={menuRef}
							id={menuId}
							role="menu"
							aria-label="Workflow actions"
							onKeyDown={handleMenuKeyDown}
							className="absolute right-0 top-full mt-2 w-56 rounded-lg border border-slate-700 bg-slate-900 p-1 shadow-xl"
						>
							<button
								type="button"
								role="menuitem"
								tabIndex={-1}
								disabled={isRunning || saving || isPersisting}
								onClick={() => selectMenuItem(() => fileInputRef.current?.click())}
								className="flex w-full items-center gap-2 px-3 py-2 rounded text-left text-xs text-slate-200 hover:bg-slate-800 focus:bg-slate-800 focus:outline-none disabled:opacity-50"
							>
								<Upload className="w-3.5 h-3.5" aria-hidden="true" />
								Import workflow JSON
							</button>
							<button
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
								className="flex w-full items-center gap-2 px-3 py-2 rounded text-left text-xs text-slate-200 hover:bg-slate-800 focus:bg-slate-800 focus:outline-none"
							>
								<Download className="w-3.5 h-3.5" aria-hidden="true" />
								Export workflow JSON
							</button>
							<button
								type="button"
								role="menuitem"
								tabIndex={-1}
								onClick={() =>
									selectMenuItem(() => {
										nameRef.current?.focus();
										nameRef.current?.select();
									})
								}
								className="flex w-full items-center gap-2 px-3 py-2 rounded text-left text-xs text-slate-200 hover:bg-slate-800 focus:bg-slate-800 focus:outline-none"
							>
								<Pencil className="w-3.5 h-3.5" aria-hidden="true" />
								Rename workflow
							</button>
							<button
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
								className="flex w-full items-center gap-2 px-3 py-2 rounded text-left text-xs text-slate-200 hover:bg-slate-800 focus:bg-slate-800 focus:outline-none disabled:opacity-50"
							>
								<Copy className="w-3.5 h-3.5" aria-hidden="true" />
								Duplicate workflow
							</button>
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
					<button
						type="button"
						aria-label="Dismiss error"
						onClick={() => setError('')}
						className="shrink-0 rounded px-2 py-1 hover:bg-slate-800 focus-visible:outline focus-visible:outline-indigo-400"
					>
						Close
					</button>
				</div>
			)}
		</header>
	);
};
