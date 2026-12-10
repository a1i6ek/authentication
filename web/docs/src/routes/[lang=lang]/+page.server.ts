import { LANGUAGES } from '#lib/i18n.js';
import type { EntryGenerator } from './$types';

// Each language's home page, which the build starts from.
export const entries: EntryGenerator = () => LANGUAGES.map((lang) => ({ lang }));
