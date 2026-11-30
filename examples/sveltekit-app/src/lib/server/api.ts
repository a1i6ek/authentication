import { createHash } from "node:crypto";
import {
  EmbeddedJWK,
  calculateJwkThumbprint,
  createRemoteJWKSet,
  jwtVerify,
  type JWTPayload,
} from "jose";
import { API_AUDIENCE, API_SCOPE, BASE_URL, ISSUER } from "./oidc.js";
import { store } from "./store.js";

// The provider's keys, refetched only for a kid not seen yet, at most every 30 s.
const keys = createRemoteJWKSet(new URL(`${ISSUER}/.well-known/jwks.json`), {
  cooldownDuration: 30_000,
});

const PROOF_ALGORITHMS = ["ES256", "RS256", "PS256"];
/** How far a proof's iat may be from now; its jti is remembered twice as long. */
const PROOF_WINDOW = 60;

export type Claims = JWTPayload & {
  scope?: string;
  client_id?: string;
  cnf?: { jkt?: string };
};

/** An answer for a request the API refuses: 401 for no valid token, 403 for one without the scope. */
export class Refusal {
  constructor(
    readonly status: 401 | 403,
    readonly scheme: "Bearer" | "DPoP",
    readonly code: string,
    readonly description: string,
  ) {}

  response(): Response {
    const algs =
      this.scheme === "DPoP" ? ` algs="${PROOF_ALGORITHMS.join(" ")}",` : "";
    return Response.json(
      { error: this.code, error_description: this.description },
      {
        status: this.status,
        headers: {
          "www-authenticate": `${this.scheme}${algs} error="${this.code}", error_description="${this.description}"`,
          "cache-control": "no-store",
        },
      },
    );
  }
}

const invalid = (scheme: "Bearer" | "DPoP", why: string) =>
  new Refusal(401, scheme, "invalid_token", why);
const badProof = (why: string) =>
  new Refusal(401, "DPoP", "invalid_dpop_proof", why);

/** The claims of the request's access token for this API, or a Refusal. Trusts nothing but a
    token it verified itself: an RFC 9068 token (typ at+jwt, so an ID token is refused) from the
    issuer, for this API, current, naming someone, carrying the scope; and, if it is bound to a
    key, sent as DPoP with a fresh proof made with that key (RFC 9449). */
export async function authenticate(
  request: Request,
  scope = API_SCOPE,
): Promise<Claims | Refusal> {
  const [scheme, token, extra] = (
    request.headers.get("authorization") ?? ""
  ).split(" ");
  const dpop = scheme?.toLowerCase() === "dpop";
  if (
    !token ||
    extra !== undefined ||
    !(dpop || scheme?.toLowerCase() === "bearer")
  )
    return invalid("Bearer", "an access token is required");
  const challenge = dpop ? "DPoP" : "Bearer";

  let claims: Claims;
  try {
    ({ payload: claims } = await jwtVerify<Claims>(token, keys, {
      issuer: ISSUER,
      audience: API_AUDIENCE,
      typ: "at+jwt",
      algorithms: ["RS256"],
      requiredClaims: ["sub", "exp"],
      clockTolerance: 30,
    }));
  } catch {
    return invalid(challenge, "the access token is not valid");
  }

  const jkt = claims.cnf?.jkt;
  if (jkt && !dpop)
    return invalid(
      "DPoP",
      "this access token is bound to a key: send it as DPoP, with a proof",
    );
  if (!jkt && dpop)
    return invalid(
      "DPoP",
      "this access token is not bound to a key: send it as Bearer",
    );
  if (jkt) {
    const refused = await checkProof(request, token, jkt);
    if (refused) return refused;
  }

  if (
    !String(claims.scope ?? "")
      .split(" ")
      .includes(scope)
  )
    return new Refusal(
      403,
      challenge,
      "insufficient_scope",
      `the access token lacks ${scope}`,
    );
  return claims;
}

async function checkProof(
  request: Request,
  token: string,
  jkt: string,
): Promise<Refusal | null> {
  const proofs = request.headers.get("dpop");
  if (!proofs || proofs.includes(","))
    return badProof("send exactly one DPoP proof");

  let proof: JWTPayload & { htm?: string; htu?: string; ath?: string };
  let key;
  try {
    // The key is the one the proof carries; EmbeddedJWK refuses one with private parts.
    const verified = await jwtVerify(proofs, EmbeddedJWK, {
      typ: "dpop+jwt",
      algorithms: PROOF_ALGORITHMS,
    });
    proof = verified.payload;
    key = verified.protectedHeader.jwk!;
  } catch {
    return badProof(
      "the DPoP proof is not a valid dpop+jwt signed with the key it carries",
    );
  }
  if ("d" in key)
    return badProof("the DPoP proof carries private key material");
  if ((await calculateJwkThumbprint(key, "sha256")) !== jkt)
    return badProof(
      "the DPoP proof is from another key than the token is bound to",
    );
  if (proof.ath !== createHash("sha256").update(token).digest("base64url"))
    return badProof("the DPoP proof is for another access token");
  if (proof.htm !== request.method)
    return badProof("the DPoP proof is for another method");

  // The address clients reach this API at, from configuration, never from a Host header a
  // proxy or client could set; without query or fragment.
  const expected = new URL(new URL(request.url).pathname, BASE_URL);
  let claimed: URL;
  try {
    claimed = new URL(proof.htu ?? "");
  } catch {
    return badProof("the DPoP proof is for another address");
  }
  if (
    claimed.origin !== expected.origin ||
    claimed.pathname !== expected.pathname
  )
    return badProof("the DPoP proof is for another address");

  if (
    typeof proof.iat !== "number" ||
    Math.abs(Date.now() / 1000 - proof.iat) > PROOF_WINDOW
  )
    return badProof("the DPoP proof is too old, or from the future");
  if (!proof.jti || proof.jti.length > 256)
    return badProof("the DPoP proof needs a jti");
  // Each proof once, across every instance: the first to record it wins.
  if (
    !(await store.add(`sk-app:dpop:${jkt}:${proof.jti}`, "1", 2 * PROOF_WINDOW))
  )
    return badProof("the DPoP proof has been used before");
  return null;
}
