<script lang="ts">
	import { CodeBlock, SegmentedControl, type CodeLanguage } from '#lib/components/ui/index.js';
	import { LANGUAGES, type Guide, type Language } from './quickstarts';

	type Props = {
		/** The guides that fit, from quickstarts.ts. */
		guides: Guide[];
		title?: string;
		description?: string;
	};

	let {
		guides,
		title = 'Quickstart',
		description = 'Working code for this application, made from its own settings.'
	}: Props = $props();

	let chosen = $state<Language | ''>('');
	const language = $derived(
		guides.some((guide) => guide.language === chosen) ? chosen : (guides[0]?.language ?? '')
	);
	const guide = $derived(guides.find((it) => it.language === language));
	/** The grammar a file is coloured with, from its name. */
	const grammars: Record<string, CodeLanguage> = {
		java: 'java',
		go: 'go',
		py: 'python',
		js: 'javascript',
		ts: 'typescript',
		tsx: 'tsx',
		svelte: 'svelte',
		yml: 'yaml',
		properties: 'properties'
	};
	const langOf = (name: string): CodeLanguage =>
		grammars[name.split('.').pop() ?? ''] ?? 'shellscript';
	const installLang = (install: string): CodeLanguage =>
		install.startsWith('// build.gradle') ? 'groovy' : 'shellscript';

	const options = $derived(
		guides.map((it) => ({ value: it.language, label: LANGUAGES[it.language] }))
	);
</script>

{#if guide}
	<section class="quickstart" aria-labelledby="quickstart-title">
		<header>
			<h4 id="quickstart-title">{title}</h4>
			<p>{description}</p>
		</header>

		<SegmentedControl
			label="Language"
			{options}
			value={guide.language}
			onChange={(value) => (chosen = value)}
		/>

		<p class="summary">{guide.summary}</p>

		<CodeBlock
			code={guide.install}
			title="Install"
			copy="install command"
			lang={installLang(guide.install)}
		/>
		{#each guide.files as file (file.name)}
			<CodeBlock code={file.code} title={file.name} copy={file.name} lang={langOf(file.name)} />
		{/each}

		{#if guide.notes.length > 0}
			<ul class="notes">
				{#each guide.notes as note (note)}
					<li>{note}</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}

<style>
	.quickstart {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		min-width: 0;
	}

	header h4 {
		margin: 0;
		font-size: var(--font-size-md);
	}

	header p,
	.summary {
		margin: 0;
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		line-height: var(--line-height-md);
	}

	.notes {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		margin: 0;
		padding-left: var(--space-4);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		line-height: var(--line-height-md);
	}
</style>
