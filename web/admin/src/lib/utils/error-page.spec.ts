import { describe, expect, it } from 'vitest';
import { describeError } from './error-page';

describe('describeError', () => {
	const titles: { status: number; title: string; retry: boolean }[] = [
		{ status: 404, title: 'Page not found', retry: false },
		{ status: 403, title: 'You don’t have access to this page', retry: false },
		{ status: 500, title: 'Something went wrong', retry: true },
		{ status: 503, title: 'Something went wrong', retry: true },
		{ status: 405, title: 'This page can’t be shown', retry: false }
	];

	for (const { status, title, retry } of titles) {
		it(`says what a ${status} is, and whether to try again`, () =>
			expect(describeError(status)).toMatchObject({ title, retry }));
	}

	it("shows the API's own sentence", () =>
		expect(describeError(404, 'There is no such user.').description).toBe(
			'There is no such user.'
		));

	for (const message of ['Not Found', 'Internal Error', '']) {
		it(`never shows SvelteKit's own "${message}"`, () =>
			expect(describeError(404, message)).toEqual(describeError(404)));
	}
});
