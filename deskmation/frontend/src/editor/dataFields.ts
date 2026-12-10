import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';

export const FIELD_DRAG_TYPE = 'application/x-deskmation-field';

export function getDataFields(
	value: Record<string, unknown>,
	root = '$json',
	depth = 0,
): { path: string; value: unknown; depth: number }[] {
	return Object.entries(value).flatMap(([key, child]) => {
		const path = /^[A-Za-z_$][\w$]*$/.test(key)
			? `${root}.${key}`
			: `${root}[${JSON.stringify(key)}]`;
		const nested = Array.isArray(child) ? child[0] : child;
		// shortcut: sample the first array item, merge item shapes if arrays need a combined schema.
		return [
			{ path, value: child, depth },
			...(isRecord(nested)
				? getDataFields(nested, Array.isArray(child) ? `${path}[0]` : path, depth + 1)
				: []),
		];
	});
}
