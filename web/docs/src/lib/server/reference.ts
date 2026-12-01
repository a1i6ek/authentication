import { error } from '@sveltejs/kit';
import { renderApiReferenceToString } from '@scalar/server-side-rendering';
import { API_URL, CONSOLE_URL, ID_URL } from '$app/env/private';
import type { ApiDocument } from '#lib/documents.js';

type Configuration = Parameters<typeof renderApiReferenceToString>[0];
type Description = { paths?: Record<string, Record<string, unknown>> };

/** Where callers reach each API. The descriptions say `/`, which here would be this app. */
const SERVERS: Record<ApiDocument['slug'], string> = { account: ID_URL, admin: CONSOLE_URL };

/** The languages requests are shown in. */
const CLIENTS = ['shell/curl', 'js/fetch', 'python/requests', 'go/native'] as const;

/** The order a path's methods are read in; the API sends them by name. */
const METHODS = ['get', 'post', 'put', 'patch', 'delete'];

/** Each description's page as last rendered, and the JSON it was rendered from. */
const pages = new Map<string, { source: string; page: Promise<string> }>();

/**
 * A description's page. The description is asked for every time, so the page is never older than
 * the API, and rendered again only when it has changed.
 */
export async function reference({ slug, path }: ApiDocument): Promise<string> {
	const source = await download(path);

	const last = pages.get(slug);
	if (last?.source === source) return last.page;

	const page = render(source, SERVERS[slug]);
	pages.set(slug, { source, page });
	// One that failed is tried again next time.
	page.catch(() => pages.get(slug)?.page === page && pages.delete(slug));
	return page;
}

async function download(path: string): Promise<string> {
	const answer = await fetch(new URL(path, API_URL), {
		redirect: 'error',
		signal: AbortSignal.timeout(10_000)
	}).catch(() => null);

	if (!answer?.ok) error(503, 'The API did not send its description.');
	return answer.text();
}

async function render(source: string, server: string): Promise<string> {
	const configuration = configure(JSON.parse(source), server);
	const html = await renderApiReferenceToString(configuration);

	// One string, because Svelte writes comments around what {@html} adds, and
	// inside #reference Scalar would not recognise them as its own. The
	// configuration is data, which a browser never runs.
	return `<div id="reference">${html}</div><script type="application/json" id="configuration">${inScript(configuration)}</script>`;
}

/**
 * What Scalar is told, here and in the browser (static/start.js), which must agree for it to
 * take over the page as it was rendered.
 */
export function configure(description: Description, server: string): Configuration {
	return {
		content: { ...description, paths: inOrder(description.paths) },
		servers: [{ url: server }],

		// The look is themes.css, and the page only what a reader needs.
		theme: 'none',
		hideModels: true,
		documentDownloadType: 'json',
		httpClients: [...CLIENTS],
		featuredClients: [...CLIENTS],

		// Nothing that sends a request or leaves this site: Scalar's agent is on
		// by default on localhost, and uploads the description. The policy's
		// connect-src (vite.config.ts) holds it to that.
		agent: { disabled: true },
		telemetry: false,
		showDeveloperTools: 'never',
		hideClientButton: true,
		hideTestRequestButton: true
	};
}

function inOrder(paths: Description['paths'] = {}) {
	return Object.fromEntries(
		Object.entries(paths).map(([path, operations]) => [
			path,
			Object.fromEntries(
				Object.entries(operations).sort(([a], [b]) => METHODS.indexOf(a) - METHODS.indexOf(b))
			)
		])
	);
}

/** A value as JSON that cannot end the <script> it is written into. */
export function inScript(value: unknown): string {
	return JSON.stringify(value).replaceAll('<', '\\u003c');
}
