import type { Handle } from "@sveltejs/kit/hooks";
import { clearCookie, cookieName, fresh } from "#lib/server/sessions.js";

export const handle: Handle = async ({ event, resolve }) => {
  const id = event.cookies.get(cookieName("session"));
  try {
    event.locals.session = (await fresh(id)) ?? undefined;
  } catch (err) {
    console.error(
      "loading the session:",
      err instanceof Error ? err.message : err,
    );
  }
  if (id && !event.locals.session) clearCookie(event.cookies, "session");
  event.locals.sessionId = event.locals.session ? id : undefined;

  const response = await resolve(event);
  // A page about one person is never kept by a shared cache.
  if (event.locals.session)
    response.headers.set("cache-control", "private, no-store");
  return response;
};
