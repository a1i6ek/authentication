import { json } from "@sveltejs/kit";
import { Refusal, authenticate } from "#lib/server/api.js";

/** The API: only the provider's access token for this API, with the scope it needs. */
export async function GET({ request }) {
  const claims = await authenticate(request);
  if (claims instanceof Refusal) return claims.response();
  return json(
    {
      served_by: "sveltekit-app",
      for_user: claims.sub,
      by_client: claims.client_id,
      orders: [
        { id: 1, item: "Coffee beans" },
        { id: 2, item: "Grinder" },
      ],
    },
    { headers: { "cache-control": "no-store" } },
  );
}
