<script lang="ts">
	import { AccountHeader, AccountNav } from '#lib/components/account/index.js';
	import { SecuredBy } from '#lib/components/layout/index.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<!-- Mobile first: the header, the page, and the sections as a tab bar along
     the bottom, within the thumb's reach. From 56rem the sections are a
     column beside the page, and the page keeps a reading width. -->
<div class="frame">
	<AccountHeader user={data.user} languages={data.languages} language={data.language} />

	<div class="page">
		<AccountNav />

		<main>
			{@render children()}
		</main>
	</div>

	<footer>
		<SecuredBy />
	</footer>
</div>

<style>
	.frame {
		display: grid;
		grid-template-rows: auto 1fr auto;
		min-height: 100dvh;
		padding-bottom: calc(var(--tab-bar-height) + env(safe-area-inset-bottom));
	}

	.page {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-content: start;
		width: 100%;
		max-width: var(--account-width);
		margin: 0 auto;
		padding: var(--space-4) max(var(--space-4), env(safe-area-inset-left)) var(--space-6)
			max(var(--space-4), env(safe-area-inset-right));
	}

	main {
		min-width: 0;
	}

	footer {
		display: flex;
		justify-content: center;
		padding: var(--space-4) 0 var(--space-5);
	}

	@media (min-width: 40rem) {
		.page {
			padding: var(--space-5) var(--space-5) var(--space-7);
		}
	}

	@media (min-width: 56rem) {
		.frame {
			padding-bottom: 0;
		}

		.page {
			grid-template-columns: 13rem minmax(0, var(--content-width));
			justify-content: center;
			align-items: start;
			gap: var(--space-7);
			padding-top: var(--space-6);
		}
	}
</style>
