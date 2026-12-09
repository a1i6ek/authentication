import { queryOptions } from '@tanstack/svelte-query';

import { phoneApi, type PhoneResponse } from '#lib/api/index.js';
import { keys } from './keys';

export function phoneOptions(initial: PhoneResponse) {
	return queryOptions({
		queryKey: keys.phone.settings,
		queryFn: () => phoneApi.get(),
		initialData: initial
	});
}
