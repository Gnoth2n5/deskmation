import { describe, expect, it } from 'vitest';
import { getNodeInputs } from '../nodePorts';
import type { NodeDescriptor } from '../../types/workflow';

describe('node inputs', () => {
	const descriptor: NodeDescriptor = {
		type: 'deskmation.merge',
		name: 'Merge',
		category: 'logic',
		description: 'Merge',
		icon: 'GitFork',
		inputs: ['Input 1', 'Input 2'],
		outputs: ['main'],
	};
	it('supports both Merge inputs while preserving default action and trigger inputs', () => {
		expect(getNodeInputs(descriptor)).toEqual(['Input 1', 'Input 2']);
		expect(getNodeInputs({ ...descriptor, inputs: undefined })).toEqual(['main']);
		expect(getNodeInputs({ ...descriptor, inputs: undefined, category: 'trigger' })).toEqual([]);
	});
});
