import { readFileSync } from 'node:fs';
import ts from 'typescript';
import { describe, expect, it } from 'vitest';

const read = (relative: string) =>
	readFileSync(new URL(`../../${relative}`, import.meta.url), 'utf8');
const buttonFiles = [
	'App.tsx',
	'components/Header.tsx',
	'components/PropertyPanel.tsx',
	'components/CredentialsModal.tsx',
	'components/FixedCollection.tsx',
	'components/Sidebar.tsx',
	'components/editor/RightDock.tsx',
	'components/dashboard/DashboardLayout.tsx',
	'components/dashboard/WorkflowsTab.tsx',
	'components/dashboard/CredentialsTab.tsx',
	'components/dashboard/ExecutionsTab.tsx',
	'components/dashboard/SettingsTab.tsx',
];

describe('Phase 4 migration scope', () => {
	it.each(buttonFiles)('uses shared buttons and labels every icon action in %s', (relative) => {
		const source = read(relative);
		expect(source).toContain('import { Button }');
		let controls = 0;
		const visit = (node: ts.Node) => {
			if (ts.isJsxOpeningElement(node) || ts.isJsxSelfClosingElement(node)) {
				const name = node.tagName.getText();
				expect(name).not.toBe('button');
				if (name === 'Button') {
					controls++;
					const attrs = node.attributes.properties.filter(ts.isJsxAttribute);
					const size = attrs.find((attr) => attr.name.getText() === 'size');
					if (
						size?.initializer &&
						ts.isStringLiteral(size.initializer) &&
						size.initializer.text === 'icon'
					) {
						expect(attrs.some((attr) => attr.name.getText() === 'aria-label')).toBe(true);
					}
					const classes = attrs.find((attr) => attr.name.getText() === 'className');
					if (classes?.initializer && ts.isStringLiteral(classes.initializer)) {
						expect(classes.initializer.text).not.toMatch(
							/(?:^|\s)(?:h-|p[xy]?-|bg-|focus:|focus-visible:|disabled:)/,
						);
					}
				}
			}
			ts.forEachChild(node, visit);
		};
		visit(ts.createSourceFile(relative, source, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX));
		expect(controls).toBeGreaterThan(0);
	});

	it.each([
		['components/Sidebar.tsx', 1],
		['components/PropertyPanel.tsx', 4],
		['components/CredentialsModal.tsx', 1],
		['components/dashboard/DashboardLayout.tsx', 0],
		['components/dashboard/WorkflowsTab.tsx', 1],
		['components/dashboard/CredentialsTab.tsx', 1],
		['components/dashboard/SettingsTab.tsx', 1],
		['components/dashboard/ExecutionsTab.tsx', 3],
		['App.tsx', 1],
	])('labels and enables keyboard focus for the %s scroll regions', (relative, count) => {
		const source = read(String(relative));
		const regions = source.match(/<(?:div|pre)\s+role="region"[^>]*custom-scrollbar[^>]*>/g) ?? [];
		expect(regions).toHaveLength(Number(count));
		for (const region of regions) {
			expect(region).toContain('tabIndex={0}');
			expect(region).toContain('aria-label=');
			expect(region).toContain('overflow-');
		}
	});

	it('scopes scrollbar styles and leaves Canvas overflow and library controls intact', () => {
		const styles = read('style.css').replace(/^@import[^;]+;/, '');
		const rules = [...styles.matchAll(/([^{}]+)\{([^{}]*)\}/g)].filter((rule) =>
			rule[1].includes('custom-scrollbar'),
		);
		expect(rules).toHaveLength(6);
		for (const rule of rules) {
			for (const selector of rule[1].split(','))
				expect(selector.trim()).toMatch(/^\.custom-scrollbar(?::|$)/);
			expect(rule[1]).not.toContain('*');
			expect(rule[2]).not.toMatch(/(?:overflow|display|position|opacity)\s*:/);
		}
		expect(styles).toContain('scrollbar-width: thin');
		expect(styles).toContain('var(--color-slate-600)');
		const canvas = read('components/Canvas.tsx');
		expect(canvas).not.toContain('custom-scrollbar');
		expect(canvas).toContain('overflow-hidden');
		expect(canvas).toContain('<Controls');
		expect(read('components/Sidebar.tsx')).toContain('draggable={true}');
	});
});
