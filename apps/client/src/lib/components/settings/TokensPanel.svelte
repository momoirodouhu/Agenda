<script lang="ts">
	import { onMount } from 'svelte';
	import { TokensSection, type TokenDraft, type TokenItem, toast } from '@facile/muse';
	import { backend, type ApiToken } from '$lib/backend';
	import { t } from '$lib/i18n/index.svelte';

	let tokens = $state<TokenItem[]>([]);

	function toTokenItem(token: ApiToken): TokenItem {
		return { id: token.id, name: token.name || 'Token' };
	}

	onMount(async () => {
		try {
			const res = await backend.listApiTokens();
			tokens = res.tokens.map(toTokenItem);
		} catch {
			tokens = [];
		}
	});

	async function createToken(draft: Omit<TokenDraft, 'days'>) {
		const created = await backend.createApiToken(draft.name || 'CalDAV');
		tokens = [...tokens, { id: created.id, name: created.name || 'Token' }];
		toast.success(t('api.toastGenerated'));
		return created.token;
	}

	async function revokeToken(token: TokenItem) {
		try {
			await backend.deleteApiToken(token.id);
			tokens = tokens.filter((item) => item.id !== token.id);
			toast.success(t('api.toastRevoked'));
		} catch (error: unknown) {
			toast.danger(error instanceof Error ? error.message : t('common.error'));
			throw error;
		}
	}
</script>

<TokensSection {tokens} expiry={false} lastUsed={false} onCreate={createToken} onRevoke={revokeToken} description={t('api.tokenText')} />
