<script lang="ts">
	import type { Application } from '#lib/api/index.js';
	import { Badge, Button, FormSection } from '#lib/components/ui/index.js';
	import { formatDateTime } from '#lib/utils/format.js';
	import { profiles } from './applications';
	import { connectionValues, credentialStatus } from './connection';
	import ValueList from './ValueList.svelte';

	type Props = { application: Application; onTab: (tab: string) => void };

	let { application, onTab }: Props = $props();

	const kind = $derived(profiles[application.profile]);
	const credential = $derived(credentialStatus(application));
	const machine = $derived(application.profile === 'machine');
	const values = $derived(connectionValues(application));
</script>

<div class="overview">
	<dl class="facts">
		<div>
			<dt>Type</dt>
			<dd><i class={kind.icon} aria-hidden="true"></i> {kind.label}</dd>
		</div>
		<div>
			<dt>Status</dt>
			<dd>
				<Badge tone={application.is_enabled ? 'success' : 'neutral'}>
					{application.is_enabled ? 'Enabled' : 'Disabled'}
				</Badge>
			</dd>
		</div>
		<div>
			<dt>Credential</dt>
			<dd><Badge tone={credential.tone}>{credential.label}</Badge></dd>
		</div>
		<div>
			<dt>Created</dt>
			<dd>{formatDateTime(application.created_at)}</dd>
		</div>
		<div>
			<dt>Last got a token</dt>
			<dd>{application.last_used_at ? formatDateTime(application.last_used_at) : 'Not yet'}</dd>
		</div>
	</dl>

	<FormSection
		title="Connect it"
		description={machine
			? 'Its service asks the token endpoint for a token with its client ID and key, then calls an API with it.'
			: 'Give its code these values: the issuer is enough for a library to find every endpoint.'}
	>
		<ValueList {values} />

		<ol class="steps">
			<li>
				<Button variant="subtle" onclick={() => onTab('connect')}>
					<i class="ri-plug-line" aria-hidden="true"></i>
					Follow the setup guide
				</Button>
				<span>Working code for your framework, made from these values.</span>
			</li>
			<li>
				<Button variant="subtle" onclick={() => onTab('apis')}>
					<i class="ri-code-box-line" aria-hidden="true"></i>
					Give it an API
				</Button>
				<span>
					{machine
						? 'A service needs one: its tokens are for an API.'
						: 'Optional: signing in works without one.'}
				</span>
			</li>
		</ol>
	</FormSection>
</div>

<style>
	.overview {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.facts {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(12rem, 1fr));
		gap: var(--space-3);
		margin: 0;
		padding: var(--space-3);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-box);
	}

	dt {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-semibold);
	}

	dd {
		margin: var(--nudge-2) 0 0;
	}

	.steps {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.steps li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}
</style>
