<script lang="ts">
	import { resolve } from '$app/paths';
	import Neighbours from '#lib/components/Neighbours.svelte';
	import Sidebar from '#lib/components/Sidebar.svelte';
	import Toc from '#lib/components/Toc.svelte';
	import { TEXT } from '#lib/i18n.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const text = $derived(TEXT[data.language]);
	const all = $derived(data.navigation.flatMap((group) => group.pages));
	const at = $derived(all.findIndex((page) => page.slug === data.page.slug));

	let article: HTMLElement | undefined = $state();

	// Each code block's copy button (written with the article, src/lib/server/markdown.ts).
	$effect(() => {
		const element = article;
		if (!element) return;

		function copy(event: MouseEvent): void {
			const button = (event.target as Element).closest<HTMLButtonElement>('[data-copy]');
			const code = button?.closest('.code-block')?.querySelector('pre')?.textContent;
			const label = button?.querySelector('span');
			if (!button || code == null || !label) return;

			void navigator.clipboard.writeText(code).then(() => {
				const before = label.textContent;
				label.textContent = button.dataset.copied ?? before;
				setTimeout(() => (label.textContent = before), 1500);
			});
		}

		element.addEventListener('click', copy);
		return () => element.removeEventListener('click', copy);
	});
</script>

<svelte:head>
	<title>{data.page.title} · {text.title}</title>
	<meta name="description" content={data.page.description} />
</svelte:head>

<div class="layout">
	<aside class="sidebar">
		<Sidebar
			language={data.language}
			{text}
			navigation={data.navigation}
			current={data.page.slug}
		/>
	</aside>

	<main id="content">
		<nav class="crumbs" aria-label={text.breadcrumbs}>
			<ol>
				<li><a href={resolve('/[lang=lang]', { lang: data.language })}>{text.home}</a></li>
				<li>{text.sections[data.page.section]}</li>
			</ol>
		</nav>

		<h1>{data.page.title}</h1>
		<p class="lead">{data.page.description}</p>

		<article class="prose" bind:this={article}>
			<!-- eslint-disable-next-line svelte/no-at-html-tags -- the docs' own Markdown, rendered at build time -->
			{@html data.page.html}
		</article>

		<Neighbours language={data.language} {text} previous={all[at - 1]} next={all[at + 1]} />
	</main>

	<aside class="toc">
		<Toc headings={data.page.headings} {text} />
	</aside>
</div>

<style>
	.layout {
		display: grid;
		grid-template-columns: var(--sidebar-width) minmax(0, 1fr) var(--toc-width);
		gap: var(--space-6);
		max-width: var(--content-max-width);
		margin: 0 auto;
		padding: 0 var(--page-gutter);
	}

	main {
		width: 100%;
		max-width: var(--article-max-width);
		min-width: 0;
		padding: var(--space-5) 0 var(--space-8);
	}

	.sidebar {
		border-right: var(--nudge-1) solid var(--color-border);
	}

	.crumbs ol {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		margin: 0 0 var(--space-3);
		padding: 0;
		color: var(--color-text-hint);
		font: var(--font-body);
		list-style: none;
	}

	.crumbs li + li::before {
		margin-right: var(--space-1);
		content: '/';
		color: var(--color-text-subtlest);
	}

	h1 {
		margin: 0 0 var(--space-2);
		font: var(--font-display);
	}

	.lead {
		margin: 0 0 var(--space-6);
		color: var(--color-text-hint);
		font: var(--font-body-lg);
	}

	@media (max-width: 80rem) {
		.layout {
			grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
		}

		.toc {
			display: none;
		}
	}

	@media (max-width: 64rem) {
		.layout {
			grid-template-columns: minmax(0, 1fr);
			gap: 0;
		}

		.sidebar {
			border-right: 0;
		}
	}
</style>
