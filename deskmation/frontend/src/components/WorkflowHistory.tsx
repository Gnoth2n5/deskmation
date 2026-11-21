import { useEffect, useId, useRef, useState } from 'react';
import type { Workflow, WorkflowVersion } from '../types/workflow';
import { t } from '../i18n';
import { Button } from './ui/Button';

export function WorkflowHistory({
	workflowId,
	onClose,
	onRestore,
}: {
	workflowId: string;
	onClose: () => void;
	onRestore: (version: string) => Promise<void>;
}) {
	const dialog = useRef<HTMLDialogElement>(null);
	const title = useId();
	const [versions, setVersions] = useState<WorkflowVersion[]>([]);
	const [preview, setPreview] = useState<Workflow | null>(null);
	const [error, setError] = useState('');
	const [pending, setPending] = useState(false);
	useEffect(() => {
		const element = dialog.current;
		if (element?.showModal) element.showModal();
		else element?.setAttribute('open', '');
		let cancelled = false;
		void window.go?.main?.App?.ListWorkflowVersions?.(workflowId)
			.then((list) => {
				if (!cancelled) setVersions(list);
			})
			.catch((error: unknown) => {
				if (!cancelled) setError(error instanceof Error ? error.message : t('versions.loadFailed'));
			});
		return () => {
			cancelled = true;
			element?.close?.();
		};
	}, [workflowId]);
	const inspect = async (version: string) => {
		setError('');
		try {
			setPreview((await window.go.main.App.GetWorkflowVersion?.(workflowId, version)) ?? null);
		} catch (error) {
			setError(error instanceof Error ? error.message : t('versions.loadFailed'));
		}
	};
	const restore = async (version: string) => {
		setPending(true);
		setError('');
		try {
			await onRestore(version);
			onClose();
		} catch (error) {
			setError(error instanceof Error ? error.message : t('versions.restoreFailed'));
		} finally {
			setPending(false);
		}
	};
	return (
		<dialog
			ref={dialog}
			className="workflow-history"
			aria-labelledby={title}
			onCancel={(event) => {
				event.preventDefault();
				if (!pending) onClose();
			}}
		>
			<header>
				<h2 id={title}>{t('versions.title')}</h2>
				<Button variant="ghost" disabled={pending} onClick={onClose}>
					{t('generic.close')}
				</Button>
			</header>
			<p>{t('versions.restoreHelp')}</p>
			{error && <p role="alert">{error}</p>}
			<ul>
				{versions.map((version) => (
					<li key={version.versionId}>
						<span>
							{version.name} · {new Date(version.createdAt).toLocaleString()}{' '}
							{version.published && <span>{t('versions.published')}</span>}
						</span>
						<Button
							size="sm"
							variant="ghost"
							onClick={() => void inspect(version.versionId)}
							disabled={pending}
						>
							{t('versions.inspect')}
						</Button>
						<Button
							size="sm"
							variant="secondary"
							onClick={() => void restore(version.versionId)}
							disabled={pending}
						>
							{t('versions.restoreDraft')}
						</Button>
					</li>
				))}
			</ul>
			{!versions.length && !error && <p>{t('versions.empty')}</p>}
			{preview && (
				<pre role="region" aria-label={t('versions.snapshot')} tabIndex={0}>
					{JSON.stringify(preview, null, 2)}
				</pre>
			)}
		</dialog>
	);
}
