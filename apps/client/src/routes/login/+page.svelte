<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Alert, Button, LocaleSwitch } from '@facile/muse';
	import { backend } from '$lib/backend';
	import { rememberLocale, t } from '$lib/i18n/index.svelte';

	let failed = $state(false);

	onMount(async () => {
		failed = page.url.searchParams.has('error');
		try {
			await backend.me();
			goto('/calendar');
		} catch {}
	});
</script>

<svelte:head>
	<title>{t('login.title')}</title>
</svelte:head>

<div class="flex min-h-dvh w-full flex-col items-center justify-between gap-10 bg-fc-page px-4 py-10">
	<div aria-hidden="true"></div>
	<section
		aria-labelledby="login-heading"
		class="flex w-full max-w-[360px] flex-col items-center gap-6 rounded-fc-lg bg-fc-component p-6 text-center"
	>
		<div class="flex flex-col items-center gap-3">
			<div class="flex items-center gap-3">
				<iconify-icon icon="solar:calendar-add-bold-duotone" width="40" height="40" class="block text-fc-fg"></iconify-icon>
				<h1 id="login-heading" class="text-fc-xl font-semibold text-fc-fg">Agenda</h1>
			</div>
			<p class="text-fc-sm text-fc-fg-muted">{t('login.tagline')}</p>
		</div>
		{#if failed}
			<div class="w-full text-left">
				<Alert tone="danger">{t('login.failed')}</Alert>
			</div>
		{/if}
		<Button href="{backend.apiBaseUrl}/auth/oidc" size="lg" class="w-full">
			{t('login.signIn')}
		</Button>
	</section>
	<footer class="flex w-full max-w-3xl justify-center">
		<LocaleSwitch onChange={rememberLocale} />
	</footer>
</div>
