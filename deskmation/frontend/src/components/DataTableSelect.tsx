import { useEffect, useState } from 'react';
import type { DataTable } from '../types/workflow';
import { t } from '../i18n';
export function DataTableSelect({
	id,
	value,
	onChange,
}: { id: string; value: string; onChange: (value: string) => void }) {
	const [tables, setTables] = useState<DataTable[]>([]),
		[error, setError] = useState('');
	useEffect(() => {
		void window.go?.main?.App?.ListDataTables?.()
			.then(setTables)
			.catch(() => setError(t('tables.loadFailed')));
	}, []);
	return (
		<>
			<select
				id={id}
				className="form-input"
				value={value}
				onChange={(e) => onChange(e.target.value)}
			>
				<option value="">{t('tables.select')}</option>
				{tables.map((table) => (
					<option key={table.id} value={table.id}>
						{table.name}
					</option>
				))}
				{value && !tables.some((table) => table.id === value) && (
					<option value={value}>{value}</option>
				)}
			</select>
			{error && <p role="alert">{error}</p>}
			<p>{t('tables.manageHelp')}</p>
		</>
	);
}
