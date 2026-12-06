import { ApiError, requestApi, type CallOptions } from '$lib/api';

export { ApiError };

/** Refusal of anything but the person's own browser session on the confirm page. */
export const OWN_SESSION_REFUSAL = "only the person's own session can confirm actions";

/**
 * notOwnSession reports whether err is the confirm page's refusal of a session that is not the
 * person's own browser login: a cookie from before the upgrade, a CLI or API token session, or
 * the mobile or desktop app. Signing in again in the browser fixes it; any other 403, such as a
 * calendar the person can no longer edit, does not.
 */
export function notOwnSession(err: unknown): boolean {
	return (
		err instanceof ApiError &&
		err.status === 403 &&
		err.code === 'permission_denied' &&
		err.message === OWN_SESSION_REFUSAL
	);
}

const apiBaseUrl = '/api';

export type UserProfile = {
	id: string;
	email: string;
	name: string;
	avatar_url: string;
	avatar_source: string;
	locale: string;
	created_at: string;
};

export type MeResponse = {
	user: UserProfile;
};

export type CalendarItem = {
	id: number;
	owner_id: number;
	name: string;
	color: string;
	description: string;
	is_personal: boolean;
	role: string;
};

export type CalendarMember = {
	user_id: number;
	email: string;
	name: string;
	avatar_url: string;
	role: string;
};

export type EventCreator = {
	id: number;
	name: string;
	email: string;
	avatar_url: string;
};

export type AgendaEvent = {
	id: number;
	calendar_id: number;
	uid: string;
	etag: string;
	title: string;
	description: string;
	location: string;
	start_at: string;
	end_at: string;
	is_all_day: boolean;
	recurrence_rule: string;
	status: string;
	conference_url: string;
	conference_provider: string;
	created_by: EventCreator | null;
	created_at: string;
	updated_at: string;
};

export type CreateEventRequest = {
	title: string;
	description?: string;
	location?: string;
	start_at: string;
	end_at: string;
	is_all_day?: boolean;
	recurrence_rule?: string;
	status?: string;
	conference_url?: string;
	conference_provider?: string;
	timezone?: string;
};

export type ApiToken = {
	id: string;
	name: string;
	created_at: string;
	last_used_at?: string;
};

export type ApiTokensResponse = {
	tokens: ApiToken[];
};

export type ApiTokenCreated = {
	id: string;
	token: string;
	name: string;
	created_at: string;
};

/** The event a pending action would delete, as it is now. */
export type PendingEvent = {
	id: number;
	calendar_id: number;
	title: string;
	start_at: string;
	end_at: string;
	is_all_day: boolean;
	location: string;
	recurring: boolean;
};

/** One action an MCP client asked for, waiting for the person. */
export type PendingAction = {
	id: string;
	kind: string;
	client_id: string;
	summary: string;
	created_at: string;
	expires_at: string;
	state: 'ready' | 'changed' | 'missing';
	event?: PendingEvent;
};

/**
 * Calls the API relative to /api with same-origin cookies, CSRF header on mutations,
 * structured ApiError on non-2xx responses, and 401 redirect to /login unless quiet.
 */
async function apiFetch<T>(path: string, options: RequestInit = {}, call?: CallOptions): Promise<T> {
	return ((await requestApi<T>(apiBaseUrl, path, options, call)) ?? {}) as T;
}

export function resolveFileUrl(path: string) {
	if (!path) return '';
	if (/^https?:\/\//.test(path)) return path;
	return path.startsWith('/') ? path : `/${path}`;
}

function normalizeUser(user: UserProfile): UserProfile {
	return { ...user, avatar_url: resolveFileUrl(user.avatar_url) };
}

export const backend = {
	apiBaseUrl,

	logout() {
		return apiFetch<{ ok: boolean }>('/auth/logout', { method: 'POST' });
	},
	me() {
		return apiFetch<MeResponse>('/users/me', {}, { quiet: true }).then((r) => ({
			user: normalizeUser(r.user)
		}));
	},
	syncProfile() {
		return apiFetch<{ synced: boolean }>('/auth/sync-profile', { method: 'POST' });
	},

	listPending() {
		return apiFetch<{ actions: PendingAction[] }>('/mcp/pending');
	},
	confirmPending(id: string) {
		return apiFetch<{ status: string }>(`/mcp/pending/${encodeURIComponent(id)}/confirm`, { method: 'POST' });
	},
	dismissPending(id: string) {
		return apiFetch<{ status: string }>(`/mcp/pending/${encodeURIComponent(id)}/dismiss`, { method: 'POST' });
	},

	listCalendars() {
		return apiFetch<CalendarItem[]>('/calendars/');
	},
	createCalendar(data: { name: string; color: string; description?: string }) {
		return apiFetch<CalendarItem>('/calendars/', {
			method: 'POST',
			body: JSON.stringify(data)
		});
	},
	getCalendar(id: number) {
		return apiFetch<CalendarItem>(`/calendars/${id}/`);
	},
	updateCalendar(id: number, data: { name: string; color: string; description?: string }) {
		return apiFetch<CalendarItem>(`/calendars/${id}/`, {
			method: 'PUT',
			body: JSON.stringify(data)
		});
	},
	deleteCalendar(id: number) {
		return apiFetch<{ ok: boolean }>(`/calendars/${id}/`, { method: 'DELETE' });
	},
	listMembers(calendarId: number) {
		return apiFetch<CalendarMember[]>(`/calendars/${calendarId}/members`);
	},
	shareCalendar(calendarId: number, email: string, role: string) {
		return apiFetch<{ ok: boolean }>(`/calendars/${calendarId}/members`, {
			method: 'POST',
			body: JSON.stringify({ email, role })
		});
	},
	removeMember(calendarId: number, userId: number) {
		return apiFetch<{ ok: boolean }>(`/calendars/${calendarId}/members/${userId}`, {
			method: 'DELETE'
		});
	},

	listEvents(calendarId: number, from?: string, to?: string) {
		const params = new URLSearchParams();
		if (from) params.set('from', from);
		if (to) params.set('to', to);
		params.set('tz', Intl.DateTimeFormat().resolvedOptions().timeZone);
		const qs = params.toString();
		return apiFetch<AgendaEvent[]>(`/calendars/${calendarId}/events/${qs ? `?${qs}` : ''}`);
	},
	createEvent(calendarId: number, data: CreateEventRequest) {
		return apiFetch<AgendaEvent>(`/calendars/${calendarId}/events/`, {
			method: 'POST',
			body: JSON.stringify(data)
		});
	},
	getEvent(eventId: number) {
		return apiFetch<AgendaEvent>(`/events/${eventId}/`);
	},
	updateEvent(eventId: number, calendarId: number, data: Partial<CreateEventRequest>) {
		// calendar_id lets the API move the event to another calendar.
		return apiFetch<AgendaEvent>(`/events/${eventId}/`, {
			method: 'PUT',
			body: JSON.stringify({ ...data, calendar_id: calendarId })
		});
	},
	deleteEvent(eventId: number) {
		return apiFetch<{ ok: boolean }>(`/events/${eventId}/`, { method: 'DELETE' });
	},

	listApiTokens() {
		return apiFetch<ApiTokensResponse>('/users/me/api-tokens');
	},
	createApiToken(name: string) {
		return apiFetch<ApiTokenCreated>('/users/me/api-tokens', {
			method: 'POST',
			body: JSON.stringify({ name })
		});
	},
	deleteApiToken(id: string) {
		return apiFetch<{ deleted: boolean }>(`/users/me/api-tokens/${encodeURIComponent(id)}`, {
			method: 'DELETE'
		});
	}
};
