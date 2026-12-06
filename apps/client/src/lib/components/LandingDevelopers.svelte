<script lang="ts">
	import { ForDevelopers, icons, type DeveloperRow } from '@facile/muse';
	import { t } from '$lib/i18n/index.svelte';

	const origin = typeof location === 'undefined' ? '' : location.origin;

	const rows: DeveloperRow[] = $derived([
		{ icon: icons.refresh, title: 'CalDAV', text: t('landing.dev.caldav', { origin }) },
		{ kind: 'api', text: t('landing.dev.api'), href: `${origin}/docs` },
		{ kind: 'mcp', text: t('landing.dev.mcp', { origin }) },
		{ kind: 'source', text: t('landing.dev.source'), href: 'https://github.com/momoirodouhu/Agenda' }
	]);
</script>

<div id="developers" class="mx-auto w-full max-w-5xl scroll-mt-20 px-4 py-16 sm:px-6">
	<ForDevelopers {rows} description={t('landing.dev.line')} selfHostHref={t('landing.dev.selfHost')} />
</div>
