import { localizeCredential, t } from '../i18n';
import credentialTypes from '../generated/credentialTypes.json';
import React, { useEffect, useState } from 'react';
import { Key, Plus, Save } from 'lucide-react';
import type {
	CredentialSummary,
	NodeDescriptor,
	NodeExecutionResult,
	WorkflowNode,
	ExpressionPreviewRequest,
	Credential,
} from '../types/workflow';
import { getNodeForm, updateNodeParameter } from '../editor/nodeForm';
import { selectDatabaseConnection, useDatabaseConnection } from '../editor/databaseConnections';
import { DynamicForm, ValidationContext } from './DynamicForm';
import { CredentialsModal } from './CredentialsModal';
import { Button } from './ui/Button';
import { ExpressionContext } from './ExpressionField';

interface PropertyPanelProps {
	expressionContext?: Omit<ExpressionPreviewRequest, 'expression' | 'itemIndex'>;
	children?: React.ReactNode;
	showErrors?: boolean;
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
	children,
	showErrors = false,
	node,
	descriptor,
	onUpdate,
	onUpgradeSwitch,
	onUndoSwitch,
}: Omit<PropertyPanelProps, 'node'> & { node: WorkflowNode }) {
	const [tab, setTab] = useState<'parameters' | 'settings'>('parameters');
	useEffect(() => {
		if (showErrors) setTab('parameters');
	}, [showErrors]);
	const [credentials, setCredentials] = useState<CredentialSummary[]>([]);
	const [creatingCredential, setCreatingCredential] = useState(false);
	const [connectionDraft, setConnectionDraft] = useState<Credential>();
	const [credentialError, setCredentialError] = useState('');
	const supported = descriptor?.supportedCredentials ?? [];
	const savedTypes = supported.filter((type) => node.credentials?.[type]);
	const [authType, setAuthType] = useState(
		savedTypes.length > 1 ? 'multiple' : (savedTypes[0] ?? ''),
	);
	const credentialLabels = credentialTypes.map(localizeCredential);
	useEffect(() => {
		const selected = supported.filter((type) => node.credentials?.[type]);
		if (selected.length) setAuthType(selected.length > 1 ? 'multiple' : selected[0]);
	}, [node.credentials]);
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
	const configuration = getNodeForm(node, descriptor, authType);
	const {
		parameters,
		properties,
		credentialTypes: visibleTypes,
		beforeCredentials,
	} = configuration;
	const prepareConnection = async () => {
		try {
			if (!window.go?.main?.App?.GetNodeDatabaseConnection)
				throw new Error(t('databaseConnections.nativeRequired'));
			setConnectionDraft(await window.go.main.App.GetNodeDatabaseConnection(node));
			setCreatingCredential(true);
		} catch (error) {
			setCredentialError(
				error instanceof Error
					? error.message
					: typeof error === 'string'
						? error
						: t('databaseConnections.convertFailed'),
			);
		}
	};
	const update = (patch: Partial<WorkflowNode>) => onUpdate({ ...node, ...patch });
	const form = (fields: typeof properties) => (
		<DynamicForm
			properties={fields}
			values={parameters}
			onChange={(key, value) => onUpdate(updateNodeParameter(node, descriptor, key, value))}
		/>
	);

	return (
		<ValidationContext.Provider value={showErrors}>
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
							aria-invalid={showErrors && !node.name.trim() ? true : undefined}
							aria-describedby={
								showErrors && !node.name.trim() ? `node-name-error-${node.id}` : undefined
							}
							value={node.name}
							onChange={(event) => update({ name: event.target.value })}
						/>
						{showErrors && !node.name.trim() && (
							<p className="form-error" id={`node-name-error-${node.id}`}>
								{t('nodeEditor.nodeNameRequired')}
							</p>
						)}
					</div>
					{tab === 'parameters' ? (
						<>
							{children}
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
							<ExpressionContext.Provider value={expressionContext}>
								{!!beforeCredentials.length && form(beforeCredentials)}
								{configuration.combinedConnection && !configuration.databaseType && (
									<p className="form-help">{t('propertyPanel.savedConnectionSettingsHelp')}</p>
								)}
								{(node.type === 'deskmation.httpRequest' || !!visibleTypes.length) && (
									<section className="form-credentials">
										<div className="form-row-heading">
											<span>
												<Key className="inline w-4 h-4" />
												{t(
													configuration.databaseType
														? 'databaseConnections.connection'
														: 'propertyPanel.credentials',
												)}
											</span>
											<Button
												variant="ghost"
												size="sm"
												onClick={() => {
													setConnectionDraft(undefined);
													setCreatingCredential(true);
												}}
											>
												<Plus className="w-4 h-4" />
												{t(
													configuration.databaseType
														? 'databaseConnections.create'
														: 'credentials.create',
												)}
											</Button>
										</div>
										{node.type === 'deskmation.httpRequest' && (
											<div className="form-field">
												<label htmlFor={`authentication-${node.id}`}>
													{t('propertyPanel.authentication')}
												</label>
												<select
													className="form-input"
													id={`authentication-${node.id}`}
													value={authType}
													onChange={(event) => {
														const type = event.target.value;
														setAuthType(type);
														if (type === 'multiple') return;
														const next = { ...node.credentials };
														for (const key of supported) if (key !== type) delete next[key];
														update({ credentials: next });
													}}
												>
													<option value="">{t('propertyPanel.noAuthentication')}</option>
													{authType === 'multiple' && (
														<option value="multiple">
															{t('propertyPanel.existingCredentials')}
														</option>
													)}
													{supported.map((type) => (
														<option key={type} value={type}>
															{credentialLabels.find((item) => item.type === type)?.displayName ??
																type}
														</option>
													))}
												</select>
											</div>
										)}
										{visibleTypes.map((type) => (
											<div className="form-field" key={type}>
												<label htmlFor={`credential-${type}`}>
													{credentialLabels.find((item) => item.type === type)?.displayName ?? type}
												</label>
												<select
													id={`credential-${type}`}
													className="form-input"
													value={
														configuration.databaseType && configuration.legacyConnection
															? '__node__'
															: (node.credentials?.[type] ?? '')
													}
													aria-invalid={
														showErrors &&
														!!configuration.databaseType &&
														!configuration.legacyConnection &&
														!node.credentials?.[type]
															? true
															: undefined
													}
													onChange={(event) => {
														if (configuration.databaseType) {
															if (event.target.value !== '__node__')
																onUpdate(useDatabaseConnection(node, event.target.value));
															return;
														}
														const next = { ...node.credentials };
														if (event.target.value) next[type] = event.target.value;
														else delete next[type];
														update({ credentials: next });
													}}
												>
													<option value="">
														{t(
															configuration.databaseType
																? 'databaseConnections.select'
																: 'credentials.none',
														)}
													</option>
													{configuration.databaseType && configuration.legacyConnection && (
														<option value="__node__">
															{t('databaseConnections.savedNodeSettings')}
														</option>
													)}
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
										{configuration.databaseType && configuration.legacyConnection && (
											<div>
												<p className="form-help">{t('databaseConnections.legacyHelp')}</p>
												<Button
													size="sm"
													variant="secondary"
													onClick={() => void prepareConnection()}
												>
													{t('databaseConnections.saveNode')}
												</Button>
											</div>
										)}
										{credentialError && (
											<p role="alert" className="editor-error">
												{credentialError}
											</p>
										)}
									</section>
								)}
								{configuration.combined && (
									<p className="form-help">{t('propertyPanel.combinedFieldsHelp')}</p>
								)}
								{form(properties.filter((property) => !beforeCredentials.includes(property)))}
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
									displayName:
										node.type === 'deskmation.httpRequest'
											? t('propertyPanel.retryAllRequests')
											: t('propertyPanel.retryOnFailure'),
									description:
										node.type === 'deskmation.httpRequest'
											? t('propertyPanel.retryAllRequestsHelp')
											: undefined,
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
					databaseMode={!!configuration.databaseType}
					databaseType={configuration.databaseType}
					initialCredential={connectionDraft}
					onSaved={(credential) => {
						if (configuration.databaseType) onUpdate(selectDatabaseConnection(node, credential));
					}}
					onClose={() => setCreatingCredential(false)}
					onCredentialsChange={() => {
						void loadCredentials();
					}}
				/>
			</div>
		</ValidationContext.Provider>
	);
}

export function PropertyPanel(props: PropertyPanelProps) {
	return props.node ? <NodeConfiguration key={props.node.id} {...props} node={props.node} /> : null;
}
