import { redirect } from "@sveltejs/kit";
import * as client from "openid-client";
import {
  API_AUDIENCE,
  API_SCOPE,
  REDIRECT_URI,
  config,
} from "#lib/server/oidc.js";
import { TRANSACTION_SECONDS, begin, setCookie } from "#lib/server/sessions.js";

export async function GET({ cookies }) {
  const tx = {
    state: client.randomState(),
    nonce: client.randomNonce(),
    verifier: client.randomPKCECodeVerifier(),
    redirectUri: REDIRECT_URI,
    created: Date.now(),
  };
  setCookie(cookies, "tx", await begin(tx), TRANSACTION_SECONDS);

  redirect(
    302,
    client.buildAuthorizationUrl(config, {
      redirect_uri: tx.redirectUri,
      // offline_access asks for a refresh token, so a session outlives its first access token.
      scope: `openid profile email offline_access ${API_SCOPE}`,
      code_challenge: await client.calculatePKCECodeChallenge(tx.verifier),
      code_challenge_method: "S256",
      state: tx.state,
      nonce: tx.nonce,
      resource: API_AUDIENCE,
    }).href,
    { external: true },
  );
}
