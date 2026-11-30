<script lang="ts">
	let { data } = $props();
</script>

<svelte:head><title>SvelteKit app</title></svelte:head>

<main>
	<h1>SvelteKit app</h1>
	{#if data.email}
		<p>Signed in as <strong>{data.email}</strong>.</p>
		<form method="POST" action="/logout"><button>Sign out</button></form>
		<h2>GET /api/orders with your access token</h2>
		<p>Status {data.status}</p>
		<pre>{data.body}</pre>
	{:else}
		<p><a href="/login" data-sveltekit-reload>Sign in</a></p>
	{/if}
</main>

<style>
	main {
		max-width: 40rem;
		margin: 3rem auto;
		padding: 0 1rem;
		font-family: system-ui, sans-serif;
	}

	pre {
		overflow: auto;
		padding: 1rem;
		background: #f4f4f5;
	}
</style>
