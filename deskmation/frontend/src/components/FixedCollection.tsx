import { t } from '../i18n';
import { Button } from './ui/Button';
import { ParameterField } from './ExpressionField';
import { useId, useRef } from 'react';
import { Plus, Trash2 } from 'lucide-react';

export interface KeyValuePair {
	name: string;
	value: string;
}

interface FixedCollectionProps {
	id?: string;
	placeholderName?: string;
	placeholderValue?: string;
	values?: KeyValuePair[];
	onChange: (items: KeyValuePair[]) => void;
}

export function FixedCollection({
	id,
	placeholderName,
	placeholderValue,
	values = [],
	onChange,
}: FixedCollectionProps) {
	const prefix = useId();
	const items = Array.isArray(values) ? values : [];
	const rowKeys = useRef<string[]>([]);
	while (rowKeys.current.length < items.length) rowKeys.current.push(crypto.randomUUID());
	const update = (index: number, field: 'name' | 'value', value: string) =>
		onChange(
			items.map((item, current) => (current === index ? { ...item, [field]: value } : item)),
		);
	return (
		<div className="form-collection" id={id}>
			{items.map((item, index) => (
				<div className="key-value-row" key={rowKeys.current[index]}>
					<div className="key-value-fields">
						<div className="form-field">
							<label htmlFor={`${prefix}-${rowKeys.current[index]}-name`}>
								{t('fixedCollection.headerName')}
							</label>
							<input
								id={`${prefix}-${rowKeys.current[index]}-name`}
								className="form-input"
								value={item.name}
								placeholder={placeholderName}
								onChange={(event) => update(index, 'name', event.target.value)}
							/>
						</div>
						<div className="form-field">
							<label htmlFor={`${prefix}-${rowKeys.current[index]}-value`}>
								{t('fixedCollection.valueOrJsonValue')}
							</label>
							<ParameterField
								property={{
									name: 'value',
									displayName: t('fixedCollection.valueOrJsonValue'),
									type: 'string',
								}}
								id={`${prefix}-${rowKeys.current[index]}-value`}
								value={item.value}
								onChange={(value) => {
									if (typeof value === 'string') update(index, 'value', value);
								}}
							>
								<input
									id={`${prefix}-${rowKeys.current[index]}-value`}
									className="form-input"
									value={item.value}
									placeholder={placeholderValue}
									onChange={(event) => update(index, 'value', event.target.value)}
								/>
							</ParameterField>
						</div>
					</div>
					<Button
						variant="ghost"
						size="icon"
						aria-label={t('fixedCollection.deleteRow', { p0: index + 1 })}
						onClick={() => {
							rowKeys.current.splice(index, 1);
							onChange(items.filter((_, current) => current !== index));
						}}
					>
						<Trash2 className="w-4 h-4" />
					</Button>
				</div>
			))}
			<Button
				variant="secondary"
				size="sm"
				onClick={() => onChange([...items, { name: '', value: '' }])}
			>
				<Plus className="w-4 h-4" />
				{t('fixedCollection.addRow')}
			</Button>
		</div>
	);
}
