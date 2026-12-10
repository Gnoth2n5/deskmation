import { useEffect, useState } from 'react';
import { Button } from './ui/Button';
import { t } from '../i18n';
import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import type { DataTable, DataRow } from '../types/workflow';

export function DataTables() {
	const [tables, setTables] = useState<DataTable[]>([]),
		[tableId, setTableId] = useState(''),
		[rows, setRows] = useState<DataRow[]>([]);
	const [name, setName] = useState(''),
		[columns, setColumns] = useState(
			'[{"name":"key","type":"string"},{"name":"value","type":"json"}]',
		),
		[values, setValues] = useState('{}'),
		[error, setError] = useState('');
	const refresh = async () => setTables((await window.go?.main?.App?.ListDataTables?.()) ?? []);
	useEffect(() => {
		void refresh().catch(() => setError(t('tables.loadFailed')));
	}, []);
	const act = async (action: () => Promise<void>) => {
		try {
			setError('');
			await action();
		} catch (e) {
			setError(
				e instanceof Error ? e.message : typeof e === 'string' ? e : t('tables.actionFailed'),
			);
		}
	};
	const load = async (id: string) => {
		setTableId(id);
		setRows(
			await window.go.main.App.RunDataTable({
				tableId: id,
				operation: 'get',
				rowId: '',
				values: {},
				filter: {},
				limit: 1000,
			}),
		);
	};
	return (
		<section className="data-tables" aria-label={t('tables.title')}>
			<h2>{t('tables.title')}</h2>
			{error && <p role="alert">{error}</p>}
			<label>
				{t('tables.name')}
				<input className="form-input" value={name} onChange={(e) => setName(e.target.value)} />
			</label>
			<label>
				{t('tables.columns')}
				<textarea
					className="form-input"
					value={columns}
					onChange={(e) => setColumns(e.target.value)}
				/>
			</label>
			<Button
				onClick={() =>
					void act(async () => {
						const parsed: unknown = JSON.parse(columns);
						if (
							!Array.isArray(parsed) ||
							!parsed.every(
								(column) =>
									isRecord(column) &&
									typeof column.name === 'string' &&
									typeof column.type === 'string',
							)
						)
							throw new Error(t('tables.invalidColumns'));
						const definitions = parsed
							.filter(isRecord)
							.map((column) => ({ name: String(column.name), type: String(column.type) }));
						await window.go.main.App.SaveDataTable({ id: '', name, columns: definitions });
						await refresh();
					})
				}
			>
				{t('tables.create')}
			</Button>
			<label>
				{t('tables.select')}
				<select value={tableId} onChange={(e) => void act(() => load(e.target.value))}>
					<option value="">{t('tables.select')}</option>
					{tables.map((table) => (
						<option key={table.id} value={table.id}>
							{table.name}
						</option>
					))}
				</select>
			</label>
			{tableId && (
				<>
					<label>
						{t('tables.values')}
						<textarea
							className="form-input"
							value={values}
							onChange={(e) => setValues(e.target.value)}
						/>
					</label>
					<Button
						onClick={() =>
							void act(async () => {
								const data: unknown = JSON.parse(values);
								if (!isRecord(data)) throw new Error(t('tables.invalidValues'));
								await window.go.main.App.RunDataTable({
									tableId,
									operation: 'insert',
									rowId: '',
									values: data,
									filter: {},
									limit: 100,
								});
								await load(tableId);
							})
						}
					>
						{t('tables.insert')}
					</Button>
					<table>
						<thead>
							<tr>
								<th>{t('tables.rowId')}</th>
								<th>{t('tables.values')}</th>
								<th>{t('tables.actions')}</th>
							</tr>
						</thead>
						<tbody>
							{rows.map((row) => (
								<tr key={row.id}>
									<td>{row.id}</td>
									<td>
										<pre>{JSON.stringify(row.values)}</pre>
									</td>
									<td>
										<Button
											variant="ghost"
											onClick={() =>
												void act(async () => {
													await window.go.main.App.RunDataTable({
														tableId,
														operation: 'delete',
														rowId: row.id,
														values: {},
														filter: {},
														limit: 100,
													});
													await load(tableId);
												})
											}
										>
											{t('tables.deleteRow')}
										</Button>
									</td>
								</tr>
							))}
						</tbody>
					</table>
					<Button
						variant="ghost"
						onClick={() => {
							if (confirm(t('tables.confirmDelete')))
								void act(async () => {
									await window.go.main.App.DeleteDataTable(tableId);
									setTableId('');
									setRows([]);
									await refresh();
								});
						}}
					>
						{t('tables.deleteTable')}
					</Button>
				</>
			)}
		</section>
	);
}
