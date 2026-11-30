import { BASE_URL } from "#lib/server/oidc.js";

/** Who is signed in, and the API called with their access token, as any service of theirs would.
    Only what the page shows is returned: never a token. */
export async function load({ locals, fetch }) {
  if (!locals.session) return { email: null };
  const answer = await fetch(`${BASE_URL}/api/orders`, {
    headers: { authorization: `Bearer ${locals.session.accessToken}` },
  });
  return {
    email: locals.session.email,
    status: answer.status,
    body: await answer.text(),
  };
}
