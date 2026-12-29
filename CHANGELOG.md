# Changelog

## 1.1.0 (2026-12-29)

### Added

- Native coverage for all 59 remaining public API operations: article redirects; collection and Help Center contents; ticket types, states and tickets (search, creation, conversion, updates, notes, assignment, status, linking, sharing and deletion); ideas and idea issues; insights and transcript extractions; Feedback boards, roadmap and posts; and news shipping previews.
- Caller-controlled preview, review, confirmation and versioned operations require explicit caller-supplied IDs, versions, reviews, confirmation flags and credentials. Previews do not write, and the client never infers approval, chains follow-up actions or polls; writes are not replayed after an uncertain delivery.

## 1.0.0 (2026-12-19)

### Added

- Reusable, goroutine-safe `Client` for Go 1.22 and later, with 130 public API operations covering contacts, conversations, search, events, tags, subscription types, segments, forms, campaigns, teams, teammates, companies, company properties, contact and company notes, pipelines, stages, deals, articles, collections, assets, news centers, news items, and ecommerce.
- Plain `map[string]any` results with unwrapped envelopes, `json.Number` precision, `Extra` open attributes, pointer fields for explicit zero and empty values, and `ArgumentError` validation before any I/O.
- `Page` snapshots with lazy `NextPage`, Go 1.22-compatible `Pager.Next`, and Go 1.23+ `iter.Seq2` iterators via `Page.All` and `Pager.All`, with repeat-link protection and safe link resolution against the configured origin.
- Typed HTTP errors matching the shared SDK contract, HTTP 200 error-body detection, connection errors retaining their cause, and the approved Go `APIError` result for unexpected non-object object responses (CORE-038).
- Safe retries for rate limits, pre-connection failures, and GET-only post-connect and 502-504 failures, with one shared attempt budget and hidden transport replays disabled.
- Multipart uploads that buffer a path or `io.Reader` once, close only SDK-opened files, and sanitise part headers.
- Standard library only; CI on Linux for Go 1.22.x, 1.23.x, and stable with formatting, build, vet, tests, race checks, parity checks, and golangci-lint v2.16.0.
