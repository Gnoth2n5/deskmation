import { t } from '../../i18n';
import React, { useEffect, useState } from 'react';
import type { Item } from '../../types/workflow';
import { Button } from '../ui/Button';
import { FIELD_DRAG_TYPE, getDataFields } from '../../editor/dataFields';

interface DataPaneProps {
	title: string;
	items?: Item[] | null;
	children?: React.ReactNode;
	emptyText?: string;
	unknownText?: string;
	onInsertField?: (path: string) => void;
	mappingLabel?: string;
}
const PAGE_SIZE = 50;

export function DataPane({
	title,
	items,
	children,
	unknownText,
	emptyText = t('dataPane.noItems'),
	onInsertField,
	mappingLabel,
}: DataPaneProps) {
	const [mode, setMode] = useState<'json' | 'table' | 'schema'>(onInsertField ? 'schema' : 'table');
	const [page, setPage] = useState(0);
	const [error, setError] = useState('');
	useEffect(() => {
		setPage(0);
	}, [items]);
	const safePage = Math.min(page, Math.max(0, Math.ceil((items?.length ?? 0) / PAGE_SIZE) - 1));
	const visible = items?.slice(safePage * PAGE_SIZE, (safePage + 1) * PAGE_SIZE) ?? [];
	const columns = Array.from(
		new Set(visible.flatMap((item) => Object.keys(item.json ?? {}))),
	).slice(0, 50);
	return (
		<section className="data-pane" aria-label={title}>
			<header className="data-pane-header">
				<strong>{title}</strong>
				<span>{t('generic.itemCount', { count: items?.length ?? 0 })}</span>
			</header>
			{children}
			<nav className="editor-tabs" aria-label={t('dataPane.displayMode', { p0: title })}>
				<Button
					size="sm"
					variant={mode === 'schema' ? 'secondary' : 'ghost'}
					aria-pressed={mode === 'schema'}
					onClick={() => setMode('schema')}
				>
					{t('editor.schema')}
				</Button>
				<Button
					size="sm"
					variant={mode === 'table' ? 'secondary' : 'ghost'}
					aria-pressed={mode === 'table'}
					onClick={() => setMode('table')}
				>
					{t('editor.table')}
				</Button>
				<Button
					size="sm"
					variant={mode === 'json' ? 'secondary' : 'ghost'}
					aria-pressed={mode === 'json'}
					onClick={() => setMode('json')}
				>
					{t('editor.json')}
				</Button>
				<Button
					size="sm"
					variant="ghost"
					disabled={!items}
					onClick={async () => {
						try {
							await navigator.clipboard.writeText(JSON.stringify(items, null, 2));
						} catch {
							setError(t('dataPane.dataCouldNotBeCopiedTryAgain'));
						}
					}}
				>
					{t('generic.copy')}
				</Button>
			</nav>
			{error && (
				<p className="editor-error" role="alert">
					{error}
				</p>
			)}
			<div className="data-pane-content custom-scrollbar" tabIndex={0}>
				{items === undefined || items === null ? (
					<p className="editor-empty">
						{unknownText ?? t('dataPane.inputWasNotCapturedForThisExecutionRunPrevious')}
					</p>
				) : !items.length ? (
					<p className="editor-empty">{emptyText}</p>
				) : mode === 'json' ? (
					<pre>{JSON.stringify(visible, null, 2)}</pre>
				) : mode === 'schema' ? (
					<div className="data-schema">
						{onInsertField && (
							<p className="form-help">
								{mappingLabel
									? t('expression.selectedParameter', { field: mappingLabel })
									: t('expression.mapHint')}
							</p>
						)}
						{getDataFields(visible[0]?.json ?? {}).map((field) => (
							<div
								key={field.path}
								className="schema-field"
								style={{ paddingInlineStart: `calc(var(--editor-small-space) * ${field.depth})` }}
							>
								{onInsertField ? (
									<button
										type="button"
										draggable
										className="schema-path"
										aria-label={t('expression.insertPath', { path: field.path })}
										onDragStart={(event) => {
											event.dataTransfer.setData(FIELD_DRAG_TYPE, field.path);
											event.dataTransfer.setData('text/plain', field.path);
											event.dataTransfer.effectAllowed = 'copy';
										}}
										onClick={() => onInsertField(field.path)}
									>
										{field.path}
									</button>
								) : (
									<code className="schema-path">{field.path}</code>
								)}
								<span>
									{Array.isArray(field.value)
										? '[]'
										: typeof field.value === 'object' && field.value !== null
											? '{}'
											: String(field.value)}
								</span>
							</div>
						))}
					</div>
				) : (
					<table className="data-table">
						<thead>
							<tr>
								<th>#</th>
								{columns.map((key) => (
									<th key={key}>{key}</th>
								))}
							</tr>
						</thead>
						<tbody>
							{visible.map((item, index) => (
								<tr key={index}>
									<td>{safePage * PAGE_SIZE + index + 1}</td>
									{columns.map((key) => (
										<td key={key}>
											{typeof item.json[key] === 'object'
												? JSON.stringify(item.json[key])
												: String(item.json[key] ?? '')}
										</td>
									))}
								</tr>
							))}
						</tbody>
					</table>
				)}
				{visible.flatMap((item, index) =>
					Object.entries(item.binary ?? {}).map(([key, file]) => (
						<div className="binary-file" key={`${index}-${key}`}>
							<strong>{file.fileName || key}</strong>
							<span>
								{file.mimeType} · {t('generic.byteCount', { count: file.fileSize })}
								{file.temporary && ` · ${t('dataPane.temporaryFile')}`}
							</span>
							<Button
								size="sm"
								variant="secondary"
								onClick={async () => {
									try {
										await window.go.main.App.OpenBinaryFile(file.filePath);
									} catch {
										setError(t('dataPane.theFileIsUnavailableRunTheNodeAgain'));
									}
								}}
							>
								{t('editor.openFile')}
							</Button>
						</div>
					)),
				)}
			</div>
			{!!items?.length && (
				<footer className="data-pagination">
					<Button
						size="sm"
						variant="ghost"
						disabled={safePage === 0}
						onClick={() => setPage(safePage - 1)}
					>
						{t('generic.previous')}
					</Button>
					<span>
						{safePage + 1} / {Math.ceil(items.length / PAGE_SIZE)}
					</span>
					<Button
						size="sm"
						variant="ghost"
						disabled={(safePage + 1) * PAGE_SIZE >= items.length}
						onClick={() => setPage(safePage + 1)}
					>
						{t('generic.next')}
					</Button>
				</footer>
			)}
		</section>
	);
}
