import { localizeCredential, t } from '../i18n';
import { DynamicForm } from './DynamicForm';
import { getDefaultParameters, validateParameters } from '../editor/formUtils';
import credentialTypes from '../generated/credentialTypes.json';
import { Button } from './ui/Button';
import React, { useState, useEffect, useRef } from 'react';
import { X, Key, Plus, Trash2, ShieldCheck, Check, Edit2 } from 'lucide-react';
import { CredentialSummary, Credential, CredentialTypeDescriptor } from '../types/workflow';

interface CredentialsModalProps {
	isOpen: boolean;
	onClose: () => void;
	onCredentialsChange?: () => void;
}

export const CredentialsModal: React.FC<CredentialsModalProps> = ({
	isOpen,
	onClose,
	onCredentialsChange,
}) => {
	const [credentials, setCredentials] = useState<CredentialSummary[]>([]);
	const [types, setTypes] = useState<CredentialTypeDescriptor[]>(
		credentialTypes.map(localizeCredential),
	);
	const [editingCred, setEditingCred] = useState<Credential | null>(null);
	const [loading, setLoading] = useState(false);
	const [saving, setSaving] = useState(false);
	const [statusMsg, setStatusMsg] = useState('');
	const root = useRef<HTMLDivElement>(null);
	const dismiss = useRef(() => {});
	dismiss.current = () => {
		if (!saving) onClose();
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
				setTypes((tList || []).map(localizeCredential));
			}
			if (window.go?.main?.App?.ListCredentials) {
				const cList = await window.go.main.App.ListCredentials();
				setCredentials(cList || []);
			}
		} catch (err) {
			console.error('Failed to load credentials:', err);
		}
	};

	useEffect(() => {
		if (isOpen) {
			loadData();
			setEditingCred(null);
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
		if (!editingCred || !editingCred.name.trim() || saving) return;
		const descriptor = types.find((type) => type.type === editingCred.type);
		const normalized = getDefaultParameters(descriptor?.properties ?? [], editingCred.data ?? {});
		const errors = validateParameters(descriptor?.properties ?? [], normalized);
		if (errors.length) {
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
			setStatusMsg(t('credentialsModal.credentialSaved'));
			setTimeout(() => setStatusMsg(''), 2000);
			loadData();
			setEditingCred(null);
			onCredentialsChange?.();
		} catch (err) {
			console.error(err);
			setStatusMsg(t('credentialsModal.credentialCouldNotBeSavedTryAgain'));
		} finally {
			setSaving(false);
		}
	};

	const activeTypeDesc = types.find((t) => t.type === editingCred?.type);

	return (
		<div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4 animate-in fade-in duration-200">
			<div
				ref={root}
				role="dialog"
				aria-modal="true"
				aria-label={t('credentialsModal.credentials')}
				className="bg-slate-900 border border-slate-800 rounded-xl shadow-2xl w-full max-w-2xl overflow-hidden flex flex-col max-h-[85vh]"
			>
				{/* Header */}
				<div className="flex items-center justify-between p-4 border-b border-slate-800 bg-slate-950/60">
					<div className="flex items-center gap-2.5">
						<div className="p-2 rounded-lg bg-sky-500/10 text-sky-400 border border-sky-500/20">
							<ShieldCheck className="w-5 h-5" />
						</div>
						<div>
							<h2 className="text-sm font-semibold text-slate-100">
								{t('credentialsModal.credentials')}
							</h2>
							<p className="text-xs text-slate-400">
								{t('credentialsModal.storeCredentialsSecurelyAndReuseThemInNodes')}
							</p>
						</div>
					</div>
					<Button
						variant="ghost"
						size="icon"
						aria-label={t('credentialsModal.closeCredentials')}
						disabled={saving}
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
						<div className="p-2.5 rounded-lg bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 flex items-center gap-2">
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
										? t('credentialsModal.editCredential')
										: t('credentials.create')}
								</span>
								<Button
									variant="ghost"
									size="sm"
									disabled={saving}
									onClick={() => setEditingCred(null)}
								>
									{t('credentialsModal.backToList')}
								</Button>
							</div>

							{/* Name */}
							<div className="flex flex-col gap-1.5">
								<label className="text-slate-300 font-medium">
									{t('credentialsModal.credentialName')}
								</label>
								<input
									type="text"
									disabled={saving}
									value={editingCred.name}
									onChange={(e) => setEditingCred({ ...editingCred, name: e.target.value })}
									placeholder={t('credentialsModal.myApiCredential')}
									className="w-full bg-slate-900 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500"
								/>
							</div>

							{/* Type */}
							<div className="flex flex-col gap-1.5">
								<label className="text-slate-300 font-medium">
									{t('credentialsModal.credentialType')}
								</label>
								<select
									disabled={saving}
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
									<p className="text-[11px] text-slate-400 italic">{activeTypeDesc.description}</p>
								)}
							</div>

							<fieldset disabled={saving}>
								<DynamicForm
									properties={activeTypeDesc?.properties ?? []}
									values={editingCred.data ?? {}}
									onChange={(key, value) =>
										setEditingCred({ ...editingCred, data: { ...editingCred.data, [key]: value } })
									}
								/>
							</fieldset>

							<div className="flex justify-end gap-2 mt-2">
								<Button
									variant="secondary"
									size="sm"
									disabled={saving}
									onClick={() => setEditingCred(null)}
								>
									{t('generic.cancel')}
								</Button>
								<Button
									variant="primary"
									size="sm"
									loading={saving}
									disabled={saving}
									onClick={handleSave}
								>
									{t('credentials.save')}
								</Button>
							</div>
						</div>
					) : (
						/* Credentials List */
						<div className="flex flex-col gap-3">
							<div className="flex items-center justify-between">
								<span className="text-slate-400 font-medium">
									{t('credentialsModal.listCount', { count: credentials.length })}
								</span>
								<Button variant="primary" size="sm" disabled={saving} onClick={handleStartCreate}>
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
													disabled={saving}
													onClick={() => handleStartEdit(cred)}
													title={t('credentialsModal.editCredential')}
												>
													<Edit2 className="w-3.5 h-3.5" />
												</Button>
												<Button
													variant="danger"
													size="icon"
													aria-label={t('credentialsModal.deleteCredential', { p0: cred.name })}
													disabled={saving}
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
			</div>
		</div>
	);
};
