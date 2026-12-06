<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { backend } from '$lib/backend';
	import { Button, LandingHeader } from '@facile/muse';
	import AppFooter from '$lib/components/AppFooter.svelte';
	import LandingDevelopers from '$lib/components/LandingDevelopers.svelte';
	import { t } from '$lib/i18n/index.svelte';

	let ready = $state(false);

	const signInHref = $derived(`${backend.apiBaseUrl}/auth/oidc`);

	$effect(() => {
		document.querySelector('meta[name="description"]')?.setAttribute('content', t('landing.description'));
	});

	onMount(async () => {
		try {
			await backend.me();
			goto('/calendar');
			return;
		} catch {}
		ready = true;
	});
</script>

<svelte:head>
	<title>{t('landing.title')}</title>
</svelte:head>

{#if ready}
	<div class="flex min-h-dvh flex-col overflow-x-clip bg-fc-page text-fc-fg">
		<LandingHeader appName="Agenda" icon="solar:calendar-add-bold-duotone" skipHref="#main">
			{#snippet actions()}
				<Button href={signInHref}>{t('login.signIn')}</Button>
			{/snippet}
		</LandingHeader>

		<main id="main" class="flex-1">
			<section class="mx-auto max-w-3xl px-4 pt-20 pb-12 text-center sm:px-6 sm:pt-28">
				<h1 class="font-fc-title text-fc-3xl font-bold leading-[1.1] tracking-tight text-balance">
					{t('landing.heroTitle')}
				</h1>
				<p class="mx-auto mt-6 max-w-xl text-fc-md text-fc-fg-muted">{t('landing.heroText')}</p>
				<div class="mt-10 flex justify-center">
					<Button href={signInHref} size="lg">{t('login.signIn')}</Button>
				</div>
			</section>

			<LandingDevelopers />
		</main>

		<AppFooter
			appName="Agenda"
			icon="solar:calendar-add-bold-duotone"
			tagline={t('login.tagline')}
		/>
	</div>
{/if}
