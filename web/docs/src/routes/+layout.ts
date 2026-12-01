// Pages are drawn on the server and run no Svelte in the browser, where the
// only script is Scalar's. It also keeps the reference from being sent twice,
// as the page and again as its data.
export const csr = false;
