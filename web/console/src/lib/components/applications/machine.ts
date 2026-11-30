/** What a machine client is given: everything to get a token and call an API with it. */
export type MachineSetup = {
	issuer: string;
	clientId: string;
	/** The API's identifier, sent as resource. */
	resource: string;
	/** Where the API answers, when the panel knows: the admin API's address. */
	apiUrl?: string;
	/** The scopes it was granted there, asked for by name: only defaults come unasked. */
	scope?: string;
};

export function tokenEndpoint(issuer: string): string {
	return `${issuer.replace(/\/+$/, '')}/oauth2/token`;
}

/** What a server with a secret keeps in its environment: everything it needs, ready to paste.
    The secret is shown only when it is made; otherwise its place says where to get one. */
export function envFile(setup: MachineSetup, secret: string): string {
	const issuer = setup.issuer.replace(/\/+$/, '');
	return [
		`ISSUER=${issuer}`,
		`TOKEN_ENDPOINT=${tokenEndpoint(issuer)}`,
		`CLIENT_ID=${setup.clientId}`,
		`CLIENT_SECRET=${secret || '<shown once when made: rotate it under Credentials for a new one>'}`,
		`API_RESOURCE=${setup.resource}`,
		`API_SCOPE=${setup.scope ?? ''}`,
		...(setup.apiUrl ? [`API_URL=${setup.apiUrl}`] : [])
	].join('\n');
}

/** The two requests a server with a secret makes, with the variables envFile names. */
export function curlExample(setup: MachineSetup): string {
	const call = setup.apiUrl
		? `curl -s -H "Authorization: Bearer $ACCESS_TOKEN" "$API_URL/users"`
		: `curl -s -H "Authorization: Bearer $ACCESS_TOKEN" https://your-api.example.com/…`;
	return `# 1. A token, with the client ID and secret (lasts at most 15 minutes)
ACCESS_TOKEN=$(curl -s -u "$CLIENT_ID:$CLIENT_SECRET" \\
  -d grant_type=client_credentials -d resource="$API_RESOURCE" -d scope="$API_SCOPE" \\
  "$TOKEN_ENDPOINT" | jq -r .access_token)

# 2. Call the API with it
${call}`;
}
