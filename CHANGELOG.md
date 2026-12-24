# Changelog

<!--
Every tagged release gets an entry here, newest first, in the same commit or
PR as the change. Template:

## vX.Y.Z

One-line summary if the release needs one (e.g. a module path change).

### Breaking changes

- **Short name**: what changed. Migration: `old` → `new`.

### New

- What was added, with the exported names in backticks (`pkg.WithOption`).

### Fixed

- What was broken and what it does now.

### Removed dependencies

- `module/path` — why it's no longer needed.

Only include the sections that apply. GitHub release notes should copy the
entry verbatim rather than using a different format.
-->

## v3.3.0

Some queries that used to return wrong or empty data without an error now behave differently, so check the Fixed section before upgrading.

### New

- The errors that queries return can now be checked with `errors.Is`: `gogeek.ErrAPIError`, `ErrMaxRetriesExceeded`, `ErrUnexpectedStatusCode`, `ErrHTTPError`, `ErrEmptyResponse` and `ErrUnmarshalError`.
- `collection.CollectionItem` gains `Version` (populated by `WithVersion`) and `OriginalName`, and `collection.ItemStatus` gains `WishlistPriority`.
- `family.Item` gains `AlternateNames`.
- `plays.Player` gains `RawScore`, the score exactly as it was logged.
- `thing.Link` gains `Inbound`, which tells an expansion's base game apart from its other links, and `thing.ResultValue` gains `Level` for the language dependence poll.

### Fixed

- Queries for an unknown user or guild return an error wrapping `gogeek.ErrAPIError` with BGG's message, instead of an empty result and no error.
- `collection.WithModifiedSince` and `thread.WithMinArticleDate` convert the given time to US Central, the zone BGG reads it in. Previously the clock time was sent as it was, so the filter could be hours out. Code that already converts to US Central is unaffected.
- `thing.Item.Description` and `family.Item.Description` no longer contain HTML entities such as `&ldquo;` and `&#10;`, which are now the characters they stand for, including line breaks. Code that unescapes descriptions itself can stop doing so.
- `family.Item.Name` is the family's primary name, rather than whichever name BGG listed last.
- A play logged with a non-integer score no longer makes `plays.Query` fail for the whole page.
- Responses with more than 10 CDATA sections are no longer corrupted.
- Characters that XML forbids, invalid UTF-8 and unusual entities no longer make a whole response fail to parse, and entities with digits in their name, such as `&frac12;`, are decoded.
- Collection rating filters are sent at full precision instead of being rounded to one decimal place, and reject NaN.
- `WithRateLimit` ignores values below 1, which made the second request hang, and `WithHTTPClient` ignores nil, which made the first query panic.
- `WithRetry` treats a negative retry count as 0 instead of retrying forever, and a delay of 0 retries at once instead of waiting up to 30 seconds.
- Timeouts and cancellations can always be detected with `errors.Is(err, context.DeadlineExceeded)` or `context.Canceled`.

## v3.2.0

### New

- `thing.Query` gains the remaining API parameters as options: `WithType` filters results by thing type, `WithVersions` populates `Versions` with each item's published editions, `WithMarketplace` populates `Marketplace` with current sale listings, and `WithComments` / `WithRatingComments` populate `Comments` with user comments or ratings, paged via `WithPage` and `WithPageSize`.
- `family.Query` accepts additional IDs after the family type, so several families can be fetched in one request.

## v3.1.0

### New

- `thing.Query` takes functional options; `thing.WithVideos()` sets `videos=1` and populates the new `Videos` field on `Item` with the community-submitted videos (title, category, language, link, poster, post date). Options apply to every batch when querying more than 20 IDs.

## v3.0.0

Module path is now `github.com/kkjdaniel/gogeek/v3`.

### Breaking changes

- **Context support**: every `Query` function takes a `context.Context` as its first parameter. Migration: `thing.Query(client, ids)` → `thing.Query(ctx, client, ids)`.
- **Mandatory authentication**: `NewClient` requires an `Auth` argument built with `gogeek.APIKey(...)` or `gogeek.Cookie(...)`. Migration: `gogeek.NewClient(gogeek.WithAPIKey(k))` → `gogeek.NewClient(gogeek.APIKey(k))`. `AuthNone`, `WithAPIKey`, and `WithCookie` are removed.
- **Credential getters removed**: `Client.APIKey()`, `CookieString()`, `AuthMode()`, and `Limiter()` are gone. Migration: use `Client.Prepare(ctx, req)` to apply auth and rate limiting to a raw request, and `Client.HTTPClient()` to send it.
- **Search signature**: the variadic exact flag is replaced by options. Migration: `search.Query(client, q, true)` → `search.Query(ctx, client, q, search.WithExact())`.
- **Option types renamed and validated**: `collection.CollectionOption` → `collection.Option` (same for `forum`), and options now return an error — out-of-range values (e.g. `collection.WithMinRating(11)`) fail with `gogeek.ErrInvalidOption` instead of being silently ignored.
- **`thing.Query` auto-chunks**: more than 20 IDs are split into sequential batches of 20 and merged; `thing.ErrTooManyIDs` is removed.
- **`request` and `testutils` moved under `internal/`**: they were only ever intended for GoGeek's own use.
- **Invalid `hot.Query` item types** now return `gogeek.ErrInvalidOption` instead of hitting the API.

### New

- Injectable HTTP client with a 30-second default timeout (`gogeek.WithHTTPClient`).
- Configurable rate limit and retry behaviour (`gogeek.WithRateLimit`, `gogeek.WithRetry`).
- 429/503 responses are retried with `Retry-After` support and exponential backoff with jitter; other non-200 statuses fail fast.
- New endpoint parameters, all verified against the live API:
  - `plays`: `WithPage`, `WithMinDate`, `WithMaxDate`, `WithID`, `WithType`, `WithSubtype`
  - `guild`: `WithMembers`, `WithPage`, `WithSort` (plus the `Members` roster on the model)
  - `thread`: `WithMinArticleID`, `WithMinArticleDate`, `WithCount`
  - `search`: `WithType`
  - `user`: `WithoutBuddies`, `WithoutGuilds`, `WithoutTop`, `WithHot`, `WithDomain`, `WithPage` (plus the `Hot` list on the model)
- Doc comments on all exported types; the revive `exported` lint rule is enforced.

### Removed dependencies

- `clbanning/mxj` — the fallback XML re-parser never fired against the live API.
- `uber-go/ratelimit` and `benbjohnson/clock` — replaced by `golang.org/x/time/rate`, whose `Wait(ctx)` is context-aware.
