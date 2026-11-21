import { useState } from 'react';
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime';
import type { ExecutionResult } from '../types/workflow';
import { t } from '../i18n';
import { Button } from './ui/Button';

export function ExecutionPause({
	result,
	onCancel,
}: { result: ExecutionResult; onCancel?: () => Promise<void> }) {
	const [error, setError] = useState('');
	const [copied, setCopied] = useState(false);
	if (result.status !== 'waiting') return null;
	const waiting = result.checkpoint?.wait;
	const url = waiting?.resumeUrl;
	return (
		<div className="expression-field">
			<p>
				{waiting?.mode === 'child'
					? t('execution.waitingForChild')
					: waiting?.mode === 'form'
						? t('execution.waitingForForm')
						: waiting?.mode === 'webhook'
							? t('execution.waitingForWebhook')
							: t('execution.waitingForTimer')}
			</p>
			{url && (waiting?.mode === 'form' || waiting?.mode === 'webhook') && (
				<>
					<label>
						{t('execution.resumeUrl')}
						<input className="form-input" readOnly value={url} />
					</label>
					<Button
						size="sm"
						variant="ghost"
						onClick={async () => {
							try {
								await navigator.clipboard.writeText(url);
								setCopied(true);
								setError('');
							} catch {
								setError(t('execution.copyFailed'));
							}
						}}
					>
						{copied ? t('execution.copied') : t('execution.copyLink')}
					</Button>
					{waiting.mode === 'form' && (
						<Button size="sm" variant="secondary" onClick={() => BrowserOpenURL(url)}>
							{t('execution.openForm')}
						</Button>
					)}
				</>
			)}
			{onCancel && (
				<Button
					size="sm"
					variant="ghost"
					onClick={async () => {
						try {
							await onCancel();
						} catch {
							setError(t('execution.cancelFailed'));
						}
					}}
				>
					{t('execution.cancelWaiting')}
				</Button>
			)}
			{error && <p role="alert">{error}</p>}
		</div>
	);
}
