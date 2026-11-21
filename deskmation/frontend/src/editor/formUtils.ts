import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import type { PropertyDefinition } from '../types/workflow';

export function getDefaultParameters(
	properties: PropertyDefinition[],
	saved: Record<string, unknown> = {},
) {
	const values = { ...saved };
	for (const property of properties) {
		const value = values[property.name];
		if (property.type === 'boolean' && (value === 'true' || value === 'false'))
			values[property.name] = value === 'true';
		if (
			property.type === 'number' &&
			typeof value === 'string' &&
			value.trim() &&
			Number.isFinite(Number(value))
		)
			values[property.name] = Number(value);
	}
	for (const property of properties) {
		if (values[property.name] !== undefined) continue;
		const children = property.properties ?? [];
		if (
			property.type === 'collection' &&
			children.some((child) => saved[child.name] !== undefined)
		) {
			values[property.name] = [getDefaultParameters(children, saved)];
		} else if (property.default !== undefined) {
			values[property.name] = structuredClone(property.default);
		}
	}
	return values;
}

export function isPropertyVisible(property: PropertyDefinition, values: Record<string, unknown>) {
	const matches = (key: string, expected: unknown[]) =>
		expected.some((value) => String(value) === String(values[key]));
	if (
		Object.entries(property.displayOptions?.show ?? {}).some(
			([key, expected]) => !matches(key, expected),
		)
	)
		return false;
	return !Object.entries(property.displayOptions?.hide ?? {}).some(([key, expected]) =>
		matches(key, expected),
	);
}

export function validateParameters(
	properties: PropertyDefinition[],
	saved: Record<string, unknown>,
): string[] {
	const values = getDefaultParameters(properties, saved);
	const errors: string[] = [];
	for (const property of properties) {
		if (!isPropertyVisible(property, values)) continue;
		const value = values[property.name];
		if (property.required && (value === undefined || value === null || value === ''))
			errors.push(`${property.displayName} is required`);
		if (
			property.type === 'number' &&
			!(typeof value === 'string' && value.includes('{{')) &&
			value !== undefined &&
			value !== '' &&
			(typeof value !== 'number' ||
				!Number.isFinite(value) ||
				(property.min !== undefined && value < property.min) ||
				(property.max !== undefined && value > property.max))
		)
			errors.push(`${property.displayName} is outside the allowed range`);
		if (
			property.type === 'json' &&
			typeof value === 'string' &&
			value.trim() &&
			!value.includes('{{')
		) {
			try {
				JSON.parse(value);
			} catch {
				errors.push(`${property.displayName} must contain valid JSON`);
			}
		}
		if (property.type === 'collection' && Array.isArray(value)) {
			for (const row of value) {
				if (isRecord(row)) errors.push(...validateParameters(property.properties ?? [], row));
				else errors.push(`${property.displayName} contains an invalid row`);
			}
		}
	}
	return errors;
}

export function collectionRows(value: unknown): Record<string, unknown>[] {
	return Array.isArray(value) ? value.filter(isRecord) : [];
}
