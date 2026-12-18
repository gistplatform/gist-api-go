// Package gist provides a client for the Gist public API.
//
// Construct one reusable, goroutine-safe Client per credential with NewClient
// and call methods on its resource fields, passing a context.Context first.
// Results are plain map[string]any values with only the documented response
// envelope removed; all numbers are json.Number so large identifiers keep
// their precision. List methods return a Page whose items and metadata are
// local snapshots; NextPage fetches one successor, Pager.Next walks records on
// every supported Go version, and Page.All and Pager.All return iter.Seq2 on
// Go 1.23 and later.
//
// Input structs combine typed fields with Extra gist.Extra for open attributes.
// Extra entries are sent first, supplied typed fields override them, and
// SDK-forced values win last. Caller input is never mutated. Use pointer fields
// or Extra to distinguish omitted fields from explicit zero, empty, false or
// JSON null values.
//
// Local misuse returns *ArgumentError before any request. Service and
// transport failures return typed errors compatible with errors.As, including
// *APIError, its status-specific wrappers, and *ConnectionError. Raw response
// bodies and headers on APIError may contain sensitive data and should not be
// logged blindly. Client formatting never exposes credentials.
package gist
