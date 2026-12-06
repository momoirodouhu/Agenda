import type { AgendaEvent } from '$lib/backend';

export type AllDaySpan = Pick<AgendaEvent, 'start_at' | 'end_at' | 'is_all_day'>;

function pad(n: number): string {
	return String(n).padStart(2, '0');
}

/** Local midnight Date for the event's start (interpreting all-day dates as UTC calendar dates). */
export function eventStartLocal(event: AllDaySpan): Date {
	const d = new Date(event.start_at);
	if (!event.is_all_day) return d;
	return new Date(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate(), 0, 0, 0, 0);
}

/** Local exclusive end Date for an all-day event, or the instant for a timed event. */
export function eventEndLocal(event: AllDaySpan): Date {
	const d = new Date(event.end_at);
	if (!event.is_all_day) return d;
	const end = new Date(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate(), 0, 0, 0, 0);
	if (d.getUTCHours() !== 0 || d.getUTCMinutes() !== 0 || d.getUTCSeconds() !== 0) {
		end.setDate(end.getDate() + 1);
	}
	const start = eventStartLocal(event);
	if (end <= start) {
		return new Date(start.getFullYear(), start.getMonth(), start.getDate() + 1, 0, 0, 0, 0);
	}
	return end;
}

/** Local midnight Date of the inclusive last day of an event. */
export function eventEndDayInclusive(event: AllDaySpan): Date {
	const end = eventEndLocal(event);
	if (!event.is_all_day) {
		return new Date(end.getFullYear(), end.getMonth(), end.getDate(), 0, 0, 0, 0);
	}
	return new Date(end.getFullYear(), end.getMonth(), end.getDate() - 1, 0, 0, 0, 0);
}

/** Format a local Date as YYYY-MM-DD. */
export function toDateStr(d: Date): string {
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

/** Build UTC midnight ISO strings [start, exclusiveEnd) from inclusive YYYY-MM-DD strings. */
export function allDayISOBounds(startDateStr: string, endDateStr: string): { start_at: string; end_at: string } {
	const [sy, sm, sd] = startDateStr.split('-').map(Number);
	const [ey, em, ed] = endDateStr.split('-').map(Number);
	const start = new Date(Date.UTC(sy, sm - 1, sd, 0, 0, 0, 0));
	const end = new Date(Date.UTC(ey, em - 1, ed + 1, 0, 0, 0, 0));
	return { start_at: start.toISOString(), end_at: end.toISOString() };
}

/** Whether an event overlaps the local calendar day [dayStartMs, dayStartMs + 86400000). */
export function eventOverlapsDayBounds(event: AllDaySpan, dayStartMs: number): boolean {
	const start = eventStartLocal(event).getTime();
	const end = eventEndLocal(event).getTime();
	const dayEnd = dayStartMs + 86400000;
	return start < dayEnd && end > dayStartMs;
}
