// Scalar takes over the reference the server rendered, told what the server
// was (src/lib/server/reference.ts). Deferred, so it runs after Scalar's script.
/* global Scalar */
Scalar.createApiReference(
	'#reference',
	JSON.parse(document.getElementById('configuration').textContent)
);
