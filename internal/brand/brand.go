// Package brand is the generic name the server falls back on and every
// identifier built from its slug: cookies, the Redis prefix, locks, API
// identifiers. People see the organisation's own name wherever one is set.
// Each app has its own brand.ts; the slug must match (brand_test.go).
package brand

import (
	_ "embed"
	"encoding/base64"
)

const (
	// Name is what a person reads where no organisation name is known yet:
	// logs, the default mail sender, passkey prompts.
	Name = "Auth"

	// Slug is what identifiers are built from: lower-case letters and digits,
	// so it is a valid cookie, Redis, URN, Postgres and environment name.
	Slug = "auth"

	EnvPrefix = "AUTH_"
)

// HostPrefix starts a cookie's name over https: the browser then holds it to
// Secure, Path=/ and no Domain, so a sibling subdomain can neither set nor
// overwrite it.
const HostPrefix = "__Host-"

const (
	AdminSessionCookie = Slug + "_session"

	// UserSessionCookie carries a person's own session for single sign-on
	// between applications. It is deliberately not the administrators' cookie:
	// signing in to an application must never sign anyone in to the panel.
	UserSessionCookie = Slug + "_user_session"

	SignInStateCookie = Slug + "_sign_in_state"

	// SecondFactorCookie names a sign-in waiting for the user's second
	// factor, so only the browser that signed in can finish it.
	SecondFactorCookie = Slug + "_second_factor"

	// KnownBrowserCookie and AdminKnownBrowserCookie mark a browser that has
	// signed in to an account before, so a stranger's failed attempts at the
	// account are not counted against it. Two names: on plain-http
	// development both apps share localhost, whose cookies ignore the port.
	KnownBrowserCookie      = Slug + "_known_browser"
	AdminKnownBrowserCookie = Slug + "_admin_known_browser"

	LanguageCookie = Slug + "-account-language"
)

const (
	AdminAPIIdentifier   = "urn:" + Slug + ":admin-api"
	AccountAPIIdentifier = "urn:" + Slug + ":account-api"
)

const RedisPrefix = Slug + ":"

const Realm = Name

const (
	// AdminLock is a number, not a name, so the slug never changes it.
	AdminLock int64 = 0x6c6f67696e6572

	// SigningKeysLock is named rather than numbered, because this one is worth
	// being able to read in pg_locks.
	SigningKeysLock = Slug + "_signing_keys"
)

// favicon is the server's own, for the pages it renders itself.
//
//go:embed favicon.svg
var favicon string

// FaviconURL is the favicon as a data: URL: the server's pages have no asset
// of their own to point at.
var FaviconURL = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(favicon))
