<script lang="ts">
	import { LocaleSwitch, OptionCards, SettingsRow, SettingsSection, icons } from '@facile/muse';
	import { theme, type ThemePreference } from '$lib/theme.svelte';
	import { rememberLocale, t } from '$lib/i18n/index.svelte';

	let chosen = $state('system');

	$effect(() => {
		chosen = theme.mode;
	});

	const options = $derived([
		{ value: 'system', label: t('theme.system'), icon: icons.monitor },
		{ value: 'light', label: t('theme.light'), icon: icons.sun },
		{ value: 'dark', label: t('theme.dark'), icon: icons.moon }
	]);

	function pick(value: string) {
		theme.set(value as ThemePreference);
	}
</script>

<SettingsSection title={t('settings.tab.preferences')} description={t('preferences.description')}>
	<SettingsRow label={t('preferences.language')} description={t('preferences.languageHint')}>
		<LocaleSwitch onChange={rememberLocale} />
	</SettingsRow>
	<SettingsRow label={t('preferences.theme')} description={t('preferences.themeHint')} stacked>
		<OptionCards {options} bind:value={chosen} name="agenda-theme" label={t('preferences.theme')} onSelect={pick} />
	</SettingsRow>
</SettingsSection>
