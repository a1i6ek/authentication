import { useCallback, useEffect, useState } from 'react';
import { Button, ScrollView, StyleSheet, Text, View } from 'react-native';
import { StatusBar } from 'expo-status-bar';
import * as SecureStore from 'expo-secure-store';
import * as WebBrowser from 'expo-web-browser';
import {
	TokenResponse,
	exchangeCodeAsync,
	refreshAsync,
	revokeAsync,
	useAuthRequest,
	useAutoDiscovery,
	type DiscoveryDocument,
	type TokenResponseConfig
} from 'expo-auth-session';

WebBrowser.maybeCompleteAuthSession();

// Every value is public: a mobile app has no client secret (it signs in with PKCE), and anything
// built into it can be read out of it.
const ISSUER = process.env.EXPO_PUBLIC_ISSUER ?? '';
const CLIENT_ID = process.env.EXPO_PUBLIC_CLIENT_ID ?? '';
const REDIRECT_URI = process.env.EXPO_PUBLIC_REDIRECT_URI ?? 'com.example.ordersexpo:/callback';
const API_AUDIENCE = process.env.EXPO_PUBLIC_API_AUDIENCE ?? 'https://orders.example.com';
const API_SCOPE = process.env.EXPO_PUBLIC_API_SCOPE ?? 'orders:read';
const API_URL = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:4000';

const TOKENS = 'tokens';

/** The refresh in flight, if any: every caller waits on the same one, so a rotating refresh
    token is never sent twice (the provider would take the second as a stolen token's replay). */
let refreshing: Promise<TokenResponseConfig | null> | null = null;

/** Tokens with an access token good for a while more: refreshed first if not, the rotated refresh
    token saved before it is used. Null when the refresh is refused (revoked, expired, or reused):
    the person signs in again. A failure to reach the provider keeps the tokens, for a later try. */
function freshTokens(tokens: TokenResponseConfig, discovery: DiscoveryDocument): Promise<TokenResponseConfig | null> {
	if (!tokens.refreshToken || TokenResponse.isTokenFresh(new TokenResponse(tokens), 30)) return Promise.resolve(tokens);
	refreshing ??= refreshAsync({ clientId: CLIENT_ID, refreshToken: tokens.refreshToken }, discovery)
		.then(async (renewed) => {
			const kept = { ...renewed.getRequestConfig(), idToken: renewed.idToken ?? tokens.idToken };
			kept.refreshToken = renewed.refreshToken ?? tokens.refreshToken;
			await SecureStore.setItemAsync(TOKENS, JSON.stringify(kept));
			return kept;
		})
		.catch(async (err: { code?: string }) => {
			if (err?.code === 'invalid_grant') {
				await SecureStore.deleteItemAsync(TOKENS);
				return null;
			}
			return tokens; // offline: try again later
		})
		.finally(() => (refreshing = null));
	return refreshing;
}

/** The claims of an ID token, for showing who signed in: it came straight from the token endpoint
    over TLS, so its signature is not checked here, and nothing is trusted on it. */
function claimsOf(idToken?: string): Record<string, unknown> {
	if (!idToken) return {};
	const payload = idToken.split('.')[1].replace(/-/g, '+').replace(/_/g, '/');
	return JSON.parse(atob(payload.padEnd(Math.ceil(payload.length / 4) * 4, '=')));
}

export default function App() {
	const discovery = useAutoDiscovery(ISSUER);
	const [request, response, promptAsync] = useAuthRequest(
		{
			clientId: CLIENT_ID,
			redirectUri: REDIRECT_URI,
			// offline_access asks for a refresh token, so signing in lasts past the first access token.
			scopes: ['openid', 'profile', 'email', 'offline_access', API_SCOPE],
			// PKCE (S256), which every client sends; the library makes the verifier.
			usePKCE: true,
			// The API the access token is for (RFC 8707).
			extraParams: { resource: API_AUDIENCE }
		},
		discovery
	);
	const [tokens, setTokens] = useState<TokenResponseConfig | null>(null);
	const [answer, setAnswer] = useState('');
	const [problem, setProblem] = useState('');

	// Tokens kept from before, in the Keychain or Keystore.
	useEffect(() => {
		void SecureStore.getItemAsync(TOKENS).then((saved) => saved && setTokens(JSON.parse(saved)));
	}, []);

	// The browser came back with a code: exchange it, with the PKCE verifier and no secret.
	useEffect(() => {
		if (response?.type === 'error') setProblem(response.params.error_description ?? response.params.error);
		if (response?.type !== 'success' || !request?.codeVerifier || !discovery) return;
		exchangeCodeAsync(
			{
				clientId: CLIENT_ID,
				redirectUri: REDIRECT_URI,
				code: response.params.code,
				extraParams: { code_verifier: request.codeVerifier }
			},
			discovery
		)
			.then(async (exchanged) => {
				const kept = exchanged.getRequestConfig();
				await SecureStore.setItemAsync(TOKENS, JSON.stringify(kept));
				setTokens(kept);
				setProblem('');
			})
			.catch((err: Error) => setProblem(err.message));
	}, [response, request, discovery]);

	// The API, called with the person's access token, refreshed first if it is about to expire.
	const callApi = useCallback(async () => {
		if (!tokens || !discovery) return;
		const current = await freshTokens(tokens, discovery);
		if (!current) {
			setTokens(null);
			setProblem('Your sign-in has ended. Sign in again.');
			return;
		}
		if (current !== tokens) setTokens(current);
		try {
			const res = await fetch(`${API_URL}/api/orders`, {
				headers: { Authorization: `Bearer ${current.accessToken}` }
			});
			setAnswer(`${res.status}\n${await res.text()}`);
		} catch (err) {
			setAnswer(String(err));
		}
	}, [tokens, discovery]);

	useEffect(() => {
		void callApi();
	}, [callApi]);

	// Ends the refresh token at the provider (ending its session does not), then the provider's
	// session, then forgets the tokens here. Offline, the tokens are still forgotten here; the
	// access token lives out its few minutes, and the refresh token its idle lifetime.
	async function signOut() {
		await refreshing;
		if (tokens?.refreshToken && discovery?.revocationEndpoint) {
			await revokeAsync({ clientId: CLIENT_ID, token: tokens.refreshToken }, discovery).catch(() => {});
		}
		if (tokens?.idToken && discovery?.endSessionEndpoint) {
			const url = `${discovery.endSessionEndpoint}?${new URLSearchParams({
				id_token_hint: tokens.idToken,
				post_logout_redirect_uri: REDIRECT_URI
			})}`;
			await WebBrowser.openAuthSessionAsync(url, REDIRECT_URI);
		}
		await SecureStore.deleteItemAsync(TOKENS);
		setTokens(null);
		setAnswer('');
	}

	const email = claimsOf(tokens?.idToken).email as string | undefined;

	return (
		<ScrollView contentContainerStyle={styles.page}>
			<Text style={styles.title}>Expo app</Text>
			{tokens ? (
				<View style={styles.section}>
					<Text>Signed in as {email ?? 'someone'}.</Text>
					<Button title="Sign out" onPress={signOut} />
					<Text style={styles.heading}>GET /api/orders with your access token</Text>
					<Text style={styles.code}>{answer || '…'}</Text>
					<Button title="Call it again" onPress={callApi} />
				</View>
			) : (
				<Button title="Sign in" disabled={!request} onPress={() => promptAsync()} />
			)}
			{problem ? <Text style={styles.problem}>{problem}</Text> : null}
			<StatusBar style="auto" />
		</ScrollView>
	);
}

const styles = StyleSheet.create({
	page: { padding: 24, paddingTop: 72, gap: 16 },
	title: { fontSize: 28, fontWeight: '700' },
	section: { gap: 12 },
	heading: { fontSize: 18, fontWeight: '600', marginTop: 12 },
	code: { fontFamily: 'Courier', backgroundColor: '#f4f4f5', padding: 12 },
	problem: { color: '#b91c1c' }
});
