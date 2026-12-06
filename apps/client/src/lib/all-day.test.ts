import { describe, expect, test } from 'bun:test';
import {
	allDayISOBounds,
	eventEndDayInclusive,
	eventEndLocal,
	eventOverlapsDayBounds,
	eventStartLocal,
	toDateStr
} from './all-day';

describe('all-day RFC 5545 helpers', () => {
	test('interprets UTC midnight all-day event as single local calendar day', () => {
		const evt = {
			start_at: '2025-01-06T00:00:00Z',
			end_at: '2025-01-07T00:00:00Z',
			is_all_day: true
		};
		expect(toDateStr(eventStartLocal(evt))).toBe('2025-01-06');
		expect(toDateStr(eventEndDayInclusive(evt))).toBe('2025-01-06');
		expect(toDateStr(eventEndLocal(evt))).toBe('2025-01-07');

		const jan5 = new Date(2025, 0, 5, 0, 0, 0, 0).getTime();
		const jan6 = new Date(2025, 0, 6, 0, 0, 0, 0).getTime();
		const jan7 = new Date(2025, 0, 7, 0, 0, 0, 0).getTime();
		expect(eventOverlapsDayBounds(evt, jan5)).toBe(false);
		expect(eventOverlapsDayBounds(evt, jan6)).toBe(true);
		expect(eventOverlapsDayBounds(evt, jan7)).toBe(false);
	});

	test('handles multi-day all-day event inclusive/exclusive boundaries', () => {
		const evt = {
			start_at: '2025-01-06T00:00:00Z',
			end_at: '2025-01-09T00:00:00Z',
			is_all_day: true
		};
		expect(toDateStr(eventStartLocal(evt))).toBe('2025-01-06');
		expect(toDateStr(eventEndDayInclusive(evt))).toBe('2025-01-08');

		const jan8 = new Date(2025, 0, 8, 0, 0, 0, 0).getTime();
		const jan9 = new Date(2025, 0, 9, 0, 0, 0, 0).getTime();
		expect(eventOverlapsDayBounds(evt, jan8)).toBe(true);
		expect(eventOverlapsDayBounds(evt, jan9)).toBe(false);
	});

	test('allDayISOBounds produces exclusive UTC midnight end', () => {
		expect(allDayISOBounds('2025-01-06', '2025-01-06')).toEqual({
			start_at: '2025-01-06T00:00:00.000Z',
			end_at: '2025-01-07T00:00:00.000Z'
		});
		expect(allDayISOBounds('2025-01-31', '2025-02-02')).toEqual({
			start_at: '2025-01-31T00:00:00.000Z',
			end_at: '2025-02-03T00:00:00.000Z'
		});
	});
});
