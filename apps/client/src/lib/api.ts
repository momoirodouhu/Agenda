import { browser } from '$app/environment';
import { goto } from '$app/navigation';

const CSRF_HEADER = 'X-Facile-CSRF';
const SAFE_METHODS: ReadonlySet<string> = new Set(['GET', 'HEAD', 'OPTIONS']);
const LOGIN_PATH = '/login';

/** A non-2xx API response parsed from `{"error":{"code","message"}}`. */
export class ApiError extends Error {
	readonly status: number;
	readonly code: string;

	constructor(status: number, code: string, message: string) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
	}
}

export type CallOptions = {
	quiet?: boolean;
};

type Envelope = { code?: unknown; message?: unknown };

function text(value: unknown): string {
	return typeof value === 'string' ? value : '';
}

function parseEnvelope(body: string): Envelope {
	try {
		const error: unknown = (JSON.parse(body) as { error?: unknown } | null)?.error;
		return error && typeof error === 'object' ? (error as Envelope) : {};
	} catch {
		return {};
	}
}

async function toApiError(response: Response): Promise<ApiError> {
	const envelope = parseEnvelope(await response.text().catch(() => ''));
	const message = text(envelope.message) || `Request failed with status ${response.status}`;
	return new ApiError(response.status, text(envelope.code), message);
}

async function readBody<T>(response: Response): Promise<T> {
	if (response.status === 204) return undefined as T;
	const body = await response.text();
	if (!body) return undefined as T;
	try {
		return JSON.parse(body) as T;
	} catch {
		throw new ApiError(response.status, 'invalid_response', 'Unexpected response from server');
	}
}

function buildHeaders(init: RequestInit): Headers {
	const headers = new Headers(init.headers);
	if (typeof init.body === 'string' && !headers.has('Content-Type')) {
		headers.set('Content-Type', 'application/json');
	}
	if (!SAFE_METHODS.has((init.method ?? 'GET').toUpperCase())) {
		headers.set(CSRF_HEADER, '1');
	}
	return headers;
}

function redirectToLogin(): void {
	if (!browser) return;
	const { pathname, search } = window.location;
	if (pathname === LOGIN_PATH) return;
	void goto(`${LOGIN_PATH}?next=${encodeURIComponent(pathname + search)}`, { replaceState: true });
}

export async function requestApi<T>(base: string, path: string, init: RequestInit = {}, call: CallOptions = {}): Promise<T> {
	const response = await fetch(`${base}${path}`, {
		...init,
		headers: buildHeaders(init),
		credentials: 'same-origin'
	});
	if (response.status === 401 && !call.quiet) redirectToLogin();
	if (!response.ok) throw await toApiError(response);
	return readBody<T>(response);
}
