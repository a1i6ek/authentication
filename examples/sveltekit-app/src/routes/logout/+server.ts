import { redirect } from "@sveltejs/kit";
import * as client from "openid-client";
import { BASE_URL, config } from "#lib/server/oidc.js";
import { clearCookie, end } from "#lib/server/sessions.js";

/** POST only. SvelteKit refuses a form post from another origin, so a link or a form on another
    site cannot sign anybody out. Ends the refresh token at the provider (ending the session here
    does not), then the session here, then the provider's, which sends the person back home. */
export async function POST({ cookies, locals }) {
  const session = locals.session;
  clearCookie(cookies, "session");
  if (!session) redirect(303, "/");

  if (session.refreshToken) {
    try {
      await client.tokenRevocation(config, session.refreshToken, {
        token_type_hint: "refresh_token",
      });
    } catch (err) {
      console.error(
        "revoking the refresh token:",
        err instanceof Error ? err.message : err,
      );
    }
  }
  await end(locals.sessionId);
  redirect(
    303,
    client.buildEndSessionUrl(config, {
      id_token_hint: session.idToken,
      post_logout_redirect_uri: `${BASE_URL}/`,
    }).href,
    { external: true },
  );
}
