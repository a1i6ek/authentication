import {
  API_AUDIENCE as audience,
  API_SCOPE as scope,
  BASE_URL as base,
  CLIENT_ID as clientId,
  CLIENT_SECRET,
  ISSUER as issuer,
} from "$app/env/private";
import * as client from "openid-client";

export const ISSUER = issuer.replace(/\/+$/, "");
export const CLIENT_ID = clientId;
export const BASE_URL = base.replace(/\/+$/, "");
export const REDIRECT_URI = `${BASE_URL}/callback`;
export const API_AUDIENCE = audience;
export const API_SCOPE = scope;
export const SECURE = BASE_URL.startsWith("https://");
const host = new URL(BASE_URL).hostname;
/** Served from this machine only, where plain http and a store in this process will do. */
export const DEVELOPMENT =
  host === "localhost" || host === "127.0.0.1" || host === "[::1]";
if (!SECURE && !DEVELOPMENT)
  throw new Error("BASE_URL must be https anywhere but this machine");

/** The provider's configuration, found once from its discovery document. */
export const config = await client.discovery(
  new URL(ISSUER),
  CLIENT_ID,
  undefined,
  client.ClientSecretBasic(CLIENT_SECRET),
  // Plain http only on a development machine; https everywhere else.
  ISSUER.startsWith("http://")
    ? { execute: [client.allowInsecureRequests] }
    : undefined,
);
