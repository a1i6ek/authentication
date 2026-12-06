<script lang="ts">
	import {
		ApiError,
		signIn,
		type Application,
		type CodeChallenge,
		type Organization,
		type SignedIn
	} from '#lib/api/index.js';
	import { LIMITS } from '#lib/constants.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { legalLinks } from '#lib/utils/legal.js';
	import { Alert, Button, Checkbox, Form, TextField } from '../ui/index.js';

	type Props = {
		challenge: CodeChallenge;
		/** Whose terms a new account agrees to, when the address has none yet. */
		application?: Application | null;
		organization?: Organization | null;
		onsignedin: (result: SignedIn) => void;
		onexpired: (message: string) => void;
	};

	let {
		challenge,
		application = null,
		organization = null,
		onsignedin,
		onexpired
	}: Props = $props();

	const t = useTranslator();

	// svelte-ignore state_referenced_locally
	let waiting = $state(challenge);

	let code = $state('');
	let error = $state('');
	let notice = $state('');
	let submitting = $state(false);
	let resending = $state(false);
	/** An address with no account yet: the code was right, and stays good
	    while the terms are agreed to. */
	let askTerms = $state(false);
	let accepted = $state(false);

	const agreements = $derived(legalLinks(application, organization));

	// svelte-ignore state_referenced_locally
	let countdown = $state(challenge.resend_after);

	$effect(() => {
		if (countdown <= 0) return;

		const timer = setInterval(() => {
			countdown = Math.max(countdown - 1, 0);
		}, 1000);

		return () => clearInterval(timer);
	});

	const canSubmit = $derived(code.trim() !== '' && !submitting && (!askTerms || accepted));

	function isOver(err: unknown): boolean {
		return (
			err instanceof ApiError && (err.code === 'code_expired' || err.code === 'code_attempts_used')
		);
	}

	async function submit() {
		if (!canSubmit) return;

		error = '';
		notice = '';
		submitting = true;

		try {
			onsignedin(
				await signIn.code({ handle: waiting.handle, code: code.trim(), accept_terms: accepted })
			);
		} catch (err) {
			if (isOver(err)) {
				onexpired(messageOf(err, t));
				return;
			}

			// Every try counts against the code, right or not.
			waiting = { ...waiting, attempts_left: Math.max(waiting.attempts_left - 1, 0) };
			submitting = false;

			if (err instanceof ApiError && err.code === 'terms_required') {
				askTerms = true;
				notice = t('login.code_new_account');
				return;
			}

			error = messageOf(err, t);
			code = '';
		}
	}

	async function resend() {
		if (resending || countdown > 0) return;

		error = '';
		notice = '';
		resending = true;

		try {
			const { code: next } = await signIn.resendCode({ handle: waiting.handle });
			waiting = next;
			countdown = next.resend_after;
			code = '';
			notice = t('login.code_resent');
		} catch (err) {
			if (isOver(err)) {
				onexpired(messageOf(err, t));
				return;
			}

			error = messageOf(err, t);
		} finally {
			resending = false;
		}
	}
</script>

<Form onsubmit={submit}>
	{#if error}<Alert>{error}</Alert>{/if}
	{#if notice}<Alert tone="info">{notice}</Alert>{/if}

	<TextField
		label={t('login.code_label')}
		bind:value={code}
		name="one-time-code"
		inputmode="numeric"
		autocomplete="one-time-code"
		autocapitalize="none"
		spellcheck={false}
		maxlength={LIMITS.code}
		disabled={submitting}
		hint={t('login.code_attempts_left', { count: waiting.attempts_left })}
	/>

	{#if askTerms && agreements.length > 0}
		<Checkbox bind:checked={accepted} disabled={submitting}>
			{t('register.consent')}
			{#each agreements as agreement, index (agreement.key)}
				{#if index > 0}{` ${t('register.consent_and')} `}{/if}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={agreement.href} target="_blank" rel="noopener noreferrer">
					{t(agreement.key)}
				</a>
			{/each}
		</Checkbox>
	{/if}

	<Button type="submit" block loading={submitting} disabled={!canSubmit}>
		{submitting ? t('login.code_submitting') : t('login.code_submit')}
	</Button>

	<div class="again">
		<Button variant="link" onclick={resend} disabled={countdown > 0 || resending}>
			{countdown > 0 ? t('login.code_resend_in', { seconds: countdown }) : t('login.code_resend')}
		</Button>
	</div>
</Form>

<style>
	.again {
		font-size: var(--font-size-md);
		text-align: center;
	}
</style>
