<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { signIn, type Organization, type PublicLanguage, type User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { displayName } from '#lib/utils/format.js';
	import { Brand, LanguagePicker, ThemeToggle } from '../layout/index.js';
	import { Avatar, Button } from '../ui/index.js';

	type Props = {
		user: User;
		organization?: Organization | null;
		languages: PublicLanguage[];
		language: string;
	};

	let { user, organization = null, languages, language }: Props = $props();

	const t = useTranslator();

	let signingOut = $state(false);

	async function signOut() {
		signingOut = true;
		try {
			await signIn.logout();
		} finally {
			// One navigation that reloads the data: invalidating first would
			// make the account layout's load redirect to sign in, racing this goto.
			await goto(resolve('login'), { refreshAll: true, replace: true });
		}
	}
</script>

<header>
	<div class="bar">
		<a class="home" href={resolve('')} aria-label={t('account.your_account')}
			><Brand {organization} /></a
		>

		<div class="end">
			<LanguagePicker {languages} current={language} />
			<ThemeToggle />
			<span class="who" title={displayName(user)}><Avatar {user} /></span>
			<Button
				variant="subtle"
				size="sm"
				icon="ri-logout-box-r-line"
				loading={signingOut}
				onclick={signOut}
				aria-label={t('action.sign_out')}
			>
				<span class="signout">{t('action.sign_out')}</span>
			</Button>
		</div>
	</div>
</header>

<style>
	header {
		position: sticky;
		top: 0;
		z-index: 10;
		padding: env(safe-area-inset-top) env(safe-area-inset-right) 0 env(safe-area-inset-left);
		border-bottom: 1px solid var(--color-border);
		background: color-mix(in srgb, var(--color-surface), transparent 6%);
		backdrop-filter: blur(12px);
	}

	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		width: 100%;
		max-width: var(--account-width);
		height: var(--bar-height);
		margin: 0 auto;
		padding: 0 var(--space-3) 0 var(--space-4);
	}

	.home {
		min-width: 0;
	}

	.home:hover {
		text-decoration: none;
	}

	.end {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-width: 0;
	}

	/* Who is signed in is the avatar; the profile says the rest. */
	.who {
		display: flex;
		padding: 0 var(--space-1);
	}

	.signout {
		display: none;
	}

	@media (min-width: 40rem) {
		.bar {
			padding: 0 var(--space-5);
		}

		.end {
			gap: var(--space-2);
		}

		.signout {
			display: inline;
		}
	}
</style>
