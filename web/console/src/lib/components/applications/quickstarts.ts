import type { ApplicationProfile, AuthMethod } from '#lib/api/index.js';
import { BRAND } from '#lib/brand.js';

/**
 * Quickstarts: a working integration for each language that fits an application's profile, or an
 * API's resource server, generated from what is registered: its issuer, client ID, redirect URI,
 * scopes and API. A secret is never in them: the code reads it from the environment.
 */

export type Language =
	'spring' | 'go' | 'python' | 'javascript' | 'sveltekit' | 'react-native' | 'expo';

export const LANGUAGES: Record<Language, string> = {
	spring: 'Spring Boot',
	go: 'Go',
	python: 'Python',
	javascript: 'JavaScript',
	sveltekit: 'SvelteKit',
	'react-native': 'React Native',
	expo: 'Expo'
};

export type GuideFile = { name: string; code: string };

export type Guide = {
	language: Language;
	/** How it is put together: the flow, in a sentence. */
	summary: string;
	install: string;
	files: GuideFile[];
	notes: string[];
};

export type AppSetup = {
	profile: ApplicationProfile;
	issuer: string;
	clientId: string;
	authMethod: AuthMethod;
	/** Its first registered redirect URI, '' when it has none. */
	redirectUri: string;
	postLogoutUri: string;
	scopes: string[];
	/** The first API it may call, when it has one. */
	resource?: string;
	/** Where that API answers, when known (the admin API's address). */
	apiUrl?: string;
	/** The scopes it was granted on that API: asked for by name, since only an API's
	    defaults come unasked. */
	apiScopes?: string[];
	dpop: boolean;
};

export type ApiSetup = {
	issuer: string;
	identifier: string;
	algorithm: string;
	/** Its scopes, the first used in the examples. */
	scopes: string[];
};

const base = (issuer: string) => issuer.replace(/\/+$/, '');
const insecure = (issuer: string) => issuer.startsWith('http://');

function endpoints(issuer: string) {
	const root = base(issuer);
	return {
		issuer: root,
		discovery: `${root}/.well-known/openid-configuration`,
		authorize: `${root}/oauth2/authorize`,
		token: `${root}/oauth2/token`,
		jwks: `${root}/.well-known/jwks.json`,
		userinfo: `${root}/oauth2/userinfo`,
		logout: `${root}/oauth2/logout`
	};
}

function pathOf(uri: string, fallback: string): string {
	try {
		return new URL(uri).pathname || fallback;
	} catch {
		return fallback;
	}
}

function originOf(uri: string, fallback: string): string {
	try {
		return new URL(uri).origin;
	} catch {
		return fallback;
	}
}

/** An address the examples call the API at: its own when the panel knows it. */
function apiAddress(setup: { apiUrl?: string; resource?: string }): string {
	if (setup.apiUrl) return setup.apiUrl;
	if (setup.resource?.startsWith('https://')) return setup.resource;
	return 'https://api.example.com';
}

/** The guides that fit an application, in the order they are offered. */
export function applicationGuides(given: AppSetup): Guide[] {
	// A user's sign-in asks for the API's scopes beside its own: only defaults come unasked.
	const setup =
		given.profile === 'machine'
			? given
			: { ...given, scopes: [...given.scopes, ...(given.resource ? (given.apiScopes ?? []) : [])] };
	switch (setup.profile) {
		case 'web':
			return [webSpring, webGo, webPython, webJavaScript, webSvelteKit].map((make) => make(setup));
		case 'spa':
			return [spaJavaScript, spaSvelteKit].map((make) => make(setup));
		case 'native':
			return [nativeReactNative, nativeExpo].map((make) => make(setup));
		case 'desktop':
			return [desktopGo, desktopPython, desktopJavaScript].map((make) => make(setup));
		case 'machine':
			return [machineSpring, machineGo, machinePython, machineJavaScript, machineSvelteKit].map(
				(make) => make(setup)
			);
	}
}

/** Signing out comes back only to a registered address: say so when there is none. */
function logoutNote(setup: AppSetup): string[] {
	return setup.postLogoutUri
		? []
		: [
				'It has no post-logout redirect URI, so signing out ends on the sign-in pages. Register one under Settings, Redirects, to bring people back to the app.'
			];
}

function webNotes(setup: AppSetup): string[] {
	const notes = [
		...logoutNote(setup),
		'The client secret comes from the environment (CLIENT_SECRET), never from source control. It was shown once when the application was made; rotate it under Credentials for a new one.'
	];
	if (setup.authMethod !== 'client_secret_basic') {
		notes.push(
			`This application authenticates with ${setup.authMethod}; the examples send the secret in a Basic header. Switch it to the client secret under Credentials, or change the example's client authentication to match.`
		);
	}
	if (setup.dpop) {
		notes.push(
			'Its tokens are bound to a key (DPoP is on under Settings, Advanced): every token request also needs a DPoP proof (RFC 9449), which these examples do not send. Turn it off, or add the proof with your library.'
		);
	}
	if (!setup.resource) {
		notes.push(
			'It may call no API yet, so its access token is for the userinfo endpoint alone. Give it an API under API access, and the examples ask for a token for it.'
		);
	}
	return notes;
}

// ------------------------------------------------------------------- web

function webSpring(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const redirect = setup.redirectUri || 'http://localhost:8080/callback';
	const id = BRAND.slug;
	return {
		language: 'spring',
		summary:
			'Spring Security signs people in with the authorization code flow, PKCE and the client secret, and logs them out at the provider.',
		install: `// build.gradle
plugins {
    id 'java'
    id 'org.springframework.boot' version '4.2.0'
    id 'io.spring.dependency-management' version '1.1.7'
}
repositories {
    mavenCentral()
}
dependencies {
    implementation 'org.springframework.boot:spring-boot-starter-webmvc'
    implementation 'org.springframework.boot:spring-boot-starter-security-oauth2-client'
}`,
		files: [
			{
				name: 'src/main/resources/application.yml',
				code: `spring:
  security:
    oauth2:
      client:
        provider:
          ${id}:
            issuer-uri: ${e.issuer}
        registration:
          ${id}:
            provider: ${id}
            client-id: ${setup.clientId}
            client-secret: \${CLIENT_SECRET}
            client-authentication-method: client_secret_basic
            authorization-grant-type: authorization_code
            redirect-uri: ${redirect}
            scope: ${setup.scopes.join(', ')}`
			},
			{
				name: 'src/main/java/com/example/SecurityConfig.java',
				code: `package com.example;

import java.net.http.HttpClient;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.client.JdkClientHttpRequestFactory;
import org.springframework.http.converter.FormHttpMessageConverter;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.oauth2.client.endpoint.OAuth2AccessTokenResponseClient;
import org.springframework.security.oauth2.client.endpoint.OAuth2AuthorizationCodeGrantRequest;
import org.springframework.security.oauth2.client.endpoint.RestClientAuthorizationCodeTokenResponseClient;
import org.springframework.security.oauth2.client.http.OAuth2ErrorResponseErrorHandler;
import org.springframework.security.oauth2.client.oidc.web.logout.OidcClientInitiatedLogoutSuccessHandler;
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository;
import org.springframework.security.oauth2.client.web.DefaultOAuth2AuthorizationRequestResolver;
import org.springframework.security.oauth2.client.web.OAuth2AuthorizationRequestCustomizers;
import org.springframework.security.oauth2.core.http.converter.OAuth2AccessTokenResponseHttpMessageConverter;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.web.client.RestClient;

@Configuration
public class SecurityConfig {

    /** Spring's own code exchange, over HTTP/1.1: on plain http the JDK client would first ask
        to upgrade to HTTP/2, which a development server may leave unanswered. */
    @Bean
    OAuth2AccessTokenResponseClient<OAuth2AuthorizationCodeGrantRequest> tokenClient() {
        var client = new RestClientAuthorizationCodeTokenResponseClient();
        var errors = new OAuth2ErrorResponseErrorHandler();
        client.setRestClient(RestClient.builder()
            .requestFactory(new JdkClientHttpRequestFactory(
                HttpClient.newBuilder().version(HttpClient.Version.HTTP_1_1).build()))
            .configureMessageConverters(converters -> {
                converters.addCustomConverter(new FormHttpMessageConverter());
                converters.addCustomConverter(new OAuth2AccessTokenResponseHttpMessageConverter());
            })
            .defaultStatusHandler(HttpStatusCode::isError,
                (request, response) -> errors.handleError(request.getURI(), request.getMethod(), response))
            .build());
        return client;
    }

    @Bean
    SecurityFilterChain security(HttpSecurity http, ClientRegistrationRepository clients) throws Exception {
        // Every client sends PKCE (S256), a confidential one too.
        var requests = new DefaultOAuth2AuthorizationRequestResolver(clients, "/oauth2/authorization");
        requests.setAuthorizationRequestCustomizer(OAuth2AuthorizationRequestCustomizers.withPkce()${
					setup.resource
						? `
            .andThen(request -> request.additionalParameters(params -> params.put("resource", "${setup.resource}")))`
						: ''
				});

        var logout = new OidcClientInitiatedLogoutSuccessHandler(clients);${
					setup.postLogoutUri
						? `
        logout.setPostLogoutRedirectUri("${setup.postLogoutUri}");`
						: ''
				}

        http.authorizeHttpRequests(auth -> auth.anyRequest().authenticated())
            .oauth2Login(login -> login
                .authorizationEndpoint(endpoint -> endpoint.authorizationRequestResolver(requests))
                // The path of the redirect URI registered for this application.
                .redirectionEndpoint(endpoint -> endpoint.baseUri("${pathOf(redirect, '/callback')}")))
            .logout(out -> out.logoutSuccessHandler(logout));
        return http.build();
    }
}`
			}
		],
		notes: webNotes(setup)
	};
}

function webGo(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const redirect = setup.redirectUri || 'http://localhost:8080/callback';
	return {
		language: 'go',
		summary:
			'golang.org/x/oauth2 runs the authorization code flow with PKCE and the client secret; go-oidc verifies the ID token.',
		install: 'go get golang.org/x/oauth2 github.com/coreos/go-oidc/v3/oidc',
		files: [
			{
				name: 'main.go',
				code: `package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

func main() {
	ctx := context.Background()
	provider, err := oidc.NewProvider(ctx, "${e.issuer}")
	if err != nil {
		log.Fatal(err)
	}

	config := oauth2.Config{
		ClientID:     "${setup.clientId}",
		ClientSecret: os.Getenv("CLIENT_SECRET"),
		Endpoint:     provider.Endpoint(),
		RedirectURL:  "${redirect}",
		Scopes:       []string{${setup.scopes.map((scope) => `"${scope}"`).join(', ')}},
	}
	config.Endpoint.AuthStyle = oauth2.AuthStyleInHeader
	verifier := provider.Verifier(&oidc.Config{ClientID: config.ClientID})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		state, codeVerifier, nonce := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
		for name, value := range map[string]string{"state": state, "verifier": codeVerifier, "nonce": nonce} {
			http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode, MaxAge: 600})
		}
		http.Redirect(w, r, config.AuthCodeURL(state,
			oauth2.S256ChallengeOption(codeVerifier),
			oidc.Nonce(nonce),${setup.resource ? `\n\t\t\toauth2.SetAuthURLParam("resource", "${setup.resource}"),` : ''}
		), http.StatusFound)
	})

	http.HandleFunc("${pathOf(redirect, '/callback')}", func(w http.ResponseWriter, r *http.Request) {
		state, _ := r.Cookie("state")
		codeVerifier, _ := r.Cookie("verifier")
		nonce, _ := r.Cookie("nonce")
		if state == nil || codeVerifier == nil || nonce == nil || r.URL.Query().Get("state") != state.Value {
			http.Error(w, "the sign-in was not started here", http.StatusBadRequest)
			return
		}

		token, err := config.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(codeVerifier.Value))
		if err != nil {
			http.Error(w, "the code could not be exchanged", http.StatusBadGateway)
			return
		}
		raw, _ := token.Extra("id_token").(string)
		idToken, err := verifier.Verify(r.Context(), raw)
		if err != nil || idToken.Nonce != nonce.Value {
			http.Error(w, "the ID token is not valid", http.StatusUnauthorized)
			return
		}

		var claims struct {
			Subject string \`json:"sub"\`
			Email   string \`json:"email"\`
		}
		_ = idToken.Claims(&claims)
		// Start your own session here; keep token.AccessToken on the server.
		w.Write([]byte("Signed in as " + claims.Email))
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}`
			}
		],
		notes: webNotes(setup)
	};
}

function webPython(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const redirect = setup.redirectUri || 'http://localhost:5000/callback';
	return {
		language: 'python',
		summary:
			'Authlib, with Flask, runs the authorization code flow with PKCE and the client secret, and verifies the ID token.',
		install: 'pip install flask authlib requests',
		files: [
			{
				name: 'app.py',
				code: `import os

from authlib.integrations.flask_client import OAuth
from flask import Flask, redirect, session, url_for

app = Flask(__name__)
app.secret_key = os.environ["SESSION_SECRET"]

oauth = OAuth(app)
oauth.register(
    "idp",
    client_id="${setup.clientId}",
    client_secret=os.environ["CLIENT_SECRET"],
    server_metadata_url="${e.discovery}",
    client_kwargs={
        "scope": "${setup.scopes.join(' ')}",
        "code_challenge_method": "S256",
        "token_endpoint_auth_method": "client_secret_basic",
    },
)


@app.route("/login")
def login():
    return oauth.idp.authorize_redirect("${redirect}"${setup.resource ? `, resource="${setup.resource}"` : ''})


@app.route("${pathOf(redirect, '/callback')}")
def callback():
    token = oauth.idp.authorize_access_token()
    session["user"] = token["userinfo"]
    # Keep token["access_token"] on the server to call the API.
    return redirect(url_for("home"))


@app.route("/")
def home():
    user = session.get("user")
    return f"Signed in as {user['email']}" if user else redirect(url_for("login"))`
			}
		],
		notes: webNotes(setup)
	};
}

function webJavaScript(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const redirect = setup.redirectUri || 'http://localhost:3000/callback';
	return {
		language: 'javascript',
		summary:
			'openid-client, with Express, runs the authorization code flow with PKCE and the client secret.',
		install: 'npm install express express-session openid-client',
		files: [
			{
				name: 'server.js',
				code: `import express from 'express';
import session from 'express-session';
import * as client from 'openid-client';

const config = await client.discovery(
	new URL('${e.issuer}'),
	'${setup.clientId}',
	undefined,
	client.ClientSecretBasic(process.env.CLIENT_SECRET)${
		insecure(setup.issuer)
			? `,
	{ execute: [client.allowInsecureRequests] } // http while developed; remove for https`
			: ''
	}
);

const app = express();
app.use(session({ secret: process.env.SESSION_SECRET, resave: false, saveUninitialized: false }));

app.get('/login', async (req, res) => {
	const verifier = client.randomPKCECodeVerifier();
	req.session.verifier = verifier;
	req.session.state = client.randomState();
	req.session.nonce = client.randomNonce();
	res.redirect(
		client.buildAuthorizationUrl(config, {
			redirect_uri: '${redirect}',
			scope: '${setup.scopes.join(' ')}',
			code_challenge: await client.calculatePKCECodeChallenge(verifier),
			code_challenge_method: 'S256',
			state: req.session.state,
			nonce: req.session.nonce${setup.resource ? `,\n\t\t\tresource: '${setup.resource}'` : ''}
		}).href
	);
});

app.get('${pathOf(redirect, '/callback')}', async (req, res) => {
	const tokens = await client.authorizationCodeGrant(
		config,
		new URL(req.originalUrl, '${originOf(redirect, 'http://localhost:3000')}'),
		{
			pkceCodeVerifier: req.session.verifier,
			expectedState: req.session.state,
			expectedNonce: req.session.nonce
		}
	);
	req.session.user = tokens.claims();
	// Keep tokens.access_token on the server to call the API.
	res.redirect('/');
});

app.get('/', (req, res) =>
	req.session.user ? res.send(\`Signed in as \${req.session.user.email}\`) : res.redirect('/login')
);

app.listen(new URL('${originOf(redirect, 'http://localhost:3000')}').port || 3000);`
			}
		],
		notes: webNotes(setup)
	};
}

function webSvelteKit(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const redirect = setup.redirectUri || 'http://localhost:5173/callback';
	return {
		language: 'sveltekit',
		summary:
			'SvelteKit server routes sign people in with openid-client (code flow, PKCE, the client secret); the ID token, which the hook verifies, is kept in an HttpOnly cookie.',
		install: 'npm install openid-client jose',
		files: [
			{
				name: 'src/lib/server/oidc.ts',
				code: `import { CLIENT_SECRET } from '$env/static/private';
import * as client from 'openid-client';

export const ISSUER = '${e.issuer}';
export const CLIENT_ID = '${setup.clientId}';
export const REDIRECT_URI = '${redirect}';

export const config = await client.discovery(
	new URL(ISSUER),
	CLIENT_ID,
	undefined,
	client.ClientSecretBasic(CLIENT_SECRET)${
		insecure(setup.issuer)
			? `,
	{ execute: [client.allowInsecureRequests] } // http while developed; remove for https`
			: ''
	}
);`
			},
			{
				name: 'src/routes/login/+server.ts',
				code: `import { redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { REDIRECT_URI, config } from '$lib/server/oidc';

export async function GET({ cookies }) {
	const verifier = client.randomPKCECodeVerifier();
	const state = client.randomState();
	const options = { path: '/', httpOnly: true, secure: true, sameSite: 'lax', maxAge: 600 } as const;
	cookies.set('pkce', verifier, options);
	cookies.set('state', state, options);

	redirect(
		302,
		client.buildAuthorizationUrl(config, {
			redirect_uri: REDIRECT_URI,
			scope: '${setup.scopes.join(' ')}',
			code_challenge: await client.calculatePKCECodeChallenge(verifier),
			code_challenge_method: 'S256',
			state${setup.resource ? `,\n\t\t\tresource: '${setup.resource}'` : ''}
		})
	);
}`
			},
			{
				name: `src/routes${pathOf(redirect, '/callback')}/+server.ts`,
				code: `import { redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { config } from '$lib/server/oidc';

export async function GET({ url, cookies }) {
	const tokens = await client.authorizationCodeGrant(config, url, {
		pkceCodeVerifier: cookies.get('pkce'),
		expectedState: cookies.get('state')
	});
	cookies.delete('pkce', { path: '/' });
	cookies.delete('state', { path: '/' });
	cookies.set('id_token', tokens.id_token!, {
		path: '/',
		httpOnly: true,
		secure: true,
		sameSite: 'lax',
		maxAge: tokens.expires_in
	});
	redirect(303, '/');
}`
			},
			{
				name: 'src/hooks.server.ts',
				code: `import { createRemoteJWKSet, jwtVerify } from 'jose';
import { CLIENT_ID, ISSUER } from '$lib/server/oidc';

const keys = createRemoteJWKSet(new URL('${e.jwks}'));

export async function handle({ event, resolve }) {
	const idToken = event.cookies.get('id_token');
	if (idToken) {
		try {
			const { payload } = await jwtVerify(idToken, keys, { issuer: ISSUER, audience: CLIENT_ID });
			event.locals.user = payload;
		} catch {
			event.cookies.delete('id_token', { path: '/' });
		}
	}
	return resolve(event);
}`
			}
		],
		notes: webNotes(setup)
	};
}

// ------------------------------------------------------------------- spa

function spaNotes(setup: AppSetup): string[] {
	return [
		...logoutNote(setup),
		'A browser app has no secret: PKCE proves the sign-in, and every token is bound to a key kept in IndexedDB (DPoP), so a stolen token is no use without it.',
		`Calls to the token endpoint are taken only from this app's allowed origins (${originOf(setup.redirectUri, 'its redirect URIs’ origins')} by default).`,
		'Send each API call with a fresh proof: the API must check it (see its Quickstart).'
	];
}

function spaManager(setup: AppSetup, redirect: string): string {
	const e = endpoints(setup.issuer);
	return `new UserManager({
	authority: '${e.issuer}',
	client_id: '${setup.clientId}',
	redirect_uri: '${redirect}',
${
	setup.postLogoutUri
		? `	post_logout_redirect_uri: '${setup.postLogoutUri}',
`
		: ''
}	response_type: 'code',
	scope: '${setup.scopes.join(' ')}',${setup.resource ? `\n\tresource: '${setup.resource}',` : ''}
	// Tokens bound to a key this browser keeps (DPoP); the library answers
	// the server's nonce itself.
	dpop: { store: new IndexedDbDPoPStore() }
})`;
}

function spaJavaScript(setup: AppSetup): Guide {
	const redirect = setup.redirectUri || 'http://localhost:5173/callback';
	return {
		language: 'javascript',
		summary:
			'oidc-client-ts runs the authorization code flow with PKCE in the browser, with DPoP-bound tokens.',
		install: 'npm install oidc-client-ts',
		files: [
			{
				name: 'src/auth.js',
				code: `import { IndexedDbDPoPStore, UserManager } from 'oidc-client-ts';

export const auth = ${spaManager(setup, redirect)};

export const signIn = () => auth.signinRedirect();
export const signOut = () => auth.signoutRedirect();

/** Call on the page at ${pathOf(redirect, '/callback')}. */
export const finishSignIn = () => auth.signinCallback();

/** Calls the API with the access token and a proof made for this request. */
export async function callApi(url, init = {}) {
	const user = await auth.getUser();
	const method = init.method ?? 'GET';
	return fetch(url, {
		...init,
		headers: {
			...init.headers,
			authorization: \`DPoP \${user.access_token}\`,
			dpop: await auth.dpopProof(url, user, method)
		}
	});
}`
			}
		],
		notes: spaNotes(setup)
	};
}

function spaSvelteKit(setup: AppSetup): Guide {
	const redirect = setup.redirectUri || 'http://localhost:5173/callback';
	return {
		language: 'sveltekit',
		summary:
			'An SvelteKit app with no backend of its own: oidc-client-ts in the browser, PKCE, and DPoP-bound tokens.',
		install: 'npm install oidc-client-ts',
		files: [
			{
				name: 'src/lib/auth.ts',
				code: `import { browser } from '$app/environment';
import { IndexedDbDPoPStore, UserManager } from 'oidc-client-ts';

/** Made in the browser only: it keeps its key and tokens there. */
export const auth = browser
	? ${spaManager(setup, redirect).replace(/\n/g, '\n\t')}
	: (undefined as unknown as UserManager);

export async function callApi(url: string, init: RequestInit = {}) {
	const user = await auth.getUser();
	if (!user) throw new Error('not signed in');
	return fetch(url, {
		...init,
		headers: {
			...init.headers,
			authorization: \`DPoP \${user.access_token}\`,
			dpop: (await auth.dpopProof(url, user, init.method ?? 'GET'))!
		}
	});
}`
			},
			{
				name: `src/routes${pathOf(redirect, '/callback')}/+page.svelte`,
				code: `<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/auth';

	onMount(async () => {
		await auth.signinCallback();
		await goto('/', { replaceState: true });
	});
</script>

<p>Signing in…</p>`
			},
			{
				name: 'src/routes/+page.svelte',
				code: `<script lang="ts">
	import { onMount } from 'svelte';
	import { auth } from '$lib/auth';

	let email = $state('');
	onMount(async () => {
		email = ((await auth.getUser())?.profile.email as string) ?? '';
	});
</script>

{#if email}
	<p>Signed in as {email}</p>
	<button onclick={() => auth.signoutRedirect()}>Sign out</button>
{:else}
	<button onclick={() => auth.signinRedirect()}>Sign in</button>
{/if}`
			}
		],
		notes: spaNotes(setup)
	};
}

// ---------------------------------------------------------------- native

/** A DPoP helper for React Native and Expo, whose sign-in libraries do not make proofs:
    ES256 in plain JavaScript (@noble), as RFC 9449 describes. */
function dpopHelper(): GuideFile {
	return {
		name: 'dpop.ts',
		code: `import 'react-native-get-random-values';
import { p256 } from '@noble/curves/nist.js';
import { sha256 } from '@noble/hashes/sha2.js';

const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';
const encoder = new TextEncoder();

export function base64url(bytes: Uint8Array): string {
	let out = '';
	for (let i = 0; i < bytes.length; i += 3) {
		const n = (bytes[i] << 16) | ((bytes[i + 1] ?? 0) << 8) | (bytes[i + 2] ?? 0);
		out += ALPHABET[(n >> 18) & 63] + ALPHABET[(n >> 12) & 63];
		if (i + 1 < bytes.length) out += ALPHABET[(n >> 6) & 63];
		if (i + 2 < bytes.length) out += ALPHABET[n & 63];
	}
	return out;
}

const json64 = (value: object) => base64url(encoder.encode(JSON.stringify(value)));

/** A new key; keep it in the device's secure storage, with the tokens it binds. */
export const newKey = (): Uint8Array => p256.utils.randomPrivateKey();

function publicJwk(key: Uint8Array) {
	const point = p256.getPublicKey(key, false);
	return { kty: 'EC', crv: 'P-256', x: base64url(point.slice(1, 33)), y: base64url(point.slice(33, 65)) };
}

/** A proof for one request (RFC 9449): with the server's nonce once it has given one, and the
    access token's hash when calling an API with it. */
export function proof(key: Uint8Array, method: string, url: string, nonce?: string, accessToken?: string): string {
	const header = { typ: 'dpop+jwt', alg: 'ES256', jwk: publicJwk(key) };
	const claims = {
		jti: base64url(crypto.getRandomValues(new Uint8Array(16))),
		htm: method,
		htu: url,
		iat: Math.floor(Date.now() / 1000),
		...(nonce ? { nonce } : {}),
		...(accessToken ? { ath: base64url(sha256(encoder.encode(accessToken))) } : {})
	};
	const input = \`\${json64(header)}.\${json64(claims)}\`;
	const signature = p256.sign(sha256(encoder.encode(input)), key).toCompactRawBytes();
	return \`\${input}.\${base64url(signature)}\`;
}

/** Sends once, and again with the nonce the server answers a proof without one. */
export async function withNonce(send: (nonce?: string) => Promise<Response>): Promise<Response> {
	const first = await send();
	const nonce = first.headers.get('dpop-nonce');
	return (first.status === 400 || first.status === 401) && nonce ? send(nonce) : first;
}

export const form = (values: Record<string, string>) =>
	Object.entries(values)
		.map(([name, value]) => \`\${encodeURIComponent(name)}=\${encodeURIComponent(value)}\`)
		.join('&');`
	};
}

function nativeExchange(setup: AppSetup, redirect: string): string {
	const e = endpoints(setup.issuer);
	return `/** Exchanges the code for tokens bound to the device's key. */
export async function exchange(key: Uint8Array, code: string, codeVerifier: string) {
	const answer = await withNonce(async (nonce) =>
		fetch('${e.token}', {
			method: 'POST',
			headers: {
				'content-type': 'application/x-www-form-urlencoded',
				dpop: proof(key, 'POST', '${e.token}', nonce)
			},
			body: form({
				grant_type: 'authorization_code',
				client_id: '${setup.clientId}',
				code,
				redirect_uri: '${redirect}',
				code_verifier: codeVerifier
			})
		})
	);
	const tokens = await answer.json();
	if (!answer.ok) throw new Error(\`\${tokens.error}: \${tokens.error_description}\`);
	return tokens; // access_token, refresh_token, id_token: keep them in secure storage
}`;
}

function nativeNotes(): string[] {
	return [
		'A mobile app has no secret: the system browser signs the person in with PKCE, and every token is bound to a key the app keeps (DPoP). The sign-in libraries do not make DPoP proofs, so dpop.ts does, and the app exchanges the code itself.',
		'Keep the key and the tokens in the device’s secure storage (expo-secure-store, or the Keychain and Keystore through react-native-keychain): a refresh needs a proof from the same key.',
		'Register the app’s redirect URI exactly as it is sent: a private-use scheme such as com.example.app:/callback, or a claimed https address.'
	];
}

function nativeReactNative(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const redirect = setup.redirectUri || 'com.example.app:/callback';
	return {
		language: 'react-native',
		summary:
			'react-native-app-auth opens the system browser with PKCE; the app exchanges the code itself, with a DPoP proof.',
		install:
			'npm install react-native-app-auth react-native-get-random-values @noble/curves@1 @noble/hashes@1 react-native-keychain',
		files: [
			dpopHelper(),
			{
				name: 'auth.ts',
				code: `import { authorize } from 'react-native-app-auth';
import { form, proof, withNonce } from './dpop';

/** Signs the person in, and returns tokens bound to key. */
export async function signIn(key: Uint8Array) {
	// The browser part only: the code is exchanged below, with a proof.
	const { authorizationCode, codeVerifier } = await authorize({
		issuer: '${e.issuer}',
		clientId: '${setup.clientId}',
		redirectUrl: '${redirect}',
		scopes: [${setup.scopes.map((scope) => `'${scope}'`).join(', ')}],
		usePKCE: true,
		skipCodeExchange: true${setup.resource ? `,\n\t\tadditionalParameters: { resource: '${setup.resource}' }` : ''}
	});
	return exchange(key, authorizationCode, codeVerifier!);
}

${nativeExchange(setup, redirect)}`
			}
		],
		notes: nativeNotes()
	};
}

function nativeExpo(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const redirect = setup.redirectUri || 'com.example.app:/callback';
	return {
		language: 'expo',
		summary:
			'expo-auth-session opens the system browser with PKCE; the app exchanges the code itself, with a DPoP proof.',
		install:
			'npx expo install expo-auth-session expo-web-browser expo-secure-store react-native-get-random-values && npm install @noble/curves@1 @noble/hashes@1',
		files: [
			dpopHelper(),
			{
				name: 'App.tsx',
				code: `import { useEffect, useState } from 'react';
import { Button, Text } from 'react-native';
import * as SecureStore from 'expo-secure-store';
import * as WebBrowser from 'expo-web-browser';
import { useAuthRequest, useAutoDiscovery } from 'expo-auth-session';
import { form, newKey, proof, withNonce } from './dpop';

WebBrowser.maybeCompleteAuthSession();

/** The device's DPoP key, made once and kept in secure storage. */
async function deviceKey(): Promise<Uint8Array> {
	const saved = await SecureStore.getItemAsync('dpop-key');
	if (saved) return new Uint8Array(saved.split(',').map(Number));
	const key = newKey();
	await SecureStore.setItemAsync('dpop-key', Array.from(key).join(','));
	return key;
}

export default function App() {
	const discovery = useAutoDiscovery('${e.issuer}');
	const [request, response, promptAsync] = useAuthRequest(
		{
			clientId: '${setup.clientId}',
			redirectUri: '${redirect}',
			scopes: [${setup.scopes.map((scope) => `'${scope}'`).join(', ')}],
			usePKCE: true${setup.resource ? `,\n\t\t\textraParams: { resource: '${setup.resource}' }` : ''}
		},
		discovery
	);
	const [email, setEmail] = useState('');

	useEffect(() => {
		if (response?.type !== 'success' || !request?.codeVerifier) return;
		(async () => {
			const key = await deviceKey();
			const tokens = await exchange(key, response.params.code, request.codeVerifier!);
			await SecureStore.setItemAsync('tokens', JSON.stringify(tokens));
			const claims = JSON.parse(atob(tokens.id_token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')));
			setEmail(claims.email);
		})();
	}, [response, request]);

	return email ? (
		<Text>Signed in as {email}</Text>
	) : (
		<Button title="Sign in" disabled={!request} onPress={() => promptAsync()} />
	);
}

${nativeExchange(setup, redirect).replace('export async function', 'async function')}`
			}
		],
		notes: nativeNotes()
	};
}

// --------------------------------------------------------------- desktop

function desktopNotes(): string[] {
	return [
		'A desktop or command-line app has no secret: it signs the person in through their browser with PKCE, and the browser comes back to a server the app runs for a moment on 127.0.0.1.',
		'Register the redirect as http://127.0.0.1/callback: it matches any port (RFC 8252). Not localhost.'
	];
}

function loopbackPath(setup: AppSetup): string {
	return pathOf(setup.redirectUri || 'http://127.0.0.1/callback', '/callback');
}

function desktopGo(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const path = loopbackPath(setup);
	return {
		language: 'go',
		summary:
			'golang.org/x/oauth2 signs the person in through their browser, with PKCE and a loopback redirect.',
		install: 'go get golang.org/x/oauth2',
		files: [
			{
				name: 'main.go',
				code: `package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"

	"golang.org/x/oauth2"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	config := oauth2.Config{
		ClientID: "${setup.clientId}",
		Endpoint: oauth2.Endpoint{
			AuthURL:   "${e.authorize}",
			TokenURL:  "${e.token}",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		RedirectURL: fmt.Sprintf("http://%s${path}", listener.Addr()),
		Scopes:      []string{${setup.scopes.map((scope) => `"${scope}"`).join(', ')}},
	}

	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	fmt.Println("Open this address to sign in:\\n" + config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)${setup.resource ? `, oauth2.SetAuthURLParam("resource", "${setup.resource}")` : ''}))

	codes := make(chan string)
	go http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "not this sign-in", http.StatusBadRequest)
			return
		}
		fmt.Fprintln(w, "Signed in. You can close this tab.")
		codes <- r.URL.Query().Get("code")
	}))

	token, err := config.Exchange(context.Background(), <-codes, oauth2.VerifierOption(verifier))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("access token, valid until", token.Expiry)
}`
			}
		],
		notes: desktopNotes()
	};
}

function desktopPython(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const path = loopbackPath(setup);
	return {
		language: 'python',
		summary:
			'The standard library and requests: the browser signs the person in with PKCE and comes back to a loopback server.',
		install: 'pip install requests',
		files: [
			{
				name: 'signin.py',
				code: `import base64, hashlib, secrets, urllib.parse, webbrowser
from http.server import BaseHTTPRequestHandler, HTTPServer

import requests

ISSUER = "${e.issuer}"
CLIENT_ID = "${setup.clientId}"

verifier = secrets.token_urlsafe(48)
challenge = base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).rstrip(b"=").decode()
state = secrets.token_urlsafe(16)
answer = {}


class Callback(BaseHTTPRequestHandler):
    def do_GET(self):
        query = urllib.parse.parse_qs(urllib.parse.urlparse(self.path).query)
        # Only the sign-in's answer: a browser asks for other things too (a favicon).
        if query.get("state") != [state] or "code" not in query:
            self.send_response(404)
            self.end_headers()
            return
        answer["code"] = query["code"][0]
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"Signed in. You can close this tab.")

    def log_message(self, *args):
        pass


server = HTTPServer(("127.0.0.1", 0), Callback)
redirect_uri = f"http://127.0.0.1:{server.server_port}${path}"
webbrowser.open(f"${e.authorize}?" + urllib.parse.urlencode({
    "response_type": "code",
    "client_id": CLIENT_ID,
    "redirect_uri": redirect_uri,
    "scope": "${setup.scopes.join(' ')}",
    "state": state,
    "code_challenge": challenge,
    "code_challenge_method": "S256",${setup.resource ? `\n    "resource": "${setup.resource}",` : ''}
}))
while "code" not in answer:
    server.handle_request()

tokens = requests.post("${e.token}", data={
    "grant_type": "authorization_code",
    "client_id": CLIENT_ID,
    "code": answer["code"],
    "redirect_uri": redirect_uri,
    "code_verifier": verifier,
}).json()
print("access token, for", tokens["expires_in"], "seconds")`
			}
		],
		notes: desktopNotes()
	};
}

function desktopJavaScript(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	const path = loopbackPath(setup);
	return {
		language: 'javascript',
		summary:
			'openid-client, in Node: the browser signs the person in with PKCE and comes back to a loopback server.',
		install: 'npm install openid-client',
		files: [
			{
				name: 'signin.js',
				code: `import { createServer } from 'node:http';
import * as client from 'openid-client';

const config = await client.discovery(new URL('${e.issuer}'), '${setup.clientId}', undefined, client.None()${
					insecure(setup.issuer)
						? `, {
	execute: [client.allowInsecureRequests] // http while developed
}`
						: ''
				});

const verifier = client.randomPKCECodeVerifier();
const state = client.randomState();
const server = createServer();
await new Promise((ready) => server.listen(0, '127.0.0.1', ready));
const redirect_uri = \`http://127.0.0.1:\${server.address().port}${path}\`;

console.log('Open this address to sign in:');
console.log(
	client.buildAuthorizationUrl(config, {
		redirect_uri,
		scope: '${setup.scopes.join(' ')}',
		code_challenge: await client.calculatePKCECodeChallenge(verifier),
		code_challenge_method: 'S256',
		state${setup.resource ? `,\n\t\tresource: '${setup.resource}'` : ''}
	}).href
);

const tokens = await new Promise((done) =>
	server.on('request', async (req, res) => {
		// Only the sign-in's answer: a browser asks for other things too (a favicon).
		if (new URL(req.url, redirect_uri).pathname !== '${path}') {
			res.writeHead(404).end();
			return;
		}
		res.end('Signed in. You can close this tab.');
		server.close();
		done(
			await client.authorizationCodeGrant(config, new URL(req.url, redirect_uri), {
				pkceCodeVerifier: verifier,
				expectedState: state
			})
		);
	})
);
console.log('access token, for', tokens.expires_in, 'seconds');`
			}
		],
		notes: desktopNotes()
	};
}

// --------------------------------------------------------------- machine

function machineNotes(setup: AppSetup): string[] {
	const notes = [
		'A server proves who it is with its client ID and secret, read from the environment (CLIENT_SECRET). Never ship it to a browser or an app: sent with an Origin, it is refused.',
		'A token is for one API (resource) and lasts at most fifteen minutes; there is no refresh token. Each example keeps its token and asks again a minute before it runs out.'
	];
	if (setup.authMethod === 'private_key_jwt') {
		notes.unshift(
			'This server is in strict mode: it signs (private_key_jwt) and its tokens are bound to a key. These examples send a secret; use the complete client above, or switch it to a client secret under Credentials.'
		);
	} else if (setup.dpop) {
		notes.push(
			'Its tokens are bound to a key (DPoP is on under Settings, Advanced): each request also needs a DPoP proof, which these examples do not send. Turn it off for plain bearer tokens.'
		);
	}
	if (!setup.resource) {
		notes.push('It may call no API yet: give it one, and its scopes, under API access.');
	}
	return notes;
}

/** What a server asks for: the scopes it was granted on its API. */
function machineScope(setup: AppSetup): string {
	return (setup.apiScopes ?? []).join(' ');
}

function machineSpring(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	return {
		language: 'spring',
		summary:
			'A Spring bean asks for a token with the client ID and secret, keeps it until it nearly expires, and a RestClient sends it to the API.',
		install: `// build.gradle
plugins {
    id 'java'
    id 'org.springframework.boot' version '4.2.0'
    id 'io.spring.dependency-management' version '1.1.7'
}
repositories {
    mavenCentral()
}
dependencies {
    implementation 'org.springframework.boot:spring-boot-starter-restclient'
}`,
		files: [
			{
				name: 'src/main/resources/application.properties',
				code: `auth.token-endpoint=${e.token}
auth.client-id=${setup.clientId}
auth.client-secret=\${CLIENT_SECRET}
auth.resource=${setup.resource ?? '<an API identifier>'}
auth.scope=${machineScope(setup)}
api.url=${apiAddress(setup)}`
			},
			{
				name: 'src/main/java/com/example/TokenSource.java',
				code: `package com.example;

import java.net.http.HttpClient;
import java.time.Instant;
import java.util.Map;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.MediaType;
import org.springframework.http.client.JdkClientHttpRequestFactory;
import org.springframework.stereotype.Component;
import org.springframework.util.LinkedMultiValueMap;
import org.springframework.web.client.RestClient;

/** Gets access tokens with the client ID and secret, and keeps each until a minute before it expires. */
@Component
public class TokenSource {
    // HTTP/1.1: on plain http the JDK client would first ask to upgrade to
    // HTTP/2, which a development server may leave unanswered.
    private final RestClient http = RestClient.builder()
        .requestFactory(new JdkClientHttpRequestFactory(
            HttpClient.newBuilder().version(HttpClient.Version.HTTP_1_1).build()))
        .build();
    private final String endpoint, clientId, clientSecret, resource, scope;
    private String token;
    private Instant until = Instant.EPOCH;

    public TokenSource(@Value("\${auth.token-endpoint}") String endpoint,
                       @Value("\${auth.client-id}") String clientId,
                       @Value("\${auth.client-secret}") String clientSecret,
                       @Value("\${auth.resource}") String resource,
                       @Value("\${auth.scope:}") String scope) {
        this.endpoint = endpoint;
        this.clientId = clientId;
        this.clientSecret = clientSecret;
        this.resource = resource;
        this.scope = scope;
    }

    public synchronized String token() {
        if (Instant.now().isBefore(until)) return token;
        var form = new LinkedMultiValueMap<String, String>();
        form.add("grant_type", "client_credentials");
        form.add("resource", resource);
        if (!scope.isBlank()) form.add("scope", scope);
        Map<?, ?> answer = http.post().uri(endpoint)
            .headers(headers -> headers.setBasicAuth(clientId, clientSecret))
            .contentType(MediaType.APPLICATION_FORM_URLENCODED)
            .body(form)
            .retrieve()
            .body(Map.class);
        token = (String) answer.get("access_token");
        until = Instant.now().plusSeconds(((Number) answer.get("expires_in")).longValue() - 60);
        return token;
    }
}`
			},
			{
				name: 'src/main/java/com/example/ApiClient.java',
				code: `package com.example;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.client.RestClient;

@Configuration
public class ApiClient {
    /** A RestClient for the API that sends a current token with every request. */
    @Bean
    RestClient api(@Value("\${api.url}") String url, TokenSource tokens) {
        return RestClient.builder()
            .baseUrl(url)
            .requestInterceptor((request, body, execution) -> {
                request.getHeaders().setBearerAuth(tokens.token());
                return execution.execute(request, body);
            })
            .build();
    }
}`
			}
		],
		notes: machineNotes(setup)
	};
}

function machineGo(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	return {
		language: 'go',
		summary:
			'golang.org/x/oauth2/clientcredentials gets tokens with the client ID and secret, and its HTTP client sends a current one with every request.',
		install: 'go get golang.org/x/oauth2',
		files: [
			{
				name: 'main.go',
				code: `package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

func main() {
	config := clientcredentials.Config{
		ClientID:       "${setup.clientId}",
		ClientSecret:   os.Getenv("CLIENT_SECRET"),
		TokenURL:       "${e.token}",
		AuthStyle:      oauth2.AuthStyleInHeader,
		EndpointParams: url.Values{"resource": {"${setup.resource ?? '<an API identifier>'}"}},${
			machineScope(setup)
				? `\n\t\tScopes:         []string{${machineScope(setup)
						.split(' ')
						.map((scope) => `"${scope}"`)
						.join(', ')}},`
				: ''
		}
	}

	// Asks for a token when it needs one, and again as each runs out.
	api := config.Client(context.Background())

	res, err := api.Get("${apiAddress(setup)}${setup.apiUrl ? '/users' : '/'}")
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(res.Status, string(body))
}`
			}
		],
		notes: machineNotes(setup)
	};
}

function machinePython(setup: AppSetup): Guide {
	const e = endpoints(setup.issuer);
	return {
		language: 'python',
		summary:
			'requests asks for a token with the client ID and secret, keeps it until it nearly expires, and sends it to the API.',
		install: 'pip install requests',
		files: [
			{
				name: 'client.py',
				code: `import os
import time

import requests

TOKEN_ENDPOINT = "${e.token}"
CLIENT_ID = "${setup.clientId}"
CLIENT_SECRET = os.environ["CLIENT_SECRET"]
RESOURCE = "${setup.resource ?? '<an API identifier>'}"
SCOPE = "${machineScope(setup)}"
API_URL = "${apiAddress(setup)}"

_cached = {"token": "", "until": 0.0}


def token() -> str:
    """A current access token: asked for again a minute before it expires."""
    if time.time() < _cached["until"]:
        return _cached["token"]
    answer = requests.post(
        TOKEN_ENDPOINT,
        auth=(CLIENT_ID, CLIENT_SECRET),
        data={"grant_type": "client_credentials", "resource": RESOURCE, "scope": SCOPE},
        timeout=10,
    )
    answer.raise_for_status()
    tokens = answer.json()
    _cached.update(token=tokens["access_token"], until=time.time() + tokens["expires_in"] - 60)
    return _cached["token"]


def call(method: str, path: str, **kwargs) -> requests.Response:
    headers = {"Authorization": f"Bearer {token()}"}
    return requests.request(method, API_URL + path, headers=headers, timeout=10, **kwargs)


if __name__ == "__main__":
    answer = call("GET", "${setup.apiUrl ? '/users' : '/'}")
    print(answer.status_code, answer.text[:200])`
			}
		],
		notes: machineNotes(setup)
	};
}

function tokenFunction(setup: AppSetup, env: (name: string) => string): string {
	return `let cached = { value: '', until: 0 };

/** A current access token: asked for again a minute before it expires. */
export async function token() {
	if (Date.now() < cached.until) return cached.value;
	const answer = await fetch('${endpoints(setup.issuer).token}', {
		method: 'POST',
		headers: {
			authorization: 'Basic ' + btoa(\`${setup.clientId}:\${${env('CLIENT_SECRET')}}\`),
			'content-type': 'application/x-www-form-urlencoded'
		},
		body: new URLSearchParams({
			grant_type: 'client_credentials',
			resource: '${setup.resource ?? '<an API identifier>'}',
			scope: '${machineScope(setup)}'
		})
	});
	const tokens = await answer.json();
	if (!answer.ok) throw new Error(\`\${tokens.error}: \${tokens.error_description}\`);
	cached = { value: tokens.access_token, until: Date.now() + (tokens.expires_in - 60) * 1000 };
	return cached.value;
}`;
}

function machineJavaScript(setup: AppSetup): Guide {
	return {
		language: 'javascript',
		summary:
			'fetch, in Node 18+, Bun or Deno: a token with the client ID and secret, kept until it nearly expires, sent to the API.',
		install: '# nothing to install: fetch is built in',
		files: [
			{
				name: 'client.js',
				code: `${tokenFunction(setup, (name) => `process.env.${name}`)}

const answer = await fetch('${apiAddress(setup)}${setup.apiUrl ? '/users' : '/'}', {
	headers: { authorization: \`Bearer \${await token()}\` }
});
console.log(answer.status, await answer.text());`
			}
		],
		notes: machineNotes(setup)
	};
}

function machineSvelteKit(setup: AppSetup): Guide {
	return {
		language: 'sveltekit',
		summary:
			'A server-only module gets tokens with the client ID and secret; load functions and endpoints call the API with them. Nothing reaches the browser.',
		install: '# nothing to install: fetch is built in',
		files: [
			{
				name: 'src/lib/server/api.ts',
				code: `import { CLIENT_SECRET } from '$env/static/private';

${tokenFunction(setup, () => 'CLIENT_SECRET').replace('export async function token()', 'async function token()')}

/** Calls the API from the server, with a current token. */
export async function api(path: string, init: RequestInit = {}) {
	return fetch('${apiAddress(setup)}' + path, {
		...init,
		headers: { ...init.headers, authorization: \`Bearer \${await token()}\` }
	});
}`
			},
			{
				name: 'src/routes/+page.server.ts',
				code: `import { api } from '$lib/server/api';

export async function load() {
	const answer = await api('${setup.apiUrl ? '/users' : '/'}');
	return { status: answer.status, data: answer.ok ? await answer.json() : null };
}`
			}
		],
		notes: machineNotes(setup)
	};
}

// -------------------------------------------------------------- resource

/** How an API checks the access tokens it is sent, in each language. */
export function apiGuides(setup: ApiSetup): Guide[] {
	return [apiSpring, apiGo, apiPython, apiJavaScript, apiSvelteKit].map((make) => make(setup));
}

function apiNotes(setup: ApiSetup): string[] {
	return [
		`Every request is checked before anything else runs: the signature with a key from ${endpoints(setup.issuer).jwks}, typ at+jwt (so an ID token is refused), iss, aud ${setup.identifier}, and exp. Never accept alg none or HS256.`,
		'The server decides which scopes a token carries; the API must still check that the scope an endpoint needs is there, and that the caller may act on the record.',
		'A browser or mobile app’s tokens are bound to a key (a cnf claim): the API must check the request’s DPoP proof too (RFC 9449 §7), as the JavaScript and SvelteKit examples do.'
	];
}

function firstScope(setup: ApiSetup): string {
	return setup.scopes[0] ?? 'read';
}

function apiSpring(setup: ApiSetup): Guide {
	const e = endpoints(setup.issuer);
	return {
		language: 'spring',
		summary:
			'Spring Security’s resource server checks each token’s signature, typ, issuer, audience and expiry; scopes become SCOPE_ authorities.',
		install: `// build.gradle
plugins {
    id 'java'
    id 'org.springframework.boot' version '4.2.0'
    id 'io.spring.dependency-management' version '1.1.7'
}
repositories {
    mavenCentral()
}
dependencies {
    implementation 'org.springframework.boot:spring-boot-starter-webmvc'
    implementation 'org.springframework.boot:spring-boot-starter-security-oauth2-resource-server'
}`,
		files: [
			{
				name: 'src/main/java/com/example/SecurityConfig.java',
				code: `package com.example;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpMethod;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtValidators;
import org.springframework.security.oauth2.jwt.NimbusJwtDecoder;
import org.springframework.security.web.SecurityFilterChain;

@Configuration
public class SecurityConfig {
    static final String ISSUER = "${e.issuer}";
    static final String AUDIENCE = "${setup.identifier}";

    @Bean
    JwtDecoder jwtDecoder() {
        NimbusJwtDecoder decoder = NimbusJwtDecoder.withIssuerLocation(ISSUER).build();
        // An RFC 9068 access token: typ at+jwt (an ID token is refused), this
        // issuer, this API as its audience, and not expired.
        decoder.setJwtValidator(JwtValidators.createAtJwtValidator()
            .issuer(ISSUER)
            .audience(AUDIENCE)
            .build());
        return decoder;
    }

    @Bean
    SecurityFilterChain api(HttpSecurity http) throws Exception {
        http.authorizeHttpRequests(auth -> auth
                .requestMatchers(HttpMethod.GET, "/**").hasAuthority("SCOPE_${firstScope(setup)}")
                .anyRequest().authenticated())
            .oauth2ResourceServer(server -> server.jwt(jwt -> {}));
        return http.build();
    }
}`
			}
		],
		notes: apiNotes(setup)
	};
}

function apiGo(setup: ApiSetup): Guide {
	const e = endpoints(setup.issuer);
	return {
		language: 'go',
		summary:
			'go-oidc checks each token’s signature against the provider’s keys, its issuer, audience and expiry; the middleware checks typ and the scope.',
		install: 'go get github.com/coreos/go-oidc/v3/oidc',
		files: [
			{
				name: 'auth.go',
				code: `package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
)

const (
	issuer   = "${e.issuer}"
	audience = "${setup.identifier}"
)

type Claims struct {
	Subject string \`json:"sub"\`
	Scope   string \`json:"scope"\`
	Cnf     *struct {
		JKT string \`json:"jkt"\`
	} \`json:"cnf"\`
}

// NewAuth returns a middleware that lets a request through only with an
// access token for this API that carries scope.
func NewAuth(ctx context.Context) (func(scope string, next http.HandlerFunc) http.HandlerFunc, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}
	// ClientID is the audience the token must name: this API's identifier.
	verifier := provider.Verifier(&oidc.Config{ClientID: audience, SupportedSigningAlgs: []string{"${setup.algorithm}"}})

	return func(scope string, next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			raw, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !found || typ(raw) != "at+jwt" {
				http.Error(w, "an access token is required", http.StatusUnauthorized)
				return
			}
			token, err := verifier.Verify(r.Context(), raw)
			var claims Claims
			if err != nil || token.Claims(&claims) != nil {
				http.Error(w, "the access token is not valid", http.StatusUnauthorized)
				return
			}
			if claims.Cnf != nil {
				// Bound to a key (DPoP): check the request's proof before
				// trusting it (RFC 9449 §7), or refuse it.
				http.Error(w, "a DPoP proof is required", http.StatusUnauthorized)
				return
			}
			if !slices.Contains(strings.Fields(claims.Scope), scope) {
				http.Error(w, "the token lacks "+scope, http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}, nil
}

// typ is the token's header typ, read before anything is trusted.
func typ(raw string) string {
	header, _, _ := strings.Cut(raw, ".")
	data, err := base64.RawURLEncoding.DecodeString(header)
	var fields struct {
		Typ string \`json:"typ"\`
	}
	if err != nil || json.Unmarshal(data, &fields) != nil {
		return ""
	}
	return fields.Typ
}`
			},
			{
				name: 'main.go',
				code: `package main

import (
	"context"
	"log"
	"net/http"
)

func main() {
	auth, err := NewAuth(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("GET /orders", auth("${firstScope(setup)}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("the orders"))
	}))
	log.Fatal(http.ListenAndServe(":8080", nil))
}`
			}
		],
		notes: apiNotes(setup)
	};
}

function apiPython(setup: ApiSetup): Guide {
	const e = endpoints(setup.issuer);
	return {
		language: 'python',
		summary:
			'PyJWT checks each token against the provider’s keys: signature, typ, issuer, audience and expiry; a decorator checks the scope.',
		install: 'pip install "pyjwt[crypto]" flask',
		files: [
			{
				name: 'auth.py',
				code: `from functools import wraps

import jwt
from flask import abort, g, request

ISSUER = "${e.issuer}"
AUDIENCE = "${setup.identifier}"
keys = jwt.PyJWKClient("${e.jwks}")


def verify(token: str) -> dict:
    """The token's claims, or an exception if it is not for this API."""
    if jwt.get_unverified_header(token).get("typ") != "at+jwt":
        raise jwt.InvalidTokenError("not an access token")
    key = keys.get_signing_key_from_jwt(token).key
    return jwt.decode(
        token,
        key,
        algorithms=["${setup.algorithm}"],
        audience=AUDIENCE,
        issuer=ISSUER,
        options={"require": ["exp", "iat", "sub"]},
    )


def requires(scope: str):
    """Lets a request through only with a token for this API carrying scope."""

    def decorate(view):
        @wraps(view)
        def guarded(*args, **kwargs):
            scheme, _, token = request.headers.get("Authorization", "").partition(" ")
            try:
                claims = verify(token) if scheme == "Bearer" else abort(401)
            except jwt.PyJWTError:
                abort(401)
            if "cnf" in claims:
                abort(401)  # bound to a key (DPoP): check the proof first (RFC 9449 §7)
            if scope not in claims.get("scope", "").split():
                abort(403)
            g.claims = claims
            return view(*args, **kwargs)

        return guarded

    return decorate`
			},
			{
				name: 'app.py',
				code: `from flask import Flask, g

from auth import requires

app = Flask(__name__)


@app.get("/orders")
@requires("${firstScope(setup)}")
def orders():
    return {"orders": [], "for": g.claims["sub"]}`
			}
		],
		notes: apiNotes(setup)
	};
}

function joseVerifier(setup: ApiSetup): string {
	const e = endpoints(setup.issuer);
	return `import { EmbeddedJWK, calculateJwkThumbprint, createRemoteJWKSet, jwtVerify } from 'jose';

const keys = createRemoteJWKSet(new URL('${e.jwks}'));
const encoder = new TextEncoder();
const base64url = (bytes) => Buffer.from(bytes).toString('base64url');

/**
 * The claims of a request's access token for this API, or an error. A token bound to a key
 * (cnf.jkt) is taken only with a DPoP proof from that key for this request (RFC 9449 §7).
 */
export async function verifyRequest({ method, url, authorization = '', dpop }) {
	const [scheme, token] = authorization.split(' ');
	const { payload } = await jwtVerify(token ?? '', keys, {
		issuer: '${e.issuer}',
		audience: '${setup.identifier}',
		typ: 'at+jwt',
		algorithms: ['${setup.algorithm}']
	});

	if (payload.cnf?.jkt) {
		if (scheme !== 'DPoP' || !dpop) throw new Error('a DPoP proof is required');
		const { payload: proof, protectedHeader } = await jwtVerify(dpop, EmbeddedJWK, {
			typ: 'dpop+jwt',
			algorithms: ['ES256', 'PS256', 'RS256'],
			maxTokenAge: '60s'
		});
		const target = new URL(url);
		const hash = base64url(new Uint8Array(await crypto.subtle.digest('SHA-256', encoder.encode(token))));
		if (
			proof.htm !== method ||
			proof.htu !== target.origin + target.pathname ||
			proof.ath !== hash ||
			(await calculateJwkThumbprint(protectedHeader.jwk)) !== payload.cnf.jkt
		) {
			throw new Error('the DPoP proof does not match');
		}
		// Keep each proof's jti for a minute and refuse one seen twice.
	} else if (scheme !== 'Bearer') {
		throw new Error('an access token is required');
	}
	return payload;
}

export const hasScope = (claims, scope) => (claims.scope ?? '').split(' ').includes(scope);`;
}

function apiJavaScript(setup: ApiSetup): Guide {
	return {
		language: 'javascript',
		summary:
			'jose, with Express: each token’s signature, typ, issuer, audience and expiry, a DPoP proof when it is bound to a key, then the scope.',
		install: 'npm install jose express',
		files: [
			{ name: 'auth.js', code: joseVerifier(setup) },
			{
				name: 'server.js',
				code: `import express from 'express';
import { hasScope, verifyRequest } from './auth.js';

const requires = (scope) => async (req, res, next) => {
	try {
		req.claims = await verifyRequest({
			method: req.method,
			url: \`\${req.protocol}://\${req.get('host')}\${req.originalUrl}\`,
			authorization: req.get('authorization'),
			dpop: req.get('dpop')
		});
	} catch {
		return res.status(401).json({ error: 'invalid_token' });
	}
	if (!hasScope(req.claims, scope)) return res.status(403).json({ error: 'insufficient_scope' });
	next();
};

const app = express();
app.get('/orders', requires('${firstScope(setup)}'), (req, res) => res.json({ orders: [], for: req.claims.sub }));
app.listen(8080);`
			}
		],
		notes: apiNotes(setup)
	};
}

function apiSvelteKit(setup: ApiSetup): Guide {
	return {
		language: 'sveltekit',
		summary:
			'A hook checks the token on every /api request (signature, typ, issuer, audience, expiry, DPoP) before an endpoint runs; endpoints check the scope.',
		install: 'npm install jose',
		files: [
			{
				name: 'src/lib/server/auth.js',
				code: joseVerifier(setup)
			},
			{
				name: 'src/hooks.server.ts',
				code: `import { json } from '@sveltejs/kit';
import { verifyRequest } from '$lib/server/auth';

export async function handle({ event, resolve }) {
	if (event.url.pathname.startsWith('/api/')) {
		try {
			event.locals.claims = await verifyRequest({
				method: event.request.method,
				url: event.url.href,
				authorization: event.request.headers.get('authorization') ?? '',
				dpop: event.request.headers.get('dpop') ?? undefined
			});
		} catch {
			return json({ error: 'invalid_token' }, { status: 401 });
		}
	}
	return resolve(event);
}`
			},
			{
				name: 'src/routes/api/orders/+server.ts',
				code: `import { error, json } from '@sveltejs/kit';
import { hasScope } from '$lib/server/auth';

export function GET({ locals }) {
	if (!hasScope(locals.claims, '${firstScope(setup)}')) error(403, 'insufficient_scope');
	return json({ orders: [], for: locals.claims.sub });
}`
			}
		],
		notes: apiNotes(setup)
	};
}
