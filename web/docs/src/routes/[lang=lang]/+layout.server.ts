import { navigation } from '#lib/server/content.js';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = ({ params }) => ({
	language: params.lang,
	navigation: navigation(params.lang)
});
