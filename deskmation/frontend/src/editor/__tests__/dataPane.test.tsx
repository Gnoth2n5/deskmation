import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import { DataPane } from '../../components/editor/DataPane';

describe('execution data preview', () => {
	it('uses the output guidance when output is unavailable', () => {
		const html = renderToStaticMarkup(
			<DataPane title="Output" unknownText="Execute the node to see output" />,
		);
		expect(html).toContain('Execute the node to see output');
		expect(html).not.toContain('Input was not captured');
	});
	it('renders one page from 10,000 items', () => {
		const html = renderToStaticMarkup(
			<DataPane
				title="Input"
				items={Array.from({ length: 10000 }, (_, id) => ({ json: { id } }))}
			/>,
		);
		expect(html.match(/<tr>/g)).toHaveLength(51);
		expect(html).toContain('1 / 200');
	});
});
