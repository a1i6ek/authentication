import { createReadStream } from 'node:fs';
import type { Plugin } from 'vite';
import { defineConfig } from 'vitest/config';
import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

const SCALAR = '/node_modules/@scalar/api-reference/dist/browser/standalone.js';

/**
 * Sends Scalar's script as it is. The development server would rewrite it as a module, which a
 * plain <script> cannot run; a build only copies it.
 */
const plainScalar: Plugin = {
	name: 'plain-scalar',
	configureServer({ middlewares }) {
		middlewares.use(SCALAR, (_request, response) => {
			response.setHeader('Content-Type', 'text/javascript');
			createReadStream(import.meta.dirname + SCALAR).pipe(response);
		});
	}
};

export default defineConfig({
	// id 5173, console 5174, docs 5175. This server reads the descriptions from
	// the API itself (src/lib/server/reference.ts) and passes nothing on to it.
	server: {
		port: 5175,
		strictPort: true
	},

	plugins: [
		plainScalar,
		sveltekit({
			// TypeScript in <script lang="ts">, stripped as Svelte compiles.
			preprocess: vitePreprocess(),

			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// A Node server (`node build`) that renders each page before sending
			// it, Scalar's reference and all.
			adapter: adapter(),

			// Where browsers reach the app, given when it is built (ORIGIN), as
			// for the other apps.
			paths: { origin: process.env.ORIGIN || undefined },

			// Every script is a file of the app's own, Scalar's included, so one
			// written into the page does not run. Scalar styles its elements
			// inline. connect-src keeps it from its maker's servers (its agent,
			// proxy and registry), whatever a later version turns on.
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
	// Components mounted in a test need Svelte's browser build; the
	// accessibility specs mount them in jsdom.
	resolve: process.env.VITEST ? { conditions: ['browser'] } : undefined,
	test: {
		expect: { requireAssertions: true },
		environment: 'node',
		include: ['src/**/*.{test,spec}.{js,ts}']
	}
});
