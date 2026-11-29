<script lang="ts">
	import type { Application } from '#lib/api/index.js';
	import { Alert, Button } from '#lib/components/ui/index.js';
	import { saveJson } from '#lib/utils/download.js';
	import { connectionValues } from './connection';
	import { keyFile, type GeneratedKey } from './keys';
	import ValueList from './ValueList.svelte';

	type Props = {
		application: Application;
		/** A client secret just made: shown here once, then only its last characters. */
		secret: string;
		/** A service's key, made in this browser: its private half leaves only as a file. */
		generated: GeneratedKey | null;
	};

	let { application, secret, generated }: Props = $props();

	const values = $derived(connectionValues(application, secret));
	const fileName = $derived(`${application.client_id}-key.json`);
	let saved = $state(false);

	function download() {
		if (!generated) return;
		saveJson(fileName, keyFile(generated, application.client_id, application.issuer));
		saved = true;
	}
</script>

<section class="created" aria-labelledby="created-title">
	<header>
		<span class="mark" aria-hidden="true"><i class="ri-checkbox-circle-line"></i></span>
		<div>
			<h3 id="created-title">{application.name} is ready</h3>
			<p>
				{application.profile === 'machine'
					? 'Copy these into its configuration, with the key file below.'
					: 'Copy these into its configuration and it can sign people in now.'}
			</p>
		</div>
	</header>

	{#if secret}
		<Alert tone="warning">
			<strong>Copy the client secret now.</strong> It is shown this once: only its last characters are
			kept. Keep it in your server’s environment or secret store, never in source control or a browser.
			You can rotate it under Credentials.
		</Alert>
	{/if}

	{#if generated}
		<Alert tone={saved ? 'success' : 'warning'}>
			{#if saved}
				<strong>{fileName}</strong> was saved. It holds the private key, which never left this browser
				otherwise: keep it with the service, as secret as a password. Its public half is registered.
			{:else}
				<strong>Download the private key now.</strong> It was made in this browser and is not kept anywhere
				else: without it the service cannot get tokens. If it is lost, make a new one under Credentials.
			{/if}
		</Alert>
		<div class="download">
			<Button onclick={download} variant={saved ? 'subtle' : 'solid'}>
				<i class="ri-download-2-line" aria-hidden="true"></i>
				{saved ? 'Download again' : 'Download the private key'}
			</Button>
		</div>
	{/if}

	<ValueList {values} />

	{#if application.profile === 'machine'}
		<p class="next">
			It can call no API yet. Give it one under <strong>API access</strong>, then ask for a token
			with the key file: the <strong>Connect</strong> tab has the code.
		</p>
	{:else}
		<p class="next">
			Sign-in works now, without an API. The <strong>Connect</strong> tab has a working guide for your
			framework, made from these values.
		</p>
	{/if}
</section>

<style>
	.created {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		max-width: 52rem;
	}

	header {
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
	}

	.mark {
		color: var(--color-success);
		font-size: var(--text-2xl);
		line-height: 1;
	}

	h3 {
		margin: 0;
		font-size: var(--text-lg);
	}

	header p,
	.next {
		margin: var(--nudge-2) 0 0;
		color: var(--color-text-hint);
		font-size: var(--text-sm);
	}

	.download {
		display: flex;
	}
</style>
