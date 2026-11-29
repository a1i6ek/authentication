<script lang="ts">
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import {
		applicationsApi,
		type Application,
		type ApplicationInput,
		type ApplicationWithSecret,
		type AuthMethod
	} from '#lib/api/index.js';
	import {
		Alert,
		Badge,
		Button,
		ConfirmDialog,
		FormSection,
		Note,
		Select,
		Textarea,
		notify
	} from '#lib/components/ui/index.js';
	import { keys as queryKeys } from '#lib/query/index.js';
	import { formatDateTime } from '#lib/utils/format.js';
	import { saveJson } from '#lib/utils/download.js';
	import { authMethods, machineAuthMethods } from './applications';
	import { credentialStatus } from './connection';
	import {
		describeKeys,
		generateKey,
		keyFile,
		readPublicKey,
		type GeneratedKey,
		type KeySource
	} from './keys';
	import ValueList from './ValueList.svelte';

	type Props = { application: Application; editable: boolean };

	let { application, editable }: Props = $props();

	const queryClient = useQueryClient();

	const machine = $derived(application.profile === 'machine');
	const methods = $derived(machine ? machineAuthMethods : authMethods);
	const usesSecret = $derived(
		application.token_auth_method === 'client_secret_basic' ||
			application.token_auth_method === 'client_secret_post'
	);
	const usesKeys = $derived(application.token_auth_method === 'private_key_jwt');
	const status = $derived(credentialStatus(application));

	/** A secret just made: shown here once. */
	let secret = $state('');
	/** The key file just saved, until the page is left. */
	let savedFile = $state('');
	let busy = $state(false);
	/** A key pair being made, before anything is sent. */
	let generating = $state(false);

	/** The method chosen, until it is changed: the saved one again whenever that changes. */
	let method = $derived<AuthMethod>(application.token_auth_method);

	let confirmMethod = $state(false);
	let confirmRotate = $state(false);
	let confirmEnd = $state(false);
	let confirmKey = $state(false);

	function closeAll() {
		confirmMethod = confirmRotate = confirmEnd = confirmKey = false;
	}
	/** How long the secret being replaced keeps working, in seconds. */
	let overlap = $state(String(60 * 60));
	const overlaps = [
		{ value: '0', label: 'Stops at once' },
		{ value: String(60 * 60), label: 'Keeps working for an hour' },
		{ value: String(24 * 60 * 60), label: 'Keeps working for a day' },
		{ value: String(7 * 24 * 60 * 60), label: 'Keeps working for a week' }
	];

	let pasted = $state('');
	let reading = $state<KeySource>({ kind: 'none' });
	$effect(() => {
		const text = pasted;
		void readPublicKey(text).then((source) => {
			if (pasted === text) reading = source;
		});
	});

	/** Applies an answer. A secret just shown stays shown unless the answer replaces it, or the
	    application no longer has one: stopping the old secret is no reason to hide the new. */
	async function took(result: ApplicationWithSecret, message: string) {
		queryClient.setQueryData(queryKeys.applications.one(application.id), result.application);
		const made = result.client_secret ?? '';
		if (made || !result.application.has_secret) secret = made;
		closeAll();
		notify.success(message, made ? 'Copy the new secret now: it is shown once.' : undefined);
		await queryClient.invalidateQueries({ queryKey: queryKeys.applications.all });
	}

	function failed(err: unknown, what: string) {
		closeAll();
		notify.error(err, what);
	}

	const change = createMutation(() => ({
		mutationFn: (input: ApplicationInput) => applicationsApi.update(application.id, input),
		onSettled: () => (busy = false)
	}));

	function send(input: ApplicationInput, message: string, what: string, after?: () => void) {
		if (busy) return;
		busy = true;
		change.mutate(input, {
			onSuccess: async (result) => {
				after?.();
				await took(result, message);
			},
			onError: (err) => failed(err, what)
		});
	}

	function switchMethod() {
		// A service leaving strict mode gets plain bearer tokens; the server decides that.
		send(
			{ token_auth_method: method },
			'Authentication changed',
			'Could not change how it authenticates'
		);
	}

	const rotate = createMutation(() => ({
		mutationFn: () => applicationsApi.rotateSecret(application.id, Number(overlap)),
		onSuccess: (result: ApplicationWithSecret) => took(result, 'Secret rotated'),
		onError: (err: unknown) => failed(err, 'Could not rotate the secret'),
		onSettled: () => (busy = false)
	}));

	const end = createMutation(() => ({
		mutationFn: () => applicationsApi.endPreviousSecret(application.id),
		onSuccess: (result: ApplicationWithSecret) => took(result, 'The old secret stopped working'),
		onError: (err: unknown) => failed(err, 'Could not stop the old secret'),
		onSettled: () => (busy = false)
	}));

	/** A new key pair: the public half replaces the registered keys, the private half is saved. */
	async function newKey() {
		if (busy || generating) return;
		generating = true;
		let key: GeneratedKey;
		try {
			key = await generateKey();
		} catch (err) {
			failed(err, 'This browser could not make a key');
			return;
		} finally {
			generating = false;
		}
		const name = `${application.client_id}-key.json`;
		send(
			{ jwks: { keys: [key.publicKey] } },
			'Key replaced',
			'Could not register the new key',
			() => {
				saveJson(name, keyFile(key, application.client_id, application.issuer));
				savedFile = name;
			}
		);
	}

	function register() {
		if (reading.kind === 'jwks') {
			send({ jwks: reading.jwks }, 'Key registered', 'Could not register the key', () => {
				pasted = '';
			});
		} else if (reading.kind === 'jwks_uri') {
			send(
				{ jwks_uri: reading.uri },
				'Key address registered',
				'Could not register the address',
				() => {
					pasted = '';
				}
			);
		}
	}

	const switchImpact = $derived(
		method === 'private_key_jwt'
			? 'The secret stops working at once. It cannot get tokens until it has a key: generate one here next.'
			: usesKeys
				? 'Its keys stop working at once, and a new client secret is made and shown once.'
				: 'It keeps its secret; only how it sends it changes.'
	);
</script>

<div class="credentials">
	<FormSection
		title="Status"
		description={application.token_auth_method === 'none'
			? 'A public client cannot keep a credential, so it has none: each sign-in is protected with PKCE instead.'
			: 'What it proves who it is with when it asks for tokens.'}
	>
		<div class="status">
			<Badge tone={status.tone}>{status.label}</Badge>
		</div>

		<ValueList
			values={[
				{ label: 'Client ID', value: application.client_id, copy: 'client ID' },
				...(secret
					? [{ label: 'New client secret', value: secret, copy: 'client secret', secret: true }]
					: [])
			]}
		/>

		{#if secret}
			<Alert tone="warning">
				<strong>Copy the new secret now.</strong> It is shown this once. Give it to every copy of
				the application{application.previous_secret_until
					? ` before ${formatDateTime(application.previous_secret_until)}, when the old one stops`
					: ''}.
			</Alert>
		{/if}
	</FormSection>

	{#if application.token_auth_method !== 'none'}
		{#if usesSecret}
			<FormSection
				title="Client secret"
				description="Only its last characters are kept. Rotating makes a new one, shown once; the old one can keep working for a while so nothing stops in between."
			>
				<p class="facts">
					<span>••••••••{application.secret_hint}</span>
					{#if application.secret_created_at}
						<span>Created {formatDateTime(application.secret_created_at)}</span>
					{/if}
					{#if application.previous_secret_until}
						<span
							>The one it replaced works until {formatDateTime(
								application.previous_secret_until
							)}</span
						>
					{/if}
				</p>

				{#if editable}
					<div class="row">
						<Button size="sm" onclick={() => (confirmRotate = true)} disabled={busy}>
							<i class="ri-refresh-line" aria-hidden="true"></i>
							Rotate secret
						</Button>
						{#if application.previous_secret_until}
							<Button
								size="sm"
								variant="subtle"
								colorPalette="danger"
								onclick={() => (confirmEnd = true)}
								disabled={busy}
							>
								Stop the old secret now
							</Button>
						{/if}
					</div>
				{/if}
			</FormSection>
		{/if}

		{#if usesKeys}
			<FormSection
				title="Signing keys"
				description="It signs each token request with its private key; only the public half is registered here. Generating a key makes the pair in this browser and saves the private half as a file."
			>
				<p class="facts">
					{#if application.jwks_uri}
						<span>Published by the application at {application.jwks_uri}</span>
					{:else if application.jwks && application.jwks.keys.length > 0}
						<span>{describeKeys(application.jwks)}</span>
					{:else}
						<span>No key yet: it cannot get tokens until it has one.</span>
					{/if}
				</p>

				{#if savedFile}
					<Alert tone="success">
						<strong>{savedFile}</strong> was saved and its public half registered. Give the file to the
						application and keep it secret; the keys before it no longer work.
					</Alert>
				{/if}

				{#if editable}
					<div class="row">
						<Button size="sm" onclick={() => (confirmKey = true)} disabled={busy}>
							<i class="ri-key-2-line" aria-hidden="true"></i>
							Generate a new key
						</Button>
					</div>

					<Textarea
						label="Or register a public key"
						bind:value={pasted}
						rows={3}
						placeholder="-----BEGIN PUBLIC KEY-----  or  https://…/jwks.json"
						hint="A PEM public key, a JWK or JWK Set, or the https address where the application publishes its keys. Never the private key. It replaces the keys registered now."
						error={reading.kind === 'problem' ? reading.problem : undefined}
					/>
					<div class="row">
						<Button
							size="sm"
							variant="subtle"
							onclick={register}
							disabled={busy || (reading.kind !== 'jwks' && reading.kind !== 'jwks_uri')}
						>
							Register
						</Button>
					</div>
				{/if}
			</FormSection>
		{/if}

		{#if editable}
			<FormSection
				title="How it authenticates"
				description={machine
					? 'A private key is the stronger choice: nothing the server holds can be used to pose as the service, and its tokens are bound to the key. A secret is simpler, and its tokens last fifteen minutes.'
					: 'A secret is what every library supports. A private key means no shared secret at all.'}
			>
				<Select label="Method" bind:value={method} options={methods} />
				<div class="row">
					<Button
						size="sm"
						variant="subtle"
						onclick={() => (confirmMethod = true)}
						disabled={busy || method === application.token_auth_method}
					>
						Change
					</Button>
				</div>
			</FormSection>
		{/if}
	{:else}
		<Note boxed>
			Nothing here can be turned on: a browser, mobile or desktop app’s code is in its users’ hands,
			so a secret in it would be everyone’s. It signs people in with its client ID and PKCE.
		</Note>
	{/if}
</div>

<ConfirmDialog
	bind:open={confirmRotate}
	title="Rotate the client secret?"
	description="A new secret is made and shown once. Let the current one keep working for a while to give the new one to the application first; once it stops, anything still using it can no longer get tokens."
	tone="warning"
	icon="ri-refresh-line"
	confirmLabel="Rotate now"
	{busy}
	onConfirm={() => {
		busy = true;
		rotate.mutate();
	}}
>
	<Select label="The current secret" bind:value={overlap} options={overlaps} />
</ConfirmDialog>

<ConfirmDialog
	bind:open={confirmEnd}
	title="Stop the old secret now?"
	description="Anything still using the secret the last rotation replaced can no longer get tokens. Do this once every copy has the new one, or at once if the old one leaked."
	tone="danger"
	confirmLabel="Stop it"
	{busy}
	onConfirm={() => {
		busy = true;
		end.mutate();
	}}
/>

<ConfirmDialog
	bind:open={confirmKey}
	title="Replace its keys?"
	description="A new key pair is made in this browser and its private half saved as a file. The keys registered now stop working at once: anything signing with them can no longer get tokens."
	tone="warning"
	icon="ri-key-2-line"
	confirmLabel="Generate and replace"
	busy={busy || generating}
	onConfirm={() => void newKey()}
/>

<ConfirmDialog
	bind:open={confirmMethod}
	title="Change how it authenticates?"
	description={switchImpact}
	tone="warning"
	confirmLabel="Change"
	{busy}
	onConfirm={switchMethod}
/>

<style>
	.credentials {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.status,
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.facts {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
		margin: 0;
		overflow-wrap: anywhere;
		color: var(--color-text-hint);
		font-size: var(--text-sm);
	}

	.facts span:first-child {
		color: var(--color-text);
		font-family: var(--font-mono);
	}
</style>
