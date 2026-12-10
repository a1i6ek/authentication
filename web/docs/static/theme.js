// Applies the reader's theme before the page is drawn, so it never flashes the other one.
// A file of its own, not inline: the policy allows no inline script.
try {
	const theme = localStorage.getItem('theme');
	if (theme === 'light' || theme === 'dark') document.documentElement.dataset.theme = theme;
} catch {
	// Storage refused: the system's theme it is.
}
