import { LicenseState } from '@n8n/backend-common';
import { Service } from '@n8n/di';

import { INSIGHTS_DATE_RANGE_KEYS, keyRangeToDays } from './insights.constants';
import { InsightsByPeriodRepository } from './insights-by-period.repository';

@Service()
export class InsightsSettings {
	constructor(
		private readonly licenseState: LicenseState,
		private readonly insightsByPeriodRepository: InsightsByPeriodRepository,
	) {}

	async settings() {
		const earliest = await this.insightsByPeriodRepository.getEarliestDataDate();
		return {
			summary: true,
			dashboard: true,
			dateRanges: this.getAvailableDateRanges(),
			earliestDataDate: earliest?.toISOString() ?? null,
		};
	}

	private getAvailableDateRanges(): DateRange[] {
		return INSIGHTS_DATE_RANGE_KEYS.map((key) => ({
			key,
			licensed: true,
			granularity: key === 'day' ? 'hour' : keyRangeToDays[key] <= 30 ? 'day' : 'week',
		}));
	}
}

type DateRange = {
	key: 'day' | 'week' | '2weeks' | 'month' | 'quarter' | '6months' | 'year';
	licensed: boolean;
	granularity: 'hour' | 'day' | 'week';
};
