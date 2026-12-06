<script lang="ts">
	import {
		ApiError,
		signIn,
		type Application,
		type Organization,
		type PhoneChallenge,
		type PhoneChannel,
		type SignedIn
	} from '#lib/api/index.js';
	import { LIMITS } from '#lib/constants.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { legalLinks } from '#lib/utils/legal.js';
	import { Alert, Button, Checkbox, Form, Note, PhoneField, TextField } from '../ui/index.js';

	type Props = {
		/** The sign-in request, "" on the account's own page. */
		request: string;
		/** The ways a code can be sent, in the order offered. */
		channels: PhoneChannel[];
		/** The countries whose numbers may sign in; empty for every one. */
		countries?: string[];
		defaultCountry?: string;
		offerRemember: boolean;
		application: Application | null;
		organization: Organization | null;
		/** The number the application already knows, if any. */
		initial?: string;
		/** Signing up: the terms are asked for with the number. */
		signUp?: boolean;
		onsignedin: (result: SignedIn) => void;
		/** Whether a code is waiting: the page above changes its title. */
		onwaiting?: (challenge: PhoneChallenge | null) => void;
	};

	let {
		request,
		channels,
		countries = [],
		defaultCountry = '',
		offerRemember,
		application,
		organization,
		initial = '',
		signUp = false,
		onsignedin,
		onwaiting
	}: Props = $props();

	const t = useTranslator();

	// svelte-ignore state_referenced_locally
	let phone = $state(initial);
	let phoneReady = $state(false);
	let remember = $state(false);
	let code = $state('');
	let accepted = $state(false);
	/** Signing in, a number with no account yet asks for the terms once its code is right. */
	let askDetails = $state(false);
	let error = $state('');
	let notice = $state('');
	let sending = $state<PhoneChannel | null>(null);
	let submitting = $state(false);
	let waiting = $state<PhoneChallenge | null>(null);
	let countdown = $state(0);

	const agreements = $derived(legalLinks(application, organization));

	$effect(() => {
		if (countdown <= 0) return;

		const timer = setInterval(() => {
			countdown = Math.max(countdown - 1, 0);
		}, 1000);

		return () => clearInterval(timer);
	});

	const busy = $derived(sending !== null || submitting);
	const asking = $derived(signUp || askDetails);
	const needsConsent = $derived(asking && agreements.length > 0);
	const detailsReady = $derived(!needsConsent || accepted);
	const canSend = $derived(phoneReady && !busy && (!signUp || detailsReady));
	const canSubmit = $derived(code.trim() !== '' && !busy && detailsReady);

	function wait(next: PhoneChallenge | null) {
		waiting = next;
		countdown = next?.resend_after ?? 0;
		code = '';
		onwaiting?.(next);
	}

	function isOver(err: unknown): boolean {
		return (
			err instanceof ApiError && (err.code === 'code_expired' || err.code === 'code_attempts_used')
		);
	}

	function startOver(message: string) {
		wait(null);
		askDetails = false;
		error = message;
	}

	async function send(channel: PhoneChannel) {
		if (!canSend) return;

		error = '';
		notice = '';
		sending = channel;

		try {
			const { phone: next } = await signIn.phone({
				request,
				phone: phone.trim(),
				channel,
				remember
			});
			wait(next);
		} catch (err) {
			error = messageOf(err, t);
		} finally {
			sending = null;
		}
	}

	async function resend(channel: PhoneChannel) {
		if (!waiting || busy || countdown > 0) return;

		error = '';
		notice = '';
		sending = channel;

		try {
			const { phone: next } = await signIn.resendPhoneCode({ handle: waiting.handle, channel });
			wait(next);
			notice = t('login.phone_resent', { channel: t(`login.phone_channel.${channel}`) });
		} catch (err) {
			if (isOver(err)) {
				startOver(messageOf(err, t));
				return;
			}
			error = messageOf(err, t);
		} finally {
			sending = null;
		}
	}

	async function submit() {
		if (!waiting || !canSubmit) return;

		error = '';
		notice = '';
		submitting = true;

		try {
			onsignedin(
				await signIn.phoneCode({
					handle: waiting.handle,
					code: code.trim(),
					accept_terms: accepted
				})
			);
		} catch (err) {
			if (isOver(err)) {
				startOver(messageOf(err, t));
				submitting = false;
				return;
			}

			// Every try counts against the code, right or not.
			waiting = { ...waiting, attempts_left: Math.max(waiting.attempts_left - 1, 0) };
			submitting = false;

			// A number with no account yet: the code was right, and stays
			// good while the terms are agreed to.
			if (err instanceof ApiError && err.code === 'terms_required') {
				askDetails = true;
				notice = t('login.phone_new_account');
				return;
			}

			error = messageOf(err, t);
			code = '';
		}
	}

	function changeNumber() {
		wait(null);
		askDetails = false;
		error = '';
		notice = '';
	}
</script>

{#snippet details()}
	{#if needsConsent}
		<Checkbox bind:checked={accepted} disabled={busy}>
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
{/snippet}

{#if waiting}
	<Form onsubmit={submit}>
		{#if error}<Alert>{error}</Alert>{/if}
		{#if notice}<Alert tone="info">{notice}</Alert>{/if}

		<div class="identity">
			<i class="ri-smartphone-line" aria-hidden="true"></i>
			<span class="number">{waiting.phone}</span>
			<Button variant="link" onclick={changeNumber} disabled={busy}>
				{t('login.change')}
			</Button>
		</div>

		<TextField
			label={t('login.code_label')}
			bind:value={code}
			name="one-time-code"
			inputmode="numeric"
			autocomplete="one-time-code"
			autocapitalize="none"
			spellcheck={false}
			maxlength={LIMITS.code}
			disabled={busy}
			hint={t('login.code_attempts_left', { count: waiting.attempts_left })}
		/>

		{#if askDetails}{@render details()}{/if}

		<Button type="submit" block loading={submitting} disabled={!canSubmit}>
			{submitting ? t('login.code_submitting') : t('login.code_submit')}
		</Button>

		<div class="again">
			{#if countdown > 0}
				<Note align="center" size="sm">
					{t('login.code_resend_in', { seconds: countdown })}
				</Note>
			{:else}
				{#each waiting.channels as channel (channel)}
					<Button variant="link" onclick={() => resend(channel)} disabled={busy}>
						{channel === waiting.channel
							? t('login.phone_resend_same', { channel: t(`login.phone_channel.${channel}`) })
							: t('login.phone_resend_other', { channel: t(`login.phone_channel.${channel}`) })}
					</Button>
				{/each}
			{/if}
		</div>
	</Form>
{:else}
	<Form onsubmit={() => send(channels[0])}>
		{#if error}<Alert>{error}</Alert>{/if}

		<PhoneField
			label={t('field.phone')}
			bind:value={phone}
			bind:ready={phoneReady}
			{countries}
			{defaultCountry}
			disabled={busy}
			hint={t('login.phone_hint')}
		/>

		{#if signUp}{@render details()}{/if}

		{#if offerRemember}
			<Checkbox bind:checked={remember} disabled={busy}>
				{t('login.remember')}
				<span class="aside">{t('login.remember_hint')}</span>
			</Checkbox>
		{/if}

		<div class="channels">
			{#each channels as channel, index (channel)}
				<Button
					type={index === 0 ? 'submit' : 'button'}
					variant={index === 0 ? 'solid' : 'subtle'}
					block
					loading={sending === channel}
					disabled={!canSend}
					icon={channel === 'telegram' ? 'ri-telegram-line' : 'ri-whatsapp-line'}
					onclick={index === 0 ? undefined : () => send(channel)}
				>
					{t('login.phone_send_by', { channel: t(`login.phone_channel.${channel}`) })}
				</Button>
			{/each}
		</div>
	</Form>
{/if}

<style>
	.identity {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--field-height);
		padding: 0 var(--nudge-12);
		border-radius: var(--radius-field);
		background: var(--color-field);
	}

	.number {
		flex: 1;
		min-width: 0;
		font-variant-numeric: tabular-nums;
	}

	.channels {
		display: grid;
		gap: var(--space-2);
	}

	.again {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-1) var(--space-3);
		font-size: var(--font-size-md);
	}

	.aside {
		display: block;
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}
</style>
