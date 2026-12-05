<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { signIn, type Organization, type PublicLanguage, type User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { displayName, identifierOf } from '#lib/utils/format.js';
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
			<div class="who">
				<Avatar {user} />
				<span class="text">
					<strong>{displayName(user)}</strong>
					{#if displayName(user) !== identifierOf(user)}<span>{identifierOf(user)}</span>{/if}
				</span>
			</div>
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

	.who {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		padding: 0 var(--space-1);
	}

	/* On a phone the avatar says who is signed in; the name and address
	   join it once there is room. */
	.text,
	.signout {
		display: none;
	}

	.text {
		flex-direction: column;
		min-width: 0;
		max-width: 14rem;
		line-height: 1.25;
	}

	.text strong,
	.text span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.text span {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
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

	@media (min-width: 56rem) {
		.text {
			display: flex;
		}
	}
</style>
