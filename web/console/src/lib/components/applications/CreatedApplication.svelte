<script lang="ts">
	import type { Application } from '#lib/api/index.js';
	import { Alert } from '#lib/components/ui/index.js';
	import { connectionValues } from './connection';
	import ValueList from './ValueList.svelte';

	type Props = {
		application: Application;
		/** A client secret just made: shown here once, then only its last characters. */
		secret: string;
	};

	let { application, secret }: Props = $props();

	const values = $derived(connectionValues(application, secret));
</script>

<section class="created" aria-labelledby="created-title">
	<header>
		<span class="mark" aria-hidden="true"><i class="ri-checkbox-circle-line"></i></span>
		<div>
			<h3 id="created-title">{application.name} is ready</h3>
			<p>
				{application.profile === 'machine'
					? 'Copy these into its configuration.'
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

	<ValueList {values} />

	{#if application.profile === 'machine'}
		<p class="next">
			It can call no API yet. Give it one under <strong>API access</strong>, then ask for a token
			with its secret: the <strong>Connect</strong> tab has the code.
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
		font-size: var(--font-size-2xl);
		line-height: 1;
	}

	h3 {
		margin: 0;
		font-size: var(--font-size-lg);
	}

	header p,
	.next {
		margin: var(--nudge-2) 0 0;
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}
</style>
