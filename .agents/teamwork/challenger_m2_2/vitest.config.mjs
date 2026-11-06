export default {
	root: new URL('../../../', import.meta.url).pathname,
	test: {
		environment: 'node',
		include: ['.agents/teamwork/challenger_m2_2/boundary-probe.test.ts'],
	},
};
