import { t } from '../i18n';
import {
	createContext,
	useContext,
	useId,
	useRef,
	useState,
	useEffect,
	lazy,
	Suspense,
} from 'react';
import { Plus, Trash2, ArrowUp, ArrowDown } from 'lucide-react';
import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import type { PropertyDefinition, Workflow } from '../types/workflow';
import {
	collectionRows,
	getDefaultParameters,
	getParameterIssues,
	isPropertyVisible,
} from '../editor/formUtils';
import { FixedCollection } from './FixedCollection';
import { Button } from './ui/Button';
import { ParameterField } from './ExpressionField';
import { DataTableSelect } from './DataTableSelect';

export const ValidationContext = createContext(false);
const CodeEditor = lazy(() => import('./CodeEditor'));

interface DynamicFormProps {
	properties: PropertyDefinition[];
	values: Record<string, unknown>;
	onChange: (key: string, value: unknown) => void;
	path?: string;
}

function displayValue(value: unknown): string {
	if (value === null || value === undefined) return '';
	return typeof value === 'string'
		? value
		: typeof value === 'object'
			? JSON.stringify(value, null, 2)
			: String(value);
}

function WorkflowSelect({
	id,
	value,
	onChange,
}: { id: string; value: string; onChange: (value: string) => void }) {
	const [workflows, setWorkflows] = useState<Workflow[]>([]);
	const [error, setError] = useState('');
	useEffect(() => {
		let active = true;
		const service = window.go?.main?.App;
		if (service?.ListWorkflows)
			void service
				.ListWorkflows()
				.then((items) => {
					if (active)
						setWorkflows(
							(items ?? []).filter((workflow) =>
								workflow.nodes.some(
									(node) => node.type === 'deskmation.workflowInputTrigger' && !node.disabled,
								),
							),
						);
				})
				.catch(() => {
					if (active) setError(t('dynamicForm.workflowsCouldNotLoad'));
				});
		return () => {
			active = false;
		};
	}, []);
	if (!window.go?.main?.App?.ListWorkflows)
		return (
			<input
				id={id}
				className="form-input"
				value={value}
				onChange={(event) => onChange(event.target.value)}
			/>
		);
	return (
		<>
			<select
				id={id}
				className="form-input"
				value={value}
				onChange={(event) => onChange(event.target.value)}
			>
				<option value="">{t('dynamicForm.selectWorkflow')}</option>
				{workflows.map((workflow) => (
					<option key={workflow.id} value={workflow.id}>
						{workflow.name}
					</option>
				))}
				{value && !workflows.some((workflow) => workflow.id === value) && (
					<option value={value}>{value}</option>
				)}
			</select>
			{error && <p role="alert">{error}</p>}
		</>
	);
}

export function DynamicForm({ properties, values: saved, onChange, path = '' }: DynamicFormProps) {
	const values = getDefaultParameters(properties, saved);
	const visible = properties.filter(
		(property) => property.type !== 'hidden' && isPropertyVisible(property, values),
	);
	const sections = [
		...new Set(visible.flatMap((property) => (property.section ? [property.section] : []))),
	];
	const render = (fields: PropertyDefinition[]) => {
		if (!fields.some((field) => field.row))
			return <FormFields properties={fields} values={values} onChange={onChange} path={path} />;
		const rows = new Map<string, PropertyDefinition[]>();
		for (const field of fields) {
			const key = field.row ? `row:${field.row}` : field.name;
			rows.set(key, [...(rows.get(key) ?? []), field]);
		}
		return (
			<div className="dynamic-form">
				{[...rows.entries()].map(([key, fields]) => (
					<FormFields
						key={key}
						properties={fields}
						values={values}
						onChange={onChange}
						path={path}
						className={key.startsWith('row:') ? 'form-inline-row' : undefined}
					/>
				))}
			</div>
		);
	};
	const main = visible.filter((property) => !property.section);
	if (!sections.length) return render(main);
	return (
		<div className="dynamic-form">
			{!!main.length && render(main)}
			{sections.map((section) => {
				const fields = visible.filter((property) => property.section === section);
				const configured = fields.some((field) => {
					const value = values[field.name];
					if (value === undefined || value === null || value === '') return false;
					if (value === false && field.default === undefined) return false;
					if (Array.isArray(value) && !value.length) return false;
					return (
						JSON.stringify(value) !== JSON.stringify(field.default) &&
						!['{}', '[]'].includes(String(value))
					);
				});
				return (
					<details className="form-section" key={section} open={configured}>
						<summary>{section}</summary>
						{render(fields)}
					</details>
				);
			})}
		</div>
	);
}

function FormFields({
	properties,
	values: saved,
	onChange,
	path = '',
	className = '',
}: DynamicFormProps & { className?: string }) {
	const prefix = useId();
	const rowKeys = useRef<Record<string, string[]>>({});
	const showErrors = useContext(ValidationContext);
	const values = getDefaultParameters(properties, saved);
	const issues = showErrors ? getParameterIssues(properties, saved) : [];
	if (!properties.length)
		return <p className="form-empty">{t('dynamicForm.thisNodeHasNoAdditionalParameters')}</p>;
	return (
		<div className={`dynamic-form ${className}`}>
			{properties
				.filter((property) => property.type !== 'hidden' && isPropertyVisible(property, values))
				.map((property) => {
					const value = values[property.name];
					const id = `${prefix}-${property.name}`;
					const rows = collectionRows(value);
					const keys = rowKeys.current[property.name] ?? [];
					rowKeys.current[property.name] = keys;
					while (keys.length < rows.length) keys.push(crypto.randomUUID());
					const issue = issues.find((item) => item.path === property.name);
					const validation = {
						'aria-invalid': issue ? true : undefined,
						'aria-describedby': issue ? `${id}-error` : undefined,
					};
					const rule = property.name === 'rules' || property.name === 'conditions';
					const field = property.name === 'assignments' || property.name === 'formFields';
					return (
						<div
							className="form-field"
							key={property.name}
							data-parameter-path={path + property.name}
						>
							<label
								htmlFor={id}
								onClick={
									property.name === 'jsCode'
										? (event) => {
												event.preventDefault();
												document.getElementById(id)?.focus();
											}
										: undefined
								}
							>
								{property.displayName}
								{property.required && <span aria-hidden="true"> *</span>}
							</label>
							<ParameterField
								property={property}
								value={value}
								id={id}
								onChange={(next) => onChange(property.name, next)}
								{...validation}
							>
								{property.type === 'collection' ? (
									<div className="form-collection" id={id}>
										{rows.map((row, index) => (
											<div className="form-row" key={keys[index]}>
												<div className="form-row-heading">
													<span>
														{rule
															? `${t('dynamicForm.rule')} ${index + 1}`
															: t(field ? 'dynamicForm.field' : 'dynamicForm.item', {
																	index: index + 1,
																})}
													</span>
													<Button
														variant="ghost"
														size="icon"
														aria-label={t('dynamicForm.moveUp')}
														disabled={index === 0}
														onClick={() => {
															const next = [...rows];
															[next[index - 1], next[index]] = [next[index], next[index - 1]];
															[keys[index - 1], keys[index]] = [keys[index], keys[index - 1]];
															onChange(property.name, next);
														}}
													>
														<ArrowUp className="w-4 h-4" />
													</Button>
													<Button
														variant="ghost"
														size="icon"
														aria-label={t('dynamicForm.moveDown')}
														disabled={index === rows.length - 1}
														onClick={() => {
															const next = [...rows];
															[next[index], next[index + 1]] = [next[index + 1], next[index]];
															[keys[index], keys[index + 1]] = [keys[index + 1], keys[index]];
															onChange(property.name, next);
														}}
													>
														<ArrowDown className="w-4 h-4" />
													</Button>
													<Button
														variant="ghost"
														size="icon"
														aria-label={t('dynamicForm.deleteItem', { index: index + 1 })}
														onClick={() => {
															keys.splice(index, 1);
															onChange(
																property.name,
																rows.filter((_, current) => current !== index),
															);
														}}
													>
														<Trash2 size={16} />
													</Button>
												</div>
												<DynamicForm
													properties={property.properties ?? []}
													values={row}
													path={`${path}${property.name}.${index}.`}
													onChange={(key, next) =>
														onChange(
															property.name,
															rows.map((item, current) =>
																current === index ? { ...item, [key]: next } : item,
															),
														)
													}
												/>
											</div>
										))}
										<Button
											variant="secondary"
											size="sm"
											onClick={() =>
												onChange(property.name, [
													...rows,
													{
														...getDefaultParameters(property.properties ?? []),
														...(property.properties?.some((child) => child.name === 'id')
															? { id: crypto.randomUUID() }
															: {}),
													},
												])
											}
										>
											<Plus size={16} />
											{t(
												rule
													? 'editor.addRule'
													: field
														? 'dynamicForm.addField'
														: 'dynamicForm.addItem',
											)}
										</Button>
									</div>
								) : property.type === 'fixedCollection' ? (
									<FixedCollection
										values={
											Array.isArray(value)
												? value.filter(isRecord).map((row) => ({
														name: displayValue(row.name),
														value: displayValue(row.value),
													}))
												: []
										}
										placeholderName={property.placeholder}
										id={id}
										onChange={(next) => onChange(property.name, next)}
									/>
								) : property.type === 'dataTable' ? (
									<DataTableSelect
										id={id}
										value={displayValue(value)}
										onChange={(next) => onChange(property.name, next)}
									/>
								) : property.type === 'workflow' ? (
									<WorkflowSelect
										id={id}
										value={displayValue(value)}
										onChange={(next) => onChange(property.name, next)}
									/>
								) : property.type === 'notice' ? (
									<output id={id}>{displayValue(value)}</output>
								) : property.type === 'boolean' ? (
									<input
										id={id}
										{...validation}
										type="checkbox"
										checked={value === true}
										onChange={(event) => onChange(property.name, event.target.checked)}
									/>
								) : property.type === 'options' ? (
									<select
										id={id}
										{...validation}
										className="form-input"
										value={displayValue(value)}
										onChange={(event) =>
											onChange(
												property.name,
												property.options?.find(
													(option) => String(option.value) === event.target.value,
												)?.value ?? event.target.value,
											)
										}
									>
										{property.options?.map((option) => (
											<option key={String(option.value)} value={String(option.value)}>
												{option.name}
											</option>
										))}
									</select>
								) : property.name === 'jsCode' ? (
									<Suspense fallback={<p className="form-help">{t('generic.loading')}</p>}>
										<CodeEditor
											id={id}
											value={displayValue(value)}
											onChange={(next) => onChange(property.name, next)}
											{...validation}
										/>
									</Suspense>
								) : property.type === 'textarea' || property.type === 'json' ? (
									<textarea
										id={id}
										{...validation}
										className="form-input form-code"
										rows={property.name === 'jsCode' ? 12 : 4}
										value={displayValue(value)}
										placeholder={property.placeholder}
										required={property.required}
										spellCheck={false}
										onChange={(event) => onChange(property.name, event.target.value)}
									/>
								) : (
									<input
										id={id}
										{...validation}
										className="form-input"
										type={
											property.type === 'time'
												? 'time'
												: property.type === 'number'
													? 'number'
													: property.type === 'password'
														? 'password'
														: 'text'
										}
										value={displayValue(value)}
										placeholder={property.placeholder}
										required={property.required}
										min={property.min}
										max={property.max}
										step={property.type === 'number' ? 'any' : undefined}
										autoComplete={property.type === 'password' ? 'new-password' : 'off'}
										onChange={(event) =>
											onChange(
												property.name,
												property.type === 'number' && event.target.value !== ''
													? Number(event.target.value)
													: event.target.value,
											)
										}
									/>
								)}
								{/Path$/.test(property.name) && window.go?.main?.App?.ChoosePath && (
									<Button
										size="sm"
										variant="secondary"
										onClick={async () => {
											const kind =
												property.name === 'folderPath' ||
												values.operation === 'list' ||
												(property.name === 'destinationPath' && values.operation === 'unzip')
													? 'directory'
													: property.name === 'destinationPath' ||
															String(values.operation).startsWith('write')
														? 'save'
														: 'file';
											const path = await window.go.main.App.ChoosePath(kind);
											if (path) onChange(property.name, path);
										}}
									>
										{t('dynamicForm.choosePath')}
									</Button>
								)}
							</ParameterField>

							{issue && (
								<p id={`${id}-error`} className="form-error">
									{issue.message}
								</p>
							)}
							{property.description && <p className="form-help">{property.description}</p>}
						</div>
					);
				})}
		</div>
	);
}
