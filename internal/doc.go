// Package internal holds the whole server, in layers: each package imports
// only the layers below it, and layers_test.go is the rule that keeps it
// that way.
//
//   - model is the centre: one file per table, the types and the rules that
//     are part of what a thing is, knowing no database, HTTP or use case.
//   - store is every query; database, cache, mail, passkey, signing and
//     outbound adapt the outside world to what the domain needs.
//   - authreq, signin, oauth, oidc, federation and admin are the use cases,
//     layered by ADR 0003: authreq below signin, signin below the protocol,
//     oidc and federation on top and never importing each other.
//   - httpapi is the HTTP surface: server.go owns the engines and the route
//     tables, and one package per subject holds its handler, request,
//     response and validation.
//   - crypto, brand and config are the shared kernel; app is the composition
//     root that wires everything together (cmd only parses flags).
//
// Migrations, i18n and the OpenAPI description stand outside the layers.
package internal
