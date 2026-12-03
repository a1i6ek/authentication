import { applyAction, type SubmitFunction } from '$app/forms';

import { ApiError } from '#lib/api/index.js';
import type { ActionProblem } from '#lib/server/actions.js';

type Options<T> = {
	/** What the action is given: the page's state, sent as the form's `input` field. */
	input: () => unknown;
	/** False keeps the form from being sent at all. */
	when?: () => boolean;
	pending?: (busy: boolean) => void;
	done: (data: T) => unknown;
	failed?: (error: ApiError) => unknown;
};

/**
 * The `use:enhance` callback every panel form uses. A form's fields are its state rather than its
 * inputs (selects, switches and lists are not form controls), so the state goes as one JSON field;
 * the action answers with what the API answered, and the page applies it itself, as it applied a
 * client call's answer, rather than reloading everything.
 */
export function submit<T>(options: Options<T>): SubmitFunction {
	return ({ formElement, formData, cancel }) => {
		if (options.when && !options.when()) {
			cancel();
			return;
		}

		formData.set('input', JSON.stringify(options.input()));
		options.pending?.(true);
		const release = holdFields(formElement);

		return async ({ result }) => {
			release();
			options.pending?.(false);

			switch (result.type) {
				case 'success':
					await options.done(result.data as T);
					break;
				case 'redirect':
					await applyAction(result);
					break;
				case 'failure': {
					const { error } = result.data as ActionProblem;
					await options.failed?.(
						new ApiError(error.status, error.message, error.code, error.params)
					);
					break;
				}
				case 'error':
					await options.failed?.(
						new ApiError(result.status ?? 500, 'Something went wrong', 'unknown')
					);
			}
		};
	};
}

/**
 * While a form is on its way, its fields take no more changes: what was sent is what the page will
 * show when the answer comes. The form says it is busy (styled in components.css) and its text
 * fields turn read-only, which keeps focus where it was, unlike disabling them; only those this
 * made read-only are given back.
 */
function holdFields(form: HTMLFormElement): () => void {
	const fields = [
		...form.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>('input, textarea')
	].filter((field) => !field.readOnly);

	form.setAttribute('aria-busy', 'true');
	for (const field of fields) {
		field.readOnly = true;
		field.dataset.held = '';
	}

	return () => {
		form.removeAttribute('aria-busy');
		for (const field of fields) {
			field.readOnly = false;
			delete field.dataset.held;
		}
	};
}
