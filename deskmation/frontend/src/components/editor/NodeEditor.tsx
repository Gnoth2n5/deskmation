import { t } from '../../i18n';
import { useEffect, useMemo, useRef, useState } from 'react';
import { Pin, Play, Square, X } from 'lucide-react';
import type {
	Item,
	NodeDescriptor,
	NodeExecutionResult,
	WorkflowNode,
	Workflow,
	ExecutionResult,
} from '../../types/workflow';
import { getNodeOutputs } from '../../editor/nodePorts';
import { validateParameters } from '../../editor/formUtils';
import { PropertyPanel } from '../PropertyPanel';
import { Button } from '../ui/Button';
import { DataPane } from './DataPane';
import { MappingContext, type MappingTarget } from '../ExpressionField';

interface NodeEditorProps {
	workflow?: Workflow;
	execution?: ExecutionResult | null;
	node: WorkflowNode;
	descriptor?: NodeDescriptor;
	result?: NodeExecutionResult;
	running: boolean;
	stale: boolean;
	pinned: boolean;
	waitingUntil?: string;
	externalError?: string;
	workflowNodes?: WorkflowNode[];
	onUpgradeSwitch?: () => void;
	onUndoSwitch?: () => void;
	onClose: () => void;
	onUpdate: (node: WorkflowNode) => void;
	onRun: (node: WorkflowNode, previous: boolean, listen?: boolean) => Promise<void>;
	onCancel: () => Promise<void>;
	onPin: (data?: Item[][]) => void;
}

export function NodeEditor({
	workflow,
	execution,
	node,
	descriptor,
	result,
	running,
	stale,
	pinned,
	waitingUntil,
	externalError,
	workflowNodes,
	onUpgradeSwitch,
	onUndoSwitch,
	onClose,
	onUpdate,
	onRun,
	onCancel,
	onPin,
}: NodeEditorProps) {
	const root = useRef<HTMLDivElement>(null);
	const [triggerUrl, setTriggerUrl] = useState('');
	const [urlError, setUrlError] = useState('');
	const [copiedUrl, setCopiedUrl] = useState('');
	useEffect(() => {
		let active = true;
		setTriggerUrl('');
		setUrlError('');
		if (node.type === 'deskmation.formTrigger' || node.type === 'deskmation.webhookTrigger') {
			void window.go?.main?.App?.GetWebhookBaseURL?.()
				.then(
					(base) =>
						active &&
						setTriggerUrl(
							base +
								(node.type === 'deskmation.formTrigger' ? '/form/' : '/webhook/') +
								String(node.parameters.path ?? ''),
						),
				)
				.catch(() => {
					if (active) setUrlError(t('nodeEditor.urlFailed'));
				});
		}
		return () => {
			active = false;
		};
	}, [node.type, node.parameters.path]);
	const resolvedDescriptor = useMemo(() => {
		if (!descriptor || node.type !== 'deskmation.switch') return descriptor;
		return {
			...descriptor,
			outputs: getNodeOutputs(node, descriptor),
			properties: descriptor.properties
				?.filter((property) => node.typeVersion >= 2 || property.name !== 'allMatchingOutputs')
				.map((property) =>
					property.name === 'rules'
						? {
								...property,
								properties: property.properties?.filter((child) =>
									node.typeVersion >= 2 ? child.name !== 'output' : child.name !== 'label',
								),
							}
						: property,
				),
		};
	}, [descriptor, node.type, node.typeVersion, node.parameters.rules]);

	const [port, setPort] = useState(0);
	const [source, setSource] = useState(-1);
	const [error, setError] = useState('');
	const [showErrors, setShowErrors] = useState(false);
	const [validationAttempt, setValidationAttempt] = useState(0);
	const [mappingLabel, setMappingLabel] = useState('');
	const mappingTarget = useRef<MappingTarget | null>(null);
	const activateMapping = (target: MappingTarget) => {
		mappingTarget.current = target;
		setMappingLabel(target.label);
	};
	useEffect(() => {
		if (!showErrors || validationAttempt === 0) return;
		const frame = requestAnimationFrame(() => {
			const control = root.current?.querySelector<HTMLElement>('[aria-invalid="true"]');
			if (!control) return;
			let parent = control.parentElement;
			while (parent) {
				if (parent instanceof HTMLDetailsElement) parent.open = true;
				parent = parent.parentElement;
			}
			control.scrollIntoView?.({ block: 'nearest' });
			control.focus();
		});
		return () => cancelAnimationFrame(frame);
	}, [validationAttempt, showErrors]);
	const [left, setLeft] = useState(30);
	const [right, setRight] = useState(30);
	const [drag, setDrag] = useState<'left' | 'right' | null>(null);
	const [mobilePane, setMobilePane] = useState<'input' | 'output'>('output');
	const [remaining, setRemaining] = useState(0);
	useEffect(() => {
		if (!running || !waitingUntil) return;
		const update = () =>
			setRemaining(Math.max(0, Math.ceil((Date.parse(waitingUntil) - Date.now()) / 1000)));
		update();
		const timer = window.setInterval(update, 1000);
		return () => window.clearInterval(timer);
	}, [running, waitingUntil]);
	const closeRef = useRef(onClose);
	closeRef.current = onClose;
	useEffect(() => {
		const prior = document.activeElement;
		const element = root.current;
		const backdrop = element?.parentElement;
		const siblings = Array.from(backdrop?.parentElement?.children ?? []).filter(
			(sibling): sibling is HTMLElement => sibling instanceof HTMLElement && sibling !== backdrop,
		);
		const inert = siblings.map((sibling) => sibling.inert);
		siblings.forEach((sibling) => {
			sibling.inert = true;
		});
		element?.querySelector<HTMLButtonElement>('button')?.focus();
		const keyboard = (event: KeyboardEvent) => {
			if (event.defaultPrevented) return;
			if (event.key === 'Escape') {
				event.preventDefault();
				event.stopPropagation();
				closeRef.current();
			}
			if (event.key !== 'Tab') return;
			const scope = element?.querySelector('.code-editor.is-expanded') ?? element;
			const controls = Array.from(
				scope?.querySelectorAll<HTMLElement>(
					'button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex="0"], [contenteditable="true"]',
				) ?? [],
			).filter((control) => control.getClientRects().length > 0);
			if (!controls?.length) return;
			if (!scope?.contains(document.activeElement)) {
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
		document.addEventListener('keydown', keyboard);
		return () => {
			document.removeEventListener('keydown', keyboard);
			siblings.forEach((sibling, index) => {
				sibling.inert = inert[index];
			});
			if (prior instanceof HTMLElement) prior.focus();
		};
	}, []);
	useEffect(() => {
		if (!drag) return;
		const move = (event: PointerEvent) => {
			const bounds = root.current?.getBoundingClientRect();
			if (!bounds) return;
			const percent = Math.max(
				20,
				Math.min(
					40,
					((drag === 'left' ? event.clientX - bounds.left : bounds.right - event.clientX) /
						bounds.width) *
						100,
				),
			);
			if (drag === 'left') setLeft(percent);
			else setRight(percent);
		};
		const stop = () => setDrag(null);
		window.addEventListener('pointermove', move);
		window.addEventListener('pointerup', stop, { once: true });
		return () => {
			window.removeEventListener('pointermove', move);
			window.removeEventListener('pointerup', stop);
		};
	}, [drag]);
	const execute = async (previous: boolean, listen = false) => {
		const hasCredential = descriptor?.supportedCredentials?.some(
			(type) => node.credentials?.[type],
		);
		const credentialFields = new Set([
			'host',
			'port',
			'database',
			'user',
			'password',
			'botToken',
			'webhookUrl',
		]);
		const properties = (resolvedDescriptor?.properties ?? []).filter(
			(property) => !hasCredential || !credentialFields.has(property.name),
		);
		const errors = previous ? [] : validateParameters(properties, node.parameters);
		setShowErrors(!previous);
		setValidationAttempt((attempt) => attempt + 1);
		if (!node.name.trim()) errors.push(t('nodeEditor.nodeNameRequired'));
		if (errors.length) {
			setError(errors.join('. '));
			return;
		}
		setError('');
		try {
			await onRun(node, previous, listen);
		} catch (failure) {
			setError(failure instanceof Error ? failure.message : t('nodeEditor.executionFailed'));
		}
	};
	const currentPort = Math.min(
		port,
		Math.max(0, (result?.data?.length || resolvedDescriptor?.outputs?.length || 1) - 1),
	);
	const output = result?.data?.[currentPort];
	const input = source < 0 ? result?.inputData : result?.inputSources?.[source]?.data;
	const canPin =
		result?.status === 'success' &&
		!!result.data &&
		!result.data.some((items) =>
			items.some((item) => !!item.binary && Object.keys(item.binary).length > 0),
		);
	const trigger = [
		'deskmation.emailTrigger',
		'deskmation.webhookTrigger',
		'deskmation.localFileTrigger',
	].includes(node.type);
	return (
		<div className="node-editor-backdrop">
			<div
				ref={root}
				role="dialog"
				aria-modal="true"
				aria-label={t('nodeEditor.nodeEditor', { p0: node.name })}
				className={`node-editor mobile-${mobilePane}`}
			>
				<header className="node-editor-header">
					<strong>{node.name}</strong>
					<div className="node-editor-actions">
						<Button
							size="sm"
							variant="secondary"
							disabled={running}
							onClick={() => void execute(true)}
						>
							{t('editor.runPreviousNodes')}
						</Button>
						{running ? (
							<Button size="sm" variant="danger" onClick={() => void onCancel()}>
								<Square className="w-4 h-4" />
								{t('generic.stop')}
							</Button>
						) : (
							<Button size="sm" onClick={() => void execute(false, trigger)}>
								<Play className="w-4 h-4" />
								{trigger ? t('nodeEditor.listenForTestEvent') : t('editor.executeStep')}
							</Button>
						)}
						<Button
							size="icon"
							variant="ghost"
							aria-label={t('nodeEditor.closeNodeEditor')}
							onClick={onClose}
						>
							<X className="w-4 h-4" />
						</Button>
					</div>
				</header>
				{(error || externalError) && (
					<p role="alert" className="editor-error">
						{error || externalError}
					</p>
				)}
				{running && waitingUntil && (
					<p role="status" className="editor-notice">
						{t('nodeEditor.waitingRemaining', { seconds: remaining })}
					</p>
				)}
				{stale && (
					<p className="editor-notice">
						{t('nodeEditor.thisDataBelongsToAnEarlierConfigurationExecuteThe')}
					</p>
				)}
				<nav className="mobile-data-tabs">
					<Button
						size="sm"
						variant="ghost"
						aria-pressed={mobilePane === 'input'}
						onClick={() => setMobilePane('input')}
					>
						{t('editor.input')}
					</Button>
					<Button
						size="sm"
						variant="ghost"
						aria-pressed={mobilePane === 'output'}
						onClick={() => setMobilePane('output')}
					>
						{t('editor.output')}
					</Button>
				</nav>
				<MappingContext.Provider value={activateMapping}>
					<div
						className="node-editor-grid"
						style={{
							gridTemplateColumns: `${left}% var(--editor-divider) minmax(0, 1fr) var(--editor-divider) ${right}%`,
						}}
					>
						<div className="editor-input">
							<DataPane
								title={t('editor.input')}
								items={input}
								onInsertField={(path) => {
									const target = mappingTarget.current;
									if (target && document.getElementById(target.id)) target.insert(path);
								}}
								mappingLabel={mappingLabel}
							>
								{!!result?.inputSources?.length && (
									<select
										className="form-input"
										aria-label={t('nodeEditor.inputSource')}
										value={source}
										onChange={(event) => setSource(Number(event.target.value))}
									>
										<option value={-1}>{t('nodeEditor.allConnectedInputs')}</option>
										{result.inputSources.map((item, index) => (
											<option value={index} key={`${item.nodeId}-${item.outputIndex}-${index}`}>
												{workflowNodes?.find((node) => node.id === item.nodeId)?.name ??
													item.nodeId}
												{t('nodeEditor.sourceOutput', { index: item.outputIndex })}
											</option>
										))}
									</select>
								)}
							</DataPane>
						</div>
						<div
							className="editor-divider"
							role="separator"
							aria-orientation="vertical"
							aria-valuemin={20}
							aria-valuemax={40}
							aria-valuenow={left}
							aria-label={t('nodeEditor.resizeInputPane')}
							tabIndex={0}
							onPointerDown={() => setDrag('left')}
							onKeyDown={(event) => {
								if (event.key.startsWith('Arrow'))
									setLeft(Math.max(20, Math.min(40, left + (event.key === 'ArrowRight' ? 1 : -1))));
							}}
						/>
						<PropertyPanel
							showErrors={showErrors}
							expressionContext={
								workflow
									? {
											workflow,
											nodeId: node.id,
											items: result?.inputData ?? [],
											inputSources: result?.inputSources,
											outputs: Object.fromEntries(
												Object.entries(execution?.nodeResults ?? {}).map(([id, record]) => [
													id,
													record.data ?? [],
												]),
											),
											runOutputs: execution?.runOutputs,
											executionId: execution?.executionId,
											manual: execution?.manual ?? true,
											resumeUrl: execution?.checkpoint?.wait?.resumeUrl,
										}
									: undefined
							}
							node={node}
							descriptor={resolvedDescriptor}
							nodeResult={result}
							onClose={onClose}
							onUpdate={onUpdate}
							onUpgradeSwitch={onUpgradeSwitch}
							onUndoSwitch={onUndoSwitch}
						>
							{urlError && (
								<p role="alert" className="form-error">
									{urlError}
								</p>
							)}
							{triggerUrl && (
								<div className="trigger-urls">
									{[
										...(node.type === 'deskmation.webhookTrigger'
											? [
													{
														label: t('nodeEditor.testUrl'),
														url: triggerUrl.replace('/webhook/', '/webhook-test/'),
													},
												]
											: []),
										{ label: t('nodeEditor.productionUrl'), url: triggerUrl },
									].map(({ label, url }) => (
										<div className="form-field" key={label}>
											<label>
												{label}
												<input className="form-input" readOnly value={url} />
											</label>
											<Button
												size="sm"
												variant="ghost"
												onClick={async () => {
													try {
														await navigator.clipboard.writeText(url);
														setCopiedUrl(url);
													} catch {
														setUrlError(t('dataPane.dataCouldNotBeCopiedTryAgain'));
													}
												}}
											>
												{copiedUrl === url ? t('nodeEditor.urlCopied') : t('nodeEditor.copyUrl')}
											</Button>
										</div>
									))}
								</div>
							)}
						</PropertyPanel>
						<div
							className="editor-divider"
							role="separator"
							aria-orientation="vertical"
							aria-valuemin={20}
							aria-valuemax={40}
							aria-valuenow={right}
							aria-label={t('nodeEditor.resizeOutputPane')}
							tabIndex={0}
							onPointerDown={() => setDrag('right')}
							onKeyDown={(event) => {
								if (event.key.startsWith('Arrow'))
									setRight(
										Math.max(20, Math.min(40, right + (event.key === 'ArrowLeft' ? 1 : -1))),
									);
							}}
						/>
						<div className="editor-output">
							<DataPane
								title={t('editor.output')}
								unknownText={t('dataPane.noOutput')}
								items={output ?? (result ? [] : undefined)}
								emptyText={
									running
										? t('nodeEditor.waitingForThisExecutionToFinish')
										: result?.status === 'skipped'
											? t('nodeEditor.thisNodeWasSkipped')
											: t('nodeEditor.noOutputItemsExecuteTheNodeToSeeData')
								}
							>
								<div className="output-controls">
									<select
										className="form-input"
										aria-label={t('nodeEditor.outputBranch')}
										value={currentPort}
										onChange={(event) => setPort(Number(event.target.value))}
									>
										{(result?.data?.length
											? result.data
											: (resolvedDescriptor?.outputs ?? ['main'])
										).map((_, index) => (
											<option value={index} key={index}>
												{result?.outputNames?.[index] ??
													(stale
														? t('generic.outputNumber', { index })
														: resolvedDescriptor?.outputs?.[index]) ??
													t('generic.outputNumber', { index })}{' '}
												· {t('generic.itemCount', { count: result?.data?.[index]?.length ?? 0 })}
											</option>
										))}
									</select>
									<Button
										size="sm"
										variant={pinned ? 'secondary' : 'ghost'}
										disabled={!pinned && !canPin}
										onClick={() => onPin(pinned ? undefined : result?.data)}
									>
										<Pin className="w-4 h-4" />
										{pinned ? t('nodeEditor.unpin') : t('nodeEditor.pinJsonData')}
									</Button>
								</div>
								{result && (
									<>
										{!!result.runCount && result.runCount > 1 && (
											<p className="execution-detail">
												{t('nodeEditor.runCount', { count: result.runCount })}
											</p>
										)}
										{result.subExecutionId && (
											<p className="execution-detail">
												{t('nodeEditor.childExecution', { id: result.subExecutionId })}
											</p>
										)}
										<p className="execution-detail">
											{t('nodeEditor.elapsed', {
												status: result.status,
												milliseconds: (result.executionTime / 1000000).toFixed(1),
											})}
										</p>
									</>
								)}
								{result?.error && (
									<p role="alert" className="editor-error">
										{result.error}
									</p>
								)}
								{result?.errorData && (
									<details className="execution-logs" open>
										<summary>{t('nodeEditor.errorDetails')}</summary>
										<pre>{JSON.stringify(result.errorData, null, 2)}</pre>
									</details>
								)}
								{!!result?.logs?.length && (
									<details className="execution-logs" open>
										<summary>{t('nodeEditor.logCount', { count: result.logs.length })}</summary>
										<pre>{result.logs.slice(-500).join('\n')}</pre>
									</details>
								)}
							</DataPane>
						</div>
					</div>
				</MappingContext.Provider>
			</div>
		</div>
	);
}
