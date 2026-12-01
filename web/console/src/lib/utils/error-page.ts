export type ErrorPage = {
	title: string;
	description: string;
	/** Whether loading the page again may work. */
	retry: boolean;
};

/** What SvelteKit says when no load gave a sentence of its own. */
const UNSAID = ['', 'Not Found', 'Internal Error'];

/** What an error page says: the API's or the load's own sentence where there is one. */
export function describeError(status: number, message = ''): ErrorPage {
	const page = byStatus(status);

	return UNSAID.includes(message) ? page : { ...page, description: message };
}

function byStatus(status: number): ErrorPage {
	if (status === 404)
		return {
			title: 'Page not found',
			description:
				'Check the address for a typing mistake. The page may also have been moved or deleted.',
			retry: false
		};

	if (status === 403)
		return {
			title: 'You don’t have access to this page',
			description: 'Your roles do not allow you to see this page.',
			retry: false
		};

	if (status >= 500)
		return {
			title: 'Something went wrong',
			description: 'The page could not be loaded. Try again in a moment.',
			retry: true
		};

	return {
		title: 'This page can’t be shown',
		description: 'The request could not be completed.',
		retry: false
	};
}
