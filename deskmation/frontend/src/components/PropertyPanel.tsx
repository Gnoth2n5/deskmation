import { t } from '../i18n';
import React, { useEffect, useState } from 'react';
import { Key, Plus, Save } from 'lucide-react';
import type {
	CredentialSummary,
	NodeDescriptor,
	NodeExecutionResult,
	WorkflowNode,
	ExpressionPreviewRequest,
} from '../types/workflow';
import { getDefaultParameters } from '../editor/formUtils';
import { DynamicForm } from './DynamicForm';
import { CredentialsModal } from './CredentialsModal';
import { Button } from './ui/Button';
import { ExpressionContext } from './ExpressionField';

interface PropertyPanelProps {
	expressionContext?: Omit<ExpressionPreviewRequest, 'expression' | 'itemIndex'>;
	node: WorkflowNode | null;
	descriptor?: NodeDescriptor;
	nodeResult?: NodeExecutionResult;
	onClose: () => void;
	onUpdate: (node: WorkflowNode) => void;
	onUpgradeSwitch?: () => void;
	onUndoSwitch?: () => void;
}

function NodeConfiguration({
	expressionContext,
	node,
	descriptor,
	onUpdate,
	onUpgradeSwitch,
	onUndoSwitch,
}: Omit<PropertyPanelProps, 'node'> & { node: WorkflowNode }) {
	const [tab, setTab] = useState<'parameters' | 'settings'>('parameters');
	const [credentials, setCredentials] = useState<CredentialSummary[]>([]);
	const [creatingCredential, setCreatingCredential] = useState(false);
	const [credentialError, setCredentialError] = useState('');
	const loadCredentials = async () => {
		try {
			setCredentials((await window.go?.main?.App?.ListCredentials()) ?? []);
		} catch {
			setCredentialError(t('propertyPanel.credentialsCouldNotBeLoadedTryAgain'));
		}
	};
	useEffect(() => {
		void loadCredentials();
	}, []);
	const parameters = getDefaultParameters(descriptor?.properties ?? [], node.parameters);
	const update = (patch: Partial<WorkflowNode>) => onUpdate({ ...node, ...patch });
	return (
		<div className="node-configuration">
			<nav className="editor-tabs" aria-label={t('propertyPanel.nodeConfigurationTabs')}>
				<Button
					variant={tab === 'parameters' ? 'secondary' : 'ghost'}
					size="sm"
					aria-pressed={tab === 'parameters'}
					onClick={() => setTab('parameters')}
				>
					{t('editor.parameters')}
				</Button>
				<Button
					variant={tab === 'settings' ? 'secondary' : 'ghost'}
					size="sm"
					aria-pressed={tab === 'settings'}
					onClick={() => setTab('settings')}
				>
					{t('generic.settings')}
				</Button>
			</nav>
			<div
				role="region"
				tabIndex={0}
				aria-label={t('propertyPanel.configuration')}
				className="configuration-scroll custom-scrollbar overflow-auto"
			>
				<div className="form-field">
					<label htmlFor={`node-name-${node.id}`}>{t('propertyPanel.nodeName')}</label>
					<input
						id={`node-name-${node.id}`}
						className="form-input"
						value={node.name}
						onChange={(event) => update({ name: event.target.value })}
					/>
				</div>
				{tab === 'parameters' ? (
					<>
						{node.type === 'deskmation.switch' && (
							<section className="form-help">
								{node.typeVersion < 2 && (
									<Button size="sm" variant="secondary" onClick={onUpgradeSwitch}>
										{t('propertyPanel.enableDynamicOutputs')}
									</Button>
								)}
								{onUndoSwitch && (
									<Button size="sm" variant="ghost" onClick={onUndoSwitch}>
										{t('propertyPanel.undoBranchingChange')}
									</Button>
								)}
							</section>
						)}
						{descriptor?.description && <p className="form-help">{descriptor.description}</p>}
						{!!descriptor?.supportedCredentials?.length && (
							<section className="form-credentials">
								<div className="form-row-heading">
									<span>
										<Key className="inline w-4 h-4" />
										{t('propertyPanel.credentials')}
									</span>
									<Button variant="ghost" size="sm" onClick={() => setCreatingCredential(true)}>
										<Plus className="w-4 h-4" />
										{t('credentials.create')}
									</Button>
								</div>
								{descriptor.supportedCredentials.map((type) => (
									<div className="form-field" key={type}>
										<label htmlFor={`credential-${type}`}>
											{type.replace(/Auth$|Webhook$|Api$/g, '')}
										</label>
										<select
											id={`credential-${type}`}
											className="form-input"
											value={node.credentials?.[type] ?? ''}
											onChange={(event) => {
												const next = { ...node.credentials };
												if (event.target.value) next[type] = event.target.value;
												else delete next[type];
												update({ credentials: next });
											}}
										>
											<option value="">{t('credentials.none')}</option>
											{credentials
												.filter((credential) => credential.type === type)
												.map((credential) => (
													<option value={credential.id} key={credential.id}>
														{credential.name}
													</option>
												))}
										</select>
									</div>
								))}
								{credentialError && (
									<p role="alert" className="editor-error">
										{credentialError}
									</p>
								)}
							</section>
						)}
						<ExpressionContext.Provider value={expressionContext}>
							<DynamicForm
								properties={(descriptor?.properties ?? []).filter(
									(property) =>
										!descriptor?.supportedCredentials?.some((type) => node.credentials?.[type]) ||
										![
											'host',
											'port',
											'database',
											'user',
											'password',
											'botToken',
											'webhookUrl',
										].includes(property.name),
								)}
								values={parameters}
								onChange={(key, value) => update({ parameters: { ...parameters, [key]: value } })}
							/>
						</ExpressionContext.Provider>
					</>
				) : (
					<DynamicForm
						properties={[
							{ name: 'disabled', displayName: t('propertyPanel.disableNode'), type: 'boolean' },
							{
								name: 'executeOnce',
								displayName: t('propertyPanel.executeOnce'),
								type: 'boolean',
								description: t('propertyPanel.useOnlyTheFirstInputItem'),
							},
							{
								name: 'retryOnFail',
								displayName: t('propertyPanel.retryOnFailure'),
								type: 'boolean',
							},
							{
								name: 'maxTries',
								displayName: t('propertyPanel.maximumAttempts'),
								type: 'number',
								default: 3,
								min: 1,
								max: 10,
								displayOptions: { show: { retryOnFail: [true] } },
							},
							{
								name: 'waitBetweenTries',
								displayName: t('propertyPanel.retryDelayMs'),
								type: 'number',
								default: 1000,
								min: 0,
								max: 60000,
								displayOptions: { show: { retryOnFail: [true] } },
							},
							{
								name: 'onError',
								displayName: t('propertyPanel.onError'),
								type: 'options',
								default: 'stop',
								options: [
									{ name: t('propertyPanel.stopWorkflow'), value: 'stop' },
									{ name: t('propertyPanel.continueWithErrorData'), value: 'continue' },
									{ name: t('propertyPanel.continueWithErrorOutput'), value: 'errorOutput' },
								],
							},
						]}
						values={{
							disabled: node.disabled,
							executeOnce: node.executeOnce,
							retryOnFail: node.retryOnFail,
							maxTries: node.maxTries,
							waitBetweenTries: node.waitBetweenTries,
							onError: node.onError,
						}}
						onChange={(key, value) => {
							if (key === 'disabled' || key === 'executeOnce' || key === 'retryOnFail')
								update({ [key]: value === true });
							else if (
								(key === 'maxTries' || key === 'waitBetweenTries') &&
								typeof value === 'number'
							)
								update({ [key]: value });
							else if (key === 'onError' && typeof value === 'string') update({ onError: value });
						}}
					/>
				)}
			</div>
			<p className="configuration-footer">
				<Save className="w-4 h-4" />
				{t('propertyPanel.changesStayInThisWorkflowSaveWorkflowToStore')}
			</p>
			<CredentialsModal
				isOpen={creatingCredential}
				onClose={() => setCreatingCredential(false)}
				onCredentialsChange={() => {
					void loadCredentials();
				}}
			/>
		</div>
	);
}

export function PropertyPanel(props: PropertyPanelProps) {
	return props.node ? <NodeConfiguration key={props.node.id} {...props} node={props.node} /> : null;
}
