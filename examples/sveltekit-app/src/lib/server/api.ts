import {
  createRemoteJWKSet,
  jwtVerify,
  type JWTPayload,
} from "jose";
import { API_AUDIENCE, API_SCOPE, ISSUER } from "./oidc.js";

// The provider's keys, refetched only for a kid not seen yet, at most every 30 s.
const keys = createRemoteJWKSet(new URL(`${ISSUER}/.well-known/jwks.json`), {
  cooldownDuration: 30_000,
});

export type Claims = JWTPayload & {
  scope?: string;
  client_id?: string;
  cnf?: { jkt?: string };
};

/** An answer for a request the API refuses: 401 for no valid token, 403 for one without the scope. */
export class Refusal {
  constructor(
    readonly status: 401 | 403,
    readonly code: string,
    readonly description: string,
  ) {}

  response(): Response {
    return Response.json(
      { error: this.code, error_description: this.description },
      {
        status: this.status,
        headers: {
          "www-authenticate": `Bearer error="${this.code}", error_description="${this.description}"`,
          "cache-control": "no-store",
        },
      },
    );
  }
}

const invalid = (why: string) => new Refusal(401, "invalid_token", why);

/** The claims of the request's access token for this API, or a Refusal. Trusts nothing but a
    token it verified itself: an RFC 9068 token (typ at+jwt, so an ID token is refused) from the
    issuer, for this API, current, naming someone, carrying the scope. The provider issues bearer
    tokens only (ADR 0014): a token bound to a key (a cnf claim) is refused, never silently read
    as a bearer one — the binding would mean nothing. */
export async function authenticate(
  request: Request,
  scope = API_SCOPE,
): Promise<Claims | Refusal> {
  const [scheme, token, extra] = (
    request.headers.get("authorization") ?? ""
  ).split(" ");
  if (
    !token ||
    extra !== undefined ||
    scheme?.toLowerCase() !== "bearer"
  )
    return invalid("an access token is required");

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
    return invalid("the access token is not valid");
  }

  if (claims.cnf?.jkt)
    return invalid(
      "this access token is bound to a key and cannot be used as a bearer token",
    );

  if (
    !String(claims.scope ?? "")
      .split(" ")
      .includes(scope)
  )
    return new Refusal(403, "insufficient_scope", `the access token lacks ${scope}`);
  return claims;
}
