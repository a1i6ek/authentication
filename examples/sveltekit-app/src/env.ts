import { defineEnvVars } from "@sveltejs/kit/env";

/** A value the app cannot start without: copy .env.example to .env and fill it in. */
const required = (name: string) => (input: string | undefined) => {
  if (!input)
    throw new Error(
      `${name} is not set: copy .env.example to .env and fill it in`,
    );
  return input;
};

export const variables = defineEnvVars({
  ISSUER: { schema: required("ISSUER") },
  CLIENT_ID: { schema: required("CLIENT_ID") },
  CLIENT_SECRET: { schema: required("CLIENT_SECRET") },
  BASE_URL: { schema: required("BASE_URL") },
  API_AUDIENCE: { schema: required("API_AUDIENCE") },
  API_SCOPE: { schema: (input) => input || "orders:read" },
  /** Required anywhere but a development machine: sessions shared by every instance. */
  REDIS_URL: { schema: (input) => input ?? "" },
  /** 32 bytes, base64 (openssl rand -base64 32): seals sessions at rest. */
  SESSION_KEY: { schema: (input) => input ?? "" },
});
