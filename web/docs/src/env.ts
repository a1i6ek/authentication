import { defineEnvVars } from '@sveltejs/kit/env';

// API_URL is where the API really listens, which the browser never sees: this
// server reads the descriptions from it. ID_URL and CONSOLE_URL are where
// callers reach each API, through its app: the examples call those.
// Development runs them all on this machine.
export const variables = defineEnvVars({
	API_URL: { schema: (input) => input || 'http://localhost:8080' },
	ID_URL: { schema: (input) => input || 'http://localhost:5173' },
	CONSOLE_URL: { schema: (input) => input || 'http://localhost:5174' }
});
