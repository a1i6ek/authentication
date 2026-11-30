import { error, redirect } from "@sveltejs/kit";
import * as client from "openid-client";
import { config } from "#lib/server/oidc.js";
import {
  clearCookie,
  consume,
  cookieName,
  create,
  end,
  setCookie,
} from "#lib/server/sessions.js";

export async function GET({ url, cookies }) {
  // The sign-in is taken once, before the code is spent.
  const tx = await consume(cookies.get(cookieName("tx")));
  clearCookie(cookies, "tx");
  if (!tx)
    error(
      400,
      "This sign-in was not started here, or has expired. Sign in again.",
    );

  let tokens;
  try {
    // Checks state, then exchanges the code with the verifier and the client secret, and
    // verifies the ID token: signature, issuer, audience, azp, expiry, nonce.
    tokens = await client.authorizationCodeGrant(config, url, {
      pkceCodeVerifier: tx.verifier,
      expectedState: tx.state,
      expectedNonce: tx.nonce,
      idTokenExpected: true,
    });
  } catch (err) {
    console.error(
      "completing the sign-in:",
      err instanceof Error ? err.message : err,
    );
    error(400, "The sign-in could not be completed. Sign in again.");
  }
  const claims = tokens.claims()!;

  // A new session for the signed-in person; whatever came before ends.
  await end(cookies.get(cookieName("session")));
  const id = await create({
    sub: claims.sub,
    email: String(claims.email ?? claims.sub),
    accessToken: tokens.access_token,
    refreshToken: tokens.refresh_token,
    idToken: tokens.id_token!,
    expires: Date.now() + (tokens.expiresIn() ?? 300) * 1000,
  });
  setCookie(cookies, "session", id);
  redirect(303, "/");
}
