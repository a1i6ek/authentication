import { createClient } from "redis";
import { REDIS_URL } from "$app/env/private";
import { DEVELOPMENT } from "./oidc.js";

/** What the app keeps between requests: sign-ins in progress, sessions, refresh locks and seen
    DPoP proofs. Redis whenever REDIS_URL is set, so every instance sees the same state; a map in
    this process only on a development machine. Never a silent fallback. */
export type Store = {
  set(key: string, value: string, seconds: number): Promise<void>;
  get(key: string): Promise<string | null>;
  /** Reads and removes a key in one step: two requests never both take it. */
  take(key: string): Promise<string | null>;
  /** Sets a key only if absent, saying whether it did. */
  add(key: string, value: string, seconds: number): Promise<boolean>;
  del(key: string): Promise<void>;
  /** Removes a key only while it holds value: a lock is released only by its holder. */
  delIf(key: string, value: string): Promise<void>;
};

function memory(): Store {
  const entries = new Map<string, { value: string; expires: number }>();
  const live = (key: string) => {
    const entry = entries.get(key);
    if (entry && entry.expires <= Date.now()) entries.delete(key);
    return entries.get(key);
  };
  return {
    async set(key, value, seconds) {
      entries.set(key, { value, expires: Date.now() + seconds * 1000 });
    },
    async get(key) {
      return live(key)?.value ?? null;
    },
    async take(key) {
      const value = live(key)?.value ?? null;
      entries.delete(key);
      return value;
    },
    async add(key, value, seconds) {
      if (live(key)) return false;
      entries.set(key, { value, expires: Date.now() + seconds * 1000 });
      return true;
    },
    async del(key) {
      entries.delete(key);
    },
    async delIf(key, value) {
      if (live(key)?.value === value) entries.delete(key);
    },
  };
}

const DEL_IF = `if redis.call("GET", KEYS[1]) == ARGV[1] then return redis.call("DEL", KEYS[1]) end return 0`;

async function redis(url: string): Promise<Store> {
  const client = createClient({ url });
  client.on("error", (err) => console.error("redis:", err.message));
  await client.connect();
  return {
    async set(key, value, seconds) {
      await client.set(key, value, {
        expiration: { type: "EX", value: seconds },
      });
    },
    get: (key) => client.get(key),
    take: (key) => client.getDel(key),
    async add(key, value, seconds) {
      const answer = await client.set(key, value, {
        condition: "NX",
        expiration: { type: "EX", value: seconds },
      });
      return answer === "OK";
    },
    async del(key) {
      await client.del(key);
    },
    async delIf(key, value) {
      await client.eval(DEL_IF, { keys: [key], arguments: [value] });
    },
  };
}

function choose(): Promise<Store> | Store {
  if (REDIS_URL) return redis(REDIS_URL);
  if (!DEVELOPMENT)
    throw new Error("REDIS_URL is required outside a development machine");
  console.warn(
    "REDIS_URL is not set: sessions are kept in this process only (development)",
  );
  return memory();
}

export const store: Store = await choose();
export { memory };
