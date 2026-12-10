import { defineConfig } from 'vitest/config';
import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
	// id 5173, admin 5174, docs 5175.
	server: {
		port: 5175,
		strictPort: true
	},

	plugins: [
		sveltekit({
			// TypeScript in <script lang="ts">, stripped as Svelte compiles.
			preprocess: vitePreprocess(),

			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// Every page is prerendered (src/routes/+layout.ts): `node build` serves the files, and
			// build/prerendered can be served by any static server as it is.
			adapter: adapter(),

			// Where browsers reach the docs, given when they are built (ORIGIN).
			paths: { origin: process.env.ORIGIN || undefined },

			// The docs hold no one's session, but are held to the apps' policy all the same: no
			// script but their own, no plugin, no <base>, no form posting elsewhere, no frame.
			// Highlighted code colours its tokens with style attributes, so styles stay
			// inline-able.
			csp: {
				mode: 'auto',
				directives: {
					'default-src': ['self'],
					'script-src': ['self'],
					'style-src': ['self', 'unsafe-inline'],
					'img-src': ['self', 'data:'],
					'font-src': ['self'],
					'connect-src': ['self'],
					'object-src': ['none'],
					'base-uri': ['none'],
					'form-action': ['self'],
					'frame-ancestors': ['none']
				}
			}
		})
	],
	// Components mounted in a test need Svelte's browser build; the accessibility specs mount
	// them in jsdom.
	resolve: process.env.VITEST ? { conditions: ['browser'] } : undefined,
	test: {
		expect: { requireAssertions: true },
		environment: 'node',
		include: ['src/**/*.{test,spec}.{js,ts}']
	}
});
