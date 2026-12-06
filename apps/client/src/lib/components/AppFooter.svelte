<script lang="ts">
	import { Icon, LocaleSwitch } from '@facile/muse';
	import { rememberLocale } from '$lib/i18n/index.svelte';

	let {
		appName = 'Agenda',
		icon = 'solar:calendar-add-bold-duotone',
		tagline = ''
	}: {
		appName?: string;
		icon?: string;
		tagline?: string;
	} = $props();

	let year = $state('');
	$effect(() => {
		year = String(new Date().getFullYear());
	});
</script>

<footer class="mx-auto w-full max-w-fc-xl px-4 pt-8 pb-10 sm:px-6 md:px-10">
	<div class="fc-chrome flex flex-col rounded-fc-outer bg-fc-component p-(--fc-pad)">
		<div class="flex flex-col gap-4 px-6 py-8 md:flex-row md:items-center md:justify-between md:px-8">
			<div class="flex min-w-0 flex-col gap-2">
				<a
					href="/"
					class="inline-flex min-h-11 items-center gap-2 self-start rounded-fc-md text-fc-md font-semibold text-fc-fg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fc-ring"
				>
					<Icon {icon} size={22} />
					<span>{appName}</span>
				</a>
				{#if tagline}
					<p class="max-w-xs text-fc-sm text-fc-fg-muted">{tagline}</p>
				{/if}
			</div>
			<div class="flex flex-wrap items-center gap-4">
				{#if year}
					<span class="text-fc-xs text-fc-fg-muted">© {year} {appName}</span>
				{/if}
				<LocaleSwitch onChange={rememberLocale} />
			</div>
		</div>
	</div>
</footer>
