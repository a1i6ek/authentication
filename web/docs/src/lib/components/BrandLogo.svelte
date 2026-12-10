<script module lang="ts">
	/** The company's logo (src/lib/assets/app-logo.svg), as one outline: 295 by 84. The app mark
	    (favicon.svg) is the browser's icon only, never drawn in a page. */
	const WORDMARK =
		'M30.7 10.3C38.9667 10.3 43.1 14.7 43.1 23.5V76H29.1V54.3H19V76H5V23.5C5 14.7 9.13333 10.3 17.4 10.3H30.7ZM19 43.5H29.1V21.8C29.1 21.2667 28.9 20.8 28.5 20.4C28.1667 20 27.7333 19.8 27.2 19.8H20.9C20.3667 19.8 19.9 20 19.5 20.4C19.1667 20.8 19 21.2667 19 21.8V43.5ZM79.6352 11.3H93.1352L79.7352 76H63.6352L50.2352 11.3H63.8352L71.7352 58.5L79.6352 11.3ZM96.3195 23.2V11.3H131.32V23.2H120.82V76H106.82V23.2H96.3195ZM175.815 23.5V63.8C175.815 72.6 171.682 77 163.415 77H150.115C141.848 77 137.715 72.6 137.715 63.8V23.5C137.715 14.7 141.848 10.3 150.115 10.3H163.415C171.682 10.3 175.815 14.7 175.815 23.5ZM161.815 65.4V21.8C161.815 21.2667 161.615 20.8 161.215 20.4C160.882 20 160.448 19.8 159.915 19.8H153.615C153.082 19.8 152.615 20 152.215 20.4C151.882 20.8 151.715 21.2667 151.715 21.8V65.4C151.715 65.9333 151.882 66.4 152.215 66.8C152.615 67.2 153.082 67.4 153.615 67.4H159.915C160.448 67.4 160.882 67.2 161.215 66.8C161.615 66.4 161.815 65.9333 161.815 65.4ZM182.452 23.2V11.3H217.452V23.2H206.952V76H192.952V23.2H182.452ZM237.848 64.4H253.348V76H223.848V11.3H253.348V22.7H237.848V37.9H252.348V48.9H237.848V64.4ZM257.745 23.2V11.3H292.745V23.2H282.245V76H268.245V23.2H257.745Z';
</script>

<script lang="ts">
	type Props = {
		/** Height in pixels; the width follows. */
		height?: number;
		/** What a screen reader hears. Without it the logo is decoration, as beside a name. */
		label?: string;
	};

	let { height = 24, label }: Props = $props();

	const width = $derived(Math.round((height * 295) / 84));
</script>

<!-- In the text colour, so it follows the light and the dark theme. -->
<svg
	class="logo"
	{width}
	{height}
	viewBox="0 0 295 84"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
	focusable="false"
	xmlns="http://www.w3.org/2000/svg"
>
	<path d={WORDMARK} />
</svg>

<style>
	.logo {
		display: block;
		flex: none;
		color: var(--color-text);
		fill: currentcolor;
	}
</style>
