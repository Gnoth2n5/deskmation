import en from '../../../packages/frontend/@n8n/i18n/src/locales/deskmation.en.json';
import type {
	CredentialTypeDescriptor,
	NodeDescriptor,
	PropertyDefinition,
} from './types/workflow';

const messages: Record<string, string> = en;

export function text(key: string, fallback: string, values: Record<string, unknown> = {}): string {
	return (messages[key] ?? fallback).replace(/\{(\w+)\}/g, (match, name: string) =>
		values[name] === undefined ? match : String(values[name]),
	);
}

export function t(key: keyof typeof en, values: Record<string, unknown> = {}): string {
	return text(key, en[key], values);
}

function localizeProperties(
	prefix: string,
	properties: PropertyDefinition[],
): PropertyDefinition[] {
	return properties.map((property) => {
		const key = `${prefix}.${property.name}`;
		return {
			...property,
			displayName: text(`${key}.label`, property.displayName),
			description: property.description
				? text(`${key}.description`, property.description)
				: undefined,
			placeholder: property.placeholder
				? text(`${key}.placeholder`, property.placeholder)
				: undefined,
			options: property.options?.map((option) => ({
				...option,
				name: text(`${key}.options.${JSON.stringify(option.value)}`, option.name),
			})),
			properties: property.properties ? localizeProperties(key, property.properties) : undefined,
		};
	});
}

export function localizeNode(descriptor: NodeDescriptor): NodeDescriptor {
	const prefix = `nodes.${descriptor.type}`;
	return {
		...descriptor,
		name: text(`${prefix}.name`, descriptor.name),
		description: text(`${prefix}.description`, descriptor.description),
		inputs: descriptor.inputs?.map((label, index) => text(`${prefix}.inputs.${index}`, label)),
		properties: localizeProperties(prefix, descriptor.properties ?? []),
	};
}

export function localizeCredential(descriptor: CredentialTypeDescriptor): CredentialTypeDescriptor {
	const prefix = `credentials.${descriptor.type}`;
	return {
		...descriptor,
		displayName: text(`${prefix}.name`, descriptor.displayName),
		properties: localizeProperties(prefix, descriptor.properties),
	};
}
