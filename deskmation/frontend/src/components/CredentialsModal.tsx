import { localizeCredential, t } from '../i18n';
import { DynamicForm, ValidationContext } from './DynamicForm';
import { getDefaultParameters, validateParameters } from '../editor/formUtils';
import {
	databaseDrivers,
	isDatabaseCredential,
	createDatabaseConnection,
	databaseConnectionProperties,
} from '../editor/databaseConnections';
import credentialTypes from '../generated/credentialTypes.json';
import { Button } from './ui/Button';
import React, { useState, useEffect, useRef } from 'react';
import { X, Key, Database, Plus, Trash2, ShieldCheck, Check, Edit2 } from 'lucide-react';
import { CredentialSummary, Credential, CredentialTypeDescriptor } from '../types/workflow';

interface CredentialsModalProps {
	isOpen: boolean;
	onClose: () => void;
	onCredentialsChange?: () => void;
	databaseMode?: boolean;
	databaseType?: string;
	initialCredential?: Credential;
	onSaved?: (credential: Credential) => void;
}

export const CredentialsModal: React.FC<CredentialsModalProps> = ({
	isOpen,
	onClose,
	onCredentialsChange,
	databaseMode = false,
	databaseType,
	initialCredential,
	onSaved,
}) => {
	const [credentials, setCredentials] = useState<CredentialSummary[]>([]);
	const [types, setTypes] = useState<CredentialTypeDescriptor[]>(
		credentialTypes
			.filter((type) => isDatabaseCredential(type.type) === databaseMode)
			.map(localizeCredential),
	);
	const [editingCred, setEditingCred] = useState<Credential | null>(null);
	const [loading, setLoading] = useState(false);
	const [saving, setSaving] = useState(false);
	const [statusMsg, setStatusMsg] = useState('');
	const [testing, setTesting] = useState(false);
	const [statusError, setStatusError] = useState(false);
	const [showErrors, setShowErrors] = useState(false);
	const [useURL, setUseURL] = useState(false);
	const busy = saving || testing;
	const root = useRef<HTMLDivElement>(null);
	const dismiss = useRef(() => {});
	dismiss.current = () => {
		if (!busy) onClose();
	};
	useEffect(() => {
		if (!isOpen) return;
		const prior = document.activeElement;
		const element = root.current;
		element?.querySelector<HTMLButtonElement>('button:not(:disabled)')?.focus();
		const keyboard = (event: KeyboardEvent) => {
			if (event.key === 'Escape') {
				event.preventDefault();
				event.stopImmediatePropagation();
				dismiss.current();
			}
			if (event.key !== 'Tab') return;
			event.stopImmediatePropagation();
			const controls = Array.from(
				element?.querySelectorAll<HTMLElement>(
					'button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex="0"]',
				) ?? [],
			).filter((control) => control.getClientRects().length > 0);
			if (!controls.length) return;
			if (!element?.contains(document.activeElement)) {
				event.preventDefault();
				controls[event.shiftKey ? controls.length - 1 : 0].focus();
			} else if (event.shiftKey && document.activeElement === controls[0]) {
				event.preventDefault();
				controls[controls.length - 1].focus();
			} else if (!event.shiftKey && document.activeElement === controls[controls.length - 1]) {
				event.preventDefault();
				controls[0].focus();
			}
		};
		document.addEventListener('keydown', keyboard, true);
		return () => {
			document.removeEventListener('keydown', keyboard, true);
			if (prior instanceof HTMLElement) prior.focus();
		};
	}, [isOpen]);

	// Tải danh sách credentials và các loại types từ backend Go
	const loadData = async () => {
		try {
			if (window.go?.main?.App?.GetCredentialTypes) {
				const tList = await window.go.main.App.GetCredentialTypes();
				setTypes(
					(tList || [])
						.filter((type) => isDatabaseCredential(type.type) === databaseMode)
						.map(localizeCredential),
				);
			}
			if (window.go?.main?.App?.ListCredentials) {
				const cList = await window.go.main.App.ListCredentials();
				setCredentials(
					(cList || []).filter(
						(credential) => isDatabaseCredential(credential.type) === databaseMode,
					),
				);
			}
		} catch (err) {
			console.error('Failed to load credentials:', err);
		}
	};

	useEffect(() => {
		if (isOpen) {
			loadData();
			setEditingCred(
				initialCredential
					? {
							...initialCredential,
							id: initialCredential.id || createDatabaseConnection(initialCredential.type).id,
						}
					: databaseType
						? createDatabaseConnection(databaseType)
						: null,
			);
			setUseURL(Boolean(initialCredential?.data?.connectionString));
			setShowErrors(false);
			setStatusError(false);
			setStatusMsg('');
		}
	}, [isOpen]);

	if (!isOpen) return null;

	const handleStartCreate = () => {
		const firstType = types[0]?.type || 'httpBearerAuth';
		setEditingCred({
			id: `cred_${Date.now()}`,
			name: 'My New Credential',
			type: firstType,
			data: {},
		});
	};

	const handleStartEdit = async (item: CredentialSummary) => {
		setLoading(true);
		try {
			if (window.go?.main?.App?.GetCredential) {
				const full = await window.go.main.App.GetCredential(item.id);
				setEditingCred(full);
			} else {
				setEditingCred({
					id: item.id,
					name: item.name,
					type: item.type,
					data: {},
				});
			}
		} catch (err) {
			console.error(err);
		} finally {
			setLoading(false);
		}
	};

	const handleDelete = async (id: string) => {
		if (!confirm(t('credentialsModal.deleteThisCredential'))) return;
		try {
			if (window.go?.main?.App?.DeleteCredential) {
				await window.go.main.App.DeleteCredential(id);
			}
			setCredentials((prev) => prev.filter((c) => c.id !== id));
			if (editingCred?.id === id) setEditingCred(null);
			onCredentialsChange?.();
		} catch (err) {
			console.error(err);
		}
	};

	const handleSave = async () => {
		if (!editingCred || busy) return;
		if (!editingCred.name.trim()) {
			setShowErrors(true);
			setStatusError(true);
			setStatusMsg(t('databaseConnections.nameRequired'));
			return;
		}
		const descriptor = types.find((type) => type.type === editingCred.type);
		const fields = databaseMode
			? databaseConnectionProperties(editingCred, useURL)
			: (descriptor?.properties ?? []);
		const normalized = getDefaultParameters(fields, editingCred.data ?? {});
		const errors = validateParameters(fields, normalized);
		setShowErrors(true);
		if (errors.length) {
			setStatusError(true);
			setStatusMsg(errors.join('. '));
			return;
		}

		setSaving(true);
		try {
			if (window.go?.main?.App?.SaveCredential) {
				await window.go.main.App.SaveCredential({ ...editingCred, data: normalized });
			} else {
				throw new Error('The credential service is unavailable.');
			}
			setStatusError(false);
			setStatusMsg(
				t(databaseMode ? 'databaseConnections.saved' : 'credentialsModal.credentialSaved'),
			);
			onSaved?.({ ...editingCred, data: normalized });
			if (databaseMode) onClose();
			setTimeout(() => setStatusMsg(''), 2000);
			loadData();
			setEditingCred(null);
			onCredentialsChange?.();
		} catch (err) {
			console.error(err);
			setStatusError(true);
			setStatusMsg(
				t(
					databaseMode
						? 'databaseConnections.saveFailed'
						: 'credentialsModal.credentialCouldNotBeSavedTryAgain',
				),
			);
		} finally {
			setSaving(false);
		}
	};

	const activeTypeDesc = types.find((t) => t.type === editingCred?.type);
	const fields =
		editingCred && databaseMode
			? databaseConnectionProperties(editingCred, useURL)
			: (activeTypeDesc?.properties ?? []);
	const handleTest = async () => {
		if (!editingCred || busy) return;
		const data = getDefaultParameters(fields, editingCred.data ?? {});
		const errors = validateParameters(fields, data);
		setShowErrors(true);
		if (errors.length) {
			setStatusError(true);
			setStatusMsg(errors.join('. '));
			return;
		}
		setTesting(true);
		setStatusMsg('');
		try {
			if (!window.go?.main?.App?.TestDatabaseConnection)
				throw new Error(t('databaseConnections.nativeRequired'));
			await window.go.main.App.TestDatabaseConnection({ ...editingCred, data });
			setStatusError(false);
			setStatusMsg(t('databaseConnections.testSuccess'));
		} catch (error) {
			setStatusError(true);
			setStatusMsg(
				error instanceof Error
					? error.message
					: typeof error === 'string'
						? error
						: t('databaseConnections.testFailed'),
			);
		} finally {
			setTesting(false);
		}
	};

	const actions = editingCred && (
		<div className="database-actions flex justify-end gap-2">
			{databaseMode && (
				<Button
					variant="secondary"
					size="sm"
					loading={testing}
					disabled={busy}
					onClick={() => void handleTest()}
				>
					{t('databaseConnections.test')}
				</Button>
			)}
			<Button
				variant="secondary"
				size="sm"
				disabled={busy}
				onClick={() => (databaseMode ? onClose() : setEditingCred(null))}
			>
				{t('generic.cancel')}
			</Button>
			<Button variant="primary" size="sm" loading={saving} disabled={busy} onClick={handleSave}>
				{t(databaseMode ? 'databaseConnections.save' : 'credentials.save')}
			</Button>
		</div>
	);

	return (
		<div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4 animate-in fade-in duration-200">
			<div
				ref={root}
				role="dialog"
				aria-modal="true"
				aria-label={t(databaseMode ? 'databaseConnections.title' : 'credentialsModal.credentials')}
				className="database-connection-dialog bg-slate-900 border border-slate-800 rounded-xl shadow-2xl w-full max-w-2xl overflow-hidden flex flex-col max-h-[85vh]"
			>
				{/* Header */}
				<div className="flex items-center justify-between p-4 border-b border-slate-800 bg-slate-950/60">
					<div className="flex items-center gap-2.5">
						<div className="p-2 rounded-lg bg-sky-500/10 text-sky-400 border border-sky-500/20">
							<ShieldCheck className="w-5 h-5" />
						</div>
						<div>
							<h2 className="text-sm font-semibold text-slate-100">
								{t(databaseMode ? 'databaseConnections.title' : 'credentialsModal.credentials')}
							</h2>
							<p className="text-xs text-slate-400">
								{t(
									databaseMode
										? 'databaseConnections.description'
										: 'credentialsModal.storeCredentialsSecurelyAndReuseThemInNodes',
								)}
							</p>
						</div>
					</div>
					<Button
						variant="ghost"
						size="icon"
						aria-label={t(
							databaseMode ? 'databaseConnections.close' : 'credentialsModal.closeCredentials',
						)}
						disabled={busy}
						onClick={onClose}
					>
						<X className="w-4 h-4" />
					</Button>
				</div>

				{/* Content */}
				<div
					role="region"
					aria-label={t('credentialsModal.credentialDetails')}
					tabIndex={0}
					className="flex-1 min-h-0 overflow-y-auto custom-scrollbar p-5 flex flex-col gap-5 text-xs"
				>
					{statusMsg && (
						<div
							role={statusError ? 'alert' : 'status'}
							className={`p-2.5 rounded-lg border flex items-center gap-2 ${statusError ? 'border-rose-500/20 text-rose-300' : 'border-emerald-500/20 text-emerald-400'}`}
						>
							<Check className="w-4 h-4" />
							<span>{statusMsg}</span>
						</div>
					)}

					{editingCred ? (
						/* Edit / Create Form */
						<div className="flex flex-col gap-4 bg-slate-950/40 p-4 rounded-lg border border-slate-800">
							<div className="flex items-center justify-between">
								<span className="font-semibold text-sky-400 text-sm">
									{credentials.some((c) => c.id === editingCred.id)
										? t(
												databaseMode
													? 'databaseConnections.edit'
													: 'credentialsModal.editCredential',
											)
										: t(databaseMode ? 'databaseConnections.create' : 'credentials.create')}
								</span>
								{(!databaseMode || (!initialCredential?.id && !databaseType)) && (
									<Button
										variant="ghost"
										size="sm"
										disabled={busy}
										onClick={() => setEditingCred(null)}
									>
										{t(databaseMode ? 'databaseConnections.back' : 'credentialsModal.backToList')}
									</Button>
								)}
							</div>

							{/* Name */}
							<div className="flex flex-col gap-1.5">
								<label htmlFor="connection-name" className="text-slate-300 font-medium">
									{t(databaseMode ? 'databaseConnections.name' : 'credentialsModal.credentialName')}
								</label>
								<input
									id="connection-name"
									aria-invalid={showErrors && !editingCred.name.trim() ? true : undefined}
									type="text"
									disabled={busy}
									value={editingCred.name}
									onChange={(e) => setEditingCred({ ...editingCred, name: e.target.value })}
									placeholder={t(
										databaseMode
											? 'databaseConnections.namePlaceholder'
											: 'credentialsModal.myApiCredential',
									)}
									className="w-full bg-slate-900 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500"
								/>
							</div>

							{/* Type */}
							{!databaseMode && (
								<div className="flex flex-col gap-1.5">
									<label className="text-slate-300 font-medium">
										{t('credentialsModal.credentialType')}
									</label>
									<select
										disabled={busy}
										value={editingCred.type}
										onChange={(e) =>
											setEditingCred({
												...editingCred,
												type: e.target.value,
												data: {},
											})
										}
										className="w-full bg-slate-900 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500"
									>
										{types.map((t) => (
											<option key={t.type} value={t.type}>
												{t.displayName}
											</option>
										))}
									</select>
									{activeTypeDesc && (
										<p className="text-[11px] text-slate-400 italic">
											{activeTypeDesc.description}
										</p>
									)}
								</div>
							)}
							{databaseMode && (
								<p className="form-help">
									{activeTypeDesc?.displayName}
									{initialCredential?.id && <> — {t('databaseConnections.sharedEdit')}</>}
								</p>
							)}
							{databaseMode && editingCred.type !== 'sqliteConnection' && (
								<details className="form-section" open={useURL}>
									<summary>{t('propertyPanel.options')}</summary>
									<label className="database-url-option">
										<input
											type="checkbox"
											checked={useURL}
											disabled={busy}
											onChange={(event) => {
												setUseURL(event.target.checked);
												setStatusMsg('');
												if (!event.target.checked)
													setEditingCred({
														...editingCred,
														data: { ...editingCred.data, connectionString: '' },
													});
											}}
										/>
										{t('databaseConnections.useURL')}
									</label>
								</details>
							)}

							<ValidationContext.Provider value={showErrors}>
								<fieldset disabled={busy}>
									<DynamicForm
										properties={fields}
										values={editingCred.data ?? {}}
										onChange={(key, value) => {
											setStatusMsg('');
											setEditingCred({
												...editingCred,
												data: { ...editingCred.data, [key]: value },
											});
										}}
									/>
								</fieldset>
							</ValidationContext.Provider>

							{!databaseMode && actions}
						</div>
					) : databaseMode ? (
						<section className="database-driver-picker">
							<h3>{t('databaseConnections.selectDatabase')}</h3>
							<p className="form-help">{t('databaseConnections.chooseHelp')}</p>
							<div className="database-driver-grid">
								{databaseDrivers.map((driver) => (
									<Button
										key={driver.type}
										className="database-driver-card"
										variant="secondary"
										onClick={() => {
											setEditingCred(createDatabaseConnection(driver.type));
											setUseURL(false);
											setStatusMsg('');
											setShowErrors(false);
										}}
									>
										<Database aria-hidden="true" />
										<span>{driver.name}</span>
									</Button>
								))}
							</div>
						</section>
					) : (
						/* Credentials List */
						<div className="flex flex-col gap-3">
							<div className="flex items-center justify-between">
								<span className="text-slate-400 font-medium">
									{t('credentialsModal.listCount', { count: credentials.length })}
								</span>
								<Button variant="primary" size="sm" disabled={busy} onClick={handleStartCreate}>
									<Plus className="w-3.5 h-3.5" />
									<span>{t('credentials.create')}</span>
								</Button>
							</div>

							{credentials.length === 0 ? (
								<div className="py-8 text-center text-slate-500 italic border border-dashed border-slate-800 rounded-lg">
									{t('credentialsModal.noCredentialsYetCreateACredentialToConnectA')}
								</div>
							) : (
								<div className="flex flex-col gap-2">
									{credentials.map((cred) => (
										<div
											key={cred.id}
											className="flex items-center justify-between p-3 rounded-lg bg-slate-950/60 border border-slate-800/80 hover:border-slate-700 transition-all"
										>
											<div className="flex items-center gap-3">
												<div className="p-2 rounded-md bg-slate-800/80 text-amber-400">
													<Key className="w-4 h-4" />
												</div>
												<div>
													<div className="font-semibold text-slate-200">{cred.name}</div>
													<div className="text-[11px] text-slate-400 font-mono">{cred.type}</div>
												</div>
											</div>

											<div className="flex items-center gap-1">
												<Button
													variant="ghost"
													size="icon"
													aria-label={t('credentialsModal.editCredential2', { p0: cred.name })}
													loading={loading}
													disabled={busy}
													onClick={() => handleStartEdit(cred)}
													title={t('credentialsModal.editCredential')}
												>
													<Edit2 className="w-3.5 h-3.5" />
												</Button>
												<Button
													variant="danger"
													size="icon"
													aria-label={t('credentialsModal.deleteCredential', { p0: cred.name })}
													disabled={busy}
													onClick={() => handleDelete(cred.id)}
													title={t('credentialsModal.deleteCredential')}
												>
													<Trash2 className="w-3.5 h-3.5" />
												</Button>
											</div>
										</div>
									))}
								</div>
							)}
						</div>
					)}
				</div>
				{databaseMode && editingCred && (
					<footer className="database-dialog-actions">{actions}</footer>
				)}
			</div>
		</div>
	);
};
