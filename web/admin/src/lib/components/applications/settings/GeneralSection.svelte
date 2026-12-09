<script lang="ts">
	import {
		FieldGrid,
		FormSection,
		Input,
		SwitchField,
		Textarea
	} from '#lib/components/ui/index.js';
	import type { ApplicationForm } from '../form.svelte';

	let { form }: { form: ApplicationForm } = $props();
</script>

<FormSection title="General" description="How the application is named and presented.">
	<Input
		label="Type"
		value={form.kind.label}
		readOnly
		hint="The type cannot change: copies of the app already in use depend on it. Make a new application for another kind."
	/>

	<Input label="Name" bind:value={form.input.name} placeholder="Shop" required />

	<Textarea
		label="Description"
		bind:value={form.input.description}
		rows={2}
		placeholder="What the application is, for other administrators"
	/>

	<!-- Shown to a person on the consent page; a machine client has none. -->
	{#if !form.machine}
		<FieldGrid>
			<Input
				label="Homepage URL"
				bind:value={form.input.website_url}
				type="url"
				placeholder="https://shop.example.com"
			/>
			<Input
				label="Logo URL"
				bind:value={form.input.logo_url}
				type="url"
				placeholder="https://shop.example.com/logo.png"
				hint="https only."
			/>
		</FieldGrid>
	{/if}

	<SwitchField
		label="Enabled"
		description={form.machine
			? 'A disabled application gets no tokens, and those it holds stop working.'
			: 'A disabled application cannot sign anyone in.'}
		bind:checked={form.input.is_enabled}
	/>
</FormSection>
