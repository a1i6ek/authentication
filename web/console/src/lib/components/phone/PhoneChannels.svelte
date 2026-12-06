<script lang="ts">
	import { enhance } from '$app/forms';
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import {
		phoneApi,
		type PhoneChannel,
		type PhoneResponse,
		type PhoneSettings
	} from '#lib/api/index.js';
	import {
		Button,
		FieldGrid,
		FormSection,
		Input,
		PhoneField,
		SaveBar,
		Select,
		SwitchField,
		Tag,
		notify
	} from '#lib/components/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import { submit } from '#lib/forms.js';
	import { countryList } from '#lib/utils/phone.js';
	import CountryChecklist from './CountryChecklist.svelte';

	type Props = {
		settings: PhoneResponse;
	};

	let { settings }: Props = $props();

	const queryClient = useQueryClient();

	const stored = $derived(settings.phone);

	function formOf(phone: PhoneSettings) {
		return {
			telegram_enabled: phone.telegram_enabled,
			whatsapp_enabled: phone.whatsapp_enabled,
			whatsapp_phone_number_id: phone.whatsapp_phone_number_id,
			whatsapp_template: phone.whatsapp_template,
			whatsapp_language: phone.whatsapp_language,
			limited: phone.countries.length > 0,
			countries: [...phone.countries],
			default_country: phone.default_country
		};
	}

	// Seeded once, when the panel is first drawn: a refetch in the background
	// leaves what is being typed alone, and a save fills it in again.
	// svelte-ignore state_referenced_locally
	let form = $state(formOf(settings.phone));

	/** Tokens are never read back: typing one replaces the stored one, leaving the field alone keeps it. */
	let telegramToken = $state('');
	let whatsAppToken = $state('');
	let forgetTelegram = $state(false);
	let forgetWhatsApp = $state(false);

	let saving = $state(false);

	function discard() {
		telegramToken = '';
		whatsAppToken = '';
		forgetTelegram = false;
		forgetWhatsApp = false;
		form = formOf(stored);
	}

	const input = $derived({
		telegram_enabled: form.telegram_enabled,
		whatsapp_enabled: form.whatsapp_enabled,
		whatsapp_phone_number_id: form.whatsapp_phone_number_id.trim(),
		whatsapp_template: form.whatsapp_template.trim(),
		whatsapp_language: form.whatsapp_language.trim()
	});

	const countries = $derived(form.limited ? form.countries : []);
	// A default the list no longer has goes with it.
	const defaultCountry = $derived(
		countries.length === 0 || countries.includes(form.default_country) ? form.default_country : ''
	);
	const countriesChanged = $derived(
		countries.join() !== stored.countries.join() || defaultCountry !== stored.default_country
	);

	const allCountries = countryList();
	const defaultOptions = $derived([
		{ value: '', label: 'By the page’s language' },
		...(countries.length > 0
			? allCountries.filter((country) => countries.includes(country.code))
			: allCountries
		).map((country) => ({
			value: country.code,
			label: `${country.flag}  ${country.name} (${country.dial})`
		}))
	]);

	function tokenInput(typed: string, forget: boolean, has: boolean): string | undefined {
		if (typed.trim() !== '') return typed.trim();
		return forget && has ? '' : undefined;
	}

	const tokens = $derived({
		telegram_token: tokenInput(telegramToken, forgetTelegram, stored.has_telegram_token),
		whatsapp_token: tokenInput(whatsAppToken, forgetWhatsApp, stored.has_whatsapp_token)
	});

	/** Whether a channel will have its token once saved. */
	const hasTelegram = $derived(
		tokens.telegram_token !== undefined ? tokens.telegram_token !== '' : stored.has_telegram_token
	);
	const hasWhatsApp = $derived(
		tokens.whatsapp_token !== undefined ? tokens.whatsapp_token !== '' : stored.has_whatsapp_token
	);
	const whatsAppComplete = $derived(
		hasWhatsApp && input.whatsapp_phone_number_id !== '' && input.whatsapp_template !== ''
	);

	const dirty = $derived(
		countriesChanged ||
			tokens.telegram_token !== undefined ||
			tokens.whatsapp_token !== undefined ||
			(Object.keys(input) as (keyof typeof input)[]).some((key) => input[key] !== stored[key])
	);

	const complete = $derived(
		(!form.limited || countries.length > 0) &&
			input.whatsapp_language !== '' &&
			(!input.telegram_enabled || hasTelegram) &&
			(!input.whatsapp_enabled || whatsAppComplete)
	);

	const save = submit<PhoneResponse>({
		input: () => [{ ...input, ...tokens, countries, default_country: defaultCountry }],
		when: () => dirty && complete,
		pending: (busy) => (saving = busy),
		done: (result) => {
			queryClient.setQueryData(keys.phone.settings, result);
			form = formOf(result.phone);
			telegramToken = '';
			whatsAppToken = '';
			forgetTelegram = false;
			forgetWhatsApp = false;
			notify.success(
				'Settings saved',
				result.phone.channels.length > 0
					? 'The next code goes out with these settings.'
					: 'No channel is on: nobody can sign in with a phone number.'
			);
		},
		failed: (err) => notify.error(err, 'Could not save these settings')
	});

	let testTo = $state('');
	let testToReady = $state(false);
	let testChannel = $state<PhoneChannel>('telegram');

	const channelOptions = [
		{ value: 'telegram' as const, label: 'Telegram' },
		{ value: 'whatsapp' as const, label: 'WhatsApp' }
	];

	const testReady = $derived(
		testToReady && (testChannel === 'telegram' ? hasTelegram : whatsAppComplete)
	);

	const test = createMutation(() => ({
		mutationFn: () =>
			phoneApi.test({ ...input, ...tokens, channel: testChannel, phone: testTo.trim() }),
		onSuccess: (result) => {
			notify.success(
				`Test code sent to ${result.to}`,
				result.channel === 'telegram'
					? 'It arrives in Telegram, from the Verification Codes account.'
					: 'It arrives in WhatsApp, from your business number.'
			);
		},
		onError: (err: unknown) => notify.error(err, 'Could not send a test code')
	}));

	function sendTest() {
		if (test.isPending || !testReady) return;
		test.mutate();
	}
</script>

<form method="POST" action="/actions/phone?/update" use:enhance={save}>
	<FormSection
		title="Telegram"
		description="Codes sent through Telegram Gateway, as a message from Telegram's own Verification Codes account. Only numbers with a Telegram account receive them."
		icon="ri-telegram-line"
	>
		{#snippet meta()}
			{#if stored.channels.includes('telegram')}
				<Tag tone="success" dot small>Sending</Tag>
			{:else}
				<Tag tone="neutral" dot small>Off</Tag>
			{/if}
		{/snippet}

		<SwitchField
			label="Send codes by Telegram"
			description="Offered to people signing in with a phone number."
			bind:checked={form.telegram_enabled}
		/>

		<Input
			label="API token"
			icon="ri-lock-line"
			bind:value={telegramToken}
			type="password"
			autocomplete="off"
			maxlength={1024}
			disabled={forgetTelegram}
			placeholder={stored.has_telegram_token ? 'Stored — type to replace it' : ''}
			hint="From gateway.telegram.org, under API. Sealed with the server's secret key, and never read back."
		/>

		{#if stored.has_telegram_token}
			<SwitchField
				label="Forget the stored token"
				description="Removed when you save. Telegram must be off first."
				bind:checked={forgetTelegram}
				onChange={() => (telegramToken = '')}
			/>
		{/if}
	</FormSection>

	<FormSection
		title="WhatsApp"
		description="Codes sent through the WhatsApp Cloud API, from your business number, with an approved authentication template."
		icon="ri-whatsapp-line"
	>
		{#snippet meta()}
			{#if stored.channels.includes('whatsapp')}
				<Tag tone="success" dot small>Sending</Tag>
			{:else}
				<Tag tone="neutral" dot small>Off</Tag>
			{/if}
		{/snippet}

		<SwitchField
			label="Send codes by WhatsApp"
			description="Offered to people signing in with a phone number."
			bind:checked={form.whatsapp_enabled}
		/>

		<FieldGrid spacing="comfortable">
			<Input
				label="Phone number ID"
				bind:value={form.whatsapp_phone_number_id}
				maxlength={64}
				inputmode="numeric"
				hint="The sending number's ID in WhatsApp Manager — not the number itself."
			/>

			<Input
				label="Access token"
				icon="ri-lock-line"
				bind:value={whatsAppToken}
				type="password"
				autocomplete="off"
				maxlength={1024}
				disabled={forgetWhatsApp}
				placeholder={stored.has_whatsapp_token ? 'Stored — type to replace it' : ''}
				hint="A system user's permanent token. Sealed, and never read back."
			/>

			<Input
				label="Template name"
				bind:value={form.whatsapp_template}
				maxlength={512}
				placeholder="sign_in_code"
				hint="An approved Authentication template with a copy-code button."
			/>

			<Input
				label="Template language"
				bind:value={form.whatsapp_language}
				maxlength={16}
				placeholder="en"
				hint="The language the template was approved in, such as en or en_US."
			/>
		</FieldGrid>

		{#if stored.has_whatsapp_token}
			<SwitchField
				label="Forget the stored token"
				description="Removed when you save. WhatsApp must be off first."
				bind:checked={forgetWhatsApp}
				onChange={() => (whatsAppToken = '')}
			/>
		{/if}
	</FormSection>

	<FormSection
		title="Countries"
		description="Whose numbers may sign in, and the country the number field starts on. A number from a country not ticked is refused before any code is sent."
		icon="ri-earth-line"
	>
		{#snippet meta()}
			{#if stored.countries.length > 0}
				<Tag tone="neutral" small>{stored.countries.length} ticked</Tag>
			{:else}
				<Tag tone="neutral" small>Every country</Tag>
			{/if}
		{/snippet}

		<SwitchField
			label="Only some countries"
			description="Off, a number from anywhere may sign in."
			bind:checked={form.limited}
		/>

		{#if form.limited}
			<CountryChecklist bind:value={form.countries} />
			{#if countries.length === 0}
				<p class="warning">Tick at least one country, or turn this off.</p>
			{/if}
		{/if}

		<Select
			label="Start the number field on"
			bind:value={form.default_country}
			options={defaultOptions}
			hint="Anyone can pick another country there. By the page’s language: Kyrgyz and Russian pages start on Kyrgyzstan and Russia."
		/>
	</FormSection>

	<FormSection
		title="Send a test"
		description="One code with the settings on this form, saved or not, so a channel can be tried before anybody's sign-in depends on it. A token left blank is the stored one."
		icon="ri-chat-check-line"
	>
		<div class="try">
			<Select label="Channel" bind:value={testChannel} options={channelOptions} />

			<PhoneField
				label="Send a test code to"
				bind:value={testTo}
				bind:ready={testToReady}
				defaultCountry={stored.default_country}
			/>

			<Button
				size="lg"
				variant="outline"
				onclick={sendTest}
				loading={test.isPending}
				disabled={test.isPending || !testReady}
			>
				Send
			</Button>
		</div>
	</FormSection>

	{#if dirty}
		<SaveBar {saving} ready={complete} ondiscard={discard} />
	{/if}
</form>

<style>
	form > :global(.save-bar) {
		margin-top: var(--space-5);
	}

	.try {
		display: flex;
		align-items: flex-end;
		gap: var(--space-2);
	}

	.warning {
		color: var(--color-danger);
		font: var(--font-body);
	}

	.try > :global(:nth-child(2)) {
		flex: 1;
		min-width: 0;
	}
</style>
