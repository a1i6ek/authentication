// The theme the reader last chose in Scalar, which keeps it as `colorMode`, or
// else the system's. A file rather than an inline script, for the policy.
(() => {
	let saved = null;
	try {
		saved = localStorage.getItem('colorMode');
	} catch {
		// No storage: the system's.
	}
	const dark =
		saved === 'dark' || (saved !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches);
	document.body.classList.toggle('dark-mode', dark);
	document.body.classList.toggle('light-mode', !dark);
})();
