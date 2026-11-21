import { t } from '../i18n';
import React, { useId, useState, useEffect } from 'react';
import { Plus, Trash2, ArrowUp, ArrowDown } from 'lucide-react';
import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import type { PropertyDefinition, Workflow } from '../types/workflow';
import { collectionRows, getDefaultParameters, isPropertyVisible } from '../editor/formUtils';
import { FixedCollection } from './FixedCollection';
import { Button } from './ui/Button';
import { ParameterField } from './ExpressionField';
import { DataTableSelect } from './DataTableSelect';

interface DynamicFormProps {
	properties: PropertyDefinition[];
	values: Record<string, unknown>;
	onChange: (key: string, value: unknown) => void;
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

export function DynamicForm({ properties, values: saved, onChange }: DynamicFormProps) {
	const prefix = useId();
	const values = getDefaultParameters(properties, saved);
	if (!properties.length)
		return <p className="form-empty">{t('dynamicForm.thisNodeHasNoAdditionalParameters')}</p>;
	return (
		<div className="dynamic-form">
			{properties
				.filter((property) => property.type !== 'hidden' && isPropertyVisible(property, values))
				.map((property) => {
					const value = values[property.name];
					const id = `${prefix}-${property.name}`;
					const rows = collectionRows(value);
					return (
						<div className="form-field" key={property.name}>
							<label htmlFor={id}>
								{property.displayName}
								{property.required && <span aria-hidden="true"> *</span>}
							</label>
							<ParameterField
								property={property}
								value={value}
								id={id}
								onChange={(next) => onChange(property.name, next)}
							>
								{property.type === 'collection' ? (
									<div className="form-collection" id={id}>
										{rows.map((row, index) => (
											<div className="form-row" key={index}>
												<div className="form-row-heading">
													<span>
														{t('dynamicForm.rule')}
														{index + 1}
													</span>
													<Button
														variant="ghost"
														size="icon"
														aria-label="Move rule up"
														disabled={index === 0}
														onClick={() => {
															const next = [...rows];
															[next[index - 1], next[index]] = [next[index], next[index - 1]];
															onChange(property.name, next);
														}}
													>
														<ArrowUp className="w-4 h-4" />
													</Button>
													<Button
														variant="ghost"
														size="icon"
														aria-label="Move rule down"
														disabled={index === rows.length - 1}
														onClick={() => {
															const next = [...rows];
															[next[index], next[index + 1]] = [next[index + 1], next[index]];
															onChange(property.name, next);
														}}
													>
														<ArrowDown className="w-4 h-4" />
													</Button>
													<Button
														variant="ghost"
														size="icon"
														aria-label={t('dynamicForm.deleteRule', { p0: index + 1 })}
														onClick={() =>
															onChange(
																property.name,
																rows.filter((_, current) => current !== index),
															)
														}
													>
														<Trash2 size={16} />
													</Button>
												</div>
												<DynamicForm
													properties={property.properties ?? []}
													values={row}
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
											{t('editor.addRule')}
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
								) : property.type === 'boolean' ? (
									<input
										id={id}
										type="checkbox"
										checked={value === true}
										onChange={(event) => onChange(property.name, event.target.checked)}
									/>
								) : property.type === 'options' ? (
									<select
										id={id}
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
								) : property.type === 'textarea' || property.type === 'json' ? (
									<textarea
										id={id}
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
										className="form-input"
										type={
											property.type === 'number'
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
										variant="ghost"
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
										Choose path
									</Button>
								)}
							</ParameterField>
							{property.description && <p className="form-help">{property.description}</p>}
						</div>
					);
				})}
		</div>
	);
}
