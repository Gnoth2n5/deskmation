import { createContext, useContext, useEffect, useId, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import type { ExpressionPreviewRequest, PropertyDefinition } from '../types/workflow';
import { t } from '../i18n';
import { Button } from './ui/Button';
import { FIELD_DRAG_TYPE, getDataFields } from '../editor/dataFields';

export interface MappingTarget {
	id: string;
	label: string;
	insert: (path: string) => void;
}
export const MappingContext = createContext<(target: MappingTarget) => void>(() => {});

export const ExpressionContext = createContext<
	Omit<ExpressionPreviewRequest, 'expression' | 'itemIndex'> | undefined
>(undefined);

export function ParameterField({
	property,
	value,
	id,
	onChange,
	children,
	'aria-invalid': invalid,
	'aria-describedby': describedBy,
}: {
	property: PropertyDefinition;
	value: unknown;
	id: string;
	onChange: (value: unknown) => void;
	children: ReactNode;
	'aria-invalid'?: boolean;
	'aria-describedby'?: string;
}) {
	const context = useContext(ExpressionContext);
	const activate = useContext(MappingContext);
	const change = useRef(onChange);
	change.current = onChange;
	const fixed = useRef(value);
	const expression = typeof value === 'string' && value.includes('{{');
	const eligible =
		context &&
		!property.noExpression &&
		!['collection', 'fixedCollection', 'password', 'hidden', 'notice'].includes(property.type) &&
		property.name !== 'jsCode';
	const selectMode = (nextExpression: boolean, focusEditor: boolean) => {
		if (nextExpression !== expression) {
			if (nextExpression) {
				fixed.current = value;
				onChange(`{{ ${JSON.stringify(value ?? property.default ?? '')} }}`);
			} else {
				onChange(fixed.current === value ? (property.default ?? '') : fixed.current);
			}
		}
		if (focusEditor) requestAnimationFrame(() => document.getElementById(id)?.focus());
	};
	if (!eligible) return children;
	return (
		<div
			className="parameter-input"
			onFocusCapture={() =>
				activate({
					id,
					label: property.displayName,
					insert: (path) => change.current(`{{ ${path} }}`),
				})
			}
			onDragOver={(event) => {
				if (event.dataTransfer.types.includes(FIELD_DRAG_TYPE)) event.preventDefault();
			}}
			onDrop={(event) => {
				const path = event.dataTransfer.getData(FIELD_DRAG_TYPE);
				if (!path) return;
				event.preventDefault();
				onChange(`{{ ${path} }}`);
			}}
		>
			<div
				className="expression-switch"
				role="radiogroup"
				aria-label={t('expression.valueMode', { field: property.displayName })}
				onKeyDown={(event) => {
					if (
						!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown', 'Home', 'End'].includes(event.key)
					)
						return;
					event.preventDefault();
					const group = event.currentTarget;
					selectMode(
						event.key === 'Home' ? false : event.key === 'End' ? true : !expression,
						false,
					);
					requestAnimationFrame(() =>
						group.querySelector<HTMLButtonElement>('[aria-checked="true"]')?.focus(),
					);
				}}
			>
				<Button
					size="sm"
					variant="ghost"
					className="mode-option"
					role="radio"
					aria-checked={!expression}
					tabIndex={expression ? -1 : 0}
					onClick={(event) => selectMode(false, event.detail > 0)}
				>
					{t('expression.fixed')}
				</Button>
				<Button
					size="sm"
					variant="ghost"
					className="mode-option"
					role="radio"
					aria-checked={expression}
					tabIndex={expression ? 0 : -1}
					onClick={(event) => selectMode(true, event.detail > 0)}
				>
					{t('expression.expression')}
				</Button>
			</div>
			{expression ? (
				<ExpressionField
					id={id}
					value={value}
					onChange={onChange}
					aria-invalid={invalid}
					aria-describedby={describedBy}
				/>
			) : (
				children
			)}
		</div>
	);
}

function ExpressionField({
	id,
	value,
	onChange,
	'aria-invalid': invalid,
	'aria-describedby': describedBy,
}: {
	id: string;
	value: string;
	onChange: (value: string) => void;
	'aria-invalid'?: boolean;
	'aria-describedby'?: string;
}) {
	const context = useContext(ExpressionContext);
	const input = useRef<HTMLTextAreaElement>(null);
	const listId = useId();
	const [itemIndex, setItemIndex] = useState(0);
	const [preview, setPreview] = useState<{ value?: unknown; error?: string; pending?: boolean }>(
		{},
	);
	const [completion, setCompletion] = useState(false);
	const [active, setActive] = useState(0);
	const [prefix, setPrefix] = useState('');
	useEffect(
		() => setItemIndex((index) => Math.min(index, Math.max(0, (context?.items.length ?? 0) - 1))),
		[context?.items.length],
	);
	const suggestions = useMemo(() => {
		const fields = getDataFields(context?.items[itemIndex]?.json ?? {});
		return [
			'$json',
			'$input.item.json',
			'$input.all()',
			'$input.first().json',
			'$input.last().json',
			'$itemIndex',
			'$binary',
			'$execution.id',
			'$execution.mode',
			'$execution.resumeUrl',
			'$workflow.id',
			'$workflow.name',
			'$vars',
			'$now.toISO()',
			'$today.toISO()',
			...fields.map((field) => field.path),
			...(context?.workflow.nodes ?? []).flatMap((node) => [
				`$(${JSON.stringify(node.name || node.id)}).item.json`,
				`$(${JSON.stringify(node.name || node.id)}).first().json`,
				`$(${JSON.stringify(node.name || node.id)}).all()`,
			]),
		].filter((candidate) => candidate.startsWith(prefix));
	}, [context, itemIndex, prefix]);
	useEffect(() => {
		if (completion)
			document.getElementById(`${listId}-${active}`)?.scrollIntoView?.({ block: 'nearest' });
	}, [active, completion, listId, suggestions]);
	useEffect(() => {
		let cancelled = false;
		setPreview({ pending: true });
		const timer = setTimeout(async () => {
			const api = window.go?.main?.App?.PreviewExpression;
			if (!context || !api) {
				if (!cancelled) setPreview({ error: t('expression.previewUnavailable') });
				return;
			}
			try {
				const next = await api({ ...context, expression: value, itemIndex });
				if (!cancelled) setPreview(next);
			} catch (error) {
				if (!cancelled)
					setPreview({
						error: error instanceof Error ? error.message : t('expression.previewFailed'),
					});
			}
		}, 300);
		return () => {
			cancelled = true;
			clearTimeout(timer);
		};
	}, [context, value, itemIndex]);
	const insert = (candidate: string) => {
		let cursor = input.current?.selectionStart ?? value.length;
		const closing = value.lastIndexOf('}}');
		const firstOpening = value.lastIndexOf('{{', closing);
		if (closing >= 0 && (cursor <= firstOpening + 2 || cursor > closing)) {
			onChange(value.slice(0, firstOpening + 2) + ` ${candidate} ` + value.slice(closing));
			setCompletion(false);
			return;
		}
		if (closing >= 0 && cursor > closing) cursor = closing;
		const dollar = value.lastIndexOf('$', cursor - 1);
		const opening = value.lastIndexOf('{{', cursor);
		const start = dollar > opening ? dollar : cursor;
		onChange(value.slice(0, start) + candidate + value.slice(cursor));
		setCompletion(false);
		requestAnimationFrame(() => {
			input.current?.focus();
			input.current?.setSelectionRange(start + candidate.length, start + candidate.length);
		});
	};
	return (
		<div className="expression-field">
			<textarea
				id={id}
				aria-invalid={invalid}
				aria-describedby={describedBy}
				ref={input}
				className="form-input"
				value={value}
				spellCheck={false}
				role="combobox"
				aria-multiline="true"
				aria-label={t('expression.expression')}
				aria-expanded={completion}
				aria-controls={listId}
				aria-autocomplete="list"
				aria-activedescendant={
					completion && suggestions[active] ? `${listId}-${active}` : undefined
				}
				onChange={(event) => {
					onChange(event.target.value);
					const cursor = event.target.selectionStart;
					const dollar = event.target.value.lastIndexOf('$', cursor - 1);
					setPrefix(dollar >= 0 ? event.target.value.slice(dollar, cursor) : '');
					setCompletion(dollar >= 0);
					setActive(0);
				}}
				onKeyDown={(event) => {
					if (event.ctrlKey && event.code === 'Space') {
						event.preventDefault();
						setPrefix('');
						setCompletion(true);
						return;
					}
					if (!completion) return;
					if (event.key === 'Escape') {
						event.preventDefault();
						event.stopPropagation();
						setCompletion(false);
					}
					if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
						event.preventDefault();
						setActive((index) =>
							Math.max(
								0,
								Math.min(suggestions.length - 1, index + (event.key === 'ArrowDown' ? 1 : -1)),
							),
						);
					}
					if (event.key === 'Enter' && suggestions[active]) {
						event.preventDefault();
						insert(suggestions[active]);
					}
				}}
			/>
			<Button
				size="sm"
				variant="secondary"
				onClick={() => {
					setPrefix('');
					setCompletion(!completion);
					setActive(0);
				}}
			>
				{t('expression.insertField')}
			</Button>
			{completion && (
				<div
					className="expression-completions"
					id={listId}
					role="listbox"
					aria-label={t('expression.suggestions')}
				>
					{suggestions.map((candidate, index) => (
						<button
							type="button"
							role="option"
							id={`${listId}-${index}`}
							key={candidate}
							aria-selected={active === index}
							onMouseDown={(event) => event.preventDefault()}
							onClick={() => insert(candidate)}
						>
							{candidate}
						</button>
					))}
				</div>
			)}
			{(context?.items.length ?? 0) > 1 && (
				<label>
					{t('expression.inputItem')}
					<select value={itemIndex} onChange={(event) => setItemIndex(Number(event.target.value))}>
						{context?.items.map((_, index) => (
							<option key={index} value={index}>
								{index + 1}
							</option>
						))}
					</select>
				</label>
			)}
			<div className="expression-preview" aria-live="polite">
				{preview.pending
					? t('expression.evaluating')
					: (preview.error ?? JSON.stringify(preview.value, null, 2) ?? t('expression.noValue'))}
			</div>
		</div>
	);
}
