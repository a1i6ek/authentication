<script lang="ts">
	import { resolve } from '$app/paths';
	import { TEXT } from '#lib/i18n.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const text = $derived(TEXT[data.language]);

	// The guides people open first: the ones a new integration starts with.
	const POPULAR = ['tokens', 'sessions', 'registration', 'roles'];
	const popular = $derived(
		data.navigation
			.flatMap((group) => group.pages)
			.filter((page) => POPULAR.includes(page.slug))
			.sort((a, b) => POPULAR.indexOf(a.slug) - POPULAR.indexOf(b.slug))
	);
</script>

<svelte:head>
	<title>{text.title}</title>
	<meta name="description" content={text.description} />
</svelte:head>

<main id="content">
	<header class="intro">
		<h1>{text.heroTitle}</h1>
		<p>{text.heroText}</p>
	</header>

	<section aria-labelledby="popular">
		<h2 id="popular">{text.popular}</h2>
		<ul class="cards">
			{#each popular as page (page.slug)}
				<li>
					<a
						class="card"
						href={resolve('/[lang=lang]/[slug]', { lang: data.language, slug: page.slug })}
					>
						<span class="icon" aria-hidden="true"><i class={page.icon}></i></span>
						<span class="card-title">{page.title}</span>
						<span class="card-text">{page.description}</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>

	<section aria-labelledby="browse">
		<h2 id="browse">{text.browse}</h2>
		<div class="topics">
			{#each data.navigation as group (group.section)}
				<section class="topic" aria-labelledby="topic-{group.section}">
					<h3 id="topic-{group.section}">{text.sections[group.section]}</h3>
					<p>{text.sectionText[group.section]}</p>
					<ul>
						{#each group.pages as page (page.slug)}
							<li>
								<a href={resolve('/[lang=lang]/[slug]', { lang: data.language, slug: page.slug })}
									><i class={page.icon} aria-hidden="true"></i>{page.title}</a
								>
							</li>
						{/each}
					</ul>
				</section>
			{/each}
		</div>
	</section>
</main>

<style>
	main {
		display: grid;
		gap: var(--space-6);
		max-width: calc(var(--article-max-width) + var(--toc-width) + var(--space-6));
		margin: 0 auto;
		padding: var(--space-6) var(--page-gutter) var(--space-7);
	}

	.intro {
		padding-bottom: var(--space-5);
		border-bottom: 1px solid var(--color-border);
	}

	h1 {
		margin: 0 0 var(--space-2);
		font: var(--font-display);
	}

	.intro p {
		max-width: 640px;
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-body-lg);
	}

	h2 {
		margin: 0 0 var(--space-3);
		font: var(--font-heading-md);
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.cards {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
		gap: var(--space-3);
	}

	.card {
		display: grid;
		align-content: start;
		gap: var(--space-1);
		height: 100%;
		padding: var(--space-4);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
		color: var(--color-text);
		text-decoration: none;
		transition:
			background-color var(--speed-fast),
			border-color var(--speed-fast);
	}

	.card:hover {
		border-color: var(--color-border-strong);
		background: var(--row-hover);
		text-decoration: none;
	}

	.icon {
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		margin-bottom: var(--space-2);
		border-radius: var(--radius-md);
		background: var(--color-brand-subtle);
		color: var(--color-icon-brand);
		font-size: var(--icon-lg);
	}

	.card-title {
		font: var(--font-heading-sm);
	}

	.card-text {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.topics {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3);
	}

	.topic {
		padding: var(--space-4);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-lg);
	}

	h3 {
		margin: 0 0 var(--space-1);
		font: var(--font-heading-sm);
	}

	.topic p {
		margin: 0 0 var(--space-3);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.topic ul {
		display: grid;
		gap: var(--nudge-2);
	}

	.topic a {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin-inline: calc(-1 * var(--space-2));
		padding: var(--space-1) var(--space-2);
		border-radius: var(--radius-md);
		color: var(--color-text);
		text-decoration: none;
	}

	.topic a:hover {
		background: var(--row-hover);
		text-decoration: none;
	}

	@media (max-width: 40rem) {
		.topics {
			grid-template-columns: minmax(0, 1fr);
		}
	}

	.topic i {
		color: var(--color-icon);
		font-size: var(--icon-md);
	}
</style>
