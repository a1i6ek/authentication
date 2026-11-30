import { defineConfig } from 'vite';
import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
	server: { port: 4200, strictPort: true },
	plugins: [sveltekit({ preprocess: vitePreprocess(), adapter: adapter() })]
});
