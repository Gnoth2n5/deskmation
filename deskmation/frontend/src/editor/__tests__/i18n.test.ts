import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join } from 'node:path';
import ts from 'typescript';
import { describe, expect, it } from 'vitest';
import en from '../../../../../packages/frontend/@n8n/i18n/src/locales/deskmation.en.json';
import nodes from '../../generated/nodeCatalog.json';
import credentials from '../../generated/credentialTypes.json';
import { text } from '../../i18n';
import type { PropertyDefinition } from '../../types/workflow';

const messages: Record<string, string> = en;
const vietnamese = /[ÀÁÂÃÈÉÊÌÍÒÓÔÕÙÚÝàáâãèéêìíòóôõùúýĂăĐđĨĩŨũƠơƯư\u1ea0-\u1ef9]/u;
function checkProperties(prefix: string, properties: PropertyDefinition[]) {
	for (const property of properties) {
		const key = `${prefix}.${property.name}`;
		expect(messages[`${key}.label`], key).toBe(property.displayName);
		for (const field of ['description', 'placeholder'] as const) {
			if (property[field]) expect(messages[`${key}.${field}`], key).toBe(property[field]);
		}
		for (const option of property.options ?? [])
			expect(messages[`${key}.options.${JSON.stringify(option.value)}`], key).toBe(option.name);
		checkProperties(key, property.properties ?? []);
	}
}

describe('English product catalog', () => {
	it('covers all node and credential descriptors', () => {
		expect(nodes).toHaveLength(38);
		for (const node of nodes) {
			const prefix = `nodes.${node.type}`;
			expect(messages[`${prefix}.name`]).toBe(node.name);
			expect(messages[`${prefix}.description`]).toBe(node.description);
			checkProperties(prefix, node.properties as PropertyDefinition[]);
		}
		for (const credential of credentials) {
			const prefix = `credentials.${credential.type}`;
			expect(messages[`${prefix}.name`]).toBe(credential.displayName);
			checkProperties(prefix, credential.properties);
		}
		for (const [key, value] of Object.entries(messages))
			expect(vietnamese.test(value), key).toBe(false);
		expect(text('missing.key', 'Readable fallback')).toBe('Readable fallback');
	});
	it('keeps product string literals in English and verifies static lookup keys', () => {
		function scan(path: string) {
			for (const entry of readdirSync(path, { withFileTypes: true })) {
				if (entry.name === '__tests__') continue;
				const file = join(path, entry.name);
				if (entry.isDirectory()) {
					scan(file);
					continue;
				}
				if (!/\.tsx?$/.test(file)) continue;
				const source = ts.createSourceFile(
					file,
					readFileSync(file, 'utf8'),
					ts.ScriptTarget.Latest,
					true,
				);
				function visit(node: ts.Node) {
					if (
						ts.isStringLiteral(node) ||
						ts.isNoSubstitutionTemplateLiteral(node) ||
						ts.isJsxText(node)
					)
						expect(vietnamese.test(node.text), file + ': ' + node.text).toBe(false);
					if (
						ts.isCallExpression(node) &&
						ts.isIdentifier(node.expression) &&
						node.expression.text === 't' &&
						node.arguments[0] &&
						ts.isStringLiteral(node.arguments[0])
					)
						expect(messages[node.arguments[0].text], file).toBeDefined();
					ts.forEachChild(node, visit);
				}
				visit(source);
			}
		}
		scan(fileURLToPath(new URL('../../', import.meta.url)));
	});
});
