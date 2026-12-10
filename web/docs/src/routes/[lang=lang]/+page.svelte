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
	<section class="hero">
		<div class="inner">
			<h1>{text.heroTitle}</h1>
			<p>{text.heroText}</p>
		</div>
	</section>

	<div class="inner body">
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
										>{page.title}</a
									>
								</li>
							{/each}
						</ul>
					</section>
				{/each}
			</div>
		</section>
	</div>
</main>

<style>
	.inner {
		max-width: var(--content-max-width);
		margin: 0 auto;
		padding: 0 var(--page-gutter);
	}

	.hero {
		padding: var(--space-8) 0 var(--space-7);
		border-bottom: var(--nudge-1) solid var(--color-border);
		background: var(--color-surface-alt);
	}

	h1 {
		margin: 0 0 var(--space-3);
		font: var(--font-display);
	}

	.hero p {
		max-width: 640px;
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-body-lg);
	}

	.body {
		padding-top: var(--space-6);
		padding-bottom: var(--space-8);
	}

	h2 {
		margin: 0 0 var(--space-4);
		font: var(--font-heading-lg);
	}

	section + section {
		margin-top: var(--space-7);
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.cards {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
		gap: var(--space-4);
	}

	.card {
		display: grid;
		align-content: start;
		gap: var(--space-2);
		height: 100%;
		padding: var(--space-5);
		border: var(--nudge-1) solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
		color: var(--color-text);
		text-decoration: none;
		transition:
			box-shadow var(--speed) var(--ease-out),
			border-color var(--speed) var(--ease-out);
	}

	.card:hover {
		border-color: transparent;
		box-shadow: var(--shadow-overlay);
	}

	.icon {
		display: grid;
		place-items: center;
		width: var(--field-height);
		height: var(--field-height);
		margin-bottom: var(--space-2);
		border-radius: var(--radius-md);
		background: var(--color-selected);
		color: var(--color-icon-brand);
		font-size: var(--icon-xl);
	}

	.card-title {
		color: var(--color-link);
		font: var(--font-heading-md);
	}

	.card-text {
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.topics {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
		gap: var(--space-6) var(--space-5);
	}

	.topic + .topic {
		margin-top: 0;
	}

	h3 {
		margin: 0 0 var(--space-1);
		font: var(--font-heading-md);
	}

	.topic p {
		margin: 0 0 var(--space-3);
		color: var(--color-text-hint);
	}

	.topic li + li {
		margin-top: var(--space-2);
	}

	.topic a {
		font: var(--font-body-lg);
	}
</style>
