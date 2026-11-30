import {
  createCipheriv,
  createDecipheriv,
  randomBytes,
  timingSafeEqual,
} from "node:crypto";
import type { Cookies } from "@sveltejs/kit";
import * as client from "openid-client";
import { SESSION_KEY } from "$app/env/private";
import { DEVELOPMENT, SECURE, config } from "./oidc.js";
import { store } from "./store.js";

/** One sign-in in progress, kept on the server behind an opaque cookie: the state, nonce and PKCE
    verifier never reach the browser, and two sign-ins at once never share one. */
export type Transaction = {
  state: string;
  nonce: string;
  verifier: string;
  redirectUri: string;
  created: number;
};

/** One signed-in person. The tokens stay on the server; the browser holds only an opaque id. */
export type Session = {
  sub: string;
  email: string;
  accessToken: string;
  refreshToken?: string;
  idToken: string;
  /** When the access token expires, in milliseconds. */
  expires: number;
  created: number;
};

export const TRANSACTION_SECONDS = 600;
/** A session ends after this long unused, and after ABSOLUTE_SECONDS whatever happens. */
const IDLE_SECONDS = 30 * 60;
const ABSOLUTE_SECONDS = 12 * 60 * 60;

export const random = () => randomBytes(32).toString("base64url");

function sealingKey(): Buffer {
  if (SESSION_KEY) {
    const key = Buffer.from(SESSION_KEY, "base64");
    if (key.length !== 32)
      throw new Error("SESSION_KEY must be 32 bytes, base64 encoded");
    return key;
  }
  if (!DEVELOPMENT)
    throw new Error("SESSION_KEY is required outside a development machine");
  return randomBytes(32); // one process: a key of its own is enough
}
const key = sealingKey();

/** AES-256-GCM, bound to the key it is stored under: a value moved elsewhere does not open. */
export function seal(name: string, value: unknown): string {
  const iv = randomBytes(12);
  const cipher = createCipheriv("aes-256-gcm", key, iv).setAAD(
    Buffer.from(name),
  );
  const body = Buffer.concat([
    cipher.update(JSON.stringify(value)),
    cipher.final(),
  ]);
  return Buffer.concat([iv, cipher.getAuthTag(), body]).toString("base64url");
}

export function open<T>(name: string, sealed: string): T | null {
  try {
    const data = Buffer.from(sealed, "base64url");
    const decipher = createDecipheriv("aes-256-gcm", key, data.subarray(0, 12))
      .setAAD(Buffer.from(name))
      .setAuthTag(data.subarray(12, 28));
    return JSON.parse(
      Buffer.concat([
        decipher.update(data.subarray(28)),
        decipher.final(),
      ]).toString(),
    );
  } catch {
    return null;
  }
}

const txKey = (id: string) => `sk-app:tx:${id}`;
const sessionKey = (id: string) => `sk-app:session:${id}`;
const lockKey = (id: string) => `sk-app:refresh-lock:${id}`;

/** __Host- over https: the browser takes the cookie only from this exact origin, Secure. */
export const cookieName = (base: string) =>
  SECURE ? `__Host-sk_${base}` : `sk_${base}`;

export function setCookie(
  cookies: Cookies,
  base: string,
  value: string,
  maxAge?: number,
) {
  cookies.set(cookieName(base), value, {
    path: "/",
    httpOnly: true,
    secure: SECURE,
    sameSite: "lax",
    ...(maxAge === undefined ? {} : { maxAge }),
  });
}

export const clearCookie = (cookies: Cookies, base: string) =>
  cookies.delete(cookieName(base), { path: "/", secure: SECURE });

export async function begin(tx: Transaction): Promise<string> {
  const id = random();
  await store.set(txKey(id), seal(txKey(id), tx), TRANSACTION_SECONDS);
  return id;
}

/** Takes a sign-in once: the same callback again, a replay, finds nothing. */
export async function consume(
  id: string | undefined,
): Promise<Transaction | null> {
  if (!id) return null;
  const sealed = await store.take(txKey(id));
  const tx = sealed ? open<Transaction>(txKey(id), sealed) : null;
  if (!tx || Date.now() - tx.created > TRANSACTION_SECONDS * 1000) return null;
  return tx;
}

/** A session under a new id: whatever the browser had before signing in is never the signed-in
    one (no session fixation). */
export async function create(
  session: Omit<Session, "created">,
): Promise<string> {
  const id = random();
  await save(id, { ...session, created: Date.now() });
  return id;
}

async function save(id: string, session: Session) {
  const left = Math.floor(
    (session.created + ABSOLUTE_SECONDS * 1000 - Date.now()) / 1000,
  );
  if (left <= 0) return store.del(sessionKey(id));
  await store.set(
    sessionKey(id),
    seal(sessionKey(id), session),
    Math.min(IDLE_SECONDS, left),
  );
}

/** The request's session, its idle lifetime extended. */
export async function load(id: string | undefined): Promise<Session | null> {
  if (!id) return null;
  const sealed = await store.get(sessionKey(id));
  const session = sealed ? open<Session>(sessionKey(id), sealed) : null;
  if (!session) return null;
  if (Date.now() - session.created > ABSOLUTE_SECONDS * 1000) {
    await store.del(sessionKey(id));
    return null;
  }
  await save(id, session);
  return session;
}

export async function end(id: string | undefined) {
  if (id) await store.del(sessionKey(id));
}

const sleep = (ms: number) => new Promise((done) => setTimeout(done, ms));

/** The session with an access token good for half a minute more, refreshed first if not. One
    refresh at a time per session, across every instance: whoever waits reads what the holder
    saved instead of spending the old refresh token, which the provider would take as a replay. */
export async function fresh(id: string | undefined): Promise<Session | null> {
  let session = await load(id);
  if (
    !id ||
    !session ||
    !session.refreshToken ||
    session.expires - Date.now() > 30_000
  )
    return session;

  const holder = random();
  for (
    let attempt = 0;
    !(await store.add(lockKey(id), holder, 15));
    attempt++
  ) {
    if (attempt >= 50)
      throw new Error("another refresh of this session did not finish");
    await sleep(100);
  }
  try {
    session = await load(id);
    if (!session?.refreshToken || session.expires - Date.now() > 30_000)
      return session;
    let tokens;
    try {
      tokens = await client.refreshTokenGrant(config, session.refreshToken);
    } catch {
      // Refused: revoked, expired, or a reuse the provider caught. The session cannot go on.
      await end(id);
      return null;
    }
    session = {
      ...session,
      accessToken: tokens.access_token,
      // Rotated: the old one is spent, keep only the new.
      refreshToken: tokens.refresh_token ?? session.refreshToken,
      expires: Date.now() + (tokens.expiresIn() ?? 300) * 1000,
    };
    await save(id, session);
    return session;
  } finally {
    await store.delIf(lockKey(id), holder);
  }
}

/** Compares two secrets in constant time. */
export function same(
  a: string | null | undefined,
  b: string | null | undefined,
): boolean {
  if (!a || !b) return false;
  const x = Buffer.from(a);
  const y = Buffer.from(b);
  return x.length === y.length && timingSafeEqual(x, y);
}
