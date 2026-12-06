import { browser } from '$app/environment';

export type ThemePreference = 'system' | 'light' | 'dark';

const STORAGE_KEY = 'agenda.theme';
const DARK_QUERY = '(prefers-color-scheme: dark)';

function isTheme(value: unknown): value is ThemePreference {
	return value === 'system' || value === 'light' || value === 'dark';
}

function readStored(): ThemePreference {
	try {
		const value = localStorage.getItem(STORAGE_KEY);
		return isTheme(value) ? value : 'system';
	} catch {
		return 'system';
	}
}

class ThemeStore {
	mode = $state<ThemePreference>('system');
	resolved = $state<'light' | 'dark'>('light');
	#watching = false;

	restore(): void {
		if (!browser) return;
		this.mode = readStored();
		this.#apply();
		if (this.#watching) return;
		this.#watching = true;
		window.matchMedia(DARK_QUERY).addEventListener('change', () => this.#apply());
	}

	set(mode: ThemePreference): void {
		this.mode = mode;
		if (!browser) return;
		this.#apply();
		try {
			localStorage.setItem(STORAGE_KEY, mode);
		} catch {}
	}

	#apply(): void {
		const root = document.documentElement;
		root.classList.toggle('dark', this.mode === 'dark');
		root.classList.toggle('light', this.mode === 'light');
		const dark = this.mode === 'dark' || (this.mode === 'system' && window.matchMedia(DARK_QUERY).matches);
		this.resolved = dark ? 'dark' : 'light';
	}
}

export const theme = new ThemeStore();
