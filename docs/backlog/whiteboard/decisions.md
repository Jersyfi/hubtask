# Decisions — the whiteboard, grown up

**For** the builder of a step J1 to J4 of [`build-plan.md`](./build-plan.md) §4, and later for a
maintainer who asks why the board behaves as it does. Each section is the specification of its
decision: what was decided, why, where it is built, the plan, the rules it changes, the tests that
prove it and what is still open.

The owner decided forty points on 2026-12-05 and accepted every proposal as it was last presented.
They are the rows of `build-plan.md` §11 and one point found that day (D-40). Each proposal was
researched one point at a time against the code of this branch. It was proven by probes on the
repository's code, by prototypes, and for seven decisions (D-01, D-16, D-32, D-33, D-34, D-38,
D-39) by a trial change in the running app. Where a trial changed a proposal, the section says so,
and the trial's result is what the owner accepted. The owner accepted one more point on 2026-12-06,
D-41, found by J2's screen review and proven by a trial in the running app. On 2026-12-07 the
owner accepted two more as proposed, D-42 and D-43, about the workspace's templates of stage I.

**Inside this concept** means the decision is built on this branch, in one of the steps below,
before the presentation. **A follow-up task** means nothing of it is built in this concept. Its
section holds the plan for the task, and an issue is opened for it when the concept's pull request
is opened. **Recorded** means the decision needs no build: its section and the build plan say what
holds.

| Step | What it holds | Decisions |
|---|---|---|
| J1 Decisions: server, files and limits | The server's limits, the conversion's refusals and readers, imported words and colours | D-01, D-02, D-03, D-04, D-05, D-06, D-17 (the grey bound), D-40 (the token's depth and the walks on production limits) |
| J2 Decisions: patterns across the product | Patterns every screen shares: a refusal's reference, a message's *Undo*, the words for removing, a read refused for a moment | D-11, D-16, D-18, D-40 (the app's retry and its message) |
| J3 Decisions: sessions | Private mode, presenting, the people present, the timer, versions brought back, a newer object, a slow connection | D-19, D-21, D-22, D-23, D-24, D-25, D-26, D-28, D-29, D-30 (the clear sign) |
| J3a Decision: a write the limiter refused | A change refused by the server's rate limiter, sent again by the engine in the order made | D-41 |
| J4 Decisions: the board on the screen | Comments' mentions, a large import on a tablet, cards in an export, pasted web addresses, a card's open mark, the board's focus and Tab | D-09, D-32, D-35, D-36, D-37, D-38, D-39 |
| J5 Decisions: templates | What a workspace template keeps: its own copies of office files, and no note private mode covers for the person saving | D-42, D-43 |
| Recorded, nothing to build | What the owner accepted as it stands, with the honest sentence where one was missing | D-10, D-15, D-20 (the risk, written now), D-27, D-31 |
| Follow-up tasks | Each a task of its own after this concept | D-07, D-08, D-12, D-13, D-14, D-33, D-34; the later parts of D-17 (the two hue boundaries), D-20 (the server's relay rule), D-30 (the live board kept on the device) and D-40 (fewer reads per hub) |
| K1 to K3 The concept round of feedback round 1 | Pen and marker, the board's background, Focus (`build-plan.md`, "Feedback round 1 — the concept round") | D-44 to D-61 |
| A1 to A4, B1 to B5 Feedback round 2 | Pictures in either light (the plate) and the board's colour (`build-plan.md`, "Feedback round 2") | D-62 to D-82 |

The owner asked, with D-10, to be shown the design system's workbench at the presentation.

**The concept round of feedback round 1.** The owner's findings F7, F8 and F9 asked for a concept
round on the pen and the marker, the board's background and a focus mode. The proposal held
eighteen choices, N-1 to N-18, each with its recommendation first. On 2026-12-09 the owner
answered "Release as proposed": every choice takes its first option. D-44 to D-61 record them, one
section each, in the order N-1 to N-18. The concept's part is [`README.md`](./README.md) §18, the
build-ready text `specification.md` §13 and `specification-client.md` §17, the steps K1 to K3 in
`build-plan.md`.

**Feedback round 2.** The owner asked where the board's colour is changed (finding F11) and, on the
proposal for it, for a study of one board seen by people in light and in dark (F12). The proposal
for F11 held thirteen choices, N-19 to N-31; the study for F12 eight, N-32 to N-39, and it named
the board's colour as its choice N-35. On 2026-12-14 the owner answered "Option 1 as proposed.
Option 2 and Option 3 can be deleted." Option 1 is the study's first model: colours stay names
that each person sees in their own light or dark tone, and a see-through picture gets a plate where
it would vanish for that person. Every choice takes its recommended option. D-62 to D-82 record
them, one section each, in the order N-19 to N-39.

The orchestrator reads "as proposed" as including the board's colour, because the study presented
option 1 with N-35 recommending it. That reading is recorded here and in D-78; **the owner may
overrule it**, and then D-62 to D-74 and package B fall away, D-53 stands again, and package A is
built alone. The concept's part is [`README.md`](./README.md) §19, the build-ready text
`specification.md` §14 and `specification-client.md` §18, the packages A and B in `build-plan.md`.

## D-01 Pictures on a large board load slowly and can block sign-in

**Decision.** A picture's download with a valid signed link no longer counts against the visitor's internet address. It counts against a bucket of its own link, at the anonymous rate, and against a download budget of the workspace the link names, kept apart from the workspace's other reads. A board hands over its pictures' download links in a few paged reads (`GET /whiteboards/{whiteboardId}/media`) instead of one record read per picture, and the app asks for that list again when it is refused for the moment. Both halves are built together; neither works alone.

**Why.** Each picture's bytes are fetched by a signed link that carries no bearer, so the server counts them in the anonymous bucket of the caller's address: `CredentialBucket` in `presentation/rest/RateLimit.go`, 60 a minute with a burst of 60 (`infrastructure/environment/EnvConfig.go`). The sign-in pages spend the same bucket. Every picture also needs one signed-in read of its record (`GET /media/{id}`), which mints a link valid for five minutes (`core/application/service/media/ReadMedia.go`). `make dev` raises the burst to 600 (`scripts/dev.sh`), which hid most of this.

A trial change in the running app, on production default limits, with a board of 480 pictures:

| | Today | With the decision |
|---|---|---|
| First opening, all pictures drawn | 428 s | 3.2 s |
| A fresh sign-in right afterwards, then the board | 427 s | 3.2 s |
| Five people behind one address at once | none finished in 480 s (about 100 of 480 pictures each) | all finished in 5–28 s |
| A stranger from another workspace signing in meanwhile | the sign-in page's `GET /meta/capabilities` was refused 429 | no refusal |
| A leaked picture link polled 100 times a second for 5½ minutes | – | served 360 times, refused 26,034 times; five colleagues still opened the board in 7–27 s |
| An invalid link hammered | – | served 0 times, refused 12,388 times |

The listing alone took 427 s (the address's wall stays) and the new download budget alone 145 s (the record reads are paced by the bearer's burst). The first trial run, without asking the list again after a 429, took 145 s: the page's own reads spend the bearer's burst of 60 at load and the list read lands in it. With the list asked again after its `Retry-After`, 3.2 s.

The link already names its workspace: the token is checked by an HMAC over purpose, workspace, object and expiry, without the database (`infrastructure/security/MediaToken.go`, `ValidateDownload`). So the limiter knows the workspace before any lookup, as the calendar feed's bucket keys on its token (`FeedBucket`, T-21). A shared workspace budget was rejected: one leaked link polled from many addresses would spend the workspace's API budget for the link's five minutes (modelled: openings from 16–20 s to 317–322 s). A per-link bucket at the anonymous rate bounds a leaked link to what a stranger's address may fetch today. Letting the browser cache the files was rejected: it does not help a first opening, and "Local storage is encrypted and discarded completely on sign-out" (`docs/architecture/offline-sync.md` §9 rule 6) would not hold for the browser's HTTP cache. On object storage the link points straight at the bucket (`IssueDownload` in `infrastructure/storage/S3Storage.go`), so nothing changes there but the listing, which still saves 480 record reads.

**Where.** Step J1 (server, files and limits).

**Plan.**

1. **Contract.** In `api/openapi.yaml`, add `get` to `/whiteboards/{whiteboardId}/media` (beside the existing `post`): `operationId: listWhiteboardMedia`, `x-hubtask-rest: generated`, `x-hubtask-cli: "whiteboard files"`; it takes `cursor` and the page size (at most 200, as the contract's cursor pagination names it) and answers a page of `MediaObject`, each carrying the `download` member `getMedia` answers today (the schema reused; additive only). Description: "The board's files with a download target each, so a client draws a board's pictures without reading each record. Needs read access to the board." Then `make generate` and `make api-client`. The generator also writes one row into `docs/audit/event-matrix.md`; through the catalogue the operation is on MCP, and `x-hubtask-cli` gives `hubctl whiteboard files <id>`.
2. **Limiter**, `presentation/rest/RateLimit.go`:
   - `MediaCapability func(*http.Request) (tenant string, token string, ok bool)`: ok only for `GET` on `APIBasePath+"/media/{id}:content"` whose `token` passes `ValidateDownload` (signature only: authentication, not authorisation, so rule 2 holds).
   - `CredentialBucket` takes it and answers the empty `Bucket{}` for such a request: a valid link no longer counts against the address.
   - `CapabilityBucket(perMinute, burst)`, keyed by `fingerprint(token)`, as `FeedBucket` is.
   - `MediaBucket(perMinute, depth)`, keyed `"media:"+tenant`, answering `Bucket{}` when `perMinute <= 0` (single mode sets no workspace budget).
   - An invalid or expired token stays in the address's bucket, so guessing costs what it costs today.
3. **Wiring**, `cmd/server/main.go` (the limiter chain): two `Limited` levels, `capability` (`cfg.RateLimit.AnonymousPerMinute`, `cfg.RateLimit.Burst`) and `media` (`cfg.RateLimit.TenantPerMinute`, `cfg.RateLimit.TenantDepth()`), inside `credential` and before `Authenticated`. The validator is the `MediaTokenIssuer` already built for the media door. No new environment variable. `gofmt` re-indents the chain (about 117 lines of diff).
4. **Query**, `db/queries/Whiteboard.sql`: `ListBoardFiles` stays (the export's, no paging). Add `PageBoardMedia :many`: the media ids of one board from `whiteboard_media`, `media_id > sqlc.narg('after')`, `ORDER BY media_id`, `LIMIT sqlc.arg('size')`. The tenant comes through the transaction wrapper (rule 3). No migration: the primary key `(tenant_id, whiteboard_id, media_id)` of `db/migrations/0242_whiteboard_media.sql` serves the keyset.
5. **Port and repository**: `PageBoardMedia(ctx, boardID, after, size)` on the board repository port (`core/application/repository/whiteboard/Boards.go`, beside `PlacedMedia`), implemented in `infrastructure/postgres/WhiteboardRepository.go`. The objects are read with the media repository's existing `FindMany` (the `MediaObjects` port in `core/application/service/whiteboard/Files.go`).
6. **Application**: a use case `ListWhiteboardMedia` in a new file of `core/application/service/whiteboard/`. It authorises as reading the board (the hub's read, as `GetWhiteboard` does), reads the page, and mints each READY object's download with `Transfers.IssueDownload(…, now+media.DownloadWindow)`. A PENDING object comes back without a target, as `GetMedia` returns it. Registered in the catalogue.
7. **REST**: the generated handler maps to the use case; `mediaResponse` is reused.
8. **Client**, `apps/webapp/src/lib/data/media.svelte.ts`:
   - When a board is entered (`apps/webapp/src/lib/whiteboards/stage/Stage.svelte`, beside `openBoard()`), read `/whiteboards/{id}/media` page by page; `READS_AT_ONCE` stays for file cards and other screens.
   - A list read refused with 429 is asked again after its `Retry-After` (the trial asked up to five times). This read goes through `engine.refresh` with no screen listening, so D-40's retry in the sync engine does not cover it.
   - A picture waits for the list while the list is pending instead of reading its own record (the trial still made 7–18 record reads per opening).
   - Keep each record and its target, and hand `PictureQueue` the address (`arrived`), so its `read(id)` is skipped.
   - When the board's addresses pass `expires_at` (five minutes), read the list again, not one record per picture. A single picture's target that cannot be had from the list falls back to today's record read.
   - `packages/sync-engine`: nothing new (a bearer read through `FetchTransport`).
9. **Locale keys**: none. No new words reach a person; the error codes exist.
10. **Documents**: `docs/architecture/security.md` §9 and `docs/architecture/multi-tenancy.md` §4 (see *Rules that change*); `docs/architecture/deployment.md` names the two new refusal levels; `specification.md` §6.8's last sentences of the second fix round rewritten; `specification.md` §4 lists the operation; `build-plan.md` §11's row is closed with this decision.

**Rules that change.**

- `docs/architecture/security.md` §9, row "Rate limits": "Per IP (unauthenticated), per token, per tenant; stricter for login, password reset, invitation, search and bulk; `429` with `Retry-After` and `RateLimit-*`". It gains: "A media download with a valid capability counts per capability and per workspace, not per address."
- `docs/architecture/multi-tenancy.md` §4: one sentence under the limits table saying the same.
- `docs/backlog/whiteboard/specification.md` §6.8: "What the client cannot change is the server's budget for downloads: each is anonymous and counts against the address's bucket (`build-plan.md` §11)." Rewritten: a download with a valid link counts per link and per workspace; the board's links come from its list.
- The contract gains `listWhiteboardMedia`; additive, nothing renamed or removed.

**Tests.**

- `presentation/rest/RateLimit_test.go`: `TestAValidDownloadDoesNotSpendTheAddressBudget` (a spent anonymous bucket still serves a valid `:content`); `TestAnInvalidDownloadTokenSpendsTheAddressBudget`; `TestOneLinkIsHeldToTheAnonymousRate`; `TestDownloadsDoNotSpendTheWorkspacesApiBudget`; `TestSingleModeHasNoMediaWall`; `TestASignInPassesWhileAPictureBoardLoads` (480 downloads, then an anonymous `GET` passes).
- `infrastructure/postgres`, Testcontainers: `TestPageBoardMediaPagesByKey` and the cross-tenant negative test `TestPageBoardMediaSeesNoOtherWorkspacesFiles`.
- `core/application/service/whiteboard`: `TestListWhiteboardMediaNeedsTheBoardsRead`; `TestListWhiteboardMediaMintsNoTargetForAPendingFile`.
- `apps/webapp/src/lib/whiteboards/media/pictures.test.ts`: a picture with an address from the board's list asks no record; the list refused with 429 is asked again after `Retry-After`; expired addresses read the list again.
- `apps/webapp/e2e/whiteboardmedia.test.mjs`: the forty-picture walk asserts one `/whiteboards/{id}/media` read per page and no `GET /media/{id}` for its pictures.

**Open.**

- Real separate network addresses were emulated through a trusted proxy (`X-Forwarded-For`), not run.
- Single mode (no workspace budget) and object storage were read in the code, not run.
- The board embedded in a page (`apps/webapp/src/lib/whiteboards/BoardView.svelte`) and the import preview (`apps/webapp/src/lib/whiteboards/chrome/ImportPreview.svelte`) did not get the listing in the trial; whether they take it is the builder's to settle and test.
- The trial paged in memory; the keyset query, its tests and every unit test above were not written then.
- Whether a stranger whose sign-in page lost `GET /meta/capabilities` ended with a working session was not checked beyond leaving the sign-in page.
- How often signed links leak in practice is not known; the per-link bucket bounds the damage whatever the rate.

**As J1 built it.** The contract takes the contract's own page parameters, `cursor` and `size` (`PageSize`), and answers through `mediaResponse` as `getMedia` does. The query is `PageBoardMedia` in `db/queries/Whiteboard.sql`, keyed by `media_id`, a deleted file left out; it joins the media objects in the same statement, so it is the media repository's (`BoardFiles.ListForBoard`, `infrastructure/postgres/BoardMediaRepository.go`), which holds the signed cursor every list uses (`api-guidelines.md` §4), rather than a method of the board repository followed by `FindMany`. `ListWhiteboardMedia` asks the `media:read` scope beside the board's read, as `getMedia` does, because it hands out the same capabilities; its projection is `getMedia`'s without `editable` (`media.ListedOutput`). `CredentialBucket` takes the `Capability` (`MediaCapability`; nil verifies none); the two levels stand after `public_network`, before authentication. In the client the listing is `BoardLists` (`apps/webapp/src/lib/whiteboards/media/pictures.ts`): a record asked while a list is read waits for it, and one the list does not hold is read by itself after it; an address of a listed file that no longer opens reads the list again once the list is a minute old (`LIST_FRESH_MS`), else its record. The stage and a page's embedded board (`BoardView`) list their board; the import's preview does not, as its files are placed on no board until it is put down. The tests are `presentation/rest/RateLimitMedia_test.go` (with `TestOnlyADownloadCarriesACapability`), `TestPageBoardMediaPagesByKey` and `TestPageBoardMediaSeesNoOtherWorkspacesFiles` in `test/integration/whiteboard_files_test.go`, `MediaList_test.go`, `pictures.test.ts` and the forty-picture walk of `whiteboardmedia`, whose first list read is refused 429 and asked again. The list's retry waits the answer's time spread over one to one and a half of it (`spreadAbove`, the sync engine's own), so that tabs refused together ask apart. The stage asks for its board's list while it is set up, before its pictures ask for their records, and the read leaves without holding up the first draw; it asks only for a board holding a file or a picture, since a first build listed every board it opened. The stage lists a board when it is opened and holds a file or picture then; a picture someone adds later reads its own record until the board is opened again. Asked after the first draw instead, the pictures had already read their own records (the walk `whiteboardmedia` counted 4). A download's link is verified once per request, by `rest.VerifiedOnce` in front of the credential level, and the three levels that ask for it read that verdict (`TestADownloadsLinkIsVerifiedOnce`); a first build verified it up to three times. A link longer than a token can be (`mediaTokenMaxLength`, 80 characters) is refused before it is decoded or signed again (`TestAMediaTokenLongerThanOneCanBeIsRefused`).

## D-02 "File too large" names a number without saying what it counts

**Decision.** The one refusal `whiteboards.convert_too_large` is split into two codes, so every door can name the limit with its unit. `whiteboards.convert_too_large` keeps `maximum` and always means bytes; a new `whiteboards.convert_too_many_parts` carries `maximum` as a count. A `unit` parameter beside `maximum` was not chosen.

**Why.** Today one code carries one number, `maximum`, which is sometimes bytes (a ZIP that unpacks past 128 MiB, `134217728`) and sometimes a count (an SVG of more than 200,000 elements, `200000`), and nothing in the answer says which. The web app therefore names no number, and a script or an agent gets a bare number it cannot read. Of the 14 places that raise `ConvertTooLarge` (`git grep ConvertTooLarge(`), 8 carry a byte bound and 6 a count. The repository's pattern is that the code fixes the unit, never a sibling parameter: across the API `limit_bytes` for sizes and `limit` for counts (`locales/en.json`); in this family `*_too_large` in bytes (`convert_file_too_large`, `scene_too_large`) and `*_too_many_*` as a count (`convert_too_many_elements`, `convert_too_many_files`); the web app formats by code in `IN_BYTES` and `IN_COUNTS` (`apps/webapp/src/lib/problem.ts`). The code is not on `main` yet, so the split breaks nobody now; after the release it would change what an existing code means (`api-guidelines.md` §8). Detail codes are not declared in `api/openapi.yaml`, and MCP and `hubctl` pass `detail_code` and `params` through, so no contract change and no new error page is needed. The choice follows a read pattern; the call sites and their units were counted by reading, and the sentences were not rendered in the running app.

**Where.** Step J1 (server, files and limits).

**Plan.**

1. **Domain**, `core/domain/model/whiteboard/Conversion.go`: `ConvertTooLarge(maximum int64)` stays, for bytes only (its comment says so). Add `ConvertTooManyParts(maximum int)`, answering `shared.ErrValidation.WithDetail("whiteboards.convert_too_many_parts")` with the parameter `maximum`. A table test for both in `core/domain/model/whiteboard/Conversion_test.go`.
2. **Adapter**, `infrastructure/boardfile/`: the six count sites switch to `ConvertTooManyParts`: in `Bounded.go` the bounds `MaxXMLAttributes`, `MaxXMLElements`, `MaxXMLParts` and `MaxZipEntries`; in `Package.go` `MaxPackageEntries`; in `Tldraw.go` `2 * MaxElements`. The byte sites stay (`Bounded.go`'s `readUpTo` and its other byte bounds, `Drawio.go`, `Json.go`, `Svg.go`), and `tooLarge(err)` in `Bounded.go` stays on `convert_too_large`, since it judges only a byte refusal. The assertions keyed on the code in `Converter_test.go`, `Drawio_test.go`, `Fuzz_test.go`, `Memory_test.go` and `Tldraw_test.go` assert the new code for each count case.
3. **Client**, `apps/webapp/src/lib/problem.ts`: `'whiteboards.convert_too_large'` enters `IN_BYTES` (`{ code: 'app.whiteboards.convert_too_large', params: ['maximum'] }`) and `'whiteboards.convert_too_many_parts'` enters `IN_COUNTS` (`['maximum']`).
4. **Locales**, `locales/en.json` and `locales/de.json`: `whiteboards.convert_too_large` and `app.whiteboards.convert_too_large` with `{maximum}`; `whiteboards.convert_too_many_parts` (the server catalogue's text for `hubctl` and other clients):

   | Code | en | de |
   |---|---|---|
   | `whiteboards.convert_too_large` (bytes) | This file, or a part of it, comes to more than {maximum} once unpacked, so it is not read. | Diese Datei oder ein Teil davon ergibt entpackt mehr als {maximum}; sie wird nicht gelesen. |
   | `whiteboards.convert_too_many_parts` (count) | This file is made of more than {maximum} parts, more than a whiteboard can read, so it is not read. | Diese Datei besteht aus mehr als {maximum} Teilen, mehr als ein Whiteboard lesen kann; sie wird nicht gelesen. |

5. **Documents**: `specification.md` §4.3's code table and §6.5's bounds table (see *Rules that change*); the sentence of `specification-client.md` that says `whiteboards.convert_too_large` "names no number" is rewritten; `build-plan.md` §10's row on a `TLDRAW` file's assets ("`convert_too_large`, with that bound as its `maximum`") names the new code; a §10 row names the new code as built differently from the released text.

**Rules that change.**

- `docs/backlog/whiteboard/specification.md` §4.3, the code table's row "`whiteboards.convert_too_large` | 422 | `maximum` | an archive or a compressed diagram yields more than its bound (§6.5)". It reads "`maximum` in bytes", and a sibling row follows: "`whiteboards.convert_too_many_parts` | 422 | `maximum` | a file or an archive holds more parts than its bound (§6.5): XML elements, attributes or parts, ZIP or package entries, the records of a `TLDRAW` file".
- `specification.md` §6.5, the bounds table: the rows "ZIP entries" and "XML" name `convert_too_many_parts` for their counts; "ZIP yield" and the row of a compressed diagram's inflate keep `convert_too_large`.
- No `AGENTS.md` rule, use case or contract text changes.

**Tests.**

- `Conversion_test.go`: both constructors and their parameters.
- `infrastructure/boardfile` tests: each count bound answers `convert_too_many_parts`, each byte bound `convert_too_large`.
- `apps/webapp/src/lib/problem.test.ts`: the test "a file refused as unpacking to too much shows no bare bound" is replaced, on purpose, by two tests: a byte refusal names "128 MB" in English and German, a count refusal "200,000" in English and "200.000" in German. The pull request names the replaced test and why.

**Open.**

- How `formatFileSize` (`apps/webapp/src/lib/i18n/bytes.ts`) writes 134217728 in German and English (MB or MiB, decimals) was read, not run.
- Whether `hubctl`'s own text output names a parameter's unit was not checked.

**As J1 built it.** As planned. `formatFileSize` writes 134217728 as "134.2 MB" and "134,2 MB" (decimal megabytes), not "128 MB": the client tests assert that. The released sentences of `specification.md` §4.3 and §6.5 and of `specification-client.md` §9.1 are not rewritten in place; `build-plan.md` §10 names each, and `specification.md` §6.8 has the note "As J1 built it".

## D-03 A file still being virus-checked is answered as "not found"

**Decision.** When someone converts their own upload that the installation's scanner has not cleared yet, the server answers `409 whiteboards.convert_file_held` ("still being checked, try again"), not `404 convert_file_not_found`. The caller's own infected upload answers the existing `422 media.infected`, and an unscannable one the existing `422 media.too_large_to_scan`. Another person's upload, in any state, still answers "not found".

**Why.** On an installation with a scanner every upload waits in `PENDING_SCAN`. The web app's import dialog reads the upload's state first and says "still being checked" with *Try again* (`apps/webapp/src/lib/whiteboards/import/flow.ts`), but no other door does: `hubctl whiteboard import` uploads, confirms and converts at once (`cmd/hubctl/Whiteboard.go`), so the use case's own story of a script bringing in sketches overnight fails with "There is no such upload of yours to read." The refusal comes from `read` in `core/application/service/whiteboard/Convert.go`, which checks `READY` in the same condition as ownership. Answering "held" leaks nothing: only the caller's own upload reaches that point, and the caller can read the upload's state anyway (`core/application/service/media/ReadMedia.go` answers the object with its status). A held file's download answers not found on purpose, because a download grant may be in anyone's hands; a conversion needs the owner's own identity, so that reason does not apply. 409 is "the resource's state stops this now" (`presentation/rest/Problem.go` maps the categories). The code is not on `main` yet, so the answer can change without breaking anyone. A probe with the package's own fake confirmed it: today the owner's held upload answers `NOT_FOUND whiteboards.convert_file_not_found`; with the change `CONFLICT whiteboards.convert_file_held`, another person naming it still `convert_file_not_found`, and the whole package's tests pass, `TestAConversionReadsNoUploadOfAnotherWorkspace` included.

**Where.** Step J1 (server, files and limits).

**Plan.**

1. **Application**, `read` in `core/application/service/whiteboard/Convert.go`: split the condition. Ownership, deletion and usage first (otherwise `fileNotFound()`); then the state: `PENDING_SCAN` answers `shared.ErrConflict.WithDetail("whiteboards.convert_file_held")`, `INFECTED` answers `media.Infected()`, `UNSCANNABLE` answers `media.TooLargeToScan()` (both in `core/domain/model/media/Object.go`), any other state that is not `READY` answers `fileNotFound()`. Add `convert_file_held` to the descriptor's refusals if it lists them.
2. **Contract**: `convertWhiteboardFile` in `api/openapi.yaml` already answers `4XX` with a Problem, so a 409 needs no new response. Its description gains one sentence (additive): "An upload of the caller's own that the installation's scanner still holds is answered `409` until it is cleared."
3. **`hubctl`**: `cmd/hubctl/Whiteboard.go` needs nothing; it prints the problem.
4. **Web app**, `apps/webapp/src/lib/whiteboards/import/flow.ts`: the state read before converting (`host.statusOf`) is replaced by reading the refusal: `detailCode === 'whiteboards.convert_file_held'` gives the failure `{ text: words.held, canRetry: true }`. `uploadStatusOf` and `FlowHost.statusOf` are removed if nothing else uses them, in their own commit.
5. **Locales**, `locales/en.json` and `locales/de.json`: `whiteboards.convert_file_held`: "This file is still being checked for malicious content. Try again once it is cleared." / "Diese Datei wird noch auf Schadsoftware geprüft. Versuch es erneut, sobald sie freigegeben ist." `app.whiteboards.import_held` stays as the dialog's wording. `media.infected` and `media.too_large_to_scan` keep their sentences.
6. **Documents**: `specification.md` §4.3 and §6.6 (see *Rules that change*). UC-CNV-11's checks do not change: check 10 is about another workspace's upload and still holds.

**Rules that change.**

- `docs/backlog/whiteboard/specification.md` §6.6, step 3: "object: the caller's own, READY, not deleted, else `convert_file_not_found`." New: "object: the caller's own and not deleted, else `convert_file_not_found`; then by its state: held by the scanner `convert_file_held` (409), infected `media.infected`, too large to scan `media.too_large_to_scan`, any other state but READY `convert_file_not_found`."
- `specification.md` §4.3, the code table's row "`whiteboards.convert_file_not_found` | 404 | — | the upload is not the caller's own, not READY, or deleted (an object of another person is answered as not existing, T-04)". It names the state answers instead of "not READY", and a row for `whiteboards.convert_file_held` (409) is added.

**Tests.**

- `core/application/service/whiteboard/Convert_test.go`: a table test "the caller's own upload answers by its state" (held: 409 held; infected; unscannable; pending: not found), and another person's view of each: not found.
- `test/integration/whiteboard_convert_test.go`: one case of the caller's own held upload against PostgreSQL.
- `cmd/hubctl/Whiteboard_test.go`: a 409 is printed with its code.
- `apps/webapp/src/lib/whiteboards/import/flow.test.ts`: the held case driven by the refusal; the tests of `uploadStatusOf` leave with it.

**Open.**

- `hubctl` against a running server with a scanner that holds files was not run.
- Whether an agent through MCP converts by `media_id` in practice (it can send `content` instead) is not known; the descriptor accepts both.

**As J1 built it.** As planned. `hubctl` prints the code's sentence from the catalogue, not the code itself, so `TestImportingAHeldFileSaysItIsHeld` asserts the sentence. `uploadStatusOf`, `FlowHost.statusOf` and the export of `mediaPath` left in a commit of their own.

## D-04 A damaged drawing file is imported as a note of raw code

**Decision.** A JSON drawing file that is cut off or damaged is recognised by the top-level members read before it stopped, as an XML file is recognised by its root element, and its reader refuses it `convert_file_malformed` naming the format. A text that does not begin like a drawing file still falls to the text rows and becomes notes, as today. Refusing every text that starts with `{` or `<` and does not read whole was not chosen, and the file's name is not used as a tie-breaker.

**Why.** A cut-off file of the formats `EXCALIDRAW`, `TLDRAW` or `JSON_CANVAS` is answered "Recognised from its content: Plain text" and becomes notes of its raw JSON, and the report names no failure. The cause is an asymmetry in the detector, `infrastructure/boardfile/Converter.go`: XML is decided by its root element alone (`detectXML`, `xmlRoot` in `Bounded.go`), so a cut `DRAWIO`, `OPML` or `FREEMIND` file is already refused as malformed; JSON is decided only if the whole document reads (`detectJSON`: any token or decode error answers "not JSON"). Refusing every `{` or `<` text that does not read whole refuses honest text: in the probe a note starting with `{` and an HTML fragment with a bare `&`. The file's name may not decide: UC-CNV-11 check 2 says kinds are "recognised from the content and not the file's name". A probe ran 22 files through the repository's real converter, today and with the change:

| File | Today | With the decision |
|---|---|---|
| `EXCALIDRAW` cut at 67, 76 and 4,000 bytes | Plain text, 4, 1 and 47 notes | refused malformed, naming the format |
| `TLDRAW` cut at 4,000 bytes | Plain text, 39 notes | refused malformed |
| `JSON_CANVAS` cut at 68 and 500 bytes | Plain text, 3 and 6 notes | refused malformed |
| `DRAWIO`, `OPML`, `FREEMIND` cut halfway; SVG cut | malformed | unchanged |
| `DRAWIO` cut inside its first tag (20 bytes) | Plain text, 1 note | unchanged |
| A valid drawing | read | unchanged |
| A `.txt` starting `{ this is my note …`; an HTML fragment with `&`; a `.md` starting `<details>`; a `package.json`; a code snippet; other JSON cut off | Plain text | unchanged |

`TestTheKindIsRecognisedFromTheContent` passes with the change. It keeps UC-CNV-11 check 2 and check 6 ("the report never claims what was not brought in").

**Where.** Step J1 (server, files and limits).

**Plan.**

1. **Adapter**, `detectJSON` in `infrastructure/boardfile/Converter.go`: a token or decode error inside the top level ends the walk (it is cut) instead of answering "not JSON"; `nodes` and `edges` record whether their value starts as a list; the decision runs on what was read. A top level that names `"type": "excalidraw"`, `"format": "hubtask.whiteboard"`, `tldrawFileFormatVersion` or `"nodes": [` before the cut is that format, and its reader refuses it `convert_file_malformed`. Trailing bytes after a complete object still answer "not JSON". One comment line: judged by the top level read before it stopped, as XML by its root.
2. **Fixtures**: the damaged files of the table above (12 bytes to 4 KB) as a new folder `infrastructure/boardfile/testdata/damaged/`.
3. **Client**: nothing. `whiteboards.convert_file_malformed` already says "This file cannot be read in this format: {format}." / "Diese Datei lässt sich in diesem Format nicht lesen: {format}." with every format's name.
4. **Documents**: `specification.md` §6.2 (see *Rules that change*).

**Rules that change.**

- `docs/backlog/whiteboard/specification.md` §6.2, the row "First non-space byte `{`: a JSON object whose top level has `format` = `hubtask.whiteboard`" and its four sibling rows: "a JSON object whose top level has" becomes "a JSON object whose top level, as far as it reads, has". One sentence under the table: "A document that stops reading is judged by the top-level members read before; its reader then refuses it `convert_file_malformed`."
- UC-CNV-11 does not change.

**Tests.**

- `infrastructure/boardfile/Converter_test.go`: rows in `TestTheKindIsRecognisedFromTheContent` (or a table test beside it) for each damaged drawing, answering `convert_file_malformed` with its format, and for each honest text, answering `PLAIN_TEXT`.
- The whole package (`go test -count=1 ./infrastructure/boardfile/`) and the fuzz targets `FuzzExcalidraw`, `FuzzTldraw` and `FuzzJsonCanvas` beyond their seeds (60 s each). A seed that expected a cut drawing to be text is changed on purpose and named in the pull request.

**Open.**

- The whole package and the fuzz runs with the change have not run; only the one detection test ran.
- A `DRAWIO`, `OPML` or `FREEMIND` file cut inside its very first tag (under about 20 bytes) still reads as text. Such a file holds nothing to import, so the rule is not extended to it.

**As J1 built it.** As planned; fourteen of the probe's files are in `infrastructure/boardfile/testdata/damaged/`. No fuzz seed expected a cut drawing to be text.

## D-05 A picture (SVG) exported from a full board cannot be imported again

**Decision.** When an SVG carries a board as the first child of its root, the importer decodes only up to that board's end and scans the rest of the file for picture tags alone. A full board's own SVG then comes back in, up to the upload limit. Every other SVG is read as today with today's bounds. Keeping the bounds and only telling people to use the package was not chosen.

**Why.** An SVG of 5,000 notes of about 800 characters has 395,000 to 1.25 million XML elements (measured by the independent review with the app's own `toSvg`, `build-plan.md` §11), and the importer refuses any XML of more than 200,000 elements before reading it (`MaxXMLElements`, `MaxXMLParts` in `core/domain/model/whiteboard/Conversion.go`; the count in `withinParts`, `infrastructure/boardfile/Bounded.go`). Recognising an SVG walks the same way, so a full board's SVG is refused before the reader sees that it carries a board. The same board exported as a package imports fine, and nothing in the dialog says so. UC-CNV-11 check 2 lists "Hubtask's own SVG" among what `convertWhiteboardFile` reads; today that holds only for small boards. The export writes the board first: `specification.md` §2.9 says the client's SVG export "writes, as the first child of the root" `<svg>` the board (`packages/whiteboard/src/svg.ts`). Of the drawing the reader needs only the pictures: each IMAGE's bytes come from the `<image data-hubtask-id=… href="data:…">` of its id (`infrastructure/boardfile/Svg.go`). Raising the bounds alone breaks the memory rule (each reader at most 8 times its bytes and 256 MiB in all, 4 times and 128 MiB at once, `infrastructure/boardfile/Memory_test.go`): the review measured 840 MiB allocated for a 30 MiB drawing. Carrying the pictures inside the board block would change the released file format and double the pictures' bytes. A probe with a generated SVG of the export's shape (standard library only):

| SVG | Size, elements | Every token decoded, as today | Decoded to the board, then a scan | The rule, 8 × bytes + 256 MiB |
|---|---|---|---|---|
| 5,000 notes, board first | 16.1 MiB, 175,024 | 72.1 MiB in all, 51.6 MiB at once, 160 ms | 22.7 MiB, 22.7 MiB, 44 ms | 384.6 MiB |
| the same with bold runs | 26.3 MiB, 500,024 | refused today; 136.8 MiB, 75.3 MiB, 301 ms with the bound lifted | 22.7 MiB, 22.7 MiB, 64 ms, all 20 pictures found | 466.5 MiB |
| the same, board last | 26.3 MiB, 500,024 | 136.8 MiB | no early stop: today's path | 466.5 MiB |

The 22.7 MiB is the board's own text and its decoding; it does not grow with the drawing. A 73 MiB SVG is past the 64 MiB upload limit whatever the reader does; only the package brings such a board back.

**Where.** Step J1 (server, files and limits).

**Plan.** No contract change, no migration; the bounds keep their values.

1. **Reader**, `readSvg` in `infrastructure/boardfile/Svg.go`:
   - `declaresTypes(data)` still runs over the whole file first, so `DOCTYPE` and `ENTITY` stay refused anywhere.
   - It checks whether the root's first child element is `metadata` holding `hubtask-board` in `urn:hubtask:whiteboard` (the namespace resolved as today by `spaceOf`).
   - If so, it decodes with `walkXML` over `data[:end]` only, where `end` is the byte after `</metadata>`, found by `xml.Decoder.InputOffset` on a decoder that stops there. The bounds are counted over that prefix (`budget.take(data[:end], false)`).
   - When the whole file is read, it calls a new function `pictureTags(data[end:], wanted map[string]bool, visit)`. It scans as `xmlBudget.take` does (comments, CDATA and processing instructions skipped; `startTag` for the end of a tag), decodes only a tag that starts `<image`, and keeps `href` for an id in `wanted`, the first one of an id. What it holds is bounded by the board, not by the file.
   - Any other SVG takes today's path unchanged.
2. `(*reading).svg` in `Svg.go` decodes the board before it asks for the pictures, so `wanted` is the board's IMAGE ids.
3. **Detection**, the XML branch of the detector in `infrastructure/boardfile/Converter.go`: a board-first SVG is recognised by the same prefix, so a large one is not refused while it is recognised.
4. **Client words**: none for the case that works. An SVG over the upload limit keeps the existing size refusal.
5. **Documents**: `specification.md` §6.5 and §6.8 (see *Rules that change*); `build-plan.md` §10 gains a row.

**Rules that change.**

- `docs/backlog/whiteboard/specification.md` §6.5, the XML row: "`DOCTYPE`/`ENTITY` refused before parsing; `xml.Decoder` with `Strict` and no `Entity` map; depth ≤ 64; ≤ 200,000 elements". It gains: "an SVG whose first child carries a board is decoded to the board's end and its drawing scanned only for `<image data-hubtask-id>`; the element bounds apply to what is decoded". It loosens no bound on what is decoded or held.
- `specification.md` §6.8: "Recognising an SVG and reading the board it carries walk the document without a tree." It stays true and gains "to the board's end".
- No `AGENTS.md` rule, contract or use case changes.

**Tests.**

- `infrastructure/boardfile/Memory_test.go`: `TestEveryXMLReaderStaysWithinItsMemory` gains an SVG of a carried board followed by 900,000 `<tspan>` elements at about 30 MiB, converted within 8 times its bytes and 256 MiB in all and 4 times and 128 MiB at once. `xmlShapes()` gains "a carried board, then a drawing past the element bound" (converted) and "a drawing past the bound, the board last" (refused `convert_too_large` under 1 MiB allocated, as today).
- `infrastructure/boardfile/Converter_test.go`: `TestAFullBoardsSvgComesBack` (the elements, the pictures by id); `TestAPictureTagInACommentIsNotRead`; `TestAPictureOfAnIdTheBoardDoesNotNameIsNotKept`; `TestADeclarationAfterTheBoardIsStillRefused` (`convert_file_unsafe`).
- `infrastructure/boardfile/Fuzz_test.go`: `FuzzSvg` gains a board-first seed.
- A round trip on `make dev`: the review's board of 5,000 notes with bold runs exported as SVG and imported through the dialog comes back with every note and picture.

**Open.**

- The repository's own walker was not run on the review's file, so its 28 times against the probe's 5 times is not explained. The decided reader does not depend on the element count either way.
- Whether SVGs saved again by other drawing programs keep the board as the first child was not checked. If they do not, they take today's path and are read as today.
- The memory test and the round trip above have not run.
- A sentence naming the package in the size refusal of a file past the upload limit was offered and not decided; it is not built.

**As J1 built it.** The prefix is found by a byte scan that allocates nothing (`boardFirst`), not by a decoder's `InputOffset`, so a hostile `metadata` past the bounds costs nothing before the bounds refuse it. The memory case is its own test, `TestAFullBoardsSvgStaysWithinItsMemory` (5,000 notes of 800 characters, then a drawing to 30 MiB: peak 43–45 MiB, 65 MiB in all, the drawing adding nothing), because `TestEveryXMLReaderStaysWithinItsMemory` expects every shape past the bounds to be refused. That test now holds a board-first SVG's board alone to the bounds, so its shape "a carried board and many images" is converted past the bounds, on purpose; `xmlShapes()` gained "a drawing past the bounds, the board last". The round trip on `make dev` did not run.

The drawing after the board is never decoded. What it may hold is anything: other elements, a second root, bytes that are not XML; nothing of it is trusted but the `image` tags, prefixed or not, whose `data-hubtask-id` names an IMAGE of the board, the first of each id. `pictureTags` reads such a tag's `data-hubtask-id` and `href` from its own bytes, without a decoder per tag; a tag without the id is passed over. An `image` tag of more than `MaxXMLAttributes` attributes is refused `convert_too_many_parts`, and a kept tag longer than a picture of the upload limit can be (its base64 and 64 KiB) is refused `convert_too_large`. A first build decoded every `image` tag with its own decoder and no attribute bound: a drawing of one `<image a="" …/>` of 30 MiB peaked at 752 MiB and allocated 1,540 MiB, 30 MiB of `<image/>` allocated 1,940 MiB. `xmlShapes()` holds both shapes after a board naming an IMAGE ("a carried board and one image of every attribute", refused; "a carried board and empty images", converted), and a third of escaped ids, which are unescaped without a decoder, so the scan runs in `TestEveryXMLReaderStaysWithinItsMemory`; at 24 MiB the first build held 728 MiB at once and 1,231 MiB in all for the one, 1,552 MiB in all for the other.

## D-06 Imported text is read as Markdown, and a link can hide where it leads

**Decision.** Three linked choices, taken together. The importer escapes the plain words of every format that does not mean Markdown, so a file's `a*b*c` stays `a*b*c`; Markdown files, the native file and the text notes of `JSON_CANVAS` keep their marks. A link's web address writes control, format and separator characters as visible `%XX` codes, as the app's own link dialog already does, and refuses them in the host name. The reference finder counts only unescaped brackets, so escaped text makes no hidden backlink.

**Why.**

- **Words.** A CSV cell `2*3*4 = 24` arrives as "2 *3* 4 = 24" with the 3 in italics; `- dash` becomes a bullet; `[x](https://…)` typed as plain text in a drawing becomes a live link. The same values pasted into the app stay as written, because the client escapes pastes (`wordsOfValue`, `packages/whiteboard/src/table.ts`); the server's readers do not. Every importer passes words through one helper, `(*reading).words` (`infrastructure/boardfile/Converter.go`), which only cleans and shortens. The HTML and rich-text readers write marks from structure (`Html.go`, `RichText.go`) but leave their leaf words unescaped, so a bold run holding `a*b` is stored as `**a*b**` and its marks break. Of the formats read, only Markdown files, the native file and `JSON_CANVAS` text nodes mean Markdown; the other formats' texts are plain words or HTML, and CSV is data only (RFC 4180 §2). `specification.md` §2.4 already holds the principle: "The client escapes only what would read as a mark", and the board's "reader never drops a character a person wrote that is not part of a mark this table names". A 30-line Go escaper per §2.4 was fed 22 samples (backslash paths, `C:\temp\*.log`, `snake_case`, `_x_`, code spans, HTML, headings, several lines) through the client's own reader (`docOfText`): all 22 read back as written, with no mark, link, chip or list.
- **Addresses.** `WebAddress` (`core/domain/model/whiteboard/Scene.go`) refuses only ASCII controls (through `url.Parse`) and ASCII whitespace; a probe showed it accepts U+0085, U+2028, U+202E (which turns the text after it around), U+200B and U+00A0. The importers use it to keep or drop a link. The app's link dialog already normalises every typed address through the browser's URL parser (`linkAddress`, `apps/webapp/src/lib/data/whiteboards.ts`), which writes those characters as `%E2%80%AE` and so on; only imports and API clients store them raw. In a host the WHATWG URL parser refuses U+202E, U+00A0, U+2028 and U+0085 outright, and silently drops U+200B, U+2060 and U+00AD, so `exa​mple.org` opens `example.org`. The URL Standard §4.8.3 says browsers decode percent-encoded bytes for display "unless that renders those sequences invisible"; Unicode UTR #36 §2.5 says "Never allow bidi override characters". Refusing such characters in every address was not chosen: a board that already holds one could then never be saved again.
- **References.** The pattern of `entry_references_of` (`db/migrations/0244_ci_reference.sql`), the same as `addressPattern` in `core/domain/model/reference/Reference.go`, knows no escapes. It serves entries' notes, comments, pages and boards. Text whose link label is empty (`[]` before `(hubtask:entry/…)`) creates a hidden backlink, including text a person types, which the client writes with an escaped bracket (`[\]` before `(hubtask:…)`). On 9 texts the decided pattern agrees with what the reader draws in all 9; today's pattern collects 4 texts the reader draws as plain text and misses 1 reference the reader draws (the label `a\]b` before `(hubtask:page/…#intro)`). Escaping words without this would still leave hidden backlinks.

**Where.** Step J1 (server, files and limits).

**Plan.** No contract change.

1. **Words, domain**, `core/domain/model/whiteboard/Conversion.go`, beside `CleanWords`: `PlainWords(words string) string`, the escaper of §2.4's escape row (`*`, `~`, `` ` ``, `[`, `]`; a `\` before an escapable character or at a line's end; a line-start `- ` and `<digits>. `). `ShortenText` leaves no odd backslash at its cut: escape first, then shorten.
2. **Words, readers**, `infrastructure/boardfile/`: a helper `reading.plainWords(raw, id)` = `words(domain.PlainWords(raw), id)`, used for the texts and frame names of `Excalidraw.go`; the labels without `html=1` and the page names of `Drawio.go` and `Diagram.go`; the frame names of `Tldraw.go`; the tree words of `OPML`, `FREEMIND` and `XMIND` (`Outline.go` takes the format; a Markdown list keeps `words`) and the sheet titles of `XMIND` (`Xmind.go`); values (`Values.go` and a table's cells); plain text; and the group and edge labels of `JsonCanvas.go`, not its text nodes. `Html.go` and `RichText.go` escape each run of leaf words with `PlainWords` before writing the marks around it. `Native.go` and `Markdown.go` do not change. The stored text grows by its escapes, which count toward the 2,000-character limit.
3. **Addresses, domain**, `Scene.go`: `NormalWebAddress(address string) (string, bool)` percent-encodes, outside the host, each rune of the Unicode categories Cc, Cf, Zs, Zl or Zp as its UTF-8 `%XX`, and answers false where the host holds one. `CheckScene`'s LINK branch stores the normalised address. `WebAddress` answers `NormalWebAddress`'s bool, so the importers' keep-or-drop follows. The client does nothing: `linkAddress` writes the same form. A Markdown link inside words is unchanged (stored raw, §2.4).
4. **References, migration**: a new forward-only migration with the next free number (`0471_reference_escapes.sql` on this branch today): `CREATE OR REPLACE FUNCTION entry_references_of` with a pattern that consumes an escape pair (`\` before a §2.4 character) as a match of its own and ignores it: `\\[*_~`\[\]()\\-]|(!?)\[((?:[^\]\\]|\\.)*)\]\(hubtask:([a-z]+)/(<uuid>)(?:#([A-Za-z0-9_-]{1,64}))?\)` with `WHERE m[3] IS NOT NULL`; the group numbers shift by one. It is safe for rolling updates: it only collects fewer false references and one more true kind. No backfill: a text's references are written again when the text is next written, as `0244` did. Nothing a person wrote changes.
5. **References, Go**: the same pattern in `addressPattern` (`core/domain/model/reference/Reference.go`); `Extract` skips matches without a kind.
6. **Locale**: `whiteboards.link_url_invalid` names its host case. en: "A web link needs an http or https address of at most 2048 characters, with no invisible characters in its host." de: "Ein Weblink braucht eine http- oder https-Adresse mit höchstens 2048 Zeichen, ohne unsichtbare Zeichen im Hostnamen." No new keys.
7. **Design brief**: the reference change reaches entries, pages and boards (work across two or more bounded contexts) and is a structural change; its brief stands in the draft pull request before it is built.
8. **Documents**: `specification.md` §2.4, §2.3 and §6.4's mappings (see *Rules that change*), and an "As built" note in §6.8.
9. **Before the address change ships**, a count only (rule 10), run on the owner's installation by its operator as the database owner; a count above 0 in the host is shown to the owner first. The expected count is 0, since the app's dialog normalises already:

   ```sql
   SELECT count(*) FILTER (WHERE e->>'url' ~ '[\u0000-\u001F\u007F-\u00A0\u00AD\u061C\u1680\u180E\u2000-\u200F\u2028-\u202F\u205F-\u206F\u3000\uFEFF]') AS any_place,
          count(*) FILTER (WHERE split_part(split_part(e->>'url', '://', 2), '/', 1) ~ '[\u0080-\u00A0\u00AD\u061C\u1680\u180E\u2000-\u200F\u2028-\u202F\u205F-\u206F\u3000\uFEFF]') AS in_host
   FROM whiteboard w, jsonb_array_elements(w.scene) e WHERE e->>'kind' = 'LINK';
   ```

**Rules that change.**

- `docs/backlog/whiteboard/specification.md` §2.4 names no rule for a file's words; it gains after the table: "A file's words that are not Markdown — every format but a Markdown list, the native file and a `JSON_CANVAS` text node — are escaped by the escape row, so they read as written; the marks a reader writes from a file's structure (HTML, rich text) are kept."
- `specification.md` §2.4, the reference row: "drawn as its chip; found by the reference trigger (`0220_entry_link.sql:116-131`)". New: "drawn as its chip; found by the reference trigger, an escaped bracket neither starting nor ending one".
- `specification.md` §2.3 or §2.7 for the LINK kind, and the rule of `WebAddress` in `Scene.go` ("http or https with a host, no whitespace, at most `MaxURLLength`"), gain: "an address's control, format and separator characters are written percent-encoded, as a browser writes them; in its host they are refused".
- `specification.md` §6.4: a note per reader that its words are escaped.
- No use case's *Goal* or *How to check* changes; no `AGENTS.md` rule or contract text changes.

**Tests.**

- `core/domain/model/whiteboard/Conversion_test.go`: `TestPlainWordsReadBackAsWritten` (the 22 samples); `TestAShortenedTextKeepsNoHalfEscape`.
- Each reader's table test gains "a file's `a*b*c`, `- x` and `[x](https://…)` arrive escaped": `Excalidraw_test.go`, `Drawio_test.go`, `Tldraw_test.go` (a bold run holding `*`), `JsonCanvas_test.go` (a text node keeps `**b**`, an edge label is escaped), `Values_test.go`, `Converter_test.go` (`OPML`, `FREEMIND`, `XMIND`, plain text, and a Markdown list keeping its marks).
- `packages/whiteboard/test/table.test.ts`: the same 22 samples read back as written through `docOfText`, so client and server stay one grammar.
- `core/domain/model/whiteboard/Scene_test.go`: `TestALinkShowsTheCharactersItHides` (U+202E becomes `%E2%80%AE`); `TestALinksHostHoldsNoInvisibleCharacter` (refused `whiteboards.link_url_invalid`); `TestASavedBoardWithSuchALinkStillSaves`.
- `core/domain/model/reference/Reference_test.go`: `TestAnEscapedBracketMakesNoReference` (the nine texts).
- `test/integration/whiteboard_words_test.go`: `TestTheTriggerSkipsAnEscapedReference`, a board holding the nine texts read back from `whiteboard_reference` (PostgreSQL's regular expressions are not Go's); the same for a page body beside the page tests in `test/integration`.

**Open.**

- The decided pattern has not run in PostgreSQL; the integration test settles it.
- Real boards holding such addresses were not counted; the query above is for the owner's installation.
- **Before D-06's address rule ships: the count of boards holding a link with an invisible character in its host** (build-plan §11's query, `boards_in_host` beside its `links_in_host`; step 9's `in_host` counts links, not boards, and both count a character in the `?query` or `#fragment` of a link without a path, so they are upper bounds), run on the owner's installation; it has not run, and the pull request's description names it as open. Such a link passed the old `WebAddress` and is refused by `NormalWebAddress`, so a board holding one is refused whole at its next save (`whiteboards.link_url_invalid` at `/elements/<i>/url`), until that link is corrected or removed. Whether the web app points the person at that link was not checked. A count above 0 goes to the owner before the rule ships, with build-plan §11's options.
- Whether the client should show the address of a Markdown link inside words percent-encoded is a separate client question, not studied.
- A `\` in an address is read by browsers as `/` for http and https, while Go keeps it; it is left as it is.
- OPML 2.0's own definition of `text` could not be read.

**As J1 built it.** The address part: `NormalWebAddress` encodes the characters of Cc, Cf, Zs, Zl and Zp outside the host, so a space in a path is now written `%20` instead of refused, as a browser writes it. `PlainWords` and the cut that keeps no half escape are in the domain with the 22 samples. The readers escape through `reading.plainWords` (clean, escape, shorten); OPML, FreeMind and XMind escape their node words where they read them, as `Outline.go` serves Markdown lists too. In `Html.go` and `RichText.go` `PlainWords` replaces the label escaper `linkLabel`, which escaped every backslash: a link's label and the address written as one are now escaped by the escape row too. `Html.go` escapes a label's words by whole lines once the spaces at the lines' edges are trimmed (`PlainWordsAmong`, the marks a tag writes left as written), not by its text runs: escaped by runs, `<p>a\ </p><p>b</p>` left a lone backslash before a line's end and a list's mark written across two runs (`1<span>. x</span>`) was not escaped (`TestALabelsWordsAreEscapedByTheirLines`). `RichText.go` still escapes by runs. The reader tests are one table, `infrastructure/boardfile/Words_test.go`, rather than a row in each reader's test; a text file's line starting `- ` makes the file a Markdown list (§6.2), so that row is not held for plain text. The migration is `0471_reference_escapes.sql`. The grammar had a third user the plan did not name, the web app's `referencesIn` (`apps/webapp/src/lib/data/links.ts`), which says it reads as the server does; it takes the same pattern. The tests of the nine texts are in `Reference_test.go`, `links.test.ts` and `TestTheTriggerSkipsAnEscapedReference`, which holds a board and a page body. The three read a backslash before a line end alike only since `0472_reference_any_escape.sql`: Go's `.` did not match `\n`, JavaScript's none of `\n`, `\r`, U+2028, U+2029, so the trigger kept a backlink `Extract` and `referencesIn` did not see; an escape is now a backslash and any one character in each dialect, and the tables hold twelve texts in `Reference_test.go`, thirteen in `links.test.ts` (U+2029 too) and sixteen in the integration test (four more on a label's bound). Left as they are: `publicPreviewOf` (`apps/webapp/src/lib/data/pages.ts`) and `articleText` (`apps/webapp/src/lib/portal/portal.ts`) match addresses to count or leave out what a page shows, not its references.

## D-07 A card of something in the trash says "not available to you", even to its owner

**Decision.** A reference to something in the trash (a card on a board, a chip in a page or an
entry) says *In the trash* to the people who could read it before it was trashed. Everyone else
keeps seeing "Not available to you". The answer of `references:resolve` gains an optional member
`unavailable_reason: TRASHED` for this; nothing else of the answer changes.

**Why.** Today `references:resolve` answers `available: false` and nothing more for "you may not see
it", "it is not there" and "it is in the trash" alike. The owner of a trashed board reads "Für dich
nicht verfügbar" on its card, although the trash shows it to them and they can restore it. The
resolver's comment says the three cases are one answer "so a reference never tells whether something
exists (UC-PLN-01 check 4)" (`core/application/service/work/Links.go`, `ResolveReferences`). That
check reads: "A link or a reference to an entry the reader may not see shows only 'not available to
you' - never its title, key or state". It is about readers who may not see the target, and they keep
today's answer. `GET /trash` already lists a deletion to whoever has READ on its place
(`core/application/service/work/ReadTrash.go`, `trashEntryPath`), and a restricted page only to the
people it admits. So telling exactly those readers on the card reveals nothing new. The contract
already has the pattern "a boolean, and an optional reason where it is false" (`cannot_add_reason`
in `api/openapi.yaml`). The change is additive on a released operation (`api-guidelines.md` §1, item 2:
"Additive changes … are compatible and need no new version"; §8). Keeping one sentence costs nothing, but it is false for the owner and hides the way back.

**Where.** A follow-up task of its own. Nothing of it is built in this concept; an issue is opened
for it when the concept's pull request is opened. It is a structural change (a new repository
method, a contract change to an existing operation, rows of three bounded contexts), so its design
brief stands in its draft pull request first. Until then every unavailable card says "Not available
to you".

**Built** in the concept "Open items", stage 5: `ReferenceTarget.unavailable_reason: TRASHED`, answered
to a reader who holds READ on the trashed place and, for a restricted page, is among its readers;
the card, the chip, the links list and the page say *In the trash*. The title, key and person of
the trashed object are not answered.

**Plan.**

1. Contract, `api/openapi.yaml`, schema `ReferenceTarget`: add
   `unavailable_reason: { type: string, enum: [TRASHED] }`, described as "Present where `available`
   is false and the reader may read the object's place: it is in the trash. Absent for an object
   the reader may not see or that is not there." The description of `references:resolve` gains one
   sentence. `make generate`, `make api-client`.
2. Port, `core/application/repository/work/Links.go`, interface `References`: a method
   `Trashed(ctx, refs []reference.Reference) ([]TrashedTarget, error)` that answers, for the ids
   among entries, hubs and collections, pages and whiteboards that are in the trash, their kind, id,
   hub id, collection id and what the trash's path needs for an entry.
3. Query, `db/queries/EntryLink.sql`: `TrashedReferenceTargets :many`, one `UNION ALL` over
   `work_item`, `container`, `page` and `whiteboard` with `deleted_at IS NOT NULL AND id = ANY(@ids)`,
   inside the tenant transaction (rule 3). Adapter in `infrastructure/postgres/LinkRepository.go`.
4. Application, `ResolveReferences.Execute` in `core/application/service/work/Links.go`: for the
   references that fall to `unavailable`, read `Trashed`, build each one's path by
   `trashEntryPath`'s rules (`ReadTrash.go`), ask `Reader.Permitted` with READ as the trash list
   does, and for a page also whether the page admits the reader, as `ReadTrash.go` does. Where
   allowed, add `"unavailable_reason": "TRASHED"`. Authorisation only here (rule 2). The comment on
   `ResolveReferences` is narrowed: the trashed case is told only to readers of its place.
5. Client, the four places that say "Not available": the board card
   (`apps/webapp/src/lib/whiteboards/stage/render/Card.svelte`), the reference chip
   (`apps/webapp/src/lib/entries/ReferenceChip.svelte`), the links list
   (`apps/webapp/src/lib/entries/LinksSection.svelte`) and a page's embedded cards
   (`apps/webapp/src/lib/pages/PageEditor.svelte`). Where `target.unavailable_reason === 'TRASHED'`
   they say the trashed words.
6. Locales, en and de: `app.links.trashed` "In the trash" / "Im Papierkorb" (chip, links list);
   `app.whiteboards.card_trashed` "In the trash" / "Im Papierkorb" (card).
7. Documents: UC-PLN-01's *Today* where it names the sentence; `specification-client.md`'s card
   section names the trashed words; `build-plan.md` §11's row is marked built.

**Rules that change.** None of a use case's checks: UC-PLN-01 check 4 concerns readers who may not see
the target, and they get today's answer. The code comment on `ResolveReferences` ("the three are one
answer, so a reference never tells whether something exists") is narrowed with the code. A contract
change that adds an optional member is not an item the owner decides under AGENTS.md, "What you do
not decide yourself"; it needs a design brief as a structural change.

**Tests.**

- `core/application/service/work/Links_test.go`, a table: an owner or reader of the place gets
  `TRASHED`; a reader without READ gets no member; a restricted page that does not admit the reader
  gets no member; a reference to nothing gets no member.
- A Testcontainers test for `Trashed` beside `test/integration/entry_link_test.go`, with a
  cross-tenant negative test: a reader of workspace B resolving workspace A's ids gets today's
  answer.
- The integration case that settles the risk: Anna trashes a board, a page and an entry and resolves
  them (each `available: false, unavailable_reason: TRASHED`); Bert, without READ on that hub,
  resolves the same ids and gets today's answer without the member.
- Unit tests of the four client places where each has one.

**Open.** The integration test above has not run; it is the proof. Whether pages and boards of a
trashed hub get their own `deleted_at` was not read (collections and entries do, by
`TrashCollectionsOfHub` and `TrashItemsOfCollections` in `db/queries/Trash.sql`). Whether
`PageEditor.svelte` draws its own unavailable words or uses `ReferenceChip` was not read.

## D-08 The automatic name of a version kept before a restore is stored in one language

**Decision.** When a person brings an older version of a board back, the version kept just before
carries a marker, `before_restore_of: <seq>`, instead of a stored sentence. Every reader's app words
it in the reader's own language and time zone. Versions already named by the old way keep their
names; there is no data migration.

**Why.** Today the client names the kept version in the restoring person's language and zone, for
example "Vor dem Zurückholen von 05.12.2026, 07:02" (`BoardStore.bringBack` in
`apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`, with
`t('app.whiteboards.before_restore', { when })`, through `apps/webapp/src/lib/whiteboards/restore.ts`).
An English colleague in another zone sees that German sentence as if someone had typed it. The name
is not decoration: `Snapshot` (`core/domain/model/whiteboard/Version.go`) folds a save into the last
version only `if last.Name == ""`, so without the name the save after the restore would overwrite the
kept state. A page's history already marks a restore with a number, not words:
`PageVersion.restored_from` in `api/openapi.yaml`, the column `page_version.restored` in
`db/migrations/0238_knowledge_page.sql`, and a page version carrying it is never folded into
(`core/domain/model/knowledge/Version.go`: `last.Name == "" && last.Restored == 0`). Retention thins
only unnamed versions (`db/queries/DocumentRetention.sql`, `d.name = ''`), so a marked version must
be kept too. The API returns codes and values and the client words them (`api-guidelines.md` §1, item 5: "No display text from the
server … codes and parameters only"; rule 8).
Doing it the page's exact way (marking the version the restore writes) would change the board's save
path, not only its naming; a reserved name token would put a code in a free-text field that every
door prints.

**Where.** A follow-up task of its own. Nothing of it is built in this concept; an issue is opened
for it when the concept's pull request is opened. It is structural (a migration on an existing
table, a contract change to an existing operation), so its design brief stands in its draft pull
request first. Until then the kept version is named in the restoring person's language.

**Built** in the concept "Open items", stage 5: `WhiteboardVersion.before_restore_of` (migration
0490), set through `nameWhiteboardVersion` where the server announces
`features.whiteboard_restore_marker`; a marked version is neither folded into nor thinned. The web
app still sends the restorer's words as the name beside the mark, because a server of the release
before folds an unnamed version; every reader's app words the mark itself.

**Plan.**

1. Contract, `api/openapi.yaml`: `WhiteboardVersion` gains `before_restore_of: { type: [integer,
   "null"] }`, "The version brought back right after this one was kept; null for others", not
   required. The body of `nameWhiteboardVersion` becomes a schema of its own, `WhiteboardVersionName`:
   `PageVersionName`'s `name` plus `before_restore_of: { type: integer, minimum: 1 }`. Pages keep
   `PageVersionName`. `make generate`, `make api-client`.
2. Migration, the next free number in `db/migrations/` (0454 at the time of writing):
   `ALTER TABLE whiteboard_version ADD COLUMN IF NOT EXISTS before_restore_of integer NOT NULL DEFAULT 0 CHECK (before_restore_of >= 0);`
   Expand only and safe for rolling updates: an old server ignores the column.
3. Queries: `db/queries/Whiteboard.sql` (list, read, set the marker); `db/queries/DocumentRetention.sql`,
   the whiteboard version's thinning, gains `AND d.before_restore_of = 0`; `db/queries/BackupExport.sql`
   and `db/queries/BackupImport.sql` carry the column, with
   `infrastructure/postgres/BackupExportTables.go` and `BackupImportTables.go`.
4. Domain, `core/domain/model/whiteboard/Version.go`: `Version.BeforeRestoreOf int`; `Snapshot` folds
   only when `last.Name == "" && last.BeforeRestoreOf == 0`. Table test in `Version_test.go`.
5. Application, `NameWhiteboardVersion` in `core/application/service/whiteboard/History.go`: an
   optional input `before_restore_of`, which must name a version of the same board (else the
   operation's existing not-found refusal); it sets the marker without touching the name, and the
   version's output answers it. Authorisation unchanged (WRITE_ITEMS).
6. Client: `restore.ts` marks the kept version instead of naming it, and `BoardStore.bringBack`
   passes the brought-back `seq`. `apps/webapp/src/lib/whiteboards/chrome/panes/HistoryPane.svelte`
   shows the version's name, or, where `before_restore_of` is set,
   `t('app.whiteboards.before_restore', { when })` with `when` the brought-back version's
   `created_at` in the reader's format, or the fallback where that version is no longer listed.
7. Locales: `app.whiteboards.before_restore` stays ("Before bringing back {when}" / "Vor dem
   Zurückholen von {when}"). New: `app.whiteboards.before_restore_earlier`, "Before bringing back an
   earlier version" / "Vor dem Zurückholen einer früheren Version".
8. Documents: the history section of `specification-client.md`; UC-CNV-06's *Today* if it names the
   stored name; `build-plan.md` §11's row marked built.

**Rules that change.** None of AGENTS.md, a use case's checks or a specification's rules. The
contract change adds an optional member to an answer and a request of a released operation; no field
is renamed or removed.

**Tests.**

- `core/domain/model/whiteboard/Version_test.go`: a marked version is not folded into.
- `core/application/service/whiteboard/Boards_test.go`, where `NameWhiteboardVersion` is tested
  today: the marker is set and answered; a `seq` of another board is refused.
- A Testcontainers test in `test/integration/`: the column through the repository; a marked version
  survives the retention's thinning; a cross-tenant negative test (workspace B cannot mark A's
  version).
- `apps/webapp/src/lib/whiteboards/restore.test.ts`: its "named" assertions become "marked". This is
  a test changed on purpose with the behaviour, named in the pull request.

**Open.** How many versions named the old way exist in installations is not measurable from here.
Whether `hubctl`'s version naming needs a written flag or the generated command carries the member
was not checked.

## D-09 A person without a display name is stored in a comment as words in the writer's language

**Decision.** When a person is named in a board comment before the writer's device knows that
person's name, the comment stores the mention as a link labelled `@` alone to `hubtask:person/<id>`, an `@` without words,
instead of the writer's "@Somebody in this workspace" in the writer's language. Each reader's app
words such a mention itself, and a rewrite of the comment keeps the mention.

**Why.** No account is ever nameless: `account.display_name` is `NOT NULL`
(`db/migrations/0001_init.sql`), every constructor goes through `accountDisplayName`
(`core/domain/model/identity/Invitation.go`), which falls back to the address's local part, and an
erased account gets a marker name. The nameless case is the writer's device: `accounts.nameOf`
(`apps/webapp/src/lib/data/accounts.svelte.ts`) is `undefined` until `/accounts:resolve` answers,
after a refused read, or offline. The composer then writes `t('app.people.unnamed')` into the body
(`CommentComposer.svelte` and, for a reply and a rewrite, `BoardComments.svelte`), so a reader whose
app does not know the person reads the writer's language. Readers already prefer their own
knowledge (`accounts.nameOf(part.person) ?? part.name`), and the server finds a mentioned person by
the address alone (the pattern in `core/domain/model/whiteboard/Comment.go`), so a link labelled `@` alone notifies
the same person. Changing the storage alone is not enough: a probe against the repository's own
`apps/webapp/src/lib/data/whiteboards.ts` showed that a rewrite of "Look", a link labelled `@` to one person, "and", and a link labelled
`@Bob` to another shows "Look @ and @Bob" and writes back "Look @ and" as plain words before Bob's
link, so the nameless mention is lost.
`mentionsBack`'s comment says so: "a person without a name is never found in words". With the
field showing the reader's word and the stored text written back, the body came back unchanged.
Waiting for the name before inserting the mention fails offline, the case that needs it most.

**Where.** Step J4 (the board on the screen).

**Plan.**

1. `apps/webapp/src/lib/data/whiteboards.ts`: `rewritable(body, wordFor: (person, stored) => string)`
   returns `named` entries `{ person, name: <the shown word>, stored: <the stored text> }`.
   `mentionsBack` matches by the shown word, no longer skips an empty stored name, and writes
   `mentionOf(found.person, found.stored ?? found.name)`. Rewrite the comment above `mentionsBack`,
   whose sentence "a person without a name is never found in words" becomes false.
2. `apps/webapp/src/lib/whiteboards/CommentComposer.svelte` and
   `apps/webapp/src/lib/whiteboards/BoardComments.svelte` (the reply and the rewrite): insert
   `@<nameOf, or the unnamed word>` into the field as today, but record
   `{ person, name: shown, stored: accounts.nameOf(person) ?? '' }`. `BoardComments.svelte` passes
   `(person, stored) => accounts.nameOf(person) ?? (stored || t('app.people.unnamed'))` to
   `rewritable`.
3. `openToYou` in `apps/webapp/src/lib/data/whiteboards.ts` words an empty name the same way.
4. `core/application/service/whiteboard/Comments.go`: the descriptor's sentence on a person named as a
   link labelled `@Name` to `hubtask:person/<id>` ("who reads the board is told") says that the name
   may be empty.
5. Neither specification has a section on a comment's stored mention (checked); the descriptor's
   sentence of step 4 is the place that names the stored form.
6. `docs/backlog/whiteboard/build-plan.md` §11, the row "A person without a name is stored in a
   comment in the writer's language": marked built.

No contract, server rule or migration changes: the server already reads the address only.

**Rules that change.** None.

**Tests.**

- `apps/webapp/src/lib/data/whiteboards.test.ts`: a mention whose name is unknown is stored as
  a link labelled `@` alone; a rewrite of such a body keeps the address; two nameless people in one comment come back
  in their order; `namesMe` finds a nameless mention.

**Open.** How often the writer's device does not know a chosen person's name in practice is not
measured; the picker lists people whose names are still being read (`PersonPicker.svelte`), and
offline is the case that was read.

**As J4 built it.** As planned. `rewritable(body, wordFor)` and `mentionsBack` carry a `Named` of
the shown word and the stored name; a `stored` left out stands for the shown word, so callers that
know every name pass none. A premise was short: the pane drew a stored mention as
`accounts.nameOf(person) ?? part.name`, so a person the reader's app does not know either would have
read as a bare "@"; it now falls back to `app.people.unnamed`, as the whiteboards' home does through
`openToYou`'s `wordFor`. The home prefers the stored name and asks the app only for an empty one.
The descriptor of `AddWhiteboardComment` says the name may be empty; the contract's own description
of the operation is not changed (no contract change, as decided). Tests: `whiteboards.test.ts`.
Not looked at on `make dev`: a device that does not know a chosen person's name could not be made
there without taking the accounts read away.

**Fixed after J4's review.** The note above said the home prefers the stored name; plan step 3 asks
it to word a mention as the pane does, and step 2's rule puts the reader's own name for the person
first. Both now take one rule, `mentionWord` in `whiteboards.ts`: the reader's app's name, else the
stored name, else `app.people.unnamed` (`whiteboards.test.ts`; the home and the pane word one body
alike). That the composer and the reply store an empty name was not walked; `whiteboardcards`, "a
person this device cannot name, chosen into a new comment or a reply, is stored as @ alone …", now
chooses a person whose account read fails on the network and asserts in both sent bodies a link
labelled `@` alone to `hubtask:person/<id>`.

**Fixed after J4's screen review.** On `make dev` a mention stored as `@` alone read "Somebody in
this workspace" to everyone, the mentioned person included: the pane and the home asked the
accounts batch for the comments' authors only, so the reader's app never learned the name of a
person who was only mentioned. Both now ask for the named people too, in the same batch
(`peopleNamed` in `whiteboards.ts`); no endpoint and no request per mention is added. Tests:
`whiteboards.test.ts`; `whiteboardcards`, "a person named only as @ in another's comment reads, in
the pane, …" and `whiteboardwork`, "the home words a comment's mentions stored as @ alone …", each
for an account read that answers (the name) and one that fails (the unnamed word); all four failed
on the build before. The client then read a person's address as any 36 hex digits and hyphens,
where the server takes only the UUID's 8-4-4-4-12 shape: a body such as `[@x](hubtask:person/`
followed by 36 hyphens, which the server stores as text, put that address into the batch, the
server refused the whole list, and every name of the pane and the home read as the unnamed word
for the session. The client's pattern (`MENTION` in `whiteboards.ts`, the only client pattern of a
person's address) now takes the server's shape, so such an address stays text. A taken-back
comment needs nothing: the server answers its body empty. Tests: `whiteboards.test.ts`
(`commentParts` keeps it as text, `peopleNamed` leaves it out; both failed before) and
`whiteboardcards`, "a comment whose person address is malformed reads as its words …", whose batch
read answers as the contract has it and refuses a list holding a non-UUID with 400 (failed on the
build before: no name showed).

## D-10 Design-system components changed inside this concept

**Decision.** The owner accepts the design-system changes this concept made, by kind: everything
`specification-client.md` §11.1 released; the changes whose only caller is the board; and the
changes to shared components that are fixes with a test. The one visible change to a shared
component, `ProgressBar`'s indeterminate look, is shown to the owner in the workbench at the
presentation, on a surface and a sunken background, light and dark, and in the entries' import;
the owner asked to see the workbench there. The §11 row lists every change, not five.

**Why.** `packages/design-system/AGENTS.md` asks the owner's word: "No component added or changed
as a side effect of other work. … a component an application needs is a design system task of its
own." The §11 row named five changes; `git diff origin/main...HEAD --stat --
packages/design-system` shows 80 files (+2,845 / −114 lines) in 83 commits since the base
`4ef5b1b9a`. Most of it is what §11.1 released (`Dock`, `CanvasIsland`, `SessionBar`, `ContextMenu`,
`SwatchGroup`, `CanvasPane`, `HandleSet`; `FloatingToolbar`'s `room` and overflow, `Tooltip`'s
`keys`, `MenuItem`'s `shortcut`, `ChoiceCards`' `picture`). Beyond §11.1, by kind:

- Board-only (one caller, the board): `SessionBar`'s `mode`, `room`, `rowWidth`, `width` and
  `element`; `CanvasPane`'s heading without a focus ring when its opening focuses it; the new
  `BarSeam` and `DrawnIcon`; `HandleSet`'s helper `handles.ts`; `SwatchGroup`'s ink; `IconButton`'s
  count; a `Tooltip` on a mark inside an SVG and the reason bubble (`reason.ts`, `_Reason.svelte`);
  `ChoiceCards`' small rows; `rowfit.ts` and the room-contained placement in `anchor.ts`; 28 icons
  (`scan`, `circle-help`, `file`, `file-image`, `a-large-small`, the align and distribute set,
  `bell-off`, `captions`, `corner-down-right`, `list-ordered`, `locate-fixed`, `lock-open`,
  `pen-line`, `presentation`, `rotate-cw`, `smile`, `spline`, the three text alignments); the
  tokens `sound`, `upload.least`, `handle.quick`, `line.thin`, `line.medium`, `line.thick`,
  `arrange.width`, `layout.tooltip.keyed` and `shadow.lift.near`, `far` and `carried`; the status
  lint counting an SVG fill as a surface; the token build writing the label hue table for the
  board file conversion (`build/formats.js`, noted in `packages/design-system/AGENTS.md`).
- Shared components, fixes with a test: `Dialog`, `Sheet` and `Drawer` close events; `HelpTip`
  opening again on a press or a key; `MenuItem` as `menuitemradio` and named groups (also in
  `Sheet`, through `overlay.ts`); `Toolbar` letting a menu inside it keep its arrows; `Popover` and
  `ContextMenu` focusing their first row without a ring when a pointer opened them; `TemplateCard`
  without `isChosen`; `LiveBlock`.
- Shared, visible on every caller: `ProgressBar`'s indeterminate bar in `--border-strong`,
  breathing from 0.75 (it was the accent tint from 0.45; 0.75 keeps 3:1, held by the contrast
  test).

`SessionBar` and `CanvasPane` have one caller each, so changing them is invisible elsewhere.
`ProgressBar` (29 uses in 23 files), `Dialog` (272 uses in 207 files), `Sheet`, `Popover`, the
`Menu` family and `HelpTip` are shared. Taking every change back would leave the board without what
it is built on; accepting all without a look would let a shared look change unseen. The
`CanvasPane` heading has `tabindex=-1` and is never a Tab stop, so WCAG 2.4.7 is not lost.

**Where.** Recorded in this concept's documents; nothing to build. The workbench is shown to the
owner at the presentation, the progress bar included.

**Plan.**

1. `docs/backlog/whiteboard/build-plan.md` §11, the row "Design-system components changed inside
   the concept": its measured cell lists every change by kind, as above, with the owner's word.
2. At the presentation (Z3): `make workbench`, `ProgressBar`'s stories in light and dark; the
   indeterminate bar in the entries' import (`apps/webapp/src/lib/entries/ImportDialog.svelte`)
   and the restore view (`apps/webapp/src/views/RestoreView.svelte`), on a surface and a sunken
   background. It holds if the bar reads as busy, not as empty or done.
3. The pull request's *Review* section records the owner's acceptance.

**Rules that change.** None. The rule in `packages/design-system/AGENTS.md` stands; this decision is
the owner's word it asks for.

**Tests.** None: nothing is built. The changes carry their own: `test/rowfit.test.js`,
`test/handles.test.js`, `test/tokens.test.js` (the sound tokens), `test/icons.test.js`,
`test/status.test.js`, `test/contrast.test.js` (the indeterminate bar's 3:1), `test/focus.test.js`;
`SessionBar` has four stories and the walk `whiteboardsession`; the `CanvasPane` heading the walk
`whiteboardcards`.

**Open.** The indeterminate `ProgressBar` was not looked at in the running workbench while the
decision was researched; that look is the presentation's. Whether earlier stage reviews showed the
shared-component fixes to the owner is not recorded. `SessionBar` exports three measurements
(`width`, `rowWidth`, `element`) so the board places it by its one-row width, and its stacking
arithmetic is inline in the component without a unit test, unlike `rowfit.ts`; not changed by this
decision.

## D-11 Every refusal ends with "Reference: <32 characters>"

**Decision.** A refusal says what was wrong and what to do next, and nothing else, when the app
knows the reason and words it: a refused file, a link that exists already, a cycle, a size or a
rate limit. The request's reference stays in the sentence only for a server fault or no answer, a
403 (which the administrator finds in the audit log), and a code this build cannot word. Everywhere
else it stands behind *Details for support* where the screen folds, and always in
*Help › Copy details*, which keeps the last five.

**Why.** Today every refusal with status 403 or 409 and above carries the 32-character reference
in its sentence, toasts included: `quotable(status)` in `apps/webapp/src/lib/problem.ts` is
`status === 403 || (status ?? 0) >= 409`, and the sentence is `app.problem_with_reference`
("{message} Reference: {request_id}"). So a person whose own file is refused reads a system
fault's number. The subject document says the opposite: `docs/architecture/user-experience.md`
§5.8, "A reference (`Reference: <hex>`) is behind *Details*, with *Copy*, never in the sentence."
The import dialog breaks §5.8 on its own: `ImportDialog.svelte` hands `rendered.message`, a string,
to `FailureNote`, and a string cannot fold. RFC 9457 §3.1 asks the same of `detail`: it "ought to
focus on helping the client correct the problem, rather than giving debugging information". The
reference stays reachable: `rememberReference` (`apps/webapp/src/lib/support.ts`) keeps the last
five for *Help › Copy details*, and `RenderedProblem.requestId` carries it for any fold. A probe of
today's `renderProblem` with the real English and German catalogues gave:

| Case | Today | Decided |
|---|---|---|
| 422 `whiteboards.convert_file_unsafe` | "… not read for safety. Reference: …" | "… not read for safety." |
| 409 `links.exists`, 409 `links.cycle`, 429 | with the reference | without |
| 403 `access.not_permitted`, 409 with an unknown detail code, 500, 503 | with the reference | with the reference |
| no answer | without | without |

A fold in every toast was not chosen: `Toast` has no *Details*, so that would be a design-system
change for every toast, and a 5xx in a toast would lose its quotable number on the screen.

**Where.** Step J2 (patterns across the product).

**Plan.**

1. `apps/webapp/src/lib/problem.ts`: replace `quotable(status)` with `quotable(error, code)`, true
   when `error.status === 403`; or `error.status >= 500` or `error.kind !== 'problem'`; or `code`
   is `errors.internal` or `app.something_went_wrong`; or `error.detailCode` is set and `code` is
   the category's (`errors.<code>`), so the detail was not worded. Call it in `renderProblem` with
   the chosen `code`. Rewrite the comment above that call ("A refusal or a failure the person may
   take to an administrator carries its reference in the sentence …") and the module comment to
   say this.
2. `apps/webapp/src/lib/problem.test.ts`: change the test "a refusal or a failure carries its
   reference in the sentence, so every screen shows it". 403 and 503 keep the reference in the
   sentence; a 409 `links.exists` and a 422 `whiteboards.convert_file_unsafe`, both worded in the
   catalogue, do not, and their `reference` field carries the id. Add: a 409 with an unknown detail
   code keeps it; a 429 `rate_limited` without a detail does not. The pull request names the
   changed test and its reason.
3. `apps/webapp/src/lib/whiteboards/import/flow.ts`: `Failure` gains an optional
   `problem?: Pick<RenderedProblem, 'message' | 'sentence' | 'code' | 'reference' | 'requestId'>`;
   the client's own failures keep `text` alone.
   `apps/webapp/src/lib/whiteboards/chrome/dialogs/ImportDialog.svelte` carries `problem: rendered`
   in the failure and renders `<FailureNote problem={shown.failure.problem ?? shown.failure.text} />`
   in both places, so a remaining reference folds behind *Details for support*.
4. No locale change: `app.problem_with_reference` and `app.error_reference` stay.
5. `docs/architecture/user-experience.md` §5.8, first bullet: one sentence added (step 1 under
   *Rules that change*).
6. `docs/backlog/whiteboard/build-plan.md` §11, the row "Every refusal in the import dialog ends
   with …": marked built.

**Rules that change.** `docs/architecture/user-experience.md` §5.8 keeps "A reference
(`Reference: <hex>`) is behind *Details*, with *Copy*, never in the sentence." It gains the
exception the code makes for a message that cannot fold: "A passing message cannot fold, so a toast
says the reference only for a server fault, a refusal the audit keeps (403) or a code the build
cannot word; *Help › Copy details* holds the last five."

**Tests.**

- `apps/webapp/src/lib/problem.test.ts`: the changed and the two added cases of step 2; the cases
  for 500 and for a 404's reference handed to the frame stay.
- `apps/webapp/e2e/whiteboardimport.test.mjs`, a walk: a stubbed 422
  `whiteboards.convert_file_unsafe` with a `request_id`; the failure's text matches no
  `/Referen[cz]/`, *Details for support* holds the id, and *Help › Copy details* lists it.
- `apps/webapp/e2e/failuredetails.test.mjs` (a folded 403) and `crashboundary.test.mjs` (a client
  crash) stay as they are. No walk asserts a reference on a 409, 422 or 429.

**Open.** Whether operators look up 409 and 422 refusals by their reference in the audit log is not
known; no use case says so. A probe without parameters rendered a literal `{format}` for
`convert_format_unsupported`; whether the server always sends `format` was not checked.

**As J2 built it.** As planned. The walk's stubbed 422 is in the test "a busy server is said with
Try again …" of `whiteboardimport`, which also opens *Help* and finds the id under *References* in
*Copy details*. By the rule of step 1 a 400 or a 404 with a detail code this build cannot word now
carries its reference in the sentence too, as a 409 does. A `grep` of the walks for "Reference:"
and "Referenz:" finds only `crashboundary` (a client crash, unchanged).

Where the reference stands depends on the surface, not only on the status. `renderProblem` decides
whether a refusal carries it at all (the rule of step 1); a surface that draws the rendered
problem with `FailureNote` or `FailureState` (`apps/webapp/src/lib/frame/`) folds it behind
*Details for support* whenever the problem has one, a server fault included: the trash page's 503,
a screen that could not be read, the import dialog. Only a surface that takes the sentence as a
string keeps it in the sentence: a message after a write (a toast), and a banner handed the
message alone. *Help › Copy details* holds the last five either way.

## D-12 Tab in a dialog stops once on nothing per round

**Decision.** The design system's modal dialogs, `Dialog`, `Sheet` and `Drawer`, wrap Tab and
Shift+Tab at their ends themselves. Focus then never leaves an open dialog: after the last control
Tab goes to the first, and Shift+Tab on the first goes to the last. The native `<dialog>` opened with
`showModal()` stays.

**Why.** Today Tab after a dialog's last control does not return to the first. The focus leaves the
document once per round (`document.hasFocus()` is false), and the next Tab brings it back. The
premise in `build-plan.md` §11, that the focus stops "on the page's `body`", is wrong: the document
loses the focus. In a browser it goes to the browser's toolbar; in the desktop shell (`apps/webapp/src/lib/platform/desktop.ts`), which wraps the web app, there is no toolbar and
nothing visible holds it. The components rely on the browser: `focus.ts` says "`Dialog` needs none of
this - a modal `<dialog>` is trapped by the browser", and `Sheet.svelte` and `Drawer.svelte` open with
`showModal()` too. `keptFocus` (`packages/design-system/src/focus.ts`) catches only focus lost to a
removed control. The WAI-ARIA APG modal dialog pattern says Tab on the last tabbable element moves
focus to the first inside the dialog, and Shift+Tab on the first to the last. WCAG 2.2 SC 2.4.3 asks a
meaningful order; SC 2.1.2 is met by Escape and the close control; neither requires nor forbids the
wrap. The WHATWG closed its request to let modal dialogs trap focus without a change, so the browser
keeps leaving. `inert` on the page behind a non-modal dialog behaves exactly like `showModal()`
(measured). A prototype in the walks' browser, tabbed eight steps each way, showed: today's dialog leaves
the document once per round in both directions; the native dialog with a hand wrap never leaves it;
an `aria-disabled` control stays a stop, as the design system wants. About 304 uses share the three
components (`<Dialog` 272 in 207 files, `<Sheet` 22, `<Drawer` 10, counted over `apps/` and
`packages/`), so the one change fixes all of them.

**Where.** A follow-up task of its own, a design-system task (`packages/design-system/AGENTS.md`: no
component changed as a side effect of other work). Nothing of it is built in this concept; an issue
is opened for it when the concept's pull request is opened. Until then every modal dialog keeps the
browser's behaviour.

**Plan.**

1. `packages/design-system/src/focus.ts`:
   - Add `wrapTarget(isBackward: boolean, index: number, count: number): number | null`, pure: the
     index to focus when Tab leaves the last control or Shift+Tab the first, `null` otherwise and for
     `count === 0`.
   - Add `tabbables(root)`: the existing `FOCUSABLE` list plus `summary`, `[contenteditable="true"]`,
     `audio[controls]`, `video[controls]` and `iframe`; only drawn elements
     (`getClientRects().length > 0`) not inside an `[inert]`; for radio inputs the checked one of a
     name, else the first.
   - Rewrite the comment above `FOCUSABLE`: a modal `<dialog>` keeps the focus inside the page, not
     inside itself, so the dialogs wrap Tab themselves.
2. `packages/design-system/src/Dialog.svelte`, `Sheet.svelte`, `Drawer.svelte`: on `keydown` of the
   `<dialog>` element, for `Tab` without Ctrl, Alt or Meta, compute `tabbables(dialog)` and the active
   element's index, ask `wrapTarget`, and where it answers, `preventDefault()` and focus the target.
   Skip when `event.defaultPrevented`, so a component inside that handles Tab itself (`MultiSelect`,
   the editor) keeps it. One sentence in `Dialog.svelte`'s head comment says why the browser's own
   behaviour is not kept.
3. `docs/design/design-system.md` §4 gets the rule (below).
4. `build-plan.md` §11's row is marked built, with the corrected premise.

**Rules that change.** `docs/design/design-system.md` §4, the overlays paragraph: "Focus is trapped
in a `Dialog` and returned to the trigger on close;" becomes "Focus is trapped in a `Dialog`, a
`Sheet` and a `Drawer`: Tab and Shift+Tab wrap at their ends, as the WAI-ARIA APG modal dialog
pattern says, so the focus never leaves one while it is open; it is returned to the trigger on
close;". The component change is a design-system change on the owner's word
(`packages/design-system/AGENTS.md`), which this decision gives.

**Tests.**

- `packages/design-system/test/focus.test.js`: a table test of `wrapTarget` (last to first, first to
  last backwards, the middle answers `null`, a single control stays on itself, none answers `null`).
- A new walk, `apps/webapp/e2e/dialogtab.test.mjs`: open *Help and shortcuts* and the board's import
  dialog in its failed state, press Tab and Shift+Tab twice round, and after each step assert
  `document.hasFocus()` and that `document.activeElement` is inside the open `dialog`; the same for a
  `Sheet` at 390 px.

**Open.** Only the walks' browser was measured; the other two browser engines are not installed for the walks here. Where
the stop goes in the desktop shell (Windows, Linux) and the mobile shells was not measured. Whether
any dialog holds a tabbable that `tabbables()` misses (an iframe, an editor's shadow root) is covered
by the walk for two dialogs only.

## D-13 An upload's progress is announced again and again

**Decision.** The design system's `ProgressBar` stops announcing its words as they change, for every
caller. The words stay beside the bar as plain text and are read where a screen reader reaches them.
Each screen says once, through the application's announcer, that a long job started and how it
ended; the screens that run jobs already do.

**Why.** `ProgressBar` draws `valueLabel` in `<span class="value" aria-live="polite">`
(`packages/design-system/src/ProgressBar.svelte`). While a file uploads in the board's import dialog,
a screen reader hears "2,1 MB von 8 MB", then the next amount, again and again; so do a backup, a
restore, an audit export and the entries import. On goal, portfolio, quota and backlog pages the same
region speaks when a value changes behind the person's back. Of about 29 uses, 17 pass `valueLabel`:
six run while someone waits (`apps/webapp/src/lib/entries/ImportDialog.svelte`,
`apps/webapp/src/lib/audit/ExportDialog.svelte`, `apps/webapp/src/lib/backup/JobProgress.svelte`,
`apps/webapp/src/views/RestoreView.svelte`,
`apps/webapp/src/lib/whiteboards/chrome/dialogs/ImportDialog.svelte`,
`packages/design-system/src/UploadField.svelte`), the rest show values that stand still. The running
screens already say start and end through the announcer, so the live words are the only thing that
speaks during a run. No walk or unit test reads the live span; the walks read
`getByRole('progressbar', { name })` and its value, which stay. WCAG 2.2's Understanding text for SC
4.1.3 gives a progress bar with intermittent announcements as its example, not every step, and
technique ARIA25 notes that the `progressbar` role is not a live region. Screen readers can follow a
bar's value by their own setting. `aria-valuetext` on `<progress>` could carry the words to the bar,
but no check showed a screen reader reads it there, so it waits for that check. Changing only the
board's import would fix one of 17 callers.

**Where.** A follow-up task of its own, a design-system task (`packages/design-system/AGENTS.md`: no
component changed as a side effect of other work). Nothing of it is built in this concept; an issue
is opened for it when the concept's pull request is opened. Until then the board's import dialog
announces the amount as it changes, as every other caller does.

**Plan.**

1. `packages/design-system/src/ProgressBar.svelte`: drop `aria-live="polite"` from the `.value`
   span. Rewrite the comment that begins "**The number is not the message.**": the sentence the
   caller writes is shown beside the bar and read where the reader reaches it; a start and an end are
   the caller's to announce, once (WCAG 4.1.3), never every step. The `valueLabel` prop's
   documentation, "Shown beside it and announced politely as it changes", becomes "Shown beside it,
   not announced."
2. `packages/design-system/src/UploadField.svelte`: rewrite the comment above its `ProgressBar`
   ("Politeness, the accessible name and the sentence are all its"). Check that each
   `<UploadField` caller in `apps/` announces the upload's end.
3. `apps/webapp/src/lib/whiteboards/chrome/dialogs/ImportDialog.svelte`: rewrite the comment "The
   amount sent is the bar's live value as it changes": the amount is shown, not announced.
4. `apps/webapp/src/lib/audit/ExportDialog.svelte`: its end is a success `Banner`, which carries
   `role="status"` (`packages/design-system/src/Banner.svelte`), so it is announced; nothing to add.
5. `docs/design/design-system.md` §4 gets the rule (below).
6. `build-plan.md` §11's row is marked built.

**Rules that change.** `docs/design/design-system.md` §4: "`ProgressBar` is the platform's
`<progress>`, because `style-src 'self'` refuses a width in an attribute; it has an indeterminate
case for a job that answers `progress: null`." gains: "The words beside the bar are plain text and
are not announced; the caller announces a start and an end, never each step." The component's
documented behaviour ("announced politely as it changes") changes with it, on the owner's word, which
this decision gives.

**Tests.**

- A source check in `packages/design-system/test/conventions.test.js` (or a new `progress.test.js`):
  `ProgressBar.svelte` holds no `aria-live`.
- The existing walks that read the bar by role and value (`whiteboardmedia`, `workflowsoff`,
  `whiteboardimport`, `goalswalk`) stay unchanged and must pass.

**Open.** No screen reader was run: whether the change is silent while focus is elsewhere and the
words are read where the reader reaches the bar is to be checked with a screen reader on macOS and one on Windows on the
workbench story `ProgressBar`. Whether screen readers read `aria-valuetext` on `<progress>` was not
measured. Whether every `UploadField` caller announces the upload's end was not checked one by one.

## D-14 A disabled button in an island looks pressed

**Decision.** An unavailable quiet (`subtle`) button loses its box: no fill and no edge. Its words
and glyph take a new semantic colour, `text.disabled`, held to 3:1 on every surface by a new contrast
role. Only the subtle tone changes; the primary, secondary and danger tones keep their sunken box.

**Why.** Today one disabled look serves every tone: `.button[aria-disabled='true'] { background:
var(--bg-surface-sunken); border-color: var(--border-subtle); color: var(--text-subtle); }`
(`packages/design-system/src/Button.svelte`; the same in `IconButton.svelte`). In light the sunken
grey (`#e2e6ef`) is almost the fill of a button being pressed (`#dde1eb`). In dark it is a
near-black well (`#05070d`) on the island (`#242b3e`), and the words stand out more than an enabled
button's: 8.84:1 against 8.57:1. An unavailable *Present* in the board's people island reads as the
active control, and so does every disabled subtle `Button` and `IconButton` in the product (at least
45 single-line call sites pass `disabledReason` to one). An unavailable control stays focusable and
explains itself by a bubble (`docs/design/design-system.md` §4, "A control that cannot be used
now"), so its words must stay readable; hiding it is for what the role forbids. WCAG 2.2 SC 1.4.3 and
1.4.11 exempt inactive components, so any floor is the design system's own. Comparable tools'
design systems give a quiet button no fill when disabled and fade its words; a fill marks
selection. A prototype with the built tokens and the component's rules measured, words against fill:

| State | Light | Dark |
|---|---|---|
| Enabled | 10.31 | 8.57 |
| Disabled today | 4.75 | 8.84 |
| No fill, `text-subtle` | 5.93 | 6.19 |
| No fill, `text.disabled` (`n-600` light, `n-550` dark) | 4.83 | 4.34 |

`text-subtle` alone is too close to an enabled button; `n-550`/`n-600` the other way round gives
2.92:1 in dark on the island, under 3:1. The proposed pair holds at least 3.87:1 on every surface in
both modes (light 4.83 surface and raised, 4.09 canvas, 3.87 sunken; dark 4.34 raised, 5.06 surface,
5.98 canvas, 6.20 sunken).

**Where.** A follow-up task of its own, a design-system task. Nothing of it is built in this concept;
an issue is opened for it when the concept's pull request is opened. Until then a disabled subtle
button keeps the sunken box.

**Plan.**

1. `packages/design-system/tokens/tokens.json`: add `semantic.light.text.disabled` =
   `{primitive.color.neutral.600}` and `semantic.dark.text.disabled` =
   `{primitive.color.neutral.550}` beside `text.subtle`, each with the description "The words and
   glyph of a quiet control that cannot be used now; faint, still at 3:1 on every surface." Run
   `make tokens`; `LabelTokens.go` does not change.
2. `packages/design-system/test/contrast.test.js`: a role `inactive` with a floor of 3:1, measured
   against `bg.surface`, `bg.raised`, `bg.canvas` and `bg.surface-sunken` in both modes; classify
   `'text.disabled': 'inactive'`.
3. `packages/design-system/src/Button.svelte`, after the all-tone disabled rule:
   `.button[data-tone='subtle'][aria-disabled='true'] { background: transparent; border-color: transparent; color: var(--text-disabled); }`
   Its specificity wins over the all-tone rule. One comment line says why the quiet tone has no box.
4. `packages/design-system/src/IconButton.svelte`: the same for
   `.icon-button[data-tone='subtle'][aria-disabled='true']` (`IconButton` writes `data-tone`, default
   `subtle`).
5. Stories: `Button.stories.ts` and `IconButton.stories.ts` gain "Subtle, unavailable, beside
   pressed" (default, pressed and unavailable in one row).
6. Documents: the rules below; `build-plan.md` §11's row marked built.

**Rules that change.**

- `packages/design-system/AGENTS.md`, "No colour pair below its floor": "`pnpm test` measures the
  WCAG 2.2 contrast of every declared pair in both modes — 4.5:1 for text, 3:1 for a control boundary
  and the focus ring." becomes "… — 4.5:1 for text, 3:1 for a control boundary, the focus ring and
  the words of a control that cannot be used now."
- `docs/design/design-system.md` §4, the paragraph "**A control that cannot be used now**", gains:
  "A quiet control that cannot be used now has no box; its words and glyph take `text.disabled`. A box
  is for what is pressed."

**Tests.**

- `packages/design-system/test/contrast.test.js`: the `inactive` role holds `text.disabled` at 3:1 on
  the four surfaces in both modes.
- A source check in `packages/design-system/test/conventions.test.js` (or a new test): the subtle
  tone's disabled rule in `Button.svelte` and `IconButton.svelte` sets no `background` but
  `transparent`.
- The owner looks at the stories in the workbench, light and dark.

**Open.** The real components after the change were not looked at; only a prototype with copied rules
was. Whether other components draw their own disabled box for a quiet look (`Dock`'s tools,
`MenuItem`'s rows) was not checked one by one.

## D-15 Where the board's toasts stand

**Decision.** The board's toasts stay where they stand: at the foot, centred above the dock, as
every board toast does. The toast after *Reveal* does not move to the top centre. Scene `session`
panel 9, which draws it there, is a cropped detail without the board's chrome.

**Why.** The product keeps toasts at one edge and moves the anchor by screen:
`apps/webapp/src/lib/frame/ToastStack.svelte` stands them at the bottom-end corner, raises them
above a phone's bottom bar or an open save bar, and on a board places them "centred above its dock
as scene board draws it: never over the dock or an island". The board's own scene sheet agrees:
`docs/backlog/whiteboard/mockups/board.css` sets `.toasts { … inset-block-end: 88px;
inset-inline-start: 50%; transform: translateX(-50%); }`, the 88 px the build uses. Panel 9 of
scene `session`, rendered at 1440, shows only the frame of notes, with no dock, no islands and no
session bar, so its top-centre toast is no placement against the chrome. The top centre of a board
belongs to `SessionBar` (`packages/design-system/src/SessionBar.svelte`, a `CanvasIsland` at the
top centre); a toast there would cover the timer and the vote during a session, which is when
*Reveal*'s toast appears. No specification places a toast; `design-system.md` G5 asks for "a
refused act as a toast with the reason" and names no place. Comparable tools keep one edge and
raise the message above a bottom bar, as Hubtask does. A toast stands 6 s (`--dur-dwell`), 8 s
when it offers *Undo* (`--dur-dwell-offering`), and is held while pointed at or focused (WCAG
2.2.1).

**Where.** Recorded in this concept's documents; nothing to build.

**Plan.**

1. `docs/backlog/whiteboard/build-plan.md` §11, the row "The toast after *Reveal* stands at the
   foot": closed as kept, with the reason.
2. `docs/backlog/whiteboard/build-plan.md` §8: a row for scene `session`, "The toast after
   *Reveal* stands at the foot above the dock, as every board toast does (`board.css`, scene
   `board`); panel 9 draws it at the top, a crop without the board's chrome, where the session bar
   stands." The builder of step J3 adds it with the session's other rows.
3. No code changes.

**Rules that change.** None.

**Tests.** None: nothing is built.

**Open.** A closing screen review is said to have seen a toast cover the lower rows of cards; its
note was not found in the repository, and the live board was not measured. The measure, if wanted:
on `make dev`, a board with a full frame at 1440 × 900 and 390 × 844, *Reveal*, and the toast's
box compared with the dock's and every `CanvasIsland`'s.

## D-16 A toast's Undo undoes the latest step, not the act it names

**Decision.** Each board message's *Undo* takes back the act the message names, wherever that act
stands in the board's history: the import put, an object removed, an import taken back, a version
brought back. Later work stays. A message whose act Ctrl+Z has already taken back closes by itself.
Ctrl+Z and the bar's *Undo* stay "your last change". A message offers *Undo* only if its act
really added a step to the history.

**Why.** Every board message with *Undo* calls the board's plain `undo()`
(`apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`), which takes back the newest step.
Measured on `make dev` at 1440 in German: a diagram file of 17 objects (the walks' fixture) brought in, a note put by `N`
and words typed into it; the message's *Undo* removed the typed words and left the 17 objects.
The rest of the product does what the message says: an entry's message takes back its own act
(`offerUndo` and `takeBack` in `apps/webapp/src/lib/entries/undo.svelte.ts`), and so does the
board's own *Make it a dependency* message (`links.remove(link)`). The frame's rule in
`apps/webapp/src/lib/frame/toasts.ts` says each message keeps its own way back: "a second deletion
must not take the first one's way back with it". P-04 (`docs/vision/principles.md`) is broken when
"a text promises an undo that does not exist". The board's history is a `Y.UndoManager` wrapped by
`BoardHistory` (`packages/whiteboard/src/scene.ts`); one chosen step can be undone by moving its
stack item to the top and calling `undo()`.

A trial change in the running app confirmed it, with a second person watching the same board live:

| Step | With the change | Today |
|---|---|---|
| after the import of 17 objects (board of 1) | 18 saved | 18 |
| a note put and words typed | 19 | 19 |
| the message's *Undo* | 2, the typed note kept, the 17 gone | 19, the words gone, the 17 kept |
| Ctrl+Z | 2, the words gone (the latest step) | 18 |
| Ctrl+Shift+Z twice | 19, words and import back | 19 |

The messages for a removal ("Taken off the whiteboard."), for the pane's *Take back* and for a
version brought back each took back only their own act and kept a note typed afterwards. A message
whose act Ctrl+Z had taken closed at once and did not come back after redo. The announcer said
"Undone." (`app.undo.done`). `whiteboardimport` (16), `undo` (5), `whiteboardcards` (75) and
`whiteboardwork` (22) passed with the change unchanged, since they use the message's *Undo* only as
the latest step, where both behaviours agree. The trial added one guard to the plan: the trial read
the newest stack item without checking that the act added it; a version brought back that equals
now, or a removal of nothing, adds no step, and the message would then name an older one.

What goes with the act: words typed into an imported note go with the import, as with the pane's
*Take back*; a line drawn from an imported note to an own note is hidden and comes back with redo.

**Where.** Step J2 (patterns across the product).

**Plan.**

1. `packages/whiteboard/src/scene.ts`, `BoardHistory`: a type `HistoryStep` (opaque), exported
   from `packages/whiteboard/src/index.ts`.
   - `mark(before: number): HistoryStep | undefined` answers the newest stack item, read after
     `stopCapturing()`, only if the undo stack grew past `before`, its length taken before the act;
     otherwise `undefined`.
   - `undoStep(step): boolean` finds the item, moves it to the top of `undoStack` and calls
     `undo()`; it answers `false` when the item is gone.
   - `holds(step): boolean`.
2. `apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`:
   - `undoStep(step)` with the guards of `undo()` (connecting, a version looked at). It announces
     `app.undo.done` ("Undone." / "Rückgängig gemacht."), not `app.whiteboards.undone`, whose text
     is "Your last change is undone.".
   - `remove()`, the import's put, `takeBackImport` and `bringBack` take the stack's length before
     the act and `history.mark(before)` after its closing `stopCapturing()`, and pass
     `undo: () => this.undoStep(step)`. Without a step the message offers no *Undo*.
   - The store keeps each offered message's step and, in the existing `history.observe` callback
     (it already hears `stack-item-added`, `stack-item-popped` and `stack-cleared`), dismisses
     each message whose step `holds()` no longer. This takes the place of `#importGone` for the
     put's message. A new board's first message (*Take back*) is unchanged.
3. No new locale key: `app.undo.done` is reused.
4. `docs/backlog/whiteboard/specification-client.md` §3.6: one sentence, "A message's *Undo* takes
   back its own step wherever it stands; Ctrl+Z takes the newest." §9.1's "and says it in a toast
   with *Undo*" gains "which takes back the put, wherever it stands".
5. `docs/backlog/whiteboard/build-plan.md` §11, the row "The put's toast undoes the latest step …":
   marked built.

**Rules that change.** None. UC-CNV-11 check 3 ("putting them on an open board as one step *Undo*
takes back") stays true, and the frame's rule in `toasts.ts` is followed, not changed.

**Tests.**

- `packages/whiteboard/test/scene.test.ts`: `undoStep` undoes only its own step after later steps;
  it answers `false` once that step is undone; redo brings both back; `mark` answers `undefined`
  when the act added no step.
- `apps/webapp/src/lib/whiteboards/store/placing.test.ts` (the store against a `Y.Doc`): the
  removal's and the put's message undo their own act after a later edit, and close once Ctrl+Z took
  the act.
- `apps/webapp/e2e/whiteboardimport.test.mjs`: the import, a note put by `N` with words typed, the
  message's *Undo*: the 17 objects are gone and the typed note stands.
- `whiteboardimport`, `undo`, `whiteboardcards` and `whiteboardwork` stay unchanged.

**Open.** A version brought back and then undone after later edits leaves the version's objects
removed and later additions standing; nothing is lost, as what stood before is kept as a named
version. On a board whose only version equals now, *Bring it back* changed nothing and its
message's *Undo* changed nothing visible in the trial; with the guard of step 1 that message offers
no *Undo*. After this, the import's message (*Undo*) and the pane's *Take back* do nearly the same
thing; they keep their words (D-18): one lives for the message's seconds, the other as long as the
pane.

**As J2 built it.** A premise was false: `placing.test.ts` tests the pure placing functions, and no
unit test drives `BoardStore`. The store's part is proven by a walk of `whiteboardimport` instead:
the import, a note put by `N` with words typed, the put's *Undo* (the nine objects gone, the typed
note kept), then a removal's message closed by Ctrl+Z; both parts fail on the build without the
change. `BoardHistory` gains `size`, the length `mark(before)` compares with. `#importGone` stays
beside the steps: after the pane's *Take back* the put's step is still in the history, and its
message, whose *Undo* would change nothing to be seen, still goes as before. `undoStep` runs the
manager with only its step on the stack and puts the others back: where a later own step changed
the same key (a version brought back twice, two recolours, two moves of one object), the step's
undo changes nothing, and from the top the manager went on to the later step in its place. Such a
step is dropped. A message no longer offers an *Undo* for it: `holds` and `canUndo` read the
manager's own rule (`redoItem` of yjs 13.6), under which a deletion is put back only where no later
value on its key stands that the manager would pass, so the message closes on the change that left
its step nothing to change, this person's or another's (scene tests for a version brought back
twice, two recolours, two moves and another's recolour; a walk of `whiteboardcards`, both failing
without it). `canUndo` over 500 steps and 5,000 objects, every step dead after another's restore,
takes 0.27–0.28 ms a call for steps of puts and 4.1–4.6 ms for steps of moves; with the rule before
J2's fourth fix round, which did not see a later value on a step's key, 0.24–0.25 ms and 2.6–2.9 ms.
Where each step's values were taken away by the step above (100 objects moved 100, 200 and 450 times
by this person, then by another), it takes 4.0–4.1, 2.5–3.2 and 6.7 ms a call; read down the stack step
by step, as the fourth round built it, 8.0–10.4, 35.3 and 203–211 ms. CPU time, the three builds
interleaved, twice, at a load average of 4.5–4.6 (`probe-cost.ts` and a probe of the chains). The
board's listeners hear nothing while the step runs alone and are told once afterwards, so every
other message whose step is still there stays open with its *Undo* (a scene test and a walk of
`whiteboardimport`, both failing without it). They also hear the manager's `stack-item-updated`:
an own change merged into the step being captured adds no step and can leave a message's step with
nothing to change (a scene test, failing without it). One event in the history reaches every
listener, where a check in the store would need a second path for own changes. §9.1's released
sentence is not rewritten; `build-plan.md` §10 names it, and §3.6 gains its sentence.
A step can name members of an object that no longer exist: this person's undone removal put a copy
back offline, another person put the same object on the same key, and the sync dropped the copy and
collected it with its members. The manager (yjs 13.6, `redoItem`) then throws on that step after it
has taken it off the stack, and changes nothing. `holds` and `canUndo` count such a step as one that
changes nothing, and `undo` and `undoStep` answer false, drop it, go on past it as past any step
that changes nothing, and tell the listeners; before, both the reads and the undo threw, and the
bar kept its last state. Three scene tests on that sequence fail without it; a replay of 1,000
random sequences of 22 acts by two devices, offline stretches among them, finds no throw and no
difference between what `holds` and `canUndo` answer and what the manager does. A replay of 3,000
sequences of 30 acts finds no throw and 5 sequences with a difference, all from two prefixes, of 26
and 29 acts, in which both devices edit, undo and redo apart and then sync: Ctrl+Z is offered and
the press changes nothing, or a message's step is held and its *Undo* changes nothing. The same
5 appear with the build without the catch for a step the manager cannot undo. The gap is left: it
needs long stretches of undo and redo by two people apart, and its effect is one press that does
nothing.

## D-17 Ten imported colours land on the wrong label colour

**Decision.** Two changes, in two places. Inside this concept, an imported colour is a grey only below the muted label colour's paper chroma (0.016, already in `LabelHues.gen.go`), not below the constant 0.04, so pale default fills keep their colour. In a design-system task of its own, each label colour gets the hue where its reading range starts, stored in the design system's tokens; today's midpoints stay but two: red to magenta moves from 5.9° to 12° (pinks become magenta) and amber to lime from 101.3° to 116° (yellows become amber).

**Why.** An imported hex colour takes the label whose ink hue is nearest (`specification.md` §6.4.0; `labelOf` and `nearestLabel` in `infrastructure/boardfile/Colour.go`). The ten label inks, in OKLCH from the light theme's `semantic.light.label.*.fg` (`infrastructure/boardfile/LabelHues.gen.go`): red 27.1°, orange 49.6°, amber 74.9°, lime 127.6°, green 152.2°, teal 200.1°, blue 254.9°, violet 300.3°, magenta 344.7°, slate 264.2° (the muted one). There is no yellow, pink, purple or brown label. Yellows lie at 96–110° (`#ffff00` at 109.8°), past the amber–lime midpoint at 101.3°, so they become lime, though the `TLDRAW` format's own colour table maps "yellow" to amber (`infrastructure/boardfile/Tldraw.go`): the importer contradicts itself. A comparable tool's default fills for blue, green and purple (`#dae8fc`, `#d5e8d4`, `#e1d5e7`) have a chroma of 0.028–0.034 and arrive as grey. Hue alone cannot tell every name apart: purple `#800080` and magenta `#ff00ff` share 328.4°, olive and yellow share 109.8°; a lightness-dependent rule was not chosen, since no imported file has shown the need. A probe ran the rule's code, copied verbatim, on 117 colours from two comparable tools' default palettes and the CSS named colours, the palette's own name as the truth:

| Rule | Right of 117 |
|---|---|
| Today | 98 |
| Nearest in OKLab to a label's ink or paper | 96 |
| Grey only below the muted paper's chroma | 103 |
| Hue ranges only | 105 |
| Both | 110 |

Run on the repository's own 88 colours (`commonColours` in `infrastructure/boardfile/Colour_test.go`), the grey bound alone changes none, and both together change exactly five: four yellows from lime to amber, and pink from red to magenta. Seven misses remain where hue alone cannot decide: the amber–orange border (CSS orange, two light oranges), purple and CSS violet, a green stroke and a dark brown. The hue ranges are a design-system token change, which `packages/design-system/AGENTS.md` keeps to a design-system task.

**Where.** The grey bound: step J1 (server, files and limits). The two hue boundaries: a follow-up design-system task of its own. Nothing of the boundaries is built in this concept; an issue is opened for it when the concept's pull request is opened.

**Plan.**

1. **Grey bound, inside the concept**, `infrastructure/boardfile/Colour.go`: in `labelOf` the grey bound becomes `mutedLabel().paperChroma` instead of the constant `greyChroma = 0.04`. The constant is removed, since nothing uses it then. The clause "unless it is as saturated as the muted colour's paper and would be the muted colour" goes with it, since the later `slate()` branch covers that case. The comment above `labelOf` is shortened to match.
2. `infrastructure/boardfile/Colour_test.go`: `commonColours` gains a comparable tool's six default fill and stroke pairs (blue, green, orange, yellow, red, purple) and the first shade of each family of another's palette.
3. `specification.md` §6.4.0 step 2 and a row in `build-plan.md` §10 (see *Rules that change*).
4. **Hue ranges, the follow-up design-system task**:
   - `packages/design-system/tokens/tokens.json`: each `semantic.light.label.<name>` gets an `$extensions` value naming the hue where its reading range starts: today's midpoints, with red at 12° and lime at 116°.
   - `packages/design-system/build/formats.js`: `goHuesFormat` writes it as a `from` field; `make tokens` regenerates `LabelHues.gen.go`.
   - `Colour.go`: `nearestLabel` becomes a lookup of the range that holds the hue.
   - `Colour_test.go`: `TestATieGoesToTheFirstLabelColour` is replaced by a test that every hue has exactly one label; `TestTheHueTableIsTheTokensOwn` covers the `from` values; the five rows above change, with the reason (the file's comment above `commonColours` says the hue decides).
   - Documents: `specification.md` §6.4.0 step 3; the line of `packages/design-system/AGENTS.md` that names "their hues for reading foreign files only"; `build-plan.md` §10.
5. No locale key and no contract change: the report's `colour_nearest` stays.

**Rules that change.**

- `docs/backlog/whiteboard/specification.md` §6.4.0 step 2, in this concept: "Chroma below 0.04 is a grey" becomes "Chroma below the muted label colour's paper chroma is a grey". `build-plan.md` §10 lists it as built differently from the released text.
- `specification.md` §6.4.0 step 3, in the follow-up: "Otherwise the token whose hue is nearest by circular distance; a tie goes to the first in `LabelTokens` order" becomes "Otherwise the token whose hue range holds it". The design system's tokens gain a reading range per label colour.

**Tests.**

- Inside the concept: `Colour_test.go`'s `commonColours` with the added pale fills, each answering its colour, and the 88 existing rows unchanged.
- In the follow-up: the five changed rows; every hue has exactly one label; the token table's `from` values are the tokens' own.

**Open.**

- The truth is the reading of each palette's own colour name; no survey of people was run.
- The boundary values 12° and 116° were chosen on this data set; the repository's 88 colours served as a second set, where the ranges move only the five intended rows. No third, untouched palette was run.

**As J1 built it.** The grey bound as planned. A premise was off: of the three pale default fills, blue (`#dae8fc`) arrived as slate, green and purple as grey. With the bound, the added rows answer blue, green, violet; the default green stroke `#82b366` stays lime and the orange fill amber, which only the hue ranges of the follow-up can change.

## D-18 Two different acts are both called "Zurücknehmen" / "Take back"

**Decision.** The product has one word per kind of removing act, written down as one rule in
`docs/design/voice-and-tone.md` §2. The import pane's *Zurücknehmen* / *Take back* stays: taking
back what one brought in is the same kind of act as taking back one's comment or vote. The keys
that break the vocabulary are fixed.

| Act | de | en |
|---|---|---|
| Undo a step or the act a message names | Rückgängig | Undo |
| Withdraw what you yourself put out (your comment, vote, reply, published page, import, handed-in week) | Zurücknehmen | Take back |
| End what was granted to another (an app's grant, a token, a provider) | Zurückziehen | Withdraw |
| Take a part out of what holds it, the thing not deleted (a row, a condition, a card off a board, a comment by a moderator) | Entfernen | Remove |
| Move to the one trash (restorable for 30 days) | In den Papierkorb verschieben | Move to the trash |
| Delete for good, after a confirmation | Löschen / Endgültig löschen | Delete / Delete permanently |
| Throw away unsaved changes | Verwerfen | Discard |

**Why.** On a board, *Zurücknehmen* / *Take back* stands on a comment's trash icon
(`app.whiteboards.comment_delete`), the vote bar (`app.whiteboards.vote_take`) and the import pane
(`app.whiteboards.import_take_back`). A count of the labels of up to four words in
`locales/de.json` found 6 that say *Zurücknehmen*, 11 *Zurückziehen*, 34 *Entfernen*, 18
*Löschen*, 11 *Verwerfen*, 6 *Rückgängig* and 8 for the trash in three phrasings. *Take back* is
already one kind of act, a person withdrawing what they put out: a page's comment, an article
published to a portal, a post's reply, a vote, a board comment, an import; the use cases say it so
(UC-CNV-09 check 3, UC-DOC-18 check 3). *Withdraw* is a second kind, ending what was granted to
another: an app's grant, a token, a preset, a provider, a retention rule. An entry's comment says
*Entfernen* (`app.comments.remove`) because an administrator may remove it too
(`apps/webapp/src/lib/people/CommentPanel.svelte`); a moderator removes, only an author takes back.
The keys that break the pattern: `app.time.take_back` says *Zurückziehen* in German and *Take back*
in English for handing back one's own week (UC-TIM-02), and so does its report
`app.time.taken_back`; the trash has three phrasings ("In den Papierkorb verschieben",
"In den Papierkorb", "In den Papierkorb legen"); the import's message says "vom Board genommen"
where `app.whiteboards.removed` says "Vom Whiteboard genommen.". P-12
(`docs/vision/principles.md`) is broken "when a person reads … two words for one thing";
`voice-and-tone.md` §2.3 says "What reads `Publish` reports `Published` afterwards". No proof was
needed: this is wording, and the counts were measured over both catalogues.

**Where.** Step J2 (patterns across the product). The keys outside the whiteboard are part of the
decision too; the owner's word covers them, and they land in the same step.

**Plan.**

1. Inside the whiteboard:
   - `app.whiteboards.import_taken_back` (de): "vom Board genommen" becomes "vom Whiteboard
     genommen": "{count, plural, one {# Objekt des Imports vom Whiteboard genommen.} other
     {# Objekte des Imports vom Whiteboard genommen.}}". English unchanged.
   - `app.whiteboards.trash`: "In den Papierkorb legen" / "Put in the trash" becomes
     "In den Papierkorb verschieben" / "Move to the trash".
   - No change to `app.whiteboards.import_take_back`, `comment_delete` or `vote_take`.
2. Outside the whiteboard:
   - `app.time.take_back` (de): "Zurückziehen" becomes "Zurücknehmen".
   - `app.time.taken_back` (de): "Woche zurückgezogen; sie ist wieder offen." becomes
     "Woche zurückgenommen; sie ist wieder offen."
   - `app.pages.to_trash`: "In den Papierkorb" / "Put in the trash" becomes
     "In den Papierkorb verschieben" / "Move to the trash".
   - `app.flow.action.trash_work_item` (de): "In den Papierkorb" becomes
     "In den Papierkorb verschieben".
   - `app.retention.action_trash` (en): "Move it to the trash" becomes "Move to the trash".
3. `docs/design/voice-and-tone.md` §2: a rule 2.7 holding the table above.
4. `docs/backlog/whiteboard/build-plan.md` §11, the row "Two acts named *Zurücknehmen*": marked
   built.

**Rules that change.** `docs/design/voice-and-tone.md` §2 gains rule 2.7, "One word per kind of
removing act", with the table above. It is new; no existing sentence changes.

**Tests.**

- The locale gates: `make gate-architecture` and `make locales`.
- Walks that find these words by role and name change with them: `whiteboardcards` (line 1332,
  "Put in the trash" in a board's menu while a version is looked at), `pagesspace` (lines 136, 150,
  199) and `posts` (line 747), each "Put in the trash" becoming "Move to the trash".

**Open.** The walks of the plan were found by `grep` only and were not run after a wording change.
The board's object menu says *Löschen* / *Delete* (`app.whiteboards.remove`) for an act that takes
an object off the board; under the vocabulary that act is *Entfernen* / *Remove*, but the scenes
draw *Löschen* (`docs/backlog/whiteboard/mockups/scenes-objects.js`, `scenes-reach.js`). The
decision did not settle this one label: it stays *Löschen*, the Delete key's word and the scene's,
until the owner says otherwise.

**As J2 built it.** As planned. One walk more than the plan names found the trash by "Put in the
trash": `whiteboardwork` (a board put in the trash from its menu); it says "Move to the trash"
now. The design system's workbench demo (`_PageHeaderDemo.svelte`) keeps "In den Papierkorb": no
design-system file changes in this step. The review found three more keys against rule 2.7, fixed
in English: `app.whiteboards.ungroup` and `app.shortcuts.board_ungroup` said "Undo the group" and
`app.whiteboards.ungrouped` "The group is undone.", lending *Undo* to an act that is no undo; they
say "Ungroup" and "Ungrouped." (German "Gruppe lösen" stays). `app.whiteboards.locked_detail` said
"removed" in English and "gelöscht" in German for the act the object menu calls *Delete* /
*Löschen*; English says "deleted" now, as the menu and the scenes do, while that label is open
above. `app.retention.action_hard_delete` said "Delete it for good"; it says "Delete permanently".
`app.approvals.state.withdrawn` (*Withdrawn* / *Zurückgezogen*) stays: an approval is withdrawn
when its entry moves on or goes to the trash (`core/domain/model/servicedesk/Approval.go`), not by
the person's own act, so *Take back* is not its word. The walks `whiteboardkeys` and
`whiteboardchoose` find the new words.

J2's fourth fix round, after the screen review: the English trash said "Delete for good"; its
button, dialogs and sentences say "Delete permanently" and "deleted permanently" now, as rule 2.7
and 2.3 ask (German "Endgültig löschen" already did). The retention screen said "remove" /
"entfernen" for what a rule does, though a rule archives, moves to the trash, anonymises or
deletes; it names those acts or says what the rule "acts on" / "wirkt auf", since *Remove* is kept
for an act that deletes nothing. The whiteboard's put and taken-off sentences that said "board"
say "whiteboard" / "Whiteboard", as the others of their family do.

## D-19 Private mode hides words on the screen only

**Decision.** Private mode stays a courtesy of the screen, as UC-CNV-05 already says; the words are
not withheld from the other devices. The honest sentence moves to where the people who write the
covered notes read it: an info mark in the session bar's private part, open to readers and writers
alike. Real withholding would be a concept of its own, only on the owner's word.

**Why.** A covered note's words are on every device and on the server: in the live document (`covered`
and `by` are live-only keys, `packages/whiteboard/src/scene.ts`), in the saved scene beside
`covered_by`, in each saved version, and in the column `whiteboard.search_words`
(`db/migrations/0469_whiteboard_words.sql`), which no query reads yet. UC-CNV-05, *Where it ends*,
says: "Private mode is a courtesy of the screen, not a secret." Check 6 asks only that "the pane says
the words are in the live board every participant holds". The honest sentence
(`app.whiteboards.private_honest`) stands in one place only, the session pane
(`apps/webapp/src/lib/whiteboards/chrome/panes/SessionPane.svelte`), which only a writer opens. The
participants see only the bar's "New notes are covered for others until someone reveals them."
(`app.whiteboards.private_bar_mine`, `chrome/SessionStrip.svelte`). Private mode exists against
anchoring, and the screen holds that; it fails only against a member who opens the developer tools,
and such a member may read the hub anyway ("No visitors by link"). Comparable tools document hiding
on the screen and promise no secret either. Real withholding (each maker's words encrypted with a
key the server hands out on *Reveal*) touches the contract, a migration and a merge rule, and
changes UC-CNV-05's *Where it ends*; it is about 15–20 commits. No proof was needed: the facts are
read in the code.

**Where.** Step J3 (sessions).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/chrome/SessionStrip.svelte`: after the private part's words (the
   `<span class="small">` with `app.whiteboards.private_bar_mine` / `private_bar_reader`), add an
   `IconButton` `info` (size `sm`, tone `subtle`, label `app.whiteboards.private_honest_open`). It
   opens the design system's `Popover` with `app.whiteboards.private_honest`, for readers and writers
   alike.
2. Locales, one key added: `app.whiteboards.private_honest_open`, en "What covering means", de "Was
   Verdecken bedeutet". `app.whiteboards.private_honest` stays as it is.
3. `apps/webapp/e2e/whiteboardsession.test.mjs`: in the walk that turns private mode on, a second
   context with read access opens the bar's info mark and reads the honest sentence.
4. `docs/backlog/whiteboard/specification-client.md` §10.2, "The honest sentence": add that it also
   stands behind the bar's info mark for everyone on the board. The sentence §10.2 quotes names "in
   search"; the shipped key does not, because nothing reads `search_words` yet. Correct §10.2's quote
   to the shipped words.
5. `docs/architecture/known-traps.md`: one entry. Once a board's words are searchable (UC-CNV-01
   check 25), the search leaves out other people's covered words, or the honest sentence names search
   again.
6. UC-CNV-05: no change. Check 7 stays met; more is shown than it asks.

**Rules that change.** None.

**Tests.**

- `whiteboardsession`: a reader opens the bar's info mark during private mode and reads the honest
  sentence.

**Open.** Comparable tools' documentation says nothing on whether their servers withhold the words, so
"they only hide on the screen" is not established; only "none promises more" is.

**As J3 built it.** As planned, with the design system's `HelpTip`, which is that `IconButton`
`info` (size `sm`, tone `subtle`) opening a `Popover`; no design-system file changed. The tip stands
after the private part's words for writers and readers alike. The walk of `whiteboardsession` that
covers notes has the reader open *What covering means* and read the sentence, then close it with
Escape. `specification-client.md` §10.2 quotes the shipped words and names the mark; `build-plan.md`
§10's row on the honest sentence says so. `known-traps.md` holds the search entry under "Clients".

**Seen on `make dev` (J3).** With private mode on, the owner (a writer) and Clara (a reader) each
have the mark in the session bar, at 1280 × 800 in English light and German dark and at 390 × 844
in German light and English dark; a click opens the sentence. Measured on Clara's screen, the bubble
stands within the window: 924–1260 px of 1280, 1004–1340 of 1440, 38–374 of 390. Scene `session`
draws the sentence in the pane, as before (`build-plan.md` §10). Nothing was left.

## D-20 Who may call everyone or announce a Reveal is trusted from the client

**Decision.** Inside this concept the client stays as it is, and the build plan states the
remaining risk in full, saving included. Afterwards, as a task of its own, the server's relay owns
each awareness client id for the connection that first sent it, stamps `writes` and `account` from
the connection's role and account, and drops a claim on another connection's id. Then "brings
everyone", "Revealed" and "saves" come only from someone the server knows may write, and nobody
speaks in another person's name.

**Why.** The server passes awareness on byte for byte: `presentation/realtime/Handler.go` refuses a
reader's document changes (`if !c.writable`) but relays a reader's awareness after
`Documents.Relayable` checks only its size. Three things trust a peer whose awareness says
`writes: 2`: *Bring everyone to me* and the *Reveal* toast (`summoner` and `revealer` in
`apps/webapp/src/lib/whiteboards/peers.ts`) and the choice of the saver, the writer with the lowest
client id (`isSaver` in `packages/whiteboard/src/saver.ts`). A probe with the repository's own
`LiveDocument`, `peersOf`, `summoner`, `revealer` and `isSaver` showed a reader's changed client
claiming `writes: 2` with client id 7: every writer followed the reader, every writer's screen said
"Revealed. Every note shows its words." while nothing was revealed, and `isSaver` was false for the
only real writer, so no writer saved while the reader was present. That is no loss: the server keeps
the live log and the next writer saves once the reader leaves (`owesSave`); meanwhile the saved
scene, its versions, exports by REST and the embed fall behind. The probe also showed a forged
entry for the writer's own id at a higher clock replacing the writer's own state: the live-document library's awareness protocol
applies a remote state for any client id at a higher clock, the receiver's own included. A check in
the client cannot help: the client knows only its own right to write (`board.writable`), and any
account id in awareness is the client's own claim; only the server knows which connection belongs
to which account and role (`connection.actor`, `connection.writable`). The relay cannot simply
strip `writes`, because one awareness message legitimately carries other devices' states: a device
answers a newcomer with the newcomer's state beside its own (`packages/editor/src/live.ts`). Who
can do this: only a member who may read the hub, with a changed client; the use case has no
visitors by link (UC-CNV-05, *Where it ends*), and the board's content stays safe. Moving the acts
into the document was not chosen: it puts passing acts into the permanent log and still leaves the
saver and the names forgeable. The relay rule follows rule 2: the application decides the role
(`Documents.Open` answers `Writable`) and the adapter applies it, as it already does for a reader's
update; AGENTS.md's Style section exempts authorisation and input from outside the process from "no
defence against a problem nobody has shown". The probe's model of the relay rule (in TypeScript;
the real change is Go): the reader reads as a reader, nobody is followed and no toast appears, a
forged call on a second writer's id and the overwrite of the first writer's state are dropped, the
writer saves, a real writer's call still brings the others, and a reader's answer carrying a
newcomer's state at its own clock still passes.

**Where.** Recorded in this concept's documents; nothing to build now. The server's relay rule is a
follow-up task of its own. Nothing of it is built in this concept; an issue is opened for it when
the concept's pull request is opened.

**Built** in the concept "Open items", stage 5: the relay owns each client identifier for the
account whose connection first sent it and stamps `account` and `writes`
([offline-sync.md](../../architecture/offline-sync.md) §13, *Awareness* of a whiteboard). The owner
table is each process's own, so one identifier is not unique across processes.

**Plan.**

Now, inside this concept:

1. `docs/backlog/whiteboard/build-plan.md` §11, the row "Whether a caller writes is read from
   awareness": its measured cell states the full risk (a reader's client that claims `writes` with
   a lower client id stops every real writer saving while it is present; any client can overwrite
   another's awareness state, its own receiver's included), and its proposal is the relay rule as a
   task of its own.

The follow-up task (a structural change: it needs its design brief in the draft pull request
first, because it changes the realtime adapter and the meaning of the awareness relay):

2. `presentation/realtime/Awareness.go` (new): decode and encode an awareness update of the live-document library's protocol
   (a varuint count, then per entry a varuint client, a varuint clock and a varstring of JSON);
   refuse a malformed one as `realtime.awareness_invalid`, the existing code
   (`core/domain/model/realtime/Document.go`); `stamp(state, writable, account)` keeps a
   whole-number `writes` of 2 or more for a writable connection and deletes it for a reader
   (corrected in J3, below), sets `account`, and changes no other field. The existing `Awareness` function
   in `presentation/realtime/Protocol.go` frames the relayed message and stays.
3. `presentation/realtime/Relay.go`: per document key (`relayKey`, already tenant and reference), an
   owner table `map[clientID]{conn int64, clock uint64}`. `Admit(tenant, ref, from, writable,
   account, payload) []byte`: an entry for an id owned by `from`, or unowned (then owned by `from`,
   at most 32 ids per connection), is stamped and its clock noted; an entry for an id another
   connection owns passes unchanged at a clock at or below the noted one and is dropped above it.
   Leaving releases the connection's ids. A message from the bus (another process) notes its owners
   as remote with their clock and stamps nothing, since the other process stamped it.
4. `presentation/realtime/Handler.go`, the `messageAwareness` case: the relayed message is
   `c.h.Relay.Admit(c.actor.TenantID, c.ref, relayID, c.writable, string(c.actor.AccountID),
   message.Payload)`, published only when anything is left. No authorisation is decided there:
   `c.writable` is the application's answer.
5. Client: no change. `peersOf` keeps reading `writes`; `account` is D-22's.
6. Documents: `docs/architecture/offline-sync.md` §13, the *Awareness* bullet;
   `docs/backlog/whiteboard/specification-client.md` §3.7's table (`writes` and `account` "set by
   the server") and §10.2 and §10.4 ("honoured from a writer the server stamped");
   `docs/architecture/security.md`, a line under the realtime door if it lists the doors' checks.
7. No contract change (`api/openapi.yaml` does not describe the socket's frames), no migration.

**Rules that change.** None now. With the follow-up: `docs/architecture/offline-sync.md` §13,
"**Awareness** - a cursor, a selection, a name - is relayed to the document's other connections in
the same process and, through `AwarenessBus`, to those on the other processes …", gains "The relay
owns each client id for the connection that first sent it, keeps `writes` only from a writable
connection and sets `account` from the connection, and passes another connection's state only at a
clock its owner sent." (corrected in J3, below)
`specification-client.md` §3.7, "A writer announces `writes: 2` in its awareness at connect", and
the table row "`writes` | `2` for a writer | — | at connect" say that the server sets it. These are
subject documents; the design brief shows the change to the owner.

**Tests.** None now. With the follow-up:

- `presentation/realtime/Awareness_test.go` (new): table tests for decoding, malformed input and
  the bounds.
- `presentation/realtime/Handler_test.go`, with a reader and a writer connected: a reader's
  `writes: 2` arrives without `writes` and with its account; a reader's entry for a writer's id at a
  higher clock is not delivered; an answer at the owner's clock is.
- A cross-tenant negative: the same document id under two tenants shares no owners.

**Open.** What parsing every awareness message costs the server is not measured (at most 16 KiB a
message, `MaxAwarenessBytes`, about one message per 50 ms per moving pointer). Whether a page's or
an entry's awareness (`EntryPresence` sends `account_id` itself) is stamped alike is not studied;
the relay rule applies to every kind of live document. A bug in the relay would drop presence for
everyone.

**Corrected in J3 (D-29).** Plan step 2's `stamp` and the sentence under "Rules that change" were
written while a writer announced `writes: 2` only. D-29 made `writes` the scene version a writer
saves and the saver the writer of the highest version (`packages/whiteboard/src/saver.ts`). The
follow-up's stamp therefore keeps, for a writable connection, the client's own `writes` where it is
a whole number of 2 or more, and deletes it for a reader; setting 2 would make a newer writer an
older one. D-29 also widens the risk accepted above: until the follow-up is built, any client that
announces a higher `writes` - a forged one, as no honest client of this release does - becomes the
saver, and every writer of this release stops saving while its title says "Saved"; where an object
of a newer kind holds a writer's save, its note names that client as the one who saves. The
decision above stands as the owner took it.

The follow-up alone does not close this part. The relay keeps `writes` for every writable
connection, so any writer with a changed client can still announce a huge `writes`, become the
saver and stop every other writer saving while it is present, unless the relay caps the number.
The follow-up's plan therefore gains a proposal, not built: step 2's `stamp` keeps a writer's
`writes` only up to the scene version the server saves (2 today, the version `Boards.go` names in
`whiteboards.scene_version_old`) and deletes a higher one. During a rolling update a process of
the older release would cap a newer writer to its own version; the design brief weighs that. The
cap narrows the risk and does not close it: at equal `writes` the saver is the writer with the
lowest client id (`isSaver`), and a client chooses its own id, so a writer's changed client that
announces the capped version under a client id lower than the other writers' still becomes the saver and stops the
other writers saving while it is present. No proposal closes that part yet.

## D-21 Others get no sign that someone is presenting

**Decision.** While someone presents, the others see it: the presenter stands first in the people
island, ringed in their colour with the `presentation` glyph at the corner; their row in the list says
"presents" with *Follow* emphasised; each device says once, politely, "{name} presents." No banner and
no request to follow are added.

**Why.** Every device already knows who presents: the presenter's awareness carries
`presenting: { frame }` (`apps/webapp/src/lib/whiteboards/store/presence.svelte.ts`, `peers.ts`). But
nothing on the others' screens says so; the only sign is the trail, drawn only while the presenter's
pointer moves (`specification-client.md` §10.5). Neither §10.3 nor scene `present` gives the others a
cue. Comparable tools mark the presenter's face and make following one act from there. Everything
needed exists: the island's *Follow* and "You follow {name}" with *Stop*, the person's colour
(`peerColour`, `apps/webapp/src/lib/data/whiteboards.ts`) and the design system's `presentation` icon
(`packages/design-system/src/icons/base.ts`). `AvatarGroup` draws no mark, and changing it would be a
design-system change that needs the owner's word (`packages/design-system/AGENTS.md`); the board
therefore draws the presenter's `Avatar` before the group with its own CSS. A banner would be a
second place for the same fact and competes with the session bar on a phone. A prototype on the
design system's tokens showed the island at 1440 and 390, light and dark; in it the next face
overlapped the ringed one, which the real `AvatarGroup` avoids ("the first person has to be on top").

**Where.** Step J3 (sessions).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/store/presence.svelte.ts`: `presenter = $derived(...)`, the peer
   whose `presenting` is set. In `changed`, when a peer's `presenting` turns from absent to a frame,
   say `t('app.whiteboards.presents_note', { name: firstName(peer.name) })` through the announcer,
   once per start (a `Set` of the ids seen presenting).
2. `apps/webapp/src/lib/whiteboards/chrome/PeopleIsland.svelte`: when a presenter exists, draw a
   `<span class="presenter" data-peer={peerColour(id)}>` with `Avatar` (size `sm`) and `Icon`
   `presentation` (size `xs`) before the `AvatarGroup`, which gets the others. The board's CSS draws
   the ring in the label's `fg` and the badge by `data-peer`, with no inline style. The `VisuallyHidden`
   list says "{name}, presenting". In the list the presenter's row comes first, with a second line
   `app.whiteboards.presents` and *Follow* as `tone="primary"`.
3. Locales: `app.whiteboards.presents` en "presents", de "präsentiert";
   `app.whiteboards.presents_note` en "{name} presents.", de "{name} präsentiert.";
   `app.whiteboards.presents_one` (the accessible list item) en "{name}, presenting", de "{name},
   präsentiert".
4. With D-22: once people are merged by account, *Follow* on a presenter follows the view that
   presents, before the view that moved last.
5. `specification-client.md` §10.3: a bullet "**The others** see the presenter first in the island of
   who is here, ringed in their colour with the presentation glyph, and 'presents' with *Follow* in
   its list; each device says '{name} presents.' once". `build-plan.md` §8 names the difference from
   scene `present`, which stays as released.

**Rules that change.** None. No design-system component changes; the mark is the board's own CSS
around the existing `Avatar`.

**Tests.**

- `apps/webapp/src/lib/whiteboards/peers.test.ts`: the presenter is read from `presenting`; a
  malformed `presenting` is not.
- `whiteboardpeers`: B sees A first and named as presenting in `[data-board-here]`, the list row says
  "presents", and *Follow* sets "You follow A".

**Open.** Whether a participant notices the mark without a message was not tested with people. The
built island at 1440, 820 and 390, light and dark, and what a screen reader says were not looked at;
only the prototype was.

**As J3 built it.** A premise was false: the design system's `Icon` has the sizes `sm` and `md`, no
`xs`; the badge draws `Icon` `sm` inside a span at `--fs-050`, which the icon's `em` size follows.
`presenterOf` and `startedPresenting` (`peers.ts`) are pure, so the unit tests hold them: the
presenter is the person one of whose views says a frame, a frame that is no string makes none, a
turned frame is no new start, a start after a stop or a leave is said again. A presenter with two
views is followed to the view that presents (D-22's `followedView`). The ring and the badge are
`box-shadow` and a background in `--peer`, which `data-peer` sets per label in the island's own CSS;
the badge's glyph is `--text-inverse`. With a presenter the group holds two faces before its
overflow, so three faces stand as before. The presenter's *Follow* is primary only while not
followed and then carries no `aria-pressed`: `coherence.test.ts` holds that a pressed toggle never
turns primary (WB-2). Followed, the row shows the pressed toggle every row has, and the focus moves
onto it. `whiteboardpeers` asserts the presenter's face first, the
accessible list "Ada Lovelace, presenting, Sven Roth", "presents" in the first row with *Follow* in
the primary tone, "You follow Ada" and the view at hers, and "Ada presents." heard once across a
frame turned.

**Seen on `make dev` (J3).** Amelia presenting, seen by the owner at 1280 × 800 in English light
and German dark: her face first, ringed in her colour with the glyph at its corner; the list names
her first with "presents" and *Follow* as the primary act; "Amelia presents." was said once. The
look found one defect: the list ran 27 px past its popover, its *Follow* and the sentence on
following cut at the edge, as it took the island's `white-space: nowrap`; fixed, the walk asserting
that nothing runs past the list. Presenting was not started from a phone in the look, so the phone's
list of a presenter was not seen; scene `present` gives the others no cue (`build-plan.md` §8).

**Fixed after J3's recheck.** The presenter's badge covered the second initial, worst on a phone:
it is 12 px (`--sp-150`) and stands outside the face's bottom-end corner, 8 px (`--sp-100`) out as a
button's count stands out of its corner, and the next face keeps 12 px away. `whiteboardpeers`
measures it at 390 clear of the initials.

**Fixed after J3's third recheck.** "{name} presents." waited for one's own account and was never
said where the account was not answered. It now waits only while the account is read, and is said
once the account is known or its read has ended without one (D-22's note).

## D-22 One person with two tabs is listed twice

**Decision.** A board's awareness carries the person's account id, and the board lists people, not
tabs: the people island, its accessible list and the count of writers show each person once however
many tabs or devices they have, and one's own other tabs are left out. Following a person follows the
view they moved last. A merge by display name is rejected, as it would join two people of one name.

**Why.** One account in two tabs shows "AH AH" in the people island, and a screen reader hears
"Amelia Hughes, Amelia Hughes" (`build-plan.md` §11, measured by the screen review). The vote's "x of
y" counts writers' tabs (`chrome/SessionStrip.svelte` and `chrome/panes/SessionPane.svelte`,
`presence.peers.filter((peer) => peer.writes)`), while the vote itself is per account. A probe on the
repository's own `peersOf` with one's own state, two tabs of one writer and one reader answered
`["Amelia Hughes","Amelia Hughes","Sven Roth"]` and a writers' count of 3 where 2 people write; with
`account` in the states and a merge by account, it answered each person once and a count of 2.
Awareness carries no account today (`specification-client.md` §3.7; the board sends `name` and `view`,
`BoardCanvas.svelte`, and `writes`, `BoardStore.svelte.ts`). Sending it discloses nothing new: every
object's maker `by` in the live document is that account id and reaches every device, readers
included, and the saved scene carries `covered_by`. The product already does this for an entry's
presence (`apps/webapp/src/lib/entries/EntryPresence.svelte` sends `account_id`;
`apps/webapp/src/lib/entries/presence.ts` reads "one row per person however many tabs they have
open"). The saver stays per client, and *Bring everyone to me* still moves every tab, which is right.

**Where.** Step J3 (sessions).

**Plan.**

1. Contract: none; awareness is not in `api/openapi.yaml`.
2. `apps/webapp/src/lib/whiteboards/BoardCanvas.svelte`: the awareness becomes `{ account:
   actor.account?.id, name: …, view: … }`. Until the account is known it is sent without one and set
   by `setLocalStateField('account', …)` when it arrives, as `store/sessionstate.svelte.ts` already
   waits for the account.
3. `apps/webapp/src/lib/whiteboards/peers.ts`: `Peer` gains `account?: string`; `peersOf` reads a
   string of at most 64 characters, otherwise none. A function `peopleOf(peers, ownAccount)` answers
   `Person { key, account?, name, writes, views: Peer[] }`: the key is the account, or
   `client:<id>` without one; one's own account is left out; a person writes if any view writes; their
   view is the newest view's.
4. `apps/webapp/src/lib/whiteboards/store/presence.svelte.ts`: `people = $derived(peopleOf(this.peers,
   actor.account?.id))`. `follow(key)` follows a person; the followed view is the one with the newest
   change, by the awareness clock (`live.awareness.meta.get(id).clock`), preferring a view that
   presents (D-21). Following lasts while any view of that person is present.
5. `chrome/PeopleIsland.svelte` reads `presence.people` for the faces, the accessible list, "Here now ·
   {count}" and the rows. `chrome/SessionStrip.svelte` and `chrome/panes/SessionPane.svelte` count
   `presence.people.filter((p) => p.writes)`.
6. No locale key.
7. `specification-client.md` §3.7: a row `account | the account's id | 64 characters | at connect, and
   when it becomes known`; its "As G built it" adds that the island and the count list people, one per
   account.

**Rules that change.** None of a released sentence. `specification-client.md` §3.7's awareness table
gains the row `account`, an additive change; the owner accepted it with this decision.

**Tests.**

- `apps/webapp/src/lib/whiteboards/peers.test.ts`: `peopleOf` merges two states of one account, keeps
  two accounts of one name apart, leaves out one's own other tab, and keeps a state without an account.
- `whiteboardpeers`: one account in two contexts shows one face to a third person, and "Here now · 2".

**Open.** "The view that moved last" was not tested with people. Until the server sets the account in
awareness (D-20), a changed client can claim another account and be merged with that person; its own
name still shows, and it can do as much today with a name alone.

**As J3 built it.** A premise was false: the awareness clock (`awareness.meta.get(id).clock`) is a
counter of each client's own, and every client renews its state about every 15 seconds without a
move, so two tabs' clocks say nothing about which moved last. The presence instead notes when this
device last saw each view's `view` change (`#moved`, `performance.now()`), and `peopleOf` takes that
as its third argument; following prefers a view that presents (D-21), then that one. `Presence.following`
holds the person's key, not a client id; `followed` answers the view. `stillFollowing` lost its use
and left in a commit of its own. The account arriving after the live document is set with
`setLocalStateField('account', …)`, and the name with it, which was sent empty at connect before.
The history pane's line of who is here lists people too. `whiteboardpeers` holds one account in two
views: one face, one name in the accessible list, "Here now · 2", one *Follow*; followed to the
view that moved, and to the other once that one leaves. The three contexts of one account the plan's
walk names are played by the test's socket, two views of one account seen by a third.

**Seen on `make dev` (J3).** Amelia with two tabs of the board open is one face and one name: "Here
now: Amelia Hughes, Clara Neumann" at 1280 × 800 in English light and German dark, and her one row
on the phones' sheet at 390 × 844. Following the view that moved was not exercised on `make dev`;
`whiteboardpeers` holds it.

**Fixed after J3's recheck.** One's own other tabs were not left out everywhere: a person's phone
said "{own name} presents." when their desktop tab presented, followed their own call from another
tab and drew that tab's pointer with their name. `othersOf` (`peers.ts`, `peers.test.ts`) leaves
views of one's own account out of the pointers, the start of presenting and a call; *Reveal* and a
version brought back still read every view. `whiteboardpeers` holds it with a view of one's own
account presenting beside Ada's two, and holds that following ends when her last view leaves - the
proof that left with `stillFollowing`. The phone's sheet said "Here now" in its header and "Here
now · 3" below it: the count is its title now, and its rows stand at the title's inset, the
presenter's primary *Follow* included (asserted at 390).

**Corrected after J3's second recheck.** The fix above went too far: it left one's own other views
out of everything, *Bring everyone to me* included, against this decision's "still moves every
tab". A presenter's second tab on a projector was not brought, could not follow and drew no
trail, and "Everyone here now follows your whiteboard." was untrue for it. Now `othersOf` feeds the
faces, the people list and its counts and the pointers only; the presence keeps every view
(`Presence.views`): a call from one's own other view brings this one (`broughtTo` over every view).
While following one's own other view the follow bar says "This screen follows your other one"
("Dieser Bildschirm folgt deinem anderen", `following_own_note`) and its trail is drawn
(`trailedOf`). A start of presenting there is neither said nor followed (`presentingStarts` says
"{name} presents." for another person only): this decision moves every tab on a call only, and
D-21 adds no request to follow. No start of presenting is said while one's own account is read;
once it arrives, the live-document library's own change event on `setLocalStateField('account',
…)` reads the views again, so no second call was added. `peers.test.ts` holds each set;
`whiteboardpeers` walks one's own second view not followed as it starts presenting, then brought by
its call and followed with its trail, without a face or a "presents", and an account answered after
the board.

**Fixed after J3's third recheck.** Where the read of one's own account ended without one
(refused, or failed), no start of presenting was ever said. A start now waits only while the
account is read (`actor.state` is `loading`); once the read ends without one, `BoardCanvas` reads
the views again and every view counts as another person's, as the island already draws it, so
another person's start is said, and one's own other view's too, once. Holding was chosen over
saying at once: said at once, one's own other view would be named with one's own name in that
window, the defect the first recheck fixed, while the hold costs nothing where the account is
known before the board, the common case. The hold needs no timer of its own: it ends with the
read, which the sync engine bounds (`DEFAULT_TIMEOUT_MS`, 10 s a request). `peers.test.ts` holds
the three states; `whiteboardpeers` walks Ada's start said once after a late account and after a
refused one, and nothing said before.

**Fixed after J3's fourth recheck.** At 390 px in German the follow bar's "Dieser Bildschirm folgt
deinem anderen" needed 238 px of 226 and was cut under *Stopp*: the canvas island keeps its content
on one line. The bar's sentence (`FollowNote`, the webapp's) now wraps; no design-system component
changed. `whiteboardpeers` walks the bar at 390 in German: the sentence's box is not cut
(`scrollWidth` within `clientWidth`) and ends before *Stopp*; it failed before.

## D-23 The timer's sound can come late in a background tab

**Decision.** The timer's three tones are put ahead on the sound system's own clock whenever the timer
starts or changes, so that a hidden tab rings on time. Today's 250 ms tick stays as the fallback and
plays the tones only where the scheduled ones could not play.

**Why.** The tones start when the page's tick (`TICK = 250`, `store/sessionstate.svelte.ts`) sees that
the time is up and calls `TimerSound.play` (`store/sound.ts`). A browser slows a hidden tab's timers:
to once a second, and after five hidden minutes to once a minute. Measured in the walks' headless browser
with the tab hidden behind another: a 20-second timer's tone came 0.464 s late (tick gaps of
1,001 ms), a 7-minute timer's 47.024 s late (tick gaps of 60,002 ms). The same tones put on the
AudioContext's clock at the start came 0.043 s after their time in both runs, which is the detector's
own latency, so on time; the context stayed `running` for the 7 minutes. UC-CNV-05 check 10 says "The
timer plays a short sound when the time is up"; a minute late is not "when". The gesture rule is
already met: the context is made or resumed at the first press on the board (`TimerSound.prime`,
`specification-client.md` §10.6). A worker's timer is throttled too and cannot play sound.

**Where.** Step J3 (sessions).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/store/sound.ts`, `TimerSound`:
   - a field `#scheduled: { endsAt: number; nodes: OscillatorNode[] } | undefined`;
   - `schedule(endsAt: number | undefined, now: number)` stops and disconnects the scheduled nodes; if
     `endsAt > now` and the context is `running`, it puts the tones at `context.currentTime + (endsAt −
     now) / 1000` (the body of today's `play` with its start given) and keeps them;
   - `play()` becomes `playUnlessScheduled(endsAt)`: it plays now unless tones for this `endsAt` were
     scheduled and the context was running when they were due (`context.currentTime ≥ start`);
   - `prime()` takes the current `endsAt`, so a context made after the start schedules at once.
2. `apps/webapp/src/lib/whiteboards/store/sessionstate.svelte.ts`: an effect on the timer and
   `isSoundOn` calls `this.sound.schedule(this.isSoundOn ? this.timer?.endsAt : undefined,
   Date.now())`; the end calls `playUnlessScheduled(endsAt)` where it calls `play()` today; inside the
   tick, at most once a minute while visible, schedule again, so the sound clock and the wall clock
   cannot drift apart; muting cancels.
3. No contract, migration, locale or token change. The tones keep `--sound-tone-duration` and
   `--sound-tone-gap`.
4. `specification-client.md` §10.6, "As G built it": the tones are put on the AudioContext's clock
   when the timer starts or changes, so that a hidden tab rings on time; where that clock does not run
   (no press yet, a phone's interrupted sound), the end plays them when the page next sees it.

**Rules that change.** None.

**Tests.**

- `apps/webapp/src/lib/whiteboards/store/sound.test.ts`, with a fake AudioContext that records
  `start(when)` and `stop`: a timer of 300 s seen at `currentTime` 10 starts the three tones at 310,
  then at the tone's length and gap after; a pause, a minute more or a stop stops the scheduled nodes
  and puts new ones; `playUnlessScheduled` plays nothing after a running schedule and plays now where
  the context was `interrupted`; muting stops the scheduled nodes.

**Open.** Only the walks' headless browser on macOS was measured; a real browser window and the other two
browser engines were not. The manual check for the build: on `make dev`, a board in two browser windows, one press on the
board in B, a 7-minute timer started in A, B's window switched to another tab; the tones should come
at 7:00; then the same in the other two browser engines. Whether a browser suspends a silent AudioContext after
more than 7 minutes in the background is not established. On a phone's mobile system no web page plays sound in a hidden
tab; the fallback plays on return, as today.

**As J3 built it.** As planned, with one addition: `TimerSound` takes the context's maker and the
tones' lengths in its constructor, so `sound.test.ts` drives it with a fake context that records
each tone's start and whether it was taken back. The four cases are the plan's: 300 s seen at 10
start at 310, 310.3, 310.6 (tones of 200 ms, 100 ms apart); a minute more and a pause take the
tones back and put new ones; tones due on a running clock are not played again, and an
interrupted clock plays them now; a press after the start puts them ahead once, not at every press.
`play()` became `playUnlessScheduled(endsAt)`; tones put ahead and not yet due are taken back
before the end plays them, so nothing sounds twice. `whiteboardsession`'s two timer walks count the
tones that sound - started and not taken back - since the page's clock is the test's and the
sound's clock the machine's; the first also asserts three tones standing ahead after the start.
Not measured on this build: a hidden tab's tones in a real browser window and in the other two
engines, which the decision's *Open* names as the manual check.

**Seen on `make dev` (J3).** Measured with the page's `AudioContext` wrapped, a timer of one minute
on four pages: every page that had a press put the three tones 60 s ahead on the sound's clock when
the timer started. The look found one defect: the page's minute resync came 3 ms after the end, took
back the tones - the first had begun - and the end played three new ones; fixed, a unit test first.
Measured again: three tones put at the start, none taken back, none played again, the sound's clock
past all three by 66 s. A tab without a press makes no `AudioContext`, as the browsers' rule on a
gesture asks. What a headless browser cannot show: a hidden tab. The second tab stayed `visible`
behind the first, and a page frozen through the DevTools protocol (`Page.setWebLifecycleState`) kept
its timers running; a browser's slowing of a hidden tab's timers was therefore not reproduced, only
that the tones stand on the sound's clock from the start.

**Corrected after J3's recheck.** The tones' lengths are the tokens' 160 ms (`--sound-tone-duration`)
and 90 ms (`--sound-tone-gap`), so the three tones start 0.25 s apart, as the screen review measured;
the 310, 310.3 and 310.6 above are `sound.test.ts`'s own lengths of 200 and 100 ms. A tone taken back
stopped and disconnected its oscillator only and left its gain connected; both are disconnected now,
and the test's context counts the connected nodes.

## D-24 A covered note in an exported picture is a row of black blocks

**Decision.** In an SVG or PNG export made by someone who is not the maker, a covered note is drawn as
the screen draws it: a faint bar per line, and the `eye-off` mark with "Covered" at the note's foot.
The block characters go, and with them the functions that made them.

**Why.** Today `coverWords` replaces every character but spaces with `█`
(`apps/webapp/src/lib/whiteboards/store/cover.ts`), `coveredOut` applies it to the export's objects
(`export/exports.ts`), and the maker's name is left out; nothing draws "Covered". The picture is
heavier than the screen and shows each word's length and where the words break, so a short note, a
name or a yes or no can be guessed; the SVG source even holds the pattern as text
(`<tspan …>█████ ██ █████ ████ ██ </tspan>`). Bars show only the number of lines and each line's
width. `specification-client.md` §10.2 asks only that "every export of a person who is not the maker"
cover the words; the blocks are the build's own choice, recorded in §10.6's "As G built it". §4.6,
"The export draws the same lines", makes the picture the screen's drawing, and §4.7 draws a far-out
line as "a rect `lineWidth × 0.5·size` at its place, `text.primary` at `0.35` fill opacity"
(`stage/render/Words.svelte`); the foot's mark is `stage/render/CoverMark.svelte`. A fixed placeholder
of set widths would differ from the screen and hide nothing real, since the words are on the
exporter's device anyway (D-19). A run of the repository's `toSvg` with the proposed drawing produced
a file that holds no character of the words, only `<rect>` bars.

**Where.** Step J3 (sessions).

**Plan.**

1. `packages/whiteboard/src/svg.ts`: `PictureOptions` gains `covered?: (e: Element) => string |
   undefined`, which answers the word for the foot ("Covered") where the object's words are covered for
   the reader. For such an object the words are not drawn; per laid line with a width it draws
   `<rect x y=baseline − 0.75·size width=line.width height=0.5·size fill=ink fill-opacity="0.35"/>`,
   §4.7's rule. The foot draws the `eye-off` glyph and the word at `e.x + 12, e.y + e.height − 12`, the
   maker's place, in `colours.line` at size 10.5. The glyph's elements come in as an option
   `coverGlyph`, shaped as today's `glyph` for a frame, so `packages/whiteboard` imports nothing of the
   design system.
2. `apps/webapp/src/lib/whiteboards/export/exports.ts`: pass the objects as they are instead of
   `coveredOut(store.elements, store.covered)`; `covered: (e) => store.covered.has(e.id) ?
   t('app.whiteboards.covered') : undefined`; `coverGlyph` from the `eye-off` icon as `DrawnIcon` reads
   it. The maker stays left out for a covered note. The PNG goes through the same SVG.
3. `apps/webapp/src/lib/whiteboards/store/cover.ts`: `coverWords` and `coveredOut` are then used only by
   `cover.test.ts`; remove both, and their cases, in a commit of their own.
4. No locale key: `app.whiteboards.covered` exists ("Covered", "Verdeckt").
5. `specification-client.md` §10.6, "As G built it": "the picture exports draw them as one block per
   character without the maker's name" becomes "the picture exports draw them as the screen does, a bar
   per line (§4.7) and `eye-off` with "Covered" at the foot, without the maker's name".

**Rules that change.** None of the released text; only the build's own "As G built it" note in §10.6
changes, as in Plan 5.

**Tests.**

- `packages/whiteboard/test/svg-cover.test.ts` (new): a covered note's picture holds no character of
  its words, one `rect` with `fill-opacity="0.35"` per laid line, and the foot's word; a note that is not
  covered draws its words.
- `apps/webapp/src/lib/whiteboards/store/cover.test.ts`: the `coverWords` and `coveredOut` cases go
  with the functions.
- `whiteboardexport`: the private-mode case asserts that another person's SVG export holds no `█` and
  holds "Covered".

**Open.** Whether a reader of the picture understands "Covered" without the session bar beside it was
not tested with people.

**As J3 built it.** As planned, with three choices of the build. A covered shape or text draws the
glyph alone at the corner where the screen draws it (a shape at its words' box, a text at its top),
and only a note writes "Covered" at its foot, as `CoverMark` does on the screen; the plan's
foot placement is the note's. The frame's glyph and the cover's share one placement (`glyphAt`) and
one type, `Glyph`; the app's `glyph(name, side)` reads the frame at `--fs-100` and `eye-off` at
`--fs-075`, the screen's sizes. A premise was false: `whiteboardexport` has no private-mode case; the
picture of a covered note is exported in `whiteboardsession`'s private-mode walk, which now asserts
no `█`, a bar at `fill-opacity="0.35"` and "Covered". `packages/whiteboard/test/svg-cover.test.ts`
holds the note, the uncovered note and the shape and text. `coverWords` and `coveredOut` left in a
commit of their own. `build-plan.md` §10's row on §10.2's "As G built it" says what a picture draws
now.

**Seen on `make dev` (J3).** Clara, a reader who did not make it, exported PNG and SVG at 1280 × 800
in German dark while Amelia's note was covered: the PNG draws the note with a bar and `eye-off` with
"Verdeckt" at its foot, without her name; the SVG holds "Verdeckt" once, none of the note's words and
no block character. The English and the phone's exports were not made: the look's way to the export
pane did not reach them.

**Fixed after J3's recheck.** After a picture export the app said "Covered notes of others were left
out", though the picture draws them. A PNG and a PDF now say "Covered notes of others show without
their words. Export again after Reveal to include them." (`covered_shown_export`), an SVG adds that the
whiteboard the file carries leaves them out (`covered_shown_export_svg`). "Left out" stays where they
are: the clipboard, the package, the CSV and *Task from it*.

**Fixed after J3's second recheck.** *Copy as picture* drew covered notes as bars and said
nothing; it says the PNG's sentence once the picture is on the clipboard. Every picture's
sentence is raised once the picture is made, not before it is drawn. The SVG's sentence reads
"Covered notes of others show without their words, and the file's whiteboard copy leaves them out.
Export again after Reveal to include them." `whiteboardsession` asserts the SVG's;
`whiteboardexport` walks the copy's: with another person's covered note the sentence follows the
copy and the PNG is on the clipboard, and with one's own nothing is said. The note above was wrong
to say the copy never reached the clipboard: it does, and the sentence, a plain message, replaces
"The picture is on the clipboard." on the screen, as a plain message replaces the plain ones before
it (`frame/toasts.ts`). The announcer keeps only the last sentence said in one tick, so it said
that sentence alone, and nobody read a confirmation of the copy.

**Fixed after J3's fourth recheck.** The copy says one message, which confirms it and says what
covering does to it: "The picture is on the clipboard. Covered notes of others show without their
words; copy again after Reveal to include them." (`export_copied_covered`); the export's sentence,
which spoke of exporting, is no longer said for a copy. One's own copy keeps "The picture is on the
clipboard.". `whiteboardexport` asserts the whole message in the toast and in the live region, and
the plain confirmation in the live region for one's own; it failed before.

## D-25 The author cannot see that their own notes are covered for the others

**Decision.** While private mode is on, the maker's own covered note says so at its foot: the
`eye-off` mark with "Covered for others" ("Verdeckt für andere") where the others' covered notes say
"Covered", in place of the maker's own name. Its accessible name gains ", covered for others".

**Why.** On the maker's screen their covered note shows its words and their name at the foot, like any
note (`stage/render/Sticky.svelte`); a note written before private mode looks the same. Only the bar
says in general "New notes are covered for others until someone reveals them." Scene `session` panel
8 draws the maker's notes readable and nothing more. The foot is the one place on a note nothing else
uses: the vote mark stands above the top side, comment pins where they were pinned, grips at corners
and sides. The glyph `eye-off` exists in the design system (`packages/design-system/src/icons/base.ts`)
and is already drawn by `stage/render/CoverMark.svelte` for the others' covered notes with
`app.whiteboards.covered`. The store already decides who sees what (`coveredFor`, `store/cover.ts`).
A corner badge would collide with the grips and the vote mark. "Only you can read it" would be untrue,
since the words are on every device (D-19); "Covered for others" says what happens on their screens.
A prototype on the repository's `toSvg` drew the mark beside a vote mark and a comment pin, in German
and English, light and dark, with nothing in its way.

**Where.** Step J3 (sessions).

**Plan.**

1. The render context of `apps/webapp/src/lib/whiteboards/stage/render/`: beside `ctx.covered(e)`, add
   `ctx.coveredForOthers(e)`, true when the object is covered (`board.isCovered`) and its maker is this
   account; the store answers it from the same covers as `coveredFor`.
2. `stage/render/Sticky.svelte`, `Shape.svelte` and `Text.svelte`, where `CoverMark` is drawn today
   (`{#if isCovered && far === 'words'}`): add the case `coveredForOthers && far === 'words'` with
   `<CoverMark … isOwn />`, in place of the maker's name.
3. `stage/render/CoverMark.svelte` takes `isOwn` and then writes `app.whiteboards.covered_own`; its
   glyph and words take the class `own`, `color: var(--text-primary)`, while the others' stay in
   `--text-secondary`.
4. The object's accessible name, where the board composes "Covered" for the others, gains
   `app.whiteboards.covered_own_label`.
5. Locales: `app.whiteboards.covered_own` en "Covered for others", de "Verdeckt für andere";
   `app.whiteboards.covered_own_label` en "covered for others", de "für andere verdeckt".
6. `specification-client.md` §10.2, "What is covered": add "On the maker's own screen, a covered
   object's foot says *Covered for others* with the mark `eye-off`". `build-plan.md` §8 names the
   difference from scene `session` panel 8.

**Rules that change.** None. No icon is added and no design-system component changes; `CoverMark` is
the board's.

**Tests.**

- `apps/webapp/src/lib/whiteboards/store/cover.test.ts`: `coveredForOthers` is true for one's own
  covered object, false for another's, and false once private mode is off.
- `whiteboardsession`: in the private-mode walk, the maker's note holds `[data-board-covered]` with
  "Covered for others", the other context's holds "Covered", and after *Reveal* the maker's note shows
  the maker's name again.

**Open.** Whether a small shape's or text's foot has room for the words was not established; the
board already drops the mark below word size (`far === 'words'`). The built mark was not looked at on
`make dev` at 1440 and 390, light and dark.

**As J3 built it.** As planned. `coveredForOthers` (`store/cover.ts`) answers the set beside
`coveredFor`, from the same covers, and none before the account is known; the store holds it as
`BoardStore.coveredForOthers`, the stage's render context as `ctx.coveredForOthers`. The mark carries
`data-board-covered="own"`, the others' `data-board-covered=""`, so a walk tells them apart. The
accessible name is the chosen object's announcement, "Sticky note chosen: Secret plan, covered for others", composed in `BoardStore.choose`; no walk hears it.
A page's embedded board (`BoardView`) draws no maker's names and gets no own mark. The unit test uses a
real `Board` and `Facilitation`, so "once private mode is off" is *Reveal*. `whiteboardsession`'s
private-mode walk asserts the others' "Covered", the maker's "Covered for others" without a name, and
the name back after *Reveal*; the walk of a copy kept on the device asserts the maker's own mark
where it asserted none. Not looked at with a screen reader.

**Seen on `make dev` (J3).** Amelia's own note put while private mode is on says "Covered for others"
("Verdeckt für andere") at its foot on her screen, at 1280 × 800 in English light and German dark;
the owner sees its bars and "Covered". On the phones the look's N put no note, so the mark was not
seen at 390.

**Fixed after J3's recheck.** `cover.test.ts` held no case for an object of no known maker before
the account is known, so a `coveredForOthers` without its check of an unknown account passed; it
does now.

## D-26 In dark mode the presenter's trail looks grey-olive

**Decision.** The presenter's pointer trail is drawn solid in the presenter's label colour in both
themes, and shows its age by width instead of transparency: thin where it is old, wide where it is
new. One rule holds for light and dark.

**Why.** Today each segment has `opacity: 0.25 + 0.35 * fresh`
(`apps/webapp/src/lib/whiteboards/stage/render/trail.ts`) in `tokens.label[peerColour(id)].fg`
(`stage/render/Overlays.svelte`, `stage/Stage.svelte`). Laid over the canvas the colour turns grey: in
dark the old end keeps an OKLCH chroma of 0.015–0.032, about the dark canvas's 0.020, so every
presenter's trail looks the same grey or olive. Measured WCAG contrast of the colour as it lands on
the canvas, for all ten labels:

| | light canvas #E9ECF4 | dark canvas #0A0D16 |
|---|---|---|
| opacity 0.25 (oldest) | 1.46–1.53:1 | 1.83–1.88:1 |
| opacity 0.60 (newest) | 2.77–3.08:1 (7 of 10 under 3:1) | 5.21–5.48:1 |
| solid | 6.54–7.40:1 | 13.10–13.91:1 |
| solid against the worst note colour | at least 5.86:1 | at least 7.10:1 |

WCAG 2.2 SC 1.4.11 *Non-text Contrast* asks 3:1 for graphics needed to understand the content, and
the design system holds its chart colours to the same: "each at least 3:1 against every surface a
chart is drawn on (SC 1.4.11)" (`packages/design-system/tokens/tokens.json`,
`semantic.*.chart.categorical.$description`). Solid in dark only would leave light under 3:1 and two
rules. A second token per label for dark would add ten tokens for one overlay, and the solid `fg`
already passes. The solid trail is the colour of the presenter's own cursor. A prototype built from
the token values drew today's and the proposed trail for all ten labels on both canvases, half over a
note; today's dark trails read grey, the proposed ones read as their label colour. The trail is 600 ms
long and drawn only while the pointer moves (§10.5), so a solid line covers little.

**Where.** Step J3 (sessions).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/stage/render/trail.ts`: `TrailSegment` loses `opacity`. The width
   runs from `narrow` at the oldest segment to `wide` at the newest (today it runs the other way); the
   point keeps the radius `wide`. The file's comment says "thin where old, wide where new".
2. `stage/render/Trail.svelte`: `narrow = tokenLength('--sp-025')` (today `--sp-050`), `wide =
   tokenLength('--sp-050') + tokenLength('--sp-025')` as today; the `opacity` attribute goes;
   `stroke-linecap: round`, since nothing is translucent and overlapping caps draw no beads; the
   comment on butt ends goes.
3. No locale key and no contract change.
4. `specification-client.md` §10.5 as below, with an "as built" note that names the widths.

**Rules that change.**

- `specification-client.md` §10.5: "every client draws them as a line from old to new, its opacity
  falling with age, in the presenter's colour (`peerColour`)" becomes "every client draws them as a
  solid line from old to new, thin where old and wide where new, in the presenter's colour
  (`peerColour`)". The owner accepted this with the decision.
- Scene `present` draws the trail in `--accent-signature` at 0.25 and 0.6. The scene stays as released;
  `build-plan.md` §10 names the departure.

**Tests.**

- `apps/webapp/src/lib/whiteboards/stage/render/trail.test.ts`: its first test (UC-CNV-05 check 8)
  asserts widths rising from old to new and no opacity. This changes the asserted behaviour on purpose;
  the pull request names it.

**Open.** The trail was not looked at on a real board; the look at 1440 in dark is to be confirmed on
`make dev`. The evidence is the prototype, built from the same tokens and widths.

**As J3 built it.** As planned: `TrailSegment` has no `opacity`, the width runs from `--sp-025`
(2 px) at the oldest segment to `--sp-050` + `--sp-025` (6 px) at the newest, the ends are round.
`trail.test.ts`'s first test asserts widths 1, 2, 3 at zoom 2 and no opacity, a change of the
asserted behaviour on purpose; its second asserts that two positions draw one segment at the newest,
wide width. `specification-client.md` §10.5 carries the decided sentence and an "As J3 built it"
note; `build-plan.md` §10 holds what it said and the scene's departure.

**Seen on `make dev` (J3).** Sampled in Playwright, which runs animation frames in a headless
Chromium, on the owner's page at 1280 × 800 while Amelia's pointer drew a circle in about 1.3 s: 201
frames, 144 with a trail, up to 22 segments, their widths rising evenly from 2.96 to 8.87 board units
at a zoom of 68 % - 2.0 to 6.0 screen px -, opacity 1, in her label colour (rgb(126, 43, 96) in light;
rgb(209, 216, 229) in the dark run, where her client got another label), and no trail once she
stopped. The phone was not looked at: presenting was not started from one.

## D-27 An old version shows covered words to every reader

**Decision.** Nothing changes in how versions keep covered notes. A version shows a note covered
whenever the note was covered at the version's last save. The §11 row's premise was wrong: a
version saved while private mode was off covers nothing because nothing was covered then, so it
exposes nothing.

**Why.** The cover goes into the same save as the words: `Board.scene()`
(`packages/whiteboard/src/scene.ts`) adds `covered_by` to every covered object while private mode
is on, and the saver sends that projection. A version is the saved scene: `Snapshot`
(`core/domain/model/whiteboard/Version.go`) copies `board.Scene`, `covered_by` included, and a
version looked at draws the covers it carries (`savedCovers(elements)` in
`apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`). Private mode ends only by *Reveal*
(`packages/whiteboard/src/facilitation.ts`), which takes every cover off, so no version can hold a
note covered on the screen but saved without its cover. No released version predates covers:
private mode and `covered_by` arrive in the same release. Those who read versions may read the
board (`ReadWhiteboardVersion`, `BoardReadAction`) and already receive every word through the
board's read and the live document; the honest sentence says "Covering is a courtesy of the screen,
not a secret." (`app.whiteboards.private_honest`, D-19). A probe with `node --test` passed three
cases: words typed after a note was put are saved with its `covered_by`; a note put before private
mode carries no cover; a version saved under private mode and brought back while private mode is on
is covered again by its maker, and after *Reveal* no cover is saved. The existing test
`packages/whiteboard/test/facilitation.test.ts` ("UC-CNV-05 check 7 …") asserts that the saved
scene names the makers and drops them after *Reveal*. Recording private mode on the version, or
refusing a previous release's saves during private mode, was not chosen: the first repeats what
`covered_by` holds and needs a contract member and a migration; the second refuses saves for a
courtesy that is no secret.

**Where.** Recorded in this concept's documents; nothing to build.

**Plan.**

1. `docs/backlog/whiteboard/build-plan.md` §11, the row "A version saved without `covered_by`
   shows its words to every reader": its premise corrected (versions carry `covered_by` whenever
   private mode was on at their last save, and a version looked at draws them with
   `savedCovers`), and closed as kept.
2. Nothing in code, contract or tests.

**Rules that change.** None.

**Tests.** None: nothing is built. `packages/whiteboard/test/facilitation.test.ts` already holds
the saved scene's makers.

**Open.** One narrow gap was found by reading only, not run: a tab of the previous release, kept
open through an update on a board where a newer client turned private mode on, saves the scene
without `covered_by` (`covered_by` does not make a scene version 2, `Scene.Version` in
`core/domain/model/whiteboard/Scene.go`), so if that save is the session's last, the version shows
the words. That person already sees every word on the screen.

## D-28 Bringing a version back tells the others nothing

**Decision.** When someone brings a version back, everyone on the board at that moment is told once,
through awareness as *Reveal* is told: a neutral message naming who brought back which version, with
the act *History*. Someone who opens the board later is told nothing. A defect found on the way is
fixed too: a person typing in an object the version does not hold is told, and can put their words
back.

**Why.** `BoardStore.bringBack` (`apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`) keeps
what stands as a version, then replaces the board; only the restorer sees `app.whiteboards.version_back`
("The version of {when} is back on the whiteboard; what stood before is kept in the history."). The
others' board changes under them without a word. UC-CNV-06 check 3 says the version is put "for
everyone drawing at once; what stood before stays in the history as the version before", and nothing
about telling them. *Reveal* already tells the others through awareness: the revealer raises `reveal`,
and each other device shows a message once when a writer's count rises (`revealer` and `risen` in
`peers.ts`, `store/presence.svelte.ts`); someone arriving later only notes the count. Writing the
notice into the live document is rejected: the document is replayed at every opening, so later
arrivals would be told too. The defect: the text field keeps its words in `store.draft` and writes
them only on commit (`commitEdit`); `Board.replace` (`packages/whiteboard/src/scene.ts`) removes every
object and writes the version's. If the edited object is not in the version, the field closes
(`chrome/TextEditor.svelte`, `{#if editing && placed}`), `commitEdit` finds no object and returns, and
the words are dropped silently; the same happens when another person removes the note being typed in.
P-03 says "Work is never lost silently". For a table cell the product already says so
(`app.whiteboards.table_cell_gone`). A probe with two and three real awareness instances exchanging
encoded updates, read with the repository's `peersOf` and its counting rule, passed three tests: the
others are told once with the restorer's name and the version's time; a repeated state or a cursor
move tells nothing; a later comer is told nothing and a second restore is told again; a reader's count
tells nothing; with two real boards, the object the second person was typing in is gone after
`replace`. Comparable tools publish no notice to people editing at the same time; Hubtask's own
*Reveal* is the pattern.

**Where.** Step J3 (sessions).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/peers.ts`: `Peer.restore?: { seq: number; at: string }`, read in
   `peersOf` (`seq` a number, `at` a string of at most 40 characters); `restorer(peers, seen)` built on
   `risen`, beside `revealer`.
2. `store/presence.svelte.ts`: `restored(at: string)` raises the device's count and sets
   `restore: { seq, at }` in its awareness. In `changed`, when `restorer(...)` answers, a message with
   `t('app.whiteboards.version_back_by', { name: firstName(peer.name), when })` (the version's time in
   the reader's format) and the act `t('app.whiteboards.history')`, which runs `store.openHistory()`.
3. `store/BoardStore.svelte.ts` `bringBack`: after `keepThenReplace` answers true, call the presence's
   `restored(version.created_at)`.
4. The defect, in a commit of its own, test first: `edit()` keeps a copy of the object; in the store's
   change handler a field open on an object no longer in the model closes, and a warning message offers
   the words back with the act *Put back*, which puts the kept object with the draft's words under a
   fresh id as one undo step. A draft equal to the object's stored words says nothing.
5. Locales: `app.whiteboards.version_back_by` en "{name} brought back the version of {when}; what
   stood before is kept in the history.", de "{name} hat die Version vom {when} zurückgeholt; was vorher
   stand, bleibt im Verlauf."; `app.whiteboards.editing_gone` en "The object you were writing in is no
   longer on the board.", de "Das Objekt, in dem du geschrieben hast, ist nicht mehr auf dem
   Whiteboard."; `app.whiteboards.editing_put_back` en "Put back", de "Wieder hinlegen".
6. `specification-client.md`: §3.7's awareness table gains `restore | { seq: number; at: string } | at
   most 40 characters for at | on the act`; §11.6's "As H built it" on a version brought back says the
   others are told once; §4.5 says a field whose object is gone offers its words back.

**Rules that change.** None. UC-CNV-06's *Goal*, *How to check* and *Where it ends* stay; §3.7 gains a
row.

**Tests.**

- `apps/webapp/src/lib/whiteboards/peers.test.ts`: `restorer` tells once, not a later comer, not a
  reader, as for `revealer`.
- A store unit test beside `apps/webapp/src/lib/whiteboards/restore.test.ts`: an edited object that
  vanishes offers its draft.
- `whiteboardsession`: two people on one board; A brings a version back from the history; B's message
  and its *History* act are asserted; B, typing in a note the version lacks, gets the warning and *Put
  back*.

**Open.** The message and the field's closing were checked by reading the code and by the probe; the
walk in the browser has not run. A device editing offline while a restore happened elsewhere loses its
edits to the replaced objects, as any offline edit of a removed object does today (D-30).

**As J3 built it.** Two premises were false. `keepThenReplace` answers `'back'`, not true; the
presence is told on `'back'`, through the store's `onRestored`, which `BoardCanvas` sets to
`presence.restored`. `store.openHistory()` only reads the versions; the message's *History* opens
the pane with `togglePane('history')` where it is not open. And `specification-client.md` §11.6's
"As H built it" says nothing of a version brought back; the sentence that the others are told once
stands in §3.7's note instead, beside the new row `restore`. The defect is its own commit, test
first: `editgone.ts`'s `wordsLeft` (with `editgone.test.ts`) answers the object as its field opened
with the field's words under a fresh id; the store keeps the object at `edit()` and checks in its
change handler, so another person's removal is caught as much as a restore. The plan's store unit
test is that pure function, since no unit test drives `BoardStore` (D-16's note). A time that does
not parse says nothing. `whiteboardsession` holds both: a note removed by another person while
typed in (warning, *Put back*, the words on both screens), and a version brought back from the
history (the other's message naming "Jérôme", none on the restorer's, the warning for the note the
version lacks, *Put back*, *History* opening the pane).

**Seen on `make dev` (J3).** At 1280 × 800 in English light, the owner removed the note Amelia was
typing in: her warning says the object is no longer on the board, with *Put back*. The owner brought
the named first version back: Amelia reads "Jana brought back the version of Dec 6, 2026, 12:22 PM;
what stood before is kept in the history." with *History* at 390 × 844 in English dark, and in German
at 1280 dark and 390 light. The removal in German and on the phones was not reached: the look's
click on the note timed out.

**Fixed after J3's recheck.** *Put back* added a second object where the object had come back
meanwhile - the remover's undo - and it changed the board while a version was looked at. Where the
words go once the object is back is said in the final note below; while the board takes no change
the words stay offered. `whiteboardsession` walks the undo, then the warning's act, and counts the
objects. The message to the others names the version where it has a name ("Jérôme brought back the
version “Before the retro” …", `version_back_by_named`). The name is read from the board's history
(`BoardStore.versionNamed`) by each device that is told, not sent through awareness: a version's
name is the board's content, and awareness carries none of it today. Where the history cannot be
read, the message names the time as before.

**Fixed after J3's second recheck.** Once the object was back, the warning still said it was no
longer on the board, and *Put back* wrote the typed words over whatever it held, another person's
words written meanwhile included. Now the warning follows the object (`offerState`); what it says
and does is in the final note below. Leaving the board closes the warning, and *Put back* does
nothing once it is left. While a version is looked at, *Put back* keeps the warning and says "Back
to now to change the whiteboard.". `whiteboardsession` walks leaving the board and *Put back* while
a version is looked at.

**Fixed after J3's third recheck.** *Add my words* joined two texts of up to `MAX_TEXT_RUNES`
each without a check, and the server then refused every save of the board
(`whiteboards.element_text_too_long`). Joining is gone (the final note below); the bound is in it.

**Fixed after J3's fourth recheck.** *Add my words* wrote the words the field opened with twice
after the words written meanwhile; the rule of the sixth fix round (the final note below) joins no
words at all. The refusals were never heard: the refusal's toast and the warning raised again were
said in one tick, and the announcer keeps the last. The warning raised again for a refusal is now
shown without being said (a toast's `isUnsaid`), so "Back to now to change the whiteboard." and
the bound's refusal reach the live region; while connecting the wait note is the only news.
`whiteboardsession` asserts the live region holding only "Back to now to change the whiteboard."
after *Put back* while a version is looked at; it failed before.

**Fixed after J3's fifth recheck.** The warning ran out after 8 s, and the typed words with it: it
held their only copy. A toast may now last (`isLasting`, `frame/toasts.ts`, for a message that
holds a person's unsaved words and nothing else); the warning has no end of its own. It keeps its
place in the stack and pushes out nothing. A second refused *Put back* while a version is looked at
says the refusal again through the announcer. `whiteboardsession` runs the page's clock a minute
past the warning and hears the second refusal; each failed before. Where a full board takes no
object, *Put back* and the new object beside raise the offer again beside the board's reason
instead of dropping it; no walk reaches a board of 5,000 objects in a session, so this is held by
reading the code only.

**As J3 built it, final (sixth fix round).** This note states the behaviour as it stands; the notes
above hold only what it leaves true. Three reviews found the merging of typed words into words
another person wrote meanwhile wrong (words doubled, a word cut, "Review" matched inside
"Reviewed"), so nothing is cut out of or joined to anyone's words now; the person's whole field
goes somewhere whole (`editgone.ts`, `offerState`, `putBackOf`). Only the kinds whose words are
their content - a note, a shape, a text - are offered back, each warning naming its kind:

- Gone: "The object you were writing in is no longer on the board." with *Put back*, which puts
  the object as it was, with the whole field as its words, under a fresh id, as one step. It is not
  restored exactly: the person who typed becomes its maker, it lies on top of the others, and in
  private mode it is covered as theirs.
- Back with the words it left with, as stored or as read, or empty: "The note you were writing in
  is back, without your words." with *Add my words*, which writes the whole field into it as one
  step. Locked meanwhile, it takes none: the board says "Locked: unlock it first to change it." and
  the warning stays.
- Back with other words - someone wrote in it meanwhile: "The note you were writing in is back,
  with other words." with *Put mine beside it*, which puts the whole field into a new object of the
  same kind beside it, under a fresh id, as one step, chosen and covered as the person's in private
  mode; the board then says "Your words stand in a new note beside it.". The other's object is not
  touched.
- The object put back and the new one beside are brought into view where they would lie outside
  it.
- One warning stands for each field's words: a second object removed while typed in no longer takes
  the first one's words with it, nor does the same object removed again after it came back and was
  typed in once more; each warning puts its own words. A warning has no end of its own: it goes when
  it is answered, when its object holds the words, when the board is left, or when the person
  dismisses it - then the board says once "Your words were discarded." (a toast's `ondismiss`, done
  only on *Dismiss*).
- A frame removed while its name is typed is not put back: *Put back* put a whole new frame of
  that size over whatever stands there now. The board says "The frame you were naming is no longer
  on the board, so its new name was not kept." and offers nothing; a connector's label and another
  kind's words are said not kept in the same way.

`editgone.test.ts` holds each state for a note, a shape and a text, the reviewer's "Review" case
and the kinds; `whiteboardsession` walks *Add my words* after the remover's undo (the count
unchanged), the new note beside another person's (exactly her field's words, the other's note
untouched, both saved, the new note in view - it failed without the reveal), two notes removed in
turn, a dismissal, and a frame. The walk of words passing the bound together with the other's
was deleted with the behaviour.

*Open:* words past 2,000 characters are refused where they are longer than the words they replace or
go into a new object: only an object that held more already lets a field reach them, and they are
refused with "Your words pass 2,000 characters, so they cannot be put on the whiteboard." while the
warning stays, with no fix to offer.

**Seen on `make dev` after the final rule.** At 390 × 844, in English light and German dark,
three messages stack above the dock and cover none of its controls; the new note beside comes into
view flush with the stage's edge. Two warnings for two notes read alike, so only their order tells
them apart. In German the act keeps its width and leaves the sentence a narrow column: "… ist
wieder da – mit anderen Worten." with *Meine danebenlegen* takes seven lines.

## D-29 A board with an object from a newer Hubtask says "Saving failed" for ever

**Decision.** All three parts: (a) the note says the true cause in a quiet tone, that changes reach the
others live, and offers *Show the object*; (b) from this release on, the writer of the newest scene
version present is the saver, and a client refused for a kind it does not know steps aside at once;
(c) the note offers *Reload* when the app knows a newer build is out. The server keeps refusing an
unknown kind.

**Why.** A save holding an unknown kind is refused, `whiteboards.element_kind_unknown`
(`core/domain/model/whiteboard/Scene.go`, `checkElement`), and `specification.md` §2.10 accepts that
"for mixed versions during an update". This happens for minutes during a rolling update, while a tab
of this release stays open ("Two releases at once", `docs/architecture/api-guidelines.md`), and for
ever after a rollback, the documented way back being "deploy the previous chart version"
(`docs/architecture/deployment.md` §5): every live document a newer release wrote into still holds its
kinds, no newer client exists, and only *Remove* clears it. Today the title says *Saving failed* in
red, and the note says the changes stay on this device and the next change tries again; both are
untrue. The saver (`packages/whiteboard/src/saver.ts`) is the lowest client id among states with
`writes: 2`; a saver failing twice (`FAILURES_BEFORE_SILENCE = 2`) says `saves: false`, but a failure
retries only at the next change, and `writes` is compared with exactly 2 (`peers.ts`: `writes:
s.writes === 2`), so a newer release announcing another value would not count as a writer at all.
Only code already in the older client can step aside later, so the rule ships now. The app knows when
another build is due: `apps/webapp/src/lib/frame/release.ts` (`releaseToLoad`, `RELEASE_STREAK = 3`)
counts three answers in a row naming another build, and a board's saves are answers. Storing the
unknown kind unchecked is rejected: it would store unvalidated input from outside the process. A probe
against the repository's `isSaver` and `peersOf` passed three tests: today, with both clients at
`writes: 2`, the older one saves and hands over only once silenced; today, a newer client announcing
`writes: 3` is not counted and is read as a reader; with the proposed rule the newer writer saves from
the first change, the older client alone still saves, and within one release the choice is today's
lowest id.

**Where.** Step J3 (sessions).

**Plan.**

1. `packages/whiteboard/src/saver.ts`: `WRITES` stays 2, documented as the scene version this client
   saves; a state writes when `Number.isInteger(w) && w >= 2`; `isSaver` picks the highest version, then
   the lowest id; the silenced rule stays, its comment saying why a newer writer saves what an older
   cannot.
2. `apps/webapp/src/lib/whiteboards/peers.ts`, `peersOf`: `writes: typeof s.writes === 'number' &&
   s.writes >= 2`, so *Reveal* and *Bring everyone to me* from a newer writer keep working.
3. `apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`, the save: a refusal whose field code
   is `whiteboards.element_kind_unknown` on an object `!isKnownKind`, or `whiteboards.scene_version_old`,
   sets `heldByNewer = { id }` instead of `saveFailed`, and sets `saves: false` at once; it clears on a
   successful save or when the object is gone.
4. `chrome/BoardNotes.svelte`: an information-toned note (`role="status"`) for `heldByNewer`, with
   *Show the object* (chooses and frames it; its bar offers *Remove*) and, when another release is due,
   *Reload* (`location.reload()`); `frame/release.ts` exports `isReleaseDue(): boolean`.
   `chrome/TitleIsland.svelte` shows no `status_failed` for `heldByNewer`.
5. Locales: `app.whiteboards.held_by_newer` en "This whiteboard holds an object from a newer version of
   Hubtask, which this version cannot save. Your changes reach the others live and are saved as soon as
   someone with the newer version has the board open.", de "Dieses Whiteboard enthält ein Objekt aus
   einer neueren Hubtask-Version, das diese Version nicht speichern kann. Deine Änderungen erreichen die
   anderen live und werden gespeichert, sobald jemand mit der neueren Version das Whiteboard offen
   hat."; `app.whiteboards.held_by_newer_saving` (a newer writer is present) en "This whiteboard holds
   an object from a newer version of Hubtask. {name}'s newer version saves it, with your changes.", de
   "Dieses Whiteboard enthält ein Objekt aus einer neueren Hubtask-Version. Gespeichert wird es von der
   neueren Version, die {name} offen hat – deine Änderungen mit."; `app.whiteboards.held_by_newer_reload`
   en "A newer version is available.", de "Eine neuere Version ist da."; `app.whiteboards.show_object`
   en "Show the object", de "Objekt zeigen"; `app.whiteboards.reload` en "Reload", de "Neu laden".
6. `specification.md` §2.10's table gains a row for a client of this release that meets a kind of a
   newer one. §2.10's refusal and its rule stay.

**Rules that change.**

- `specification-client.md` §3.5: "is the lowest among the states that say `writes: 2`" becomes "is
  the lowest among the writers of the highest scene version announced (`writes`)"; "A writer announces
  `writes: 2` in its awareness at connect" becomes "A writer announces in `writes` the scene version it
  saves, 2 in this release"; a bullet "A newer writer" is added, and "An old client" and "A saver whose
  saves fail" name the refusal of an unknown kind.
- `specification-client.md` §3.7: the row "`writes` | `2` for a writer" becomes "`writes` | the scene
  version the writer saves, 2 in this release".

**Tests.**

- `packages/whiteboard/test/saver.test.ts`: the three mixed-version cases above.
- `apps/webapp/src/lib/whiteboards/peers.test.ts`: a writer announcing 3 is a writer.
- `whiteboardwork` (or a walk file of its own): a second context writes a raw map with `kind: 'FUTURE'`
  into the live document; the note's words are asserted, *Show the object* chooses the object, and the
  title shows no danger tone; with another build named on three answers, as `tourrelease` fakes it,
  *Reload* is asserted.

**Open.** What a future release announces in `writes` was decided nowhere before; this makes it a rule.
The rollback case was read in `deployment.md` §5, not run. Whether a newer server accepts a save from
this release is that release's own rule.

**As J3 built it.** As planned, in two commits. `saver.ts`: a state saves where `writes` is a whole
number from 2 and it does not say `saves: false`; `isSaver` takes the highest version, then the
lowest id; `newerSaver` names the writer of a newer version that saves. `peersOf` reads a writer
where `writes` is a number from 2. The store's refusal is read by a pure function,
`store/heldbynewer.ts` (`heldbynewer.test.ts`): an `element_kind_unknown` field on an object this
client does not know, or `scene_version_old`, which names the first such object where there is one.
Then `heldByNewer` is set instead of `saveFailed`, the writer counts as silenced and announces
`saves: false` at once; `heldSaver` holds the newer writer's name, read again at each awareness
change. The note is `BoardNotes`' first, `data-board-held`, a `Banner` in the information tone
(`role="status"`), with *Show the object* (`store.showHeld`, chosen and moved into the room as Tab
does) and *Reload* where `isReleaseDue()`. The title says *Not saved* with the `info` glyph and no
tone while nobody of a newer version saves, *Saved* while one does; the plan said only that it shows
no `status_failed` - the word stays, as it is true, and its danger tone and mark go. One premise was
false: `specification-client.md` §3.5 said a failing saver "stops announcing `writes: 2`"; the code
announces `saves: false` and keeps `writes` (`build-plan.md` §10). The walk is in
`whiteboardchoose`, whose walk of an object from a newer Hubtask already held the refused save: it
now asserts the note's words, the status, the information tone, no danger tone in the title, one
save before the note, `"saves":false` in the board's awareness, *Show the object* choosing the
object; a second walk names Ada as the newer writer once her state says `writes: 3`, finds no save
of this client over 12 s of the page's clock after a move, and finds *Reload* with every answer
naming another build, as `tourrelease` fakes it, and the page loaded again on it.

**Seen on `make dev` (J3).** An object of kind `HOLOGRAM` sent into the owner's live document
through a socket passed through to the real server: the next save was refused 422, once; the note
stands in the information tone, the title says "Not saved" ("Nicht gespeichert") without a tone, no
failed save is said, and *Show the object* chose it - at 1280 × 800 in English light and 390 × 844 in
German dark, as scene `states` places its notes. On `make dev` the note also offered *Reload*: the
development server names another build than the Vite page's entry, so `isReleaseDue` is true there;
a released server names the bundle it serves. The newer writer's sentence was not seen on
`make dev`, as no newer client exists; `whiteboardchoose` holds it.

**Fixed after J3's recheck.** The note's sentence with a newer writer present read awkwardly and
broke on names ending in s: it is "{name} has the newer version open; it saves the whiteboard, with
your changes." With *Reload* the note names the fix: "A newer version is available: reloading gets
it, and it saves the whiteboard with your changes." Where nobody newer is present the decided
sentence stays, as the code bears it out: changes reach the live document, which the server keeps,
and a newer writer saves them. An object of an unknown kind was announced by its raw kind ("Kind
hologram chosen."); `kindCode` (`bars.ts`) names it "An object from a newer Hubtask" wherever the
board names a kind, and `whiteboardchoose` hears it.

**Fixed after J3's second recheck.** With *Reload* offered the note ran to three or four sentences
and said twice that the whiteboard saves, spelled two ways. The note now says one state, in at most
two sentences: a newer writer present, "… {name} has the newer version open; it saves the
whiteboard with your changes."; else, with a newer build due, the cause and the step: "This
whiteboard holds an object from a newer version of Hubtask, which this version cannot save. Reload
to get the newer version." ("… Lade neu, um die neuere Version zu bekommen."), as the code only
knows that a newer build is served; else the decided sentence, two sentences of about twenty words
each. Each of the three states opens with the cause in the decided words, so they read as one family. *Reload* stays offered while a newer writer saves. `whiteboardchoose` asserts each note's
whole text. Inside a sentence the unknown object is "an object from a newer Hubtask"
(`kind_unknown_in_sentence`), and the three places that repeated `kindCode`'s rule call it.

**Fixed after J3's fourth recheck.** On a phone *Show the object* moved the view the least way and
left the object at the stage's edge, its chosen ring cut. `showHeld` now fits it whole, at most at
its own size, in the room below the note (`fitShown`, as an import's objects are shown);
`reveal.test.ts` holds the case at 390 and `whiteboardchoose` walks it at 390, the object clear of
every side and below the note; it failed before. The note's status stands mounted, empty and
unseen, for a writer and takes its sentence when the save is held, as D-30's does below;
`whiteboardchoose` asserts the status empty before the refusal and holding the sentence after.

**Fixed after J3's fifth recheck.** *Show the object* fits the object at most at its own size on
every screen, so it changes the zoom wherever the view was above 100 % or the object does not fit;
this stays, as the object is shown whole. Beside a pane that leaves less than half the stage,
`fitShown` used the whole stage and dropped the room's top, so the object could land under the
note; it now uses the whole width below the room's top, for an import's objects as well
(`reveal.test.ts`, failed before). The note is read from the board's own parts, not looked up in
the document. With *Reload* the note says "… which this version cannot save. A newer version is
out: reload to get it." ("… Eine neuere Version ist da: Lade neu, um sie zu bekommen."), as the
app only knows that a newer build is served; `whiteboardchoose` asserts it. The note's hidden state
follows the design system's `VisuallyHidden` clip.

**Note after J4.** "It now uses the whole width below the room's top, for an import's objects as
well" held until D-32 (J4): `fitShown` now fits only in the room it is given, beside a pane too, so
neither *Show the object* nor an import uses the whole width any more.

## D-30 On a slow connection the board takes no change and barely says so

**Decision.** Two parts. Now: a writer's board that waits for its live document stays read-only, and
says so clearly in a quiet note under the title island, at the first refused act or after 2 seconds,
whichever comes first. Later, as a task of its own: a device keeps the whole live document of boards it
opened, so a returning person can draw at once on a slow line. Editing optimistically on an empty
document is rejected.

**Why.** A writer's board is drawn from the saved scene at once and takes no change until the live
document has arrived (`BoardStore.isConnecting`, `mayWrite && !isLive`,
`apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`). On a normal line that takes 11–16 ms; on
a slow one it takes as long as downloading the whole live document, measured at 1.87–1.93 times the
saved scene (100 notes 24 against 13 KiB, 1,000 notes 244 against 130 KiB, 5,000 notes 1,278 against
664 KiB). The only sign is *Connecting…* in the title; a press with a tool, a key or a drop does
nothing, and only the selection bar, the object's menu and the session pane say why
(`connectingReason`). `specification-client.md` §3.3, "As G built it", ends: "Nothing else is drawn,
so the usual wait of a few milliseconds shows nothing." Read-only holds because a device's empty
document would put its own map under a saved object's id, and when the server's document arrives one
map is kept whole: a probe showed Carla's rewrite of a note lost to a device's move of it. P-11 asks
the product to be honest about its own state; WCAG 2.2 SC 4.1.3 *Status Messages* asks that such a
status reach a screen reader without taking focus. For the later part, the device keeps only unsent
updates today (`LiveDocument`, `packages/editor/src/live.ts`, collection `live_unsent`). A probe on
the real `LiveDocument` over a fake socket with real boards passed four tests: with a kept copy, a
move and a new note made before the answer arrive once each against an unchanged server; against a
server changed by others every change stands and a moved, rewritten note merges field by field; against
an empty server the copy becomes the document and the seed adds only what it lacks; without a copy, an
edit of a saved object loses one side whole. Keeping the copy changes the rule "While the server is
away the web app answers a hub's boards and a board from the copy - one never opened included -, never
writable." (`docs/architecture/offline-sync.md` §13, *Read offline*) once offline opening becomes
drawable, and it is a sync change, so a structural one.

**Where.** The clear sign: step J3 (sessions). Keeping the live board on the device: a follow-up task
of its own. Nothing of it is built in this concept; an issue is opened for it when the concept's pull
request is opened.

**Plan.**

The clear sign, in J3:

1. `apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`: `waitSaid = $state(false)`, set by a
   2-second timer started when `isConnecting` begins and by a method `#refuseConnecting()`, which the
   changing acts reached by press, key, paste and drop call instead of a bare return
   (`keymap.ts`, `tools/router.ts`, `media/drop.ts`); cleared when the live document has arrived.
2. `apps/webapp/src/lib/whiteboards/chrome/BoardNotes.svelte`: a note with `role="status"` in the
   information tone under the title island, for `store.waitSaid && store.isConnecting`; its sentence
   follows `connectingReason`.
3. Locales: `app.whiteboards.wait_connecting` en "The whiteboard is still connecting. You can look and
   comment already; you can change it once it is connected.", de "Das Whiteboard verbindet sich noch.
   Ansehen und kommentieren geht schon; ändern kannst du, sobald die Verbindung steht.";
   `app.whiteboards.wait_offline` en "No connection. You see the board as last saved; you can change it
   once the connection is back.", de "Keine Verbindung. Du siehst den zuletzt gespeicherten Stand;
   ändern kannst du, sobald die Verbindung zurück ist." The reasons "refused" and "unreachable" keep
   their title sentences.
4. The dock is not dimmed: the design system's disabled look for subtle buttons is its own question
   (D-14).
5. `specification-client.md` §3.3, "As G built it": "Nothing else is drawn, so the usual wait of a few
   milliseconds shows nothing." becomes the note's rule: a note under the title says it at the first
   refused act or after 2 seconds, and the usual wait of a few milliseconds shows nothing.

The kept live board, as the follow-up (design brief first):

1. `packages/editor/src/live.ts`: the keeper gains `loadState()` and `saveState(state)`, or a second
   keeper for whole documents; `#restore` applies the kept state with the server's origin, not counted
   as unsent; the state is saved on `pagehide`, on `destroy` and at most once a minute; a document the
   server hands out empty drops the copy and keeps today's seed, and the device's edits since opening go
   out only as new objects, with the person told.
2. `apps/webapp/src/lib/data/unsentkeeper.ts` and `unsentdocs.ts`: a collection `live_state` among the
   device's own, deleted at sign-out, bounded to the most recently opened boards with a byte cap, and
   dropped when the replica drops the board.
3. `store/BoardStore.svelte.ts`: `isConnecting` is false once a kept state is applied. Whether a board
   read offline from a kept state is writable is the owner's (UC-CNV-01 *Where it ends*,
   `offline-sync.md` §13).
4. Documents: `offline-sync.md` §13, `specification-client.md` §3.3, UC-CNV-01 *Where it ends* if
   offline drawing is chosen, `security.md` if it lists device-kept data.

**Rules that change.**

- The clear sign: none of the released text; §3.3's "As G built it" note changes as in step 5.
- The follow-up, the owner decides: `offline-sync.md` §13, "While the server is away the web app
  answers a hub's boards and a board from the copy - one never opened included -, never writable.";
  UC-CNV-01 *Where it ends*, "a board read from the copy is read only", only if a kept board opened
  offline becomes drawable.

**Tests.**

- The clear sign: a store unit test with an injected timer (the note after 2 s, at once on a refused
  act, none once live); `whiteboardsession` with the socket held, as stage G's review held it for 8 s:
  the note appears at the first press with the note tool, after 2 s without a press, and goes once
  live; a normal opening shows no note.
- The follow-up: `packages/editor/test/live.test.ts` with the three merge cases; a keeper test for
  eviction and sign-out; a walk that opens, closes, holds the socket, draws, releases, and finds each
  note once.

**Open.** The real waiting time on a train was not measured; the size ratio is measured, the bandwidth
is not. For the follow-up: how much device storage the product may take is set nowhere and needs a
cap; whether pages, which use the same `LiveDocument`, keep their state too was not studied. A restore
made while a device was away replaces objects, so that device's edits of them are lost, as offline
edits are today (D-28).

**As J3 built it.** The clear sign, as planned in its words, with three departures. The timer and
the refusal are a pure class, `store/waitsign.ts` (`WaitSign`, `WAIT_SAID_MS` 2,000), since no unit
test drives `BoardStore` (D-16's note); `waitsign.test.ts` runs it on a timer moved by hand: said at
2 s and not before, at once and once on a refused act, never once the live document has arrived,
gone when it arrives, no timer left after leaving. The store's method is public,
`refuseConnecting()`, as the stage and `media/drop.ts` call it. The press is caught in
`Stage.svelte`'s `down`, before the router: `tools/router.ts` is pure and already answers a press
with `isWritable` false by doing nothing, so the stage says it for a press with a tool other than
select, the hand and the comment tool, which is not held while connecting. `keymap.ts` answers a
changing key while connecting with a new act `waits` instead of `none` (`keymap.test.ts` asserts
it, on purpose); paste and drop call the same method. The note is `BoardNotes`' first,
`data-board-waits`, a `Banner` in the information tone (`role="status"`): `wait_connecting` or
`wait_offline` for the title's *Connecting…* and *Not connected*, the title's own sentence for the
two other reasons. One premise was false: §3.3's "As G built it" does not end with "Nothing else is
drawn ..."; the sentence stands in its middle and is replaced there. `whiteboardsession` holds it
with the socket held and the page's clock paused: nothing before an act, the note at the first press
with the note tool and no note put, its words, status and tone, gone once live; held again, the note
after 2 s of the clock without a press; a normal opening shows none past 3 s. The kept live board,
the follow-up, is not built.

**Seen on `make dev` (J3).** With the live document's socket held, the note was absent when the
board was drawn and stood after the first N, at 1280 × 800 in English light and 390 × 844 in German
dark, in the information tone under the title island, as scene `states` places its notes.

**Fixed after J3's recheck.** A move or a resize with the select tool while connecting was refused
without the note until the 2 s fallback. The stage says it once a press on an object drags past the
still reach, and at a press on a grip; a click that only chooses and a pan stay silent.
`whiteboardsession`'s D-30 walk drags a note with the socket held.

**Fixed after J3's second recheck.** On touch a plain drag on an object moves the board by design
and is no refused act. A hold then a drag, the touch move, fell through to a pan without a sign;
the router now answers it with `waiting.refused`, which the stage turns into the note, and a press
finds the saved scene's objects while the live document is still empty. With the mouse the note
is said only for what would move once connected (`pressedAt`, `wouldMove`): not for a locked
object, nor for a connector joined at an end. `router.test.ts` holds both; `whiteboardtouch` walks
a plain drag (no note) and a held drag (the note) on a connecting board with the clock paused.

**Fixed after J3's fourth recheck.** The note was a status inserted with its sentence already set,
which not every screen reader reads. For a writer its status now stands mounted, empty and unseen
(`data-board-wait-region`), and takes the sentence when it is said, as the service desk's status
does; the design system's `Banner` keeps its own role and is not changed. `whiteboardsession` asserts
the status empty before the act and the same element holding the sentence after; it failed before.

## D-31 On a phone the "file too large" title breaks onto two lines

**Decision.** On a phone the import dialog's refusal keeps its full title, "Diese Datei ist zu groß
für ein Whiteboard" / "This file is too large for a whiteboard"
(`app.whiteboards.import_too_big_title`), on two lines in the dialog's bar. No shorter title is
written for narrow windows.

**Why.** At 390 px the import dialog is full screen, and its bar holds ✕, the title and
*Schließen* / *Close*. Measured with the design system's own fonts and sizes (IBM Plex Sans
Condensed, 18 px, semibold): the title has 217 px of room and needs 314 px in German, 242 px
against 275 px in English. The design system lets a dialog title wrap: `Dialog.svelte` sets
`overflow-wrap: anywhere` and no line limit, and the bar's items are centred, so a two-line title
stands beside its buttons. The design system's own story "Size L" wraps too (2 lines at 390 in
English, 3 in German). Of 44 fixed dialog titles of size M and L in the web app, 4 wrap at 390 in
German. `docs/design/voice-and-tone.md` §5.3 says: "Nothing is written to a measured width. A
string tuned to fit one line in English wraps badly in every other language." A shorter title below
`medium` ("Datei zu groß", 100 px) would be that measured-width writing, and it would change the
dialog's accessible name (the title, through `aria-labelledby`) when a phone turns. A shorter
sentence at every width ("Zu groß für ein Whiteboard", 204 px) still takes two lines at 360 in
German. Removing the bar's *Schließen* leaves the German title on two lines (310 px of room against
314 px). The body already says what happened: "{count} Objekte sind in „{name}“. Ein Whiteboard
hält {room}. Nichts wurde übernommen." (`app.whiteboards.import_too_big_found` and
`import_too_big_body`).

**Where.** Recorded in this concept's documents; nothing to build.

**Plan.**

1. `docs/backlog/whiteboard/build-plan.md` §11, the row "At 390 the refusal of a file past what a
   board holds breaks its title onto two lines": closed as kept, with the reason: a dialog title
   wraps (`Dialog.svelte`; `voice-and-tone.md` §5.3).
2. No code, no locale key, no test.

**Rules that change.** None.

**Tests.** None: nothing is built.

**Open.** The widths were measured on a copy of the bar with the same tokens, fonts and rules, not
in the running app; the build's own look on `make dev` (two lines at 390) agrees.

## D-32 On a tablet a large import lies partly under the import pane

**Decision.** At tablet widths (600 to 831 px) a large import took the whole stage at a larger
size, with part of it under the import pane. It is now always fitted whole in the room beside the
pane, smaller, and the import's toast counts as an edge of that room. The owner chose *everything
seen, words unreadable until one zooms in* over today's *readable, half hidden*.

**Why.** At 820×1180 the 17-object draw.io file is put at 83 %, with 3 objects wholly and 2 partly
under the 750 px tall pane, 57 % of their area. The cause is one rule in `fitShown`
(`apps/webapp/src/lib/whiteboards/store/reveal.ts`): where the room beside the pane is narrower
than half the stage, what does not fit there at its own size takes the whole stage. With a pane of
400 px at an inset of 16 (`packages/design-system/src/CanvasPane.svelte`) that is every stage from
600 to 831 px wide. An import chooses nothing, so nothing brings the hidden part into view, while
the toast says "17 objects brought in": the screen shows less than it says (P-11, honest about its
own state). The research proposed the larger of two rooms, beside the pane or the band below it. A
trial change in the running app showed that the band below wins at 820 (40 %) but puts 2 objects
under the toast "17 objects brought in · Undo" (toast at 255–565 × 1034–1092). Fitted beside the
pane only, the import stands at 35 % with nothing under the pane or the toast. 1440×900 (76 %) and
390×844 (31 %, the sheet) kept identical boxes, and `whiteboardimport` passed 16 of 16. At 35 % the
file's 13 px words are drawn as bars (`FAR_OUT_PX` is 6 screen px, `packages/whiteboard/src/text.ts`):
every object is seen, none can be read until one zooms in.

**Where.** Step J4 (the board on the screen).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/store/reveal.ts`: `fitShown` fits in the room it is given, at
   most at the area's own size, with the margin as today. `isNarrow` and the whole-stage branch are
   removed. A sheet from the foot keeps the room above it, as today.
2. `apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`: in `putImport`, the import's toast
   is shown before the fit, and `room()` counts the toast's box among the feet where it stands in
   the room (its top is the room's bottom there). The band below the pane is not used.
3. The opening fit with a pane (`fitShown(this.view, all, room)`) and the frame fit
   (`fitShown(this.view, box(frame), this.room())`) take the same rule; a board opened on a tablet
   with comments open no longer lies partly under the pane.
4. `apps/webapp/src/lib/whiteboards/store/reveal.test.ts`: at 820×1180 with a 400×750 pane the
   17-object box lies wholly beside the pane; at 1440×900 the result equals today's; a phone's
   sheet keeps the room above it.
5. `apps/webapp/e2e/whiteboardimport.test.mjs`: a walk at 820×1180 imports
   `infrastructure/boardfile/testdata/flow.drawio` and asserts that no imported object's box meets
   the pane's (`[data-board-side]`) or the toast's.
6. `specification-client.md` §9.1 changes as below.

**Rules that change.** `specification-client.md` §9.1, *Bringing in*: "fits the view to them at
most at their own size, in the room the pane leaves: above a phone's sheet always; beside a pane
too, but what does not fit there at its own size where that room is narrower than half the stage
takes the whole stage, so at 820 a large import may lie partly under the pane" becomes "fits the
view to them at most at their own size, in the room the pane leaves: above a phone's sheet, and
beside a pane, never under it nor under the import's toast; on a tablet a large import is then
small enough that its words are drawn as bars until one zooms in".

**Tests.**

- `reveal.test.ts`: the fit beside the pane at 820×1180, unchanged at 1440×900, the room above a
  phone's sheet.
- `whiteboardimport`, a new walk at 820×1180: no imported object under the pane or the toast. No
  existing walk asserts the zoom at 820, so no walk changes.

**Open.** How small is still useful was not tested with people; at 35 % the words are bars. A
board of 200 notes at a tablet width was modelled (10 %), not walked. Interacts with D-33: where a
pane runs to the foot of a low window, the room beside it is the only one, which this rule already
uses.

**As J4 built it.** As planned. `fitShown` fits in the room it is given and nothing else; `room(true)`
counts the stack of messages (`[data-toast-stack]`, an attribute added to `frame/ToastStack.svelte`)
as an edge where it stands across the room, and `putImport` shows its message before it fits. The
opening fit counts it too while the import's pane is open (a board just made of a file says its
import at its first opening). The released sentence of §9.1 had grown since the decision quoted it
("takes the stage's whole width below the room's top … never under the title islands"); the new
sentence keeps "never under the title islands". Tests: `reveal.test.ts` - the walk-free cases
"at 820 the room beside it is too narrow, and the whole stage is used" and D-29's "at 820 beside the
pane an object shown in the whole width" asserted the whole-stage branch this decision removes, and
were rewritten to the room; a new case at 820 × 1180 with a 400 × 750 pane, and 1440 equal to
`fitInRoom` as before. `whiteboardimport`, "820 px: a large import lies wholly beside the import
pane …": the walks' draw.io answer (nine objects, 880 × 520; the walks convert nothing, so the
17-object file of the probe is not read) is fitted at 35 % with no object under the pane or the
message; on the build with the old `fitShown` it failed.

**Fixed after J4's review.** Nothing proved the message as an edge: at 820 × 1180 the fit is bound
by the width, so `room()` without the message passed the walk too. `whiteboardimport`, "1440 × 560:
a large import fitted by the room's height stands above its message, none under it", fits by the
height, where the message's band is the edge the import would reach.

## D-33 In a very low window a pane's sheet leaves almost no board

**Decision.** In a low and wide window (less than 500 px high and at least 600 px wide, a phone in
landscape), a board's pane keeps its top below the top islands and runs down to the foot of the
board. The people island stays where it is, and the dock is capped to the free room and scrolls
inside its bar. Narrow and low windows (390 × 380) keep today's sheet. A trial change in the running
app refuted the first proposal (the pane over the stage's whole height) and showed this variant
works, so the variant is what was decided.

**Why.** Today the pane's rule is by width only: at 600 px and wider it stands beside the board under
the top islands with `max-block-size: calc(100% - 2 * var(--sp-200) - 2 * var(--density-control-md-min) - 3 * var(--sp-200))`;
below 600 px it is a sheet of at most 60 % (`packages/design-system/src/CanvasPane.svelte`). All seven
of the board's panes use it (session, comments, history, pointing here, frames, export, import;
`apps/webapp/src/lib/whiteboards/chrome/panes/BoardPane.svelte`). A phone in landscape is wider than
600 px, so it gets the side pane squeezed between the islands and the dock. Measured on `make dev`
with all seven panes opened in turn:

| Window | Today | Full-height pane (refuted) | The variant (decided) |
|---|---|---|---|
| 844 × 390 | pane 400 × 166, body 16–92 px | body 128–236 px; meets the dock; the moved people island covers the end of the title island | pane 380 × 246, body 96–172 px; meets nothing |
| 667 × 375 | pane 400 × 151, body 16–77 px; meets the view corner | body 145–221 px; meets the dock; the 500 px dock does not fit the 351 px room | pane 300 × 231, body 81–157 px; meets nothing |
| 390 × 844, 1440 × 900 | — | unchanged | the query does not apply |

The full-height pane needs the other chrome to move beside it, and in the real app it does not fit:
the top-end island is 203 px wide and the dock 500 px, in a room of 351–448 px. The variant keeps
every island visible and gives 81–172 px of body instead of 16–92. The narrow and low case (390 ×
380) keeps the sheet: a smaller sheet (50 %) leaves the board 124 px instead of 86 but the sheet's
body falls to 16 px. The design system has no height breakpoint: `primitive.breakpoint` in
`packages/design-system/tokens/tokens.json` holds compact 0, medium 600, expanded 905, large 1240 and
xlarge 1600 px, and no `@media (height …)` exists in `packages/design-system/src` or
`apps/webapp/src`. Comparable tools treat a window lower than 500 px as a phone. The on-screen
keyboard does not cause the low window: the page sets no `interactive-widget`
(`apps/webapp/index.html`).

**Where.** A follow-up task of its own. Nothing of it is built in this concept; an issue is opened for
it when the concept's pull request is opened. It changes a design-system component and adds a token,
so the design-system part is a design-system task; it concerns all seven panes, not the import.
Until then a low window keeps today's pane.

**Plan.**

1. Token, `packages/design-system/tokens/tokens.json`: `primitive.breakpoint` gains a height bound,
   `low` 500px, described as "a phone in landscape: a pane runs down to the foot". `make tokens`.
   A media query cannot read a custom property, so the query writes `500px` with the lint-ignore
   comment the file's `600px` query carries, and names the token. The new token and the component
   change need the owner's word as design-system changes; this decision gives it for this rule.
2. `packages/design-system/src/CanvasPane.svelte`: `@media (height < 500px) and (width >= 600px)`
   keeps `inset-block-start` below the top islands, sets `inset-block-end: var(--sp-200)` and lifts
   the `max-block-size` bound, so the pane runs to the foot; its width is
   `min(var(--layout-pane-width), 45%)` (380 px at 844, 300 px at 667 in the trial). A story in
   `packages/design-system/src/CanvasPane.stories.ts` at 667 × 375.
3. The board's dock, `apps/webapp/src/lib/whiteboards/chrome/BoardDock.svelte` (`.dock-at`): in the
   same window, with a pane open, the dock is capped to the room between the undo island and the
   pane (`max-inline-size`), stands there rather than centred in the whole stage, and scrolls inside
   its bar. The people island does not move.
4. `apps/webapp/src/lib/frame/viewport.svelte.ts` gains `isLow` beside `isCompact` (one `watch`), so
   the store and the chrome read one answer.
5. The room the board reads (`BoardStore`'s room, `apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`)
   ends at the pane's edge as today; no change there.
6. Documents: `docs/design/design-system.md` (the five widths and `CanvasPane`'s entry);
   `specification-client.md` (the pane's place); `build-plan.md` §11's row marked built.

**Rules that change.**

- `CanvasPane.svelte`'s head comment, "Below `medium` it is a sheet from the foot with its grabber.",
  stays and gains: "In a window lower than `low` and at least `medium` wide it runs from under the top
  islands to the foot."
- `docs/design/design-system.md` §4, the `CanvasPane` entry ("under the top islands, … below `medium`
  a sheet from the foot with its grabber"), gains the same clause.
- `docs/design/design-system.md`, "**The five widths.** `primitive.breakpoint` carries five steps",
  gains the height bound `low` beside the five widths.

**Tests.**

- A design-system story at 667 × 375 for `CanvasPane`.
- A new walk case in `apps/webapp/e2e/` (the board's screen suite) at 844 × 390 and 667 × 375 with a
  touch pointer: each of the seven panes opened in turn; its box meets neither the dock, the top
  islands nor the view corner; its body is at least 80 px high; nothing changes at 390 × 844 and
  1440 × 900. No walk runs a window lower than 500 px today, so the existing suites cannot hold it.

**Open.** At 667 × 375 the dock already overlaps the undo island today, and in the variant as tried it
still did (it scrolled, 498 of 317 px at 667 and 498 of 414 px at 844); step 3 places the dock
between the undo island and the pane to end that, which was not tried. The variant was not run
through the existing suites (the full-height trial passed `whiteboardscreen`, `whiteboardcards` and
`whiteboardsession`). Whether 45 % or a fixed width reads better at 667 was not compared.

## D-34 A mentioned person is a chip when read but "@Name" text when written

**Decision.** A board's three comment fields (a new comment, a reply, a rewrite) keep writing a named
person as "@Name" text in this concept. The shared comment field with person chips, the pages' editor
inside the design system's `Composer` as entry comments use it, is a follow-up task of its own. That
task also takes the use case of entry comments with it, which promises "`@` for people" that is not
built. The first proposal, chips in the board's fields inside this concept, was changed after a trial
change in the running app showed it is a bigger change than proposed.

**Why.** All three fields are `Textarea`s (`apps/webapp/src/lib/whiteboards/CommentComposer.svelte`,
`apps/webapp/src/lib/whiteboards/BoardComments.svelte`). The person picker types `@Name ` into the
text, and `mentionsBack` (`apps/webapp/src/lib/data/whiteboards.ts`) turns it back into
a link labelled `@Name` to `hubtask:person/<id>` only for a whole name left unchanged; the read view draws the person
highlighted. The binding scene `comments` draws the person as a chip inside the field, so the build
differs from the scene. Entry comments already write with the pages' editor
(`apps/webapp/src/lib/people/CommentPanel.svelte` passes `apps/webapp/src/lib/entries/RichText.svelte`
to `Composer`), but their mention dialog (`apps/webapp/src/lib/entries/MentionDialog.svelte`) offers
entries and inventory objects only. UC-WRK-19 (`state: built`), *Where it ends*, says: "Comments are
written and read in the pages' editor (E-3): its marks, `@` for people and entries, `/` to insert".
People are mentioned nowhere but in a board's comments.

A trial change in the running app built only the new-comment field on `Composer` with `RichText` and
a *Mention* button opening the existing `PersonPicker`. What worked: three chips for two people both
called "Ann Lee" and one called "Ann Leeds" kept their three correct identities; Backspace removes a
chip whole; the field fits the pane at 1440 and 820 and the sheet at 390. What must be solved first:

1. Old comments read differently in the editor: `a_b_c` shows an italic b, a line starting with `#`
   becomes a heading, `~~x~~` a strike, and a rewrite of `snake_case_name` changes its words to
   `snake*case*name`. An old mention, a link labelled `@Name` to `hubtask:person/…`, parses as a link, not a chip: the
   editor reads a reference only with an empty label (`packages/editor/src/markdown.ts`).
2. The reading view and all three fields must switch in one step: the new field writes `*` and `_`
   with a backslash, and today's read view shows "2\*3".
3. The editor as it is loses the space after a chip ("@Ann Leedsend"), and Ctrl/⌘ Z after removing a
   chip empties the field (the history does not survive `insert`). The picker shows two people of one
   name with nothing to tell them apart.
4. On a phone the composer takes 220 of the sheet's 478 px, about 80 px left for the threads; today's
   field is one line.

Five walks of `whiteboardcards` assume a `textarea` and failed with the trial (69 of 75).

**Where.** A follow-up task of its own. Nothing of it is built in this concept; an issue is opened for
it when the concept's pull request is opened. This concept keeps the "@Name" text fields and names
the difference from scene `comments` in `build-plan.md` §8.

**Plan.**

1. Count first: a query over `whiteboard_comment.body` for `_`, `*`, `~~`, `#` and `- ` at a line's
   start tells how many old comments change their reading. Either they are few, or old bodies are
   read as plain text until their first rewrite.
2. `packages/editor/src/markdown.ts`: read a link labelled `@Name` to `hubtask:person/<id>` as a person
   reference, beside today's empty label, so old mentions become chips; write a person as
   a link labelled `@Name` to `hubtask:person/<id>` (`specification.md` §2.4's mention), the name through a `label`
   callback to `toMarkdown`.
3. `packages/editor/src/editor.ts`: a `person` reference is drawn as a chip whose label is the
   application's (`ReferenceDrawing.label`). Inserting a chip inserts the node and a following text
   node with its space, not Markdown through `insert`, so the space survives and the editor's undo
   history is kept.
4. `apps/webapp/src/lib/entries/RichText.svelte`: the drawing's label is "@" plus the person's current
   name, or `app.people.unnamed` without a name; opening does nothing for a person.
5. `apps/webapp/src/lib/people/PersonPicker.svelte`: two people of one name are told apart (their
   e-mail address or a second line).
6. `CommentComposer.svelte` and `BoardComments.svelte`: the three fields become `Composer` with
   `editor={RichText}`, as `CommentPanel.svelte` does; *Mention* opens a small dialog holding
   `PersonPicker`. The read view draws a body with `RichText`, not editable. All of this in one step.
   On a phone the composer has a compact form (the format bar folded).
7. `apps/webapp/src/lib/data/whiteboards.ts`: `commentParts` reads both label forms; `rewritable` and
   `mentionsBack` are no longer used and are removed with their tests, in their own commit, the
   reason named in the pull request.
8. Entry comments: their mention dialog offers people too, so UC-WRK-19's "`@` for people" holds; a
   person named in an entry comment is told as on a board. This touches the work context's comments
   and needs its own design brief.
9. Documents: `specification-client.md`'s comments part says the composer is `Composer` with the
   pages' editor and a person a chip; `build-plan.md` §8's difference for scene `comments` and §11's
   row are closed.

**Rules that change.** None in this concept. UC-WRK-19's *Where it ends* is not changed: the
follow-up makes its "`@` for people" true. Until it is built, UC-WRK-19's *Today* is to say that
entry comments mention entries and inventory objects only. UC-CNV-09's *Where it ends*, "A mention
names a person of the workspace", stays.

**Tests.**

- `packages/editor/test/markdown.test.ts`: a person reference with and without a label reads as a
  chip and writes back as a link labelled `@Name` to `hubtask:person/<id>`; an entry still writes an empty label.
- `apps/webapp/src/lib/data/whiteboards.test.ts`: `commentParts` reads both label forms.
- `apps/webapp/e2e/whiteboardcards.test.mjs`: the five walks that look for the `textarea`, its
  `inputValue()` or the *Name someone* button are rewritten against the editor and the mention
  dialog, with the pending pin's focus and Escape in the picker asserted again ("C and a click on an
  object draw the pending pin …", "after C and a click the composer's field holds what is typed …",
  "Escape in the person picker closes the picker only …", "a person chosen into a new comment or a
  reply shows as @Name and is sent as their address", "the comments pane shows open or resolved
  threads …"). A walk names Ann Lee twice and Ann Leeds, edits the words around the chips, saves and
  reads three unchanged person addresses back; Backspace into a chip removes it whole; Ctrl/⌘ Z
  brings it back.
- The existing test of UC-CNV-09 check 2 (a rewrite tells only the people it adds) stays unchanged.

**Open.** The reply and rewrite fields and the read view were not built in the trial. No screen
reader was run: whether a chip in the field is read as "@Ann Lee" needs a screen reader on macOS and one on Windows. Whether
the people named in the trial's comment were told was not checked. The count of old comments with
marks was not made.

## D-35 A page's or a board's card in an exported picture shows only its title

**Decision.** An exported SVG or PNG drew every card as a bare box with its key and title. It now
draws each card's data as the board draws it and leaves out its controls: a page's icon or glyph,
a board's glyph and its object count, an entry's person and status. The open mark, the tick's
empty box and the press areas stay out of the picture.

**Why.** `case 'CARD'` in `packages/whiteboard/src/svg.ts` draws an outline, a head of `key` and
`✓`, and the title; `CardWords` holds only `title`, `key` and `completed`. The board's
`apps/webapp/src/lib/whiteboards/stage/render/Card.svelte` draws a page or board card with its top
band, tile, emoji or glyph (`book-open`, `frame`), the bold title and for a board "N objects", and
an entry card with key, title, the person's initials, the status lozenge and the tick. The gap is
wider than the page and board cards: an entry's card in a picture falls short of UC-CNV-03 check 2,
"each card drawn with what the reader sees of its entry", and UC-CNV-02 check 9, "A card shows the
person its entry is on beside its key, and its status in the words of the workflow in force". A
probe with the repository's own `toSvg` drew today only the words (key, title, "Nicht verfügbar"),
and a prototype drew the band, tile, emoji, glyphs as SVG paths, the count, the initials and the
status, matching scene `cards`. The frame's glyph is already exported as the icon's own SVG
elements, so the page and board glyphs need no font. The object count is read when the board opens
(`references:resolve`, `specification-client.md` §8.7); a picture is a snapshot of that moment, as
the screen is. The status words, tones and product colours reach `svg.ts` as data, the way the
label colours do, so `packages/whiteboard` stays free of the design system. No contract change and
no new dependency.

**Where.** Step J4 (the board on the screen).

**Plan.**

1. `packages/whiteboard/src/svg.ts`: `CardWords` gains the optional members `kind?: 'ENTRY' |
   'PAGE' | 'WHITEBOARD'`, `icon?: string | null`, `count?: number`, `person?: string` (initials)
   and `status?: { label: string; bg: string; fg: string }`. `PictureOptions.glyph` becomes a
   glyph per kind (`frame`, `page`, `board`); the package is no contract, so the member may be
   renamed. `Colours` gains `product?: (kind: 'PAGE' | 'WHITEBOARD') => { surface: string; ink:
   string }`. `case 'CARD'` draws the three kinds at `Card.svelte`'s positions (the tile 24, the
   glyph 14, the title at y+31, the count at y+56; for an entry the key at y+24, the initials at the
   right edge less 22 in a circle of radius 10, the lozenge 20 high at the foot).
2. `apps/webapp/src/lib/data/whiteboards.ts`, `pictureColours`: adds `product` from the theme's
   `product.pages` and `product.whiteboards` values.
3. `apps/webapp/src/lib/whiteboards/export/exports.ts`, the `card` option: answers `kind` (from
   `cardKind` in `apps/webapp/src/lib/whiteboards/cards.ts`), `icon`, `count` (the target's
   `element_count`), `person` (`initialsOf` from `apps/webapp/src/lib/data/grants.ts`, as
   `Card.svelte` uses it) and `status` from `cardStatus` and the design system's `lozengeLook`,
   resolved to the tone's two colours of the chosen theme. `glyph()` builds the `page`
   (`book-open`) and `board` (`frame`) glyphs too.
4. No new locale key: `app.whiteboards.objects` and `app.whiteboards.card_unavailable_export`
   exist. An unavailable card keeps "Not available".
5. `specification-client.md` §9.2 changes as below.

**Rules that change.** `specification-client.md` §9.2, "L-2, as acceptance: an export holds the
pictures, the first page of a PDF's card, the makers' names at the foot of the notes, the marker in
the colour the screen draws (the label's `fg`, at the marker's opacity), frames drawn as the screen
draws them (fill and line, not dashed), and the objects in the screen's order (§3.3), pins, votes
and handles left out." gains, before "and the objects in the screen's order", the item "cards as
the board draws them, without their open mark, the tick's empty box and their press areas". No use
case changes: the change meets UC-CNV-03 check 2 as written.

**Tests.**

- `packages/whiteboard/test/geometry.test.ts`, a new test: a page's card draws its icon or glyph, a
  board's its glyph and count, an entry's its initials and status lozenge (a `rect` in the given
  fill); no open mark. The existing test that keeps a card's words inside the card stays.
- `whiteboardexport`, a new walk: an export with a page and a board card whose SVG holds the count
  text.

**Open.** An emoji page icon in an SVG opened on another machine is drawn by that machine's emoji
font, as an emoji text object is today; not tried on other systems. The prototype's status colours
were approximated; the build takes them from the tokens.

**As J4 built it.** As planned, with these differences. `CardWords.count` is the count in words
("38 objects", `app.whiteboards.objects`), not a number, since `packages/whiteboard` holds no
sentence. `PictureOptions.glyph` became `glyphs: { frame, page, board }`. `Colours` gained
`product`, and, to draw the entry card as the board does, `accent` (its band), `person` (the
initials' circle and ink) and `subtle` (the key and the count); the status carries its tone's
`border` too, as the board's lozenge has one. A ticked entry card keeps its ticked box, its words
struck through; only the empty box stays out. A card the reader cannot see keeps "Not available".
Tests: `geometry.test.ts`, "a page's, a board's and an entry's card are drawn with their data …";
the first SVG test asserted the key and the tick as one head, "trv-12 ✓", which the card no longer
draws, and now asserts the key and the tick apart; the frame glyph's test passes `glyphs.frame`.
`whiteboardexport`, "an SVG draws a page's card with its glyph and a board's …": failed on the
build with the old `svg.ts` (no count), passes now.

**Fixed after J4's review.** The sentence above that a ticked entry card keeps its ticked box held
for a writer only: the board draws the tick where the person may tick (`Card.svelte`, `ctx.isWritable`),
so a reader's picture drew a tick the reader's board does not. `CardWords.tick` now says whether
the tick is drawn, and the export passes it only where the board is writable for this person; the
words stay struck through for everyone, as on the board. A card's title was cut by counted
characters, so a word longer than a line ran out of the card (200 × "A" on a page card drew one text
about 2,800 units wide); `PictureOptions.titleLines` now breaks it as the board does, which the
export answers with `titleLines` of `cards.ts` and the board's measurer, and `svg.ts` keeps the
counted fallback without it. The tile's glyph is drawn at the side it is given, not at a constant 14.
Tests: `geometry.test.ts`, "a card's title is drawn in the lines the screen breaks it into …" and "a
page's and a board's glyph on a card's tile is drawn at the side it is given", both failed on the
`svg.ts` before; `whiteboardexport`, "an SVG breaks a card's long word as the board does …" and "a
ticked entry card keeps its tick in a writer's picture and has none in a reader's …".

**Fixed after J4's screen review.** The review saw an open entry card's status lozenge in a picture
start where it would follow the tick box, a gap at its left. Read against the board, the picture is
right as it stands: `Card.svelte` draws the lozenge at x + 42 whether the box is drawn or not, so a
reader's board, which draws no box, shows the same gap (seen on `make dev` in the review's own
captures). The picture draws no empty box and puts the lozenge where the reader's board puts it;
`geometry.test.ts`, "a page's, a board's and an entry's card are drawn …", already asserts both.
Nothing was changed. Whether the lozenge moves left where no box stands is a change to the board's
card, noted for Z1 (`build-plan.md`).

**Fixed after J4's second screen review.** An SVG made about 1 s after opening the board drew its
entry cards without initials (1 of 1). The picture reads a card's person with `accounts.nameOf`
while it draws (`export/exports.ts`, `svgOf`), and the names are asked only once the cards are
resolved (`BoardStore.resolveCards`), so a picture drawn before their answer drew none. A picture
now waits for the names it draws, the cards' people and the notes' makers, beside its pictures'
bytes (`accounts.named`, answered once each name is known, refused or given up). Test:
`whiteboardexport`, "a picture made before the names of the people on its cards are read waits for
them …", which holds the names' read until the export is under way (failed 3 of 3 on the build
before, passed 3 of 3 after). Offline the picture does not wait: where the app knows the device is
offline (`live.state`), it is drawn at once with the names already known, and a wait under way ends
when the device goes offline (`export/names.ts`). Tests: `names.test.ts`, and `whiteboardexport`,
"a picture made offline does not wait for names that cannot come …", gone offline before the export
and during its wait, the names' read never answered. Open: a server that does not answer holds the
picture until each of the five reads has run out its 10 s and the waits of 1, 2, 4 and 8 s between
them have passed, about 65 s; a refusal that names a long `Retry-After` is waited out as named, with
no cap (`accountbatch.ts`). The engine's own sense of the server unreachable is not offered to the
app, so neither ends the wait.

## D-36 A web address pasted alone becomes a sticky note

**Decision.** A text that is only a web address, pasted onto the board, became a sticky note with
the address as words that cannot be followed. It now becomes a *Web link* object, and a column of
such addresses, one per line, becomes one web link each. Anything else stays text as today, and a
paste into an open field always stays text.

**Why.** `specification-client.md` §8.2's paste row reads: "`clipboardData.files` first; then the
board's own format (`readCopied`, `PKG/clipboard.ts:59`); then a Hubtask address alone (§8.7);
then a spreadsheet (§7.5); then plain text: one note per line". A web address is plain text there,
although the board has a kind for it. A *Web link* holds only its address and fetches nothing: no
title, no preview, no server call, so no outbound HTTP and rule 6 is not touched. The server
accepts a link only through `WebAddress` (`core/domain/model/whiteboard/Scene.go`): http or https,
a host, no whitespace, at most `MaxURLLength = 2048`. The typing helper `linkAddress`
(`apps/webapp/src/lib/data/whiteboards.ts`) is too loose for a paste: a probe showed it makes
`https://…` of `example.org/plan` and even `notes.txt`, and accepts a space inside an address. A
probe over 21 texts with the stricter rule below made web links of https, http, an upper-case
scheme, spaces around the address, a picture's address, a 2,040-character address, an IDN host
(stored as `xn--bcher-kva.example`) and an installation page that is no card; it kept notes for
words around an address, no scheme, `v1.2`, `notes.txt`, `mailto:`, `javascript:`, `ftp:`, a space
inside and 3,000 characters. An address carrying U+202E in its path is stored percent-encoded, so
it hides nothing when drawn. A Hubtask address pasted alone already becomes its card (§8.7), and
comparable tools turn a pasted address into a link object.

**Where.** Step J4 (the board on the screen).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/cards.ts`, beside `cardOfPaste`: a new
   `webLinksOfPaste(text): string[] | undefined`. Every non-empty trimmed line starts with
   `http://` or `https://` (any case), holds no whitespace, parses with `new URL` to protocol http
   or https with a host, and has an `href` of at most 2,048 characters; at most as many lines as the
   plain-text paste's existing bound. It returns the `href`s, or nothing when one line fails.
2. `apps/webapp/src/lib/whiteboards/stage/Stage.svelte`, `pasted`: after `cardOfPaste` and before
   `readCopied`, a paste whose `webLinksOfPaste` answers is prevented and handed to
   `store.putLinks(links)`.
3. `apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`: a new `putLinks(urls)` puts one
   `LINK` per address at `landing()`, laid out as one act's grid (`actLayout` in
   `apps/webapp/src/lib/whiteboards/media/place.ts`, as notes from a text are), in one undo step,
   and announces `app.whiteboards.links_pasted`. The dialog's `putLink()` stays.
4. `locales/en.json` and `locales/de.json`: `app.whiteboards.links_pasted`, en "{count, plural,
   one {# web link put} other {# web links put}}", de "{count, plural, one {# Weblink eingefügt}
   other {# Weblinks eingefügt}}".
5. `specification-client.md` §8.2 changes as below; the "As H built it" note of §8.7 names
   `webLinksOfPaste`.

**Rules that change.** `specification-client.md` §8.2, the paste row: "then a Hubtask address
alone (§8.7); then a spreadsheet (§7.5); then plain text: one note per line" becomes "then a
Hubtask address alone (§8.7); then web addresses alone, one per line, written with http or https,
each a web link; then a spreadsheet (§7.5); then plain text: one note per line". No use case
changes; UC-CNV-01 check 8 (web links) holds as written.

**Tests.**

- `apps/webapp/src/lib/whiteboards/cards.test.ts`: an http or https address alone, or one per
  line, is a web link; words around it, no scheme, `mailto:`, a space inside or more than 2,048
  characters are not (the probe's cases).
- `whiteboardcards`, a new walk: an address pasted alone becomes a web link, and Ctrl/⌘ Z takes it
  back. UC-CNV-01 check 8's test keeps proving the address read back.

**Open.** Whether people expect a column of addresses to become several links is assumed from
common use, not measured. Several lines were not run in the probe; the rule is the same check per
line. On a freshly opened board a paste does anything only once D-38 is built.

**As J4 built it.** As planned, with one premise corrected: notes from a text are laid out by
`gridOf` of `media/place.ts` (`actGrid` in the store), as several entries are, not by `actLayout`,
which lays out files; `putLinks` takes the same grid. `webLinksOfPaste` takes at most as many lines
as a board holds (`MAX_ELEMENTS`); past that the text goes on to the plain paste, which refuses it
with its own sentence. A web link's drawing carries no `data-id`, so the walk finds a link by its
name ("Open example.org in a new tab"). Tests: `cards.test.ts` (the probe's cases, a column of
addresses, an IDN host, a hidden character written out, 2,048 characters and one more);
`whiteboardcards`, "web addresses pasted alone become web links …": one address, then two lines,
then Ctrl/⌘ Z taking the two back in one step; it failed on the build without the paste's branch
(no link saved) and passes with it.

**Fixed after J4's review.** A copy of one cell or one column of cells holding web addresses, from a
spreadsheet or the board's own table (`tsvOf` and `htmlTableOf`), has no tab in its plain text, so
the paste put web links and left the chosen cells empty. Web addresses become web links now only
where the clipboard's HTML holds no table's cells (`clipboardValues`); otherwise the paste goes on
to the values as before J4. §8.2's paste row says so, and `build-plan.md` §10 names the difference
from the rule above. Tests: `whiteboardtable`, "a cell holding a web address, copied and pasted into
another cell, fills that cell and puts no web link", failed on the build before (a web link put,
the cell empty) and passes now; `cards.test.ts` holds the bound of `MAX_ELEMENTS` lines.

## D-37 On a phone a card's open mark is 8 px small

**Decision.** A page's or board's card has a small open mark that shrinks with the board: 8 × 8 px
on a phone's opening at about 36 %. The mark stays as it is, and `specification-client.md` §13
says that it passes WCAG 2.2 success criterion 2.5.8 through its *Equivalent* exception: the chosen
card's bar *Open* does the same at 44 px. A double click or double tap on a card opens it, as it
opens a file.

**Why.** The mark is a link of 22 × 22 board units in
`apps/webapp/src/lib/whiteboards/stage/render/Card.svelte`, so 22 px at 100 % and 7.9 px at 36 %
(measured). A tap on a card chooses it, and its bar offers `card.open` first (`CARD:
['card.open', …]` in `apps/webapp/src/lib/whiteboards/bars.ts`); Enter on a chosen card opens it
(`keymap.ts`). WCAG 2.2 SC 2.5.8 asks 24 × 24 CSS px except where "the function can be achieved
through a different control on the same page that meets this criterion", and "the requirement is
independent of the zoom factor of the page". The bar's *Open* (60.6 × 44 px measured) is that
control at every zoom. A mark drawn at a least screen size, as a pin is, would be 24 px at 36 %:
67 board units, taller than the page card itself (52 units, 18.7 px on the screen), hiding the
title and turning a tap meant to choose into one that leaves the board. Today a double click on a
card does nothing: `doubleClicked` (`apps/webapp/src/lib/whiteboards/tools/router.ts`) opens a
`FILE` or `IMAGE` and sends `object.edit` for every other object, and editing returns for a card. A
double tap that opens a card gives a phone a target the size of the card and makes cards and files
consistent. Drawing the mark without its link at small zooms waits until someone shows that taps
near the corner open the card by mistake.

**Where.** Step J4 (the board on the screen).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/tools/router.ts`, `doubleClicked`: a target of kind `CARD`
   answers `command('card.open', { id: target.id })`, before the `object.edit` line.
2. `apps/webapp/src/lib/whiteboards/stage/Stage.svelte`: the effect handler that runs the
   router's commands (where `file.open` calls `store.openFile`) gains `card.open`, which calls
   `store.openCard` for the object of that id.
3. No locale key.
4. `specification-client.md` §13 and §5.3 change as below.

**Rules that change.**

- `specification-client.md` §13, the row "2.5.8 Target size": "swatches, handles and tools at
  24 px, 44 px on a coarse pointer (`layout.target`); the pins' 44 px hit (`CANVAS:1764`, kept)"
  gains "; a card's open mark and an entry card's key are drawn in board units, and at every zoom
  the chosen card's bar *Open* (44 px on a coarse pointer) and Enter are the equivalent control
  (2.5.8, *Equivalent*); a double click or tap opens a card as it opens a file".
- `specification-client.md` §5.3, the row "object | select | any, double click / double tap | — |
  edit its words, open its file, enter a table's cell" becomes "… | edit its words, open its file or
  its card, enter a table's cell".

**Tests.**

- `apps/webapp/src/lib/whiteboards/tools/router.test.ts`: a double click on a card opens it, as on
  a file.
- `whiteboardtouch`, a new walk at 390 × 844 with the board fitted: a double tap on a page's card
  opens the page. The same walk taps ten points within 12 px of the mark's centre and counts those
  that open the page instead of choosing the card.

**Open.** Whether a finger near the corner opens a card by mistake is not measured; the walk's ten
taps measure it. If any of them opens the page, the mark is drawn without its link below the zoom
where it is under 24 px, so a tap there chooses the card; if none does, the mark stays as decided.
The numbers above come from a prototype drawn with `Card.svelte`'s numbers, not from the app.

**As J4 built it.** The double click and tap as planned: `doubleClicked` answers `card.open` for a
card, and the stage opens the card of that id (`router.test.ts`, whose card row asserted the old
`object.edit` and now asserts `card.open`, the behaviour changed on purpose). The walk of
`whiteboardtouch` ("a double tap on a page's card opens the page …", 390 × 844, a page card and a
far note so the opening fits the board at 29 %, the mark 6.5 px) taps ten points 6 to 12 px from
the mark's centre, each after a tap far away so no two make a double tap. On the build with the
mark's link, 8 and then 7 of 10 opened the page: Chromium moved the finger's click onto the link
(the click's point stood on the mark, not where the finger touched). So the *Open*'s branch was
taken: under a finger - a coarse pointer or a phone width - the mark is drawn without its link where
its hit stands under 24 px (`--sp-300`) on the screen, and a tap there chooses the card; after it,
0 of 10 opened the page and the double tap opens it. A mouse keeps the link at every zoom, because
the mark is 22 units and the rule read for every pointer would take the link away at 100 % on every
desktop (`build-plan.md` §10). Open: an entry card's key is a link of the same kind and was not
measured; a screen reader's list of links loses the mark where it is drawn without its link.

**Fixed after J4's review.** `Card.svelte` read the pointer by a `matchMedia` nobody watched; it
now asks the app's `viewport.isSpacious`, the same question (a coarse pointer or below `medium`)
kept up to date. The walk's ten taps said each chose the card while about half landed on the empty
board; they now land on the card beside the mark - from straight below it round to its left, each
6 to 12 px from its centre and outside it, each after a tap that chooses the far note - and each is
asserted to choose the card (0 of 10 opened the page). §8.7's "As H built it" note names the
finger's case.

**Seen in J4's screen review.** The decision's premise that the chosen card's bar offers *Open*
does not hold on a phone: at 390 px a tap on a card shows no bar. There *Open* is reached through
*Properties*, an icon alone in the dock, or by the double tap. Left for Z1 (`build-plan.md`).

## D-38 A freshly opened board does not take keyboard shortcuts

**Decision.** A board that opened did not have the keyboard focus, so its keys and a paste did
nothing until it was clicked, and C opened the app's *Create* dialog. The board now takes the focus
when it opens, unless a layer or a text field outside it holds the focus, and gets it back with the
new object chosen after an act of *Insert* put something on it. A cancelled dialog returns the focus
to *Insert*. The canvas's accessible name becomes short, and its key hints one description.

**Why.** The board's keys are one `onkeydown` on the canvas `<svg role="application"
tabindex="0">` in `apps/webapp/src/lib/whiteboards/stage/Stage.svelte`, and copy, cut and paste
act only while that canvas is `document.activeElement` (`focused()`, `pasted`). Nothing focused it
on opening. `specification-client.md` §11.4 says the keys are "handled by `keymap.ts` on the
focused canvas"; §13's 2.4.3 row says "a dialog returns focus to its opener". The WAI-ARIA APG
modal dialog pattern returns focus to the invoking element unless the task completed in the dialog
is directly related to a next step in the work flow, which putting an object on the board is.
Comparable tools focus their editor when it mounts. A trial change in the running app (the walks' browser,
1440×900) confirmed the proposal:

- A board opened by a click on its link had the focus on the canvas (today `body`); C chose the
  comment tool (today *Create* opens).
- After a reload, Ctrl/⌘ V with an address on the clipboard put a note (today nothing).
- After *Insert* › *Web link*, the focus was on the canvas with the link chosen, and Delete took it
  off (today the focus is on *Insert*). A cancelled dialog returned to *Insert*.
- A board opened beneath the first-use tour or the command palette left the focus there.
- A board embedded in a page is another component and cannot take the page's focus.
- `whiteboardkeys` 16 of 16, `whiteboardwork` 22 of 22, `shell` 8 of 8 and `pagewhiteboard` 6 of
  6 passed.

The trial changed one point of the plan: the new keys sentence and the existing hint read together
said "N adds a sticky note" twice and ran to about 330 characters, so they are merged into one
description. Found on the way: today's name `app.whiteboards.canvas` (`locales/en.json`) says
"Space ticks a card" and "V votes while a vote runs", which `keymap.ts` does not do (Space is the
hand, V the select tool, + and − vote). With the focus on opening, it is what a screen reader
reads first.

**Where.** Step J4 (the board on the screen).

**Plan.**

1. `apps/webapp/src/lib/frame/keys.ts`: `isTextField` is exported.
2. `apps/webapp/src/lib/whiteboards/stage/Stage.svelte`: one effect focuses the canvas once with
   `preventScroll` when it is bound, unless `layers.top()` (from `@hubtask/design-system/components`)
   is not `null` or `isTextField(document.activeElement)` holds.
3. `apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts`: `putLink`, `putEmoji`,
   `putEntries`, the card dialog's put and `putTemplate` end with one private step that chooses the
   new objects and, after `tick()`, focuses `parts.surface`. `packages/design-system/src/Dialog.svelte`
   returns focus to its opener and then calls `onClose`, and its late retry for one browser engine acts only when
   the focus is on `body`, so a focus set after the close stands; no design-system change.
4. `locales/en.json` and `locales/de.json`, in its own commit (a wrong text fixed where found):
   `app.whiteboards.canvas` becomes the short name, en "Whiteboard “{title}”, {count, plural, one
   {# object} other {# objects}}", de "Whiteboard „{title}“, {count, plural, one {# Objekt} other
   {# Objekte}}". A new `app.whiteboards.canvas_keys` is the one description of a writer's canvas
   and holds what `app.whiteboards.hint_write` says, once: Tab walks the objects and leaves the
   board after the last; Escape twice returns to the tools; the arrows move the chosen object; N
   adds a sticky note; Enter edits it or opens a card or file; + and − vote while a vote runs;
   Delete takes it off; drag the empty board to move around, hold Ctrl or ⌘ and scroll to zoom. The
   canvas's `aria-describedby` names one text: `canvas_keys` for a writer, the reader's hint for a
   reader.
5. `specification-client.md` §11.4 and §13 change as below.

**Rules that change.**

- `specification-client.md` §11.4, "… and handled by `keymap.ts` on the focused canvas." gains
  "The board takes the focus when it opens, unless a layer or a text field outside it holds it, and
  when an act of *Insert* put something on it."
- `specification-client.md` §13, the 2.4.3 row: "a dialog returns focus to its opener" becomes "a
  dialog returns focus to its opener; one that put something on the board returns it to the board
  with that chosen (WAI-ARIA APG modal dialog, the work-flow exception)".
- `specification-client.md` §13, the 4.1.2 row: "canvas `role="application"` with its role
  description (kept)" becomes "canvas `role="application"` with its role description (kept), a
  short name (title and count) and the keys as its description".

No use case changes; UC-CNV-01 check 7 (Tab walks the objects) still holds.

**Tests.**

- `whiteboardkeys`, new walks: a board opened by a click on its link takes C as the comment tool
  and shows no *Create* dialog; after a reload Ctrl/⌘ V puts something; after *Insert* › *Web link*
  the canvas has the focus with the link chosen and Delete takes it off; a cancelled dialog leaves
  the focus on *Insert*; a board opened beneath the palette leaves the focus in the palette.
- `whiteboardkeys`: the assertions on the canvas's name read the short name.

**Open.** What a screen reader says first when the board takes the focus was not tested; it needs
a person with a screen reader on macOS and one on Windows. If either says nothing or reads the page from the top, the focus
is taken only on an opening by pointer. The third browser engine was not run; that a focus set right after `onClose`
stands there is read from the code.

**As J4 built it.** As planned. A premise was short: *Insert* › *Web link* chooses the link tool,
and the dialog opens at the next press on the board; the board's press keeps the focus where it was,
so a cancelled dialog returns it to *Insert*, as the trial saw. The private step is `#focusBoard`
(after `tick()`); `putLink`, `putEmoji`, `putCard`, `putEntries` and `putTemplate` end with it where
they put something (`putCard` serves the paste of an address too, where the board holds the focus
already). `app.whiteboards.hint_write` was used only as the writer's description and is removed;
`canvas_keys` says "Enter edits it or opens a card, a file or a web link", as D-39 makes Enter open a
web link. The name and description are their own commit. Walks in `whiteboardkeys`: a board opened
by the whiteboards' home link holds the focus, its name is "Whiteboard “Keys”, 2 objects", its
description says N once, C chooses the comment tool and no dialog opens, and after a reload
Ctrl/⌘ V with words on the clipboard puts a note that is saved (failed on the build before: the
focus stood on `body`); *Insert* › *Web link* cancelled leaves the focus on *Insert*, put leaves
it on the board with the link, and Delete takes the link off (failed before at the focus); a board
whose read is held while the palette opens leaves the focus in the palette (passes on the build
before too: it holds the exception, not the change). `whiteboardkeys` 19 of 19, `whiteboardwork`
22 of 22, `shell` 8 of 8 and `pagewhiteboard` 6 of 6 passed after the change. A screen reader was
not tried.

**Fixed after J4's screen review.** Two things `make dev` showed. A board chosen in the command
palette with Enter left the focus in the palette's field in 3 of 4 tries, so C typed a "c" there:
the palette, opened by its key with nothing focused, has no opener to return the focus to, closes
with the focus in its own field, and the board read that field as a text field in use. The palette
now names its bar field (`palette.hold`), and the board takes the focus from it while the palette
is closed (`palette.isIdle`); an open palette keeps it, as the walk "a board opened beneath the
command palette …" holds. The other: the canvas drew the browser's own ring whenever it held the
focus, and a mouse press on a board that held the focus from the keyboard kept the keyboard's ring,
as the browser does not judge a held focus again. The canvas draws no ring on plain focus now, only
on `:focus-visible`, and a press on the board while it holds a keyboard's ring focuses it anew as a
pointer does (`focusVisible: false`). On a full page load, a board opened by its address, the
browser itself guesses and draws the ring until the first press. Tests: `whiteboardkeys`, "a board
chosen in the command palette takes the focus once the palette closes …" (failed 5 of 5 on the build
before, passed 5 of 5 after) and "the board draws its focus ring for the keyboard only …" (failed on
the build before at the opening by the mouse, and without the press's new focus at the last press).

**Fixed after J4's second screen review.** Three things `make dev` showed. From a page at 1440, a
board of another hub chosen in the command palette lost the focus to the sidebar's *‹ All hubs* in
9 of 16 tries, so C opened *Create*: the board focused its canvas, and about 18 ms later `NavLevel`
(`packages/design-system/src/NavLevel.svelte`, its effect on `levelKey`) focused the new level's
way back, as it does on every change of the hub's level. A page and a board of different hubs stand
on different levels; at 820 the sidebar is a rail without `NavLevel`. `NavLevel` moves the focus at
a change of `levelKey` and never at its first drawing, so `WorkspaceNav.svelte` now draws the hub's
level anew when its hub changes while something outside the sidebar holds the focus; a change made
in the sidebar, or with the focus nowhere, still lands on *‹ All hubs*. No design-system change. In
7 of those tries the palette opened *Create entry “…”* instead of the board: Enter with nothing
marked opens *All results* (`Palette.svelte`, `submit`), and only a hit is marked first; the
review's script pressed ↓ until a marked row's words held the board's name, which the create row
does, as it quotes the typed words, while the hits had not arrived (the session's reads were being
refused). It is not the palette's fault. Escape from a palette opened over the focused board left
the focus in the palette's field: `palette.summon()` kept an opener only if it was an HTML element,
and the canvas is an SVG element; it keeps that too. A mouse press on a selection handle kept the
keyboard's ring: the handle keeps its press from the board, so the board's `down` and its `unring`
did not run; `handleStart` calls `unring` too. Tests in `whiteboardkeys`: "a board of another hub
chosen in the command palette keeps the focus …" (failed 4 of 4 on the build before, passed 5 of 5
after; it also holds that the sidebar's quick switch still lands on *‹ All hubs*), "Escape from the
command palette opened over the board …" (failed before) and "the board draws its focus ring for
the keyboard only …", extended by a press on a handle (failed before at that press).

## D-39 Tab leaves the last object chosen while the focus moves on

**Decision.** Past the board's last object, Tab moved the focus through every link drawn on the
board, one stop each, while the last object stayed chosen with its bar open. The board is now one
Tab stop: the links and the quick-connect grips drawn inside it leave the Tab order, so the next Tab
lands on the chosen object's bar, and the object stays chosen. Each link is reached from its object:
Enter on a chosen web link opens it, and the object's menu lists a note's links, for a writer and a
reader. Choosing nothing once Tab leaves the objects, the option the build plan's §11 row proposes,
was not taken.

**Why.** `tabTarget` (`apps/webapp/src/lib/whiteboards/keys.ts`) answers nothing past the last
object, and `keymap.ts` lets the browser move the focus, so that a board never holds a keyboard
user inside it (WCAG 2.1.2). The `<a href>` elements inside the canvas come next: a card's key and
open mark (`stage/render/Card.svelte`), a web link (`stage/render/Link.svelte`) and a link in a
note's words (`stage/render/Words.svelte`). The board's other controls inside the canvas already
carry `tabindex="-1"` (pins, a card's tick, a file, a table's grips). The WAI-ARIA APG, "Developing
a Keyboard Interface", keeps a selection when the focus leaves a widget, which un-choosing would
break. A chosen web link had no keyboard way to open it: Enter goes to `edit`, which returns for a
`LINK`, and its bar offers only *Address* (`LINK: ['link.address', …]` in `bars.ts`). A trial
change in the running app (the walks' browser, 1440×900, a writer and a German reader) confirmed the
proposal with three additions:

- Tab landed on a link inside the board 0 times (today 4, for a writer and a reader). Enter on a
  chosen web link opened its address in a new tab for both; a writer's Shift+F10 menu listed a
  note's two links and opened the first.
- After the last object, Tab first landed on three unnamed quick-connect grips (`data-handle`
  `quick-…`) before it reached the bar. They must leave the Tab order too.
- A reader has no object menu (`keymap.ts` opens it only where `s.isWritable`), so a reader could
  no longer reach a link inside a note's words by keyboard. Readers get the menu with its *Open*
  rows. A reader has no bar either: the next Tab goes to the title island.
- Tab and Shift+Tab pressed on an element inside the canvas also reached the canvas's own key
  handler and moved the choice; the handler must act only when the canvas itself has the focus.
- `whiteboardkeys` passed 16 of 16. `whiteboardcards` passed 73 of 75: the two failures are the
  walk that tabs to a card's link, for a writer and a reader, which asserts the old behaviour.

**Where.** Step J4 (the board on the screen).

**Plan.**

1. `apps/webapp/src/lib/whiteboards/stage/render/Card.svelte` (the key and the open mark),
   `stage/render/Link.svelte` and `stage/render/Words.svelte`: `tabindex="-1"` on each `<a>`. The
   `<a>` stays for the pointer, for opening in a new tab and for a screen reader's list of links.
2. The quick-connect grips (`<g class="quick" … data-handle={id}>` in
   `packages/design-system/src/HandleSet.svelte`) take no Tab stop. Which of their elements took the
   focus in the trial was not read; the builder finds it and takes it out. This is a change to a
   design-system component and is named with the concept's other component changes (D-10).
3. `apps/webapp/src/lib/whiteboards/stage/Stage.svelte`, `key`: Tab and Shift+Tab act only when
   `event.target` is the canvas. The existing Enter guard for a focused `a[href]` stays: a link
   focused by a pointer still follows itself.
4. `apps/webapp/src/lib/whiteboards/keymap.ts`: Enter on a chosen `LINK` answers `link.open`,
   before the reader branch, for writers and readers. `Stage.svelte` runs it with
   `window.open(url, '_blank', 'noopener,noreferrer')`. Shift+F10 and the context-menu key open the
   object's menu for a reader too, which then holds only the acts that look (*Open* rows).
5. `apps/webapp/src/lib/whiteboards/bars.ts`: `LINK: ['link.open', 'link.address', '|', 'comment',
   'lock', 'more']`. `apps/webapp/src/lib/whiteboards/objectacts.ts`: an *Open* row for a `LINK`,
   and for a chosen object whose words hold links one row per link, "Open {host}" (`linkHost` in
   `packages/whiteboard/src/svg.ts`), read from `runsOf` (`packages/whiteboard/src/text.ts`), at
   most five, the first five in reading order.
6. `locales/en.json` and `locales/de.json`: `app.whiteboards.link_open_button` (en "Open", de
   "Öffnen") and `app.whiteboards.words_link_open` (en "Open {host}", de "{host} öffnen").
   `app.whiteboards.link_open`, the link's existing accessible name, stays.
7. `specification-client.md` §11.4 and §13 change as below. The sentence of §8.7's "As H built it"
   note that Enter on a card's link holding the focus follows that link stays, for the pointer case.

**Rules that change.**

- `specification-client.md` §11.4, the row "Enter | a chosen object | edit its words; open a card
  or a file; a table's first cell; a connector's label | extended" becomes "… edit its words; open
  a card, a file or a web link; a table's first cell; a connector's label …".
- `specification-client.md` §11.4, the row "Shift+F10, the context-menu key | a chosen object |
  the object's menu | new" gains "; for a reader, a menu of its *Open* rows only".
- `specification-client.md` §13, the 2.4.3 row "Tab walks objects in drawing order (kept)" gains
  "; past the last object the focus goes to the chosen object's bar, for a reader to the next
  island; links drawn on the board are reached from their object (Enter, the object's menu), not
  by Tab".

No use case changes; UC-CNV-01 check 7 holds.

**Tests.**

- `apps/webapp/src/lib/whiteboards/keymap.test.ts`: Enter on a chosen web link opens it, for a
  reader too; Shift+F10 gives a reader the menu.
- `apps/webapp/src/lib/whiteboards/bars.test.ts`: *Open* stands first in a web link's bar.
- `whiteboardkeys`, a new walk on a board with a note, an entry card, a page card, a web link and a
  note whose words hold a link: Tab five times chooses each in drawing order; the next Tab lands
  inside `[data-board-bar]` with the last object still chosen; Shift+Tab returns to the canvas with
  the same object chosen; no `a[href]` and no quick grip inside the canvas is ever the active
  element; Enter on the chosen web link opens its address; Shift+F10 on the note lists its link,
  for a writer and a reader.
- `whiteboardcards`, the walk "Enter on a card's link that holds the focus opens that card's
  entry, not the one chosen" (a writer and a reader) is rewritten to choose the card and press
  Enter, or to click the link: the link no longer takes the focus by Tab, a change of behaviour made
  on purpose.

**Open.** Whether a screen-reader user misses the links: they stay in the browse mode's list of
links, which was not tested. How many links a note holds in practice, and so whether five menu
rows suffice, was not measured. In the trial the reader's Enter on a chosen entry card was not
reached the same way in either run, so it is not established for a reader.

**As J4 built it.** As planned. The quick handle that took the focus is the `g.quick` group itself
in `HandleSet.svelte`, which now carries `tabindex="-1"` (the one design-system change of J4; its
other groups were never reached by Tab). Three premises were short: the object's menu of a reader
was held closed by `ObjectMenu.svelte` (`store.writable`) as well as by `openMenu`, both now open it
where the reader's acts are not empty; the *Open* rows of a card and a file stood inside the writer's
groups and are now one list, `openActs`, that a reader's menu is made of; and the store opens an
address by `openAddress` (`window.open` with `noopener,noreferrer`) for Enter, the bar and the menu.
A note's links are read by `wordLinks` (`runsOf`, each address once, five at most) and none is
listed for words covered to this person. Tests: `keymap.test.ts` (Enter on a web link for a writer
and a reader; the reader's Shift+F10, which asserted "a reader has no menu of acts" and now asserts
the menu, a behaviour changed on purpose), `bars.test.ts`; `whiteboardkeys`: Tab chooses five
objects in drawing order with the focus on the canvas, the sixth lands in the bar with the last
object still chosen, Shift+Tab returns to the canvas with it chosen; Enter on the chosen web link
opens its address and Shift+F10 on the note lists "Open example.com", which opens it, for a writer
and a reader (a reader's menu holds only that row). On the build before all three failed: the
sixth Tab landed on a link inside the board, and after the links were taken out on `g.quick`. The
walk of `whiteboardcards` that tabbed to a card's link (a writer and a reader) asserted the removed
Tab stop; it now asserts that twelve Tabs never stop on a link inside the board and that a press on
the first card's link opens its entry while the second is chosen. `whiteboardkeys` 22 of 22,
`whiteboardcards` 78 of 78, `whiteboardchoose` 27 of 27 and the design system's tests 330 of 330
passed after it. A screen reader's list of links was not tried.

**Fixed after J4's review.** Two things the note above left out: a reader's right click and long
press open the same menu of *Open* rows as Shift+F10, as all three go through the stage's one
`openMenu` (read in the code; neither was walked for a reader); and a link past the fifth in one object's words has no keyboard way, the cap this
decision set. The open acts and `wordLinks` moved to `openacts.ts`, which the store and the menu
share, so they are tested without the store: `openacts.test.ts` holds each address once, at most
five in reading order, none for covered words, and that the open acts - the whole of a reader's
menu - hold no act that changes the board. `openAddress` opens only an http or https address
(`isOpenable`), since a web link's or a word's address comes from another person's live document.

**Fixed after J4's screen review.** Two things. On a phone the menu a long press opens is a sheet
that comes up under the finger, and lifting the finger clicked what stood there: a writer's row ran
("Add to the selection" opened its dialog), a reader's sheet closed on its scrim. The writer's case
is older than J4, which changed only the reader's menu in this path. The stage now swallows the
click of the release that follows a long press which opened the menu: that one click, or the next
press or key, ends the swallowing, so a release that sends no click costs no later tap, and a click
that comes without a press (assistive technology's activation, a script's `click()`) acts. The
first version ended it only at a press or key; `whiteboardtouch` now also clicks a row of the
sheet with `click()` after a second long press and finds the address leave the board (failed on the build
before for the writer and the reader). And a web link's drawn arrow was a link
to any address; it is a link now only where `isOpenable` holds, otherwise the plain arrow, as the
embed draws it. Tests: `whiteboardtouch`, "lifting the finger of a long press leaves the sheet it
opened open …" for a writer and a reader at 390 × 844 with Chromium's touch events (both failed 3
of 3 on the build before); `whiteboardkeys`, "a web link whose address is not http or https is
drawn without a link to follow …" (failed on the build before).

## D-40 With production limits, screens fail to open on their first load

**Decision.** A refused page load is fixed in two parts together. The sync engine asks a read refused with 429 again by itself after the server's `Retry-After`, spread, up to six times, before a screen shows the refusal. A signed-in token's bucket takes a whole page load at once: a depth of a third of its minute (200 in multi mode, 2,000 in single mode), while addresses, sign-in, public forms and feeds keep 60. The sidebar's four reads per hub, the cause of the growth, become reads that do not grow with the workspace in a follow-up task of its own.

**Why.** Found on 2026-12-05 while D-01 was proven: opening the same tab again within a minute failed in 4 of 5 runs, before and after D-01's trial alike. On production default limits, opening a main screen of the demo workspace (13 hubs) as its owner sends 74–104 signed-in requests within about 0.3 s; the per-token bucket holds 60 (`HUBTASK_RATE_LIMIT_BURST`, `infrastructure/environment/EnvConfig.go`). Measured at `548a84abb`, one load of each screen with a full bucket:

| Screen | Signed-in requests | of them per hub | Refused at 60 | What the person sees at 60 |
|---|---|---|---|---|
| Home | 95 | 56 | 31 | opens, but shows wrong counts without a sign ("Nothing waits for you" where one request waits) |
| A hub | 74 | 52 | 11 | opens |
| A collection (list) | 83 | 53 | 20 | "Too many requests …" instead of the list |
| An entry | 104 | 54 | 40 | three parts refused |
| A page | 85 | 51 | 6 | the page does not open |
| A board, 6 objects | 77 | 51 | 6 | the board does not open |

A refused read is published `failed` (`#read` in `packages/sync-engine/src/SyncEngine.ts`) and is asked again only after the live connection reconnects, which a 429 does not cause. The message says "in 1 minute" because `retryAt` in `apps/webapp/src/lib/problem.ts` rounds every wait up to a minute, while the server said `Retry-After: 1`. The burst's stated reason is out of date: the comment in `EnvConfig.go` says "the product's own first paint of a cold entry page is 24 requests", and `docs/architecture/deployment.md` says the same. The growth comes from the sidebar reading, for every hub, its collections, its memberships, its modules and its pages (`apps/webapp/src/lib/frame/WorkspaceNav.svelte`, `apps/webapp/src/lib/data/reviews.svelte.ts`): 51–56 of the 74–104. Every real installation has the bucket of 60; `make dev` (`scripts/dev.sh`), the real-server webview walk (`apps/webapp/e2e/webview/smoke.mjs`) and `docs/evidence/README.md` step 3 raise it to 600, so no walk saw it. Comparable APIs all expect a client to ask a 429 again after `Retry-After`.

Raising `HUBTASK_RATE_LIMIT_BURST` alone was rejected: the same setting is the depth of the sign-in bucket (`AuthBucket`), so one address could try that many passwords at once. The deeper bucket is only for signed-in callers, as `presentation/rest/RateLimit.go` puts it: "an anonymous caller is a stranger, a token is somebody the installation knows".

A trial in the running app (production limits, 13 hubs; the deeper bucket tried by raising the burst to 200 for the run):

| Scenario | Today (60) | Retry alone (60) | Retry and depth 200 |
|---|---|---|---|
| First load of each of the 7 screens | 6–40 refused; board, page and list do not open | all 7 open and complete; 6–63 refusals, each asked again | all 7 open; 0 refused |
| Board reloaded 3 s after it opened, ×5 | 0 of 5 open, refusal still on screen at 20 s | 5 of 5 open: 0.40–0.44 s four times, 4.5 s once | 5 of 5 open: 0.91 s four times, 1.9 s once |
| Two tabs of home at once, ×3 | 109 of 174 refused, no message | 262–269 refusals asked again | 0 refused |
| Two tabs of the board at once, ×3 | 2 of 3 runs: one board does not open | 6 of 6 open: 1.0 s four times, 8.6 s twice | 6 of 6 open in 1.1–1.5 s; 0 refused |

A misused token stays held: ten reads in flight in a loop for 70 s were served 759 at a depth of 60 and 899 at 200; 600 a minute holds in both. At 30 hubs a screen sends 142–180 signed-in requests (about 26 fixed, four per hub, and the screen's own), so a depth of 200 holds one load up to about 35 hubs; past that the retry carries it and the follow-up stops the growth. `make dev` on production limits started in 65 s and its seed passed (`scripts/seed-demo.py` asks a 429 again itself).

**Where.** The token's depth, `make dev` and the walk on production limits: step J1 (server, files and limits). The sync engine's retry and the message: step J2 (patterns across the product). Fewer reads per hub (plan step 8): a follow-up task of its own; nothing of it is built in this concept, and an issue is opened for it when the concept's pull request is opened.

**The follow-up is built** in the concept "Open items", stage 5: `listContainers` with
`expand=viewer` answers each hub's role, modules and pages to review, so a load no longer reads a
hub's memberships and pages, nor, on any screen but home, its collections. One read a hub is left
on every screen - its options in use - and two more on home.

**Plan.** No contract change, no migration, no new setting.

1. **The sync engine asks a refused read again** (`packages/sync-engine/src/SyncEngine.ts`, the `catch` of `#read`). On `status === 429`, while the entry has listeners and fewer than six refusals in a row: count the refusal on the entry (`ResourceEntry.refusals`), wait `max(Retry-After, 1 s) × (1 + random)`, then `#load` again, publishing nothing in between (the screen stays `loading`, or keeps its `ready` data on a reload). The `random` and the wait are injected through `SyncEngineOptions`, as `ListenOptions.random` and `wait` are for the stream, so a test neither guesses nor spends the wait. The waiting happens inside `#read`'s own promise: a `refresh()` (*Try again*) resolves with the last answer, and a second ask joins the waiting read through `entry.loading`. Only while a screen listens (`entry.listeners.size > 0`): a one-off `refresh()` nobody shows answers at once, so the engine test "an exchange that could not be made fails the call and keeps the session" keeps holding. A success resets the count; the sixth refusal publishes `failed` as today. Only reads: `mutate` is untouched, since a write is never repeated behind the person's back.
2. **Tests of the engine** in `packages/sync-engine/test/engine.test.ts` with the fake transport (see *Tests*).
3. **The message** (`retryAt` in `apps/webapp/src/lib/problem.ts`): a wait under a minute says the existing `app.retry_soon` ("in a moment" / "gleich") instead of "in 1 minute". Whether the reference stays in that sentence is D-11's.
4. **A deeper bucket for signed-in tokens.** In `core/port/environment/Port.go`, beside `TenantDepth`, a method `TokenDepth()` = `max(Burst, TokenPerMinute / 3)`: 200 in multi mode, 2,000 in single mode. `CredentialBucket(anonymousPerMinute, tokenPerMinute, burst, tokenDepth int)` in `presentation/rest/RateLimit.go` gives a bearer `tokenDepth` and an anonymous caller `burst`. `cmd/server/main.go` (the `credential` level and `OverrideBucket`) passes `cfg.RateLimit.TokenDepth()`. `AuthBucket`, the public form's, the feed's and the anonymous bucket keep 60.
5. **Close the gap that hid it.** `scripts/dev.sh` loses both raises (`HUBTASK_RATE_LIMIT_BURST=600`, `HUBTASK_RATE_LIMIT_TENANT_BURST=2000`), so `make dev` runs on production defaults; `apps/webapp/e2e/webview/smoke.mjs` loses its raise; `docs/evidence/README.md` step 3 and its demo block lose the instruction.
6. **A gate on the size of a page load**: a new walk `apps/webapp/e2e/pageload.test.mjs`. Its fixture answers a workspace of 30 hubs (stubbed `GET /containers`); it opens home, a hub, a collection, an entry, a page and a board, waits for the screen's content and the network to fall idle (no fixed wait, `apps/webapp/e2e/AGENTS.md`), and counts the signed-in requests of the load; each stays at or below 200, the token's depth. Today's code fails it at 30 hubs. Its top comment says `// No use case check:` and what it holds.
7. **Documents and comments**: the burst row of `docs/architecture/deployment.md`, the burst comment in `EnvConfig.go`, the `TenantDepth` comment in `Port.go` ("24 requests each"), and the comment in `scripts/hubctl-e2e.sh` ("`HUBTASK_RATE_LIMIT_BURST`, 20 by default", which is 60) are corrected; `docs/architecture/security.md` §9 gains the token's depth; `packages/sync-engine/README.md`, section "Reading", gains "a read refused with 429 is asked again after `Retry-After`, spread, up to six times, before the screen is told"; `docs/architecture/known-traps.md`, "Tests, gates and tooling", gains an entry (every real-server walk raised the burst, so a page load over 60 passed every gate) until step 6's walk holds it.
8. **Follow-up, fewer reads per page load**: the sidebar's four reads per hub become reads that do not grow with the workspace. The role per hub is read when a menu opens, not at load; the "Waiting for your yes" count comes from one server answer instead of modules and pages per hub; the collections of a collapsed hub are read when it is expanded or a deep link needs its name. What `WorkspaceNav.svelte` says the tree reads every hub's level for stays true: "a collection's hub is then known on a deep link, and a starred collection has its name". Some of it needs new or widened operations in `api/openapi.yaml` (additive), so it is a task of its own.

**Rules that change.**

- `docs/architecture/deployment.md`, the rate-limit row: "burst `60` per credential" and "The burst covers a browser opening a page (a cold first paint is 24 requests)". New: 60 per address and for sign-in, and for a signed-in token a third of the minute's budget (200, or 2,000 in single mode); the page load as measured (74–104 requests at 13 hubs).
- `docs/architecture/security.md` §9, row "Rate limits": "Per IP (unauthenticated), per token, per tenant; stricter for login, password reset, invitation, search and bulk; `429` with `Retry-After` and `RateLimit-*`". It gains: "a signed-in token's depth is a third of its minute".
- `core/port/environment/Port.go`, the comment of `TenantDepth`: "fifty people opening a cold page at the same moment (24 requests each) fit in the default 3000". A wrong statement, corrected (about 15 page loads of 90 fit in its 1,500); not a rule change.
- `docs/evidence/README.md` step 3: "Raise `HUBTASK_RATE_LIMIT_BURST` for the walk (600 is enough)". Removed; a procedure, not a rule.
- No use case, no contract and no `AGENTS.md` rule changes. Rule 15 does not apply: the retry's waits are protocol values in the sync engine, like its reconnect backoff.

**Tests.**

- `packages/sync-engine/test/engine.test.ts`: (a) a read answered 429 with `Retry-After: 1` and then 200 publishes `loading` then `ready`, never `failed`, and asks twice; (b) six 429s in a row publish `failed` with the 429; (c) a read unsubscribed during the wait is not asked again; (d) a 429 on a reload keeps the `ready` data on screen; (e) a 403 is not asked again.
- `apps/webapp/src/lib/problem.test.ts`: `Retry-After: 1` renders "Try again in a moment".
- `presentation/rest/RateLimit_test.go`: a bearer may spend `tokenDepth` at once and the next is refused with `Retry-After: 1`; an anonymous caller and the sign-in route still only `burst`.
- `core/port/environment`: `TokenDepth` of the defaults is 200 and 2,000, and never below `Burst`.
- The new walk `pageload` (plan step 6).
- Every walk against a real server and every look on `make dev` runs on production limits from then on.

**Open.**

- Measured on one machine, one client address through the development server's proxy, one browser engine only, the demo workspace as its owner, who sees all 13 hubs.
- Single mode was read, not run. The workspace's own bucket (depth 1,500) was not driven; by arithmetic about 15 page loads of about 95 requests at one moment fill it, and the retry covers a refusal there too.
- The installed apps use the same engine and were not run.
- The trial ran with a throwaway change (no injected wait, no tests), and the depth was tried by raising `HUBTASK_RATE_LIMIT_BURST` itself; sign-in kept at 60 was not run.
- Why a reload opens in 0.4 s with the retry alone but 0.9 s with the retry and the depth was not looked into.
- With the depth, D-01's list read should find room in the bearer's bucket; that follows from the arithmetic and was not run with D-01's change.
- The follow-up's exact reads and contract additions are sketched, not designed.

**As J1 built it.** The token's depth (plan step 4), `make dev`, the webview walk and `docs/evidence/README.md` on production limits (step 5) and the documents and comments of step 7 that are J1's are built. The `TenantDepth` test of fifty cold pages of 24 requests became fifteen page loads of 95. The walk `pageload` (step 6) stands on the navigation workspace's stubs (`kompassstub.mjs`), its hub list and replica answered with thirty hubs; it counts the requests that carry a bearer until the screen's content is drawn and the network falls idle (Playwright's `networkidle`). The plan's "Today's code fails it at 30 hubs" was false: at 30 hubs the six screens sent 150 to 173 signed-in requests and the walk passes; at 40 hubs home sent 224 and the entry over 200, and it fails, so it fails from about 36 hubs. The trap left `known-traps.md`, as the walk now holds it. A first load is 18 reads of the frame, 4 per hub the reader sees (its collections, its people, its modules and, where the knowledge module is on, its pages) and the screen's own: 6 to 34 more, and on home one more per hub. Counted against the walk `pageload`'s stubs with every module on, a screen sent 94 to 108 at 14 hubs, 149 to 174 at 30 and 189 to 224 at 40 (counted request by request after J1's re-review). The depth of 200 therefore covers a first load up to about 35 hubs; past that some reads are refused for a second until the app's own retry (J2) asks them again. `HUBTASK_RATE_LIMIT_TOKEN_PER_MINUTE` raises the depth, which is `max(TokenPerMinute / 3, Burst)` in whole numbers (`RateLimitConfig.TokenDepth`): 600 gives 200, 720 gives 240 (about 43 hubs), 6,000 (single mode) 2,000. `deployment.md` §6's rate-limit row says so to operators, and `known-traps.md` keeps what the walk does not hold. `OverrideBucket` does not take `TokenDepth()` as plan step 4 says: a workspace's lower ceiling of 60 a minute would then pass 200 at once (2,000 in single mode). Its depth is `RateLimitConfig.OverrideDepth`, `TokenDepth`'s rule applied to the ceiling and never deeper than `TokenDepth`: `min(TokenDepth, max(ceiling / 3, Burst))`, so a ceiling of 60 passes 60 at once and refuses the 61st (`TestALowerCeilingIsShallowerToo`).

**As J2 built it.** The sync engine asks a read refused with 429 again, as plan step 1 says, with
three differences. The refusals are counted along the read's own chain of asks, not on
`ResourceEntry`: six refusals in a row publish `failed`, so a read is asked five times again. A
read whose screen closed during the wait publishes nothing: an entry without data goes back to
`idle`, one with data keeps it, and the next screen asks again. Only a wait the server names of
at most 5 s is waited out by the engine; a longer one publishes the refusal at once, so the
sentence names the time (`build-plan.md` §10). The last two came from the independent review. Any
other refusal nobody listens to is published at once and left for the next screen to ask: a
`refresh()` whose caller paces itself, and a read whose screen closed while it was on its way. A
`refresh()` its caller awaits listens as a screen does (J2's fourth fix round, below). A longer
wait or a sixth refusal is published for the next screen too, which shows it and does not ask by
itself. Callers that ask a refusal again on a schedule of their own pass `paced`, so a refusal
reaches them at once, as before J2: the board's own list and media reads (`media.svelte.ts`, D-01), the job watcher's poll
(`jobs.svelte.ts`), a follow's read of its job (`suggestions.ts`) and the batch read of account
names (`accounts.svelte.ts`, asked again by `accountbatch.ts`). Every other `refresh` caller was
read for a retry, a poll or a backoff of its own, and has none. Only a 429 waits for that question; any other failure is published in the same turn,
as before J2. The message says "in a moment" for a wait under a minute, the true
time from a minute on. The walk `pageload` gains six walks at 40 hubs: each screen's first load is
answered through a bucket of the token's depth that refills ten a second and answers a refusal as
the server does (429, `Retry-After: 1`); every refused read must be asked again and answered, and no screen
may show the refusal. In three runs at the checkpoint home sent 243 signed-in requests and 19 were
refused, an entry 218 to 219 and 6 to 7, a collection 208 and 1; a hub, a page and a board were
refused nothing. The copy's catch-up and the stream are not refused there: a premise of the note above
was only partly true. Without the engine's retry, a refused catch-up is asked again by the
stream's loop, and its next turn reads every failed read again (`#recover`), so where the catch-up
itself was refused the screen's refused reads came back too. With the catch-up spared, the walk
fails without the retry (home, a collection and an entry) and passes with it. `moduleswitch`'s walk
of UC-INS-21 check 13 answers the private hub's memberships 429 with `Retry-After: 60`: the engine
does not wait that out, and the read lands where a read without an answer lands (a 403 would be a
decided refusal, another branch; a 503 is not declared for that operation).

Reads a caller awaits and reads sent as writes were not asked again at first: a `refresh()`
nobody listened to published its refusal at once, and the engine repeats no `mutate`, through
which many reads go (`POST`, `invalidates: []`). The screen review of J2 saw it on `make dev`
(production limits, the demo workspace): a board opened by its address right after sign-in said
"The cards could not be read: Too many requests …" (`references:resolve`, read by `resolveAll`
through `refresh`), and the trash showed the refusal over the whole page (its list, read through
`refresh`). J2's fourth fix round built the follow-up in the engine. A `refresh()` listens as a
screen does while its caller awaits it, unless the caller paces itself (`{ paced: true }`: the
board's picture reads and its file list). `mutate` takes `read: true` for a call that changes
nothing and asks no AI provider: the search and the search over everything (`/search`,
`/search:all`), a query line's count (`/items:aggregate`), an entry form's evaluation
(`form:evaluate`), a structure, policy, workflow-publishing or workflow-scheme preview, a step tried
(`:try`) and the instance settings' plan (`settings:plan`). Such a call is never queued, makes
nothing stale, and a 429 is asked again by the read's rule while its caller awaits it and its
`signal` has not stopped it; the sixth refusal or a longer wait is thrown to the caller. No declared
read of the web app passes a signal today, so a search overtaken by a newer one is still asked again
until it is answered or fails, and its answer is then dropped. Exports,
uploads, a sign-in's options, a request to the AI provider (a query line's question, `/query:ask`,
and the look-alike titles, `/items:duplicates`) and every write stay undeclared and are never
repeated (changed by D-41, below). Measured on `make dev` (production limits, the demo workspace of 13 hubs, as
its owner, one machine and Chromium), the same 23 scenarios twice before and once after: sign-in with the
board, its reload, the trash and an entry each about 4 s after the last; home, a hub, an entry,
the board list, a board and a search by in-app navigation; and each of those six opened and
reloaded about 4 s apart. A scenario sent 0 to 174 signed-in requests: three by in-app navigation
(the board list, a board, a search) 0 to 34. The other twenty sent 76 to 174 and outrun a bucket
that refills 40 in 4 s, so the refusals stay about as many (0 to 127 a scenario before, 0 to 132 after):
a refusal is asked again, not avoided. Before, one scenario of the first run showed a refusal on
screen (a search's reload, "Too many requests …", from `/search:all`) and none of the second;
after, none did. That is what the measurement shows: no refusal on screen, not complete screens.
After, 17 of the 23 scenarios ended their look with reads whose last answer was still a refusal
(489 reads), which the engine asks again while a screen listens, and 5 still showed a skeleton at
3.8 to 3.9 s. Each look lasted 4 s, so a skeleton older than that was not seen either way, and the
last answer of most scenarios came at the end of the look. The board's cards
were not refused in either run, so the review's case was not met again on `make dev`; the walk
`pageload` refuses the cards' first read and holds it. With 15 s between the board after sign-in
(204 requests), its reload and the trash, nothing was refused and the last read was answered
after 0.5 to 2.3 s.

The independent review's model, not a measurement: all of a first load's reads sent at once
against a bucket of depth 200 that refills 10 a second, each refused read asked again after 1-2 s,
giving up after six refusals, fails none of 250 reads, 111 of 400 and 309 of 600; home's reads
grow by five a hub, so home starts failing reads at roughly 50-60 hubs. A failed read is not asked
again until *Try again*, a turn of the stream or a change that names its path. The builder measured about 60 hubs on the running
app and none failed. The remedy is the follow-up "fewer reads per hub" (plan step 8); six refusals
stay as decided, and a time budget of 30-60 s is the alternative named for the owner in
`build-plan.md` §11.

The second look of J2's screen review measured an import 6 to 8 s after sign-in on `make dev`: in
2 of 3 runs `POST /media` or `POST /media/{id}:confirm` was refused with 429 (77 to 108 refusals a
run, almost all of them reads asked again unseen), and the import dialog showed the refusal,
"Too many requests …", with *Choose another file* and *Close* only. The engine repeats no write
(changed by D-41, below), so the dialog now offers *Try again* for every failure the engine calls passing (`isRetryable`: a
429, a server fault, no answer) beside the reading's own two. It takes the upload up at the step
that failed. A staging refused is sent again under the same idempotency key: the limiter and the
load shedder stand outside the idempotency guard and a server fault is not stored, so a staging
refused before it ran is staged once, and one that ran unanswered is answered from its record.
Bytes not accepted after the staging always offer *Try again*, a store's refusal of an expired
address too, and are sent again from a new staging under a new key, since the record keeps the
first answer for a day and its address lives 15 minutes (`UploadWindow`); each object whose bytes
were not accepted stays pending until the reconciliation. Bytes accepted are not sent again: the
confirmation alone is asked again, under a fresh key. It holds by the object's state
(`ConfirmMediaUpload`): a sealed object is answered as it is, and two seals at once are one
object. Under the upload's key the record would refuse the repeat as in progress for as long as
it keeps a request whose server process died, so `idempotency.in_progress` does not pass.
*Cancel* and *Close* stop a confirmation asked again (`flow.test.ts`). Whether the app may itself
send again a write the limiter refused before it ran is put to the owner as a new point
(`build-plan.md` §11).

**Changed by D-41 (2026-12-06).** Plan step 1's "Only reads: `mutate` is untouched, since a write is
never repeated behind the person's back" no longer holds. A write - and a request to the AI provider,
which stays undeclared - is sent again by the engine after the limiter's own refusal of a signed-in
caller (`access.rate_limit_exceeded` at the level `credential`, `token` or `tenant`), unchanged and
by the read's rule, in the order the writes were made. Every other 429 and every other failure of a
write is thrown at once, as this section built it. The import dialog's *Try again* stays for every
failure that passes and that the engine does not send again: a longer wait, a sixth refusal, a server
fault, no answer.

## D-41 A change made right after a page load is refused as too many requests

**Decision.** The web app's sync engine sends a change - a `mutate` that is not a declared read -
again by itself only when the server's rate limiter refused it: status 429 with the limiter's own
detail code `access.rate_limit_exceeded`. It follows the read's rule (D-40): it waits the time the
server names, at least 1 s and at most 5 s, spread up to twice that; six refusals in a row, or a
longer named wait, are thrown to the caller as before. It does so while the caller awaits the change
and until the caller's signal stops it. A change made while an earlier one waits is sent after it,
so changes reach the server in the order they were made; the changes held so share one budget, and
those held behind a change thrown for the limiter's refusal are thrown with it at once. The request
is sent again unchanged, with the same `Idempotency-Key` where it carries one. A change or a read
still waiting when the session ends - sign-out or an ended session - fails at once and is never
sent under the next session's token. Every other 429 - a use case's own:
`auth.sign_in_locked`, `accounts.address_requested_recently`, `public_forms.requester_limit`,
`backup.download_window`, `agents.budget_spent` -, a sign-in or a token exchange, and every other
failure are thrown at once, as before. The owner accepted it on 2026-12-06 as proposed, and a trial
in the running app confirmed it.

**Why.** D-40 made the engine ask a refused read again, never a write. Right after two page loads
close together the person's bucket (200 at once, then 10 a second) stays empty for several seconds
while those reads are asked again, and a change made then is refused on screen. J2's second screen
review measured it on `make dev` (production limits, the demo workspace of 13 hubs): an import
chosen 6 to 8 s after sign-in had `POST /media` or `POST /media/{id}:confirm` refused in 2 of 3
runs, and the dialog said "Too many requests at once. Try again in a moment.".

The limiter's refusal is safe to send again because nothing of the request ran. `Limited`
(`presentation/rest/RateLimit.go`) answers the 429 and never calls the next handler. In
`cmd/server/main.go` every limiter level stands outside the idempotency guard (`rest.Idempotent`,
the innermost) and outside every handler, and only wraps the body (`Bounded`); the levels `token` and
`tenant` run after `Authenticated`, which reads the token, never the change.
`TestAnExhaustedBudgetIs429WithRetryAfter` asserts that the handler is not reached. So no
idempotency record is stored, and a repeat under the same key runs as a first request. RFC 9110
§9.2.2 lets a client repeat a request that is not idempotent when it knows the first was never
applied; RFC 6585 §4 lets a 429 name the wait. The refusal is told apart by its code: a use case
answers 429 with a code of its own, after its handler decided, and that refusal is the person's to
read. The web app already reasons so once: a session refresh refused 429 was never spent
(`isUnspent` in `apps/webapp/src/lib/data/engine.ts`).

Order matters. A probe with the package's fake transport, sending again without keeping the order,
sent `older, newer, older`: change A waited, change B was answered, and A's older value landed last.

Other ways were weighed. A *Try again* on every place that can be refused costs every dialog, form
and sheet that shows a write's failure, and still shows the refusal. Separate budgets for reads and
writes on the server need the server to tell a read sent as `POST` from a write, and change
`security.md` §9. A deeper bucket alone fixes 13 hubs and not 40. Fewer reads per page load (D-40's
follow-up) removes the cause for reads; this decision makes writes safe while the bucket is busy,
which the follow-up alone does not. Holding back the engine's read retries while a write waits
helped only from about 40 hubs in a model, where reads fail anyway, and is not part of it.

The trial (a throwaway change in the working tree, `make dev` on production limits, 13 hubs, 65 s
idle before each run): an import chosen as soon as the dialog stood, about 5 to 7 s after sign-in.

| | Without the change, 10 runs | With it, 10 runs |
|---|---|---|
| Refusal on screen | 4 | 0 |
| Runs where a write met the limiter | 4 | 8, at most 3 refusals of one write |
| Sent again with the same key | - | every refused write |
| Extra wait from file to preview | - | 3.0 to 6.6 s where a write met the limiter |
| Boards and import files made | 10 boards, 9 files (3 left `PENDING`) | 10 boards, 10 files, all `READY` |

A second scenario, 5 runs: sign-in, an empty board opened by its address, a note placed and the
board renamed, then an entry's child marked done or open 2 to 4 s after a full load. The child's
write was refused in 3 of 5 runs (1 or 2 refusals), sent again with the same key and answered 1.5 to
3.8 s after the click; nothing showed a refusal, nothing was stored twice or out of order.

**Where.** The engine (`packages/sync-engine`) and the web app's import dialog, its walk and the
documents. Step J3a, after J3 and before J4.

**Plan.** No contract change, no server change, no migration, no new setting, no message code.

1. **The engine** (`packages/sync-engine/src/SyncEngine.ts`). A direct write refused by the
   limiter is sent again unchanged by the read's rule while its caller awaits it, and the stop of
   its signal ends the wait at once. While one waits, a direct write made after it waits until it is
   answered or thrown; the writes held so share one budget, so those behind a write thrown for the
   limiter's refusal are thrown with it. `reset` and `release` end what still waits. The declared read and the write share one rule, not two copies. The comment
   of `MutateOptions.read` stops saying that a write is never repeated.
2. **The engine's tests** (`packages/sync-engine/test/engine.test.ts`), one per clause (see *Tests*).
   The tests `a write the limiter refused is not repeated` and `a write refused by the limiter is
   never repeated, though it is a POST like a declared read` assert the old rule and are rewritten.
3. **The web app.** The import dialog's *Try again* stays for every failure that passes and is not
   the limiter's within the rule (a longer wait, a sixth refusal, a server fault, no answer). Its
   walk of a refused confirmation shows the import going through by itself.
4. **Documents**: `packages/sync-engine/README.md`, `docs/architecture/offline-sync.md` §1, D-40's
   notes, `build-plan.md` §4 and §11.

**Rules that change.**

- `decisions.md` D-40, plan step 1: "Only reads: `mutate` is untouched, since a write is never
  repeated behind the person's back." The owner's decided sentence stands; a note under D-40 says
  what holds since D-41. Its "As J2 built it" note, "and every write stay undeclared and are never
  repeated", gets the same pointer.
- `docs/architecture/offline-sync.md` §1: "A request to the AI provider (`/query:ask`,
  `/items:duplicates`) is not declared and, like a write, never repeated." A write, and such a
  request, is sent again after the limiter's refusal only.
- `packages/sync-engine/README.md`, "Reading": "Nothing else sent through `mutate` is ever repeated:
  a write is not asked again behind the person's back."
- No change to `AGENTS.md`, `api-guidelines.md` (its idempotency is relied on, unchanged),
  `security.md` §9, a use case or the contract. No released specification text states the old rule.

**Tests.**

- `packages/sync-engine/test/engine.test.ts`: a write the limiter refused is sent again and answered;
  the repeat carries the same body, `Idempotency-Key` and `If-Match`; a 429 with each of the five use
  cases' codes is thrown after one call; the sign-in level and a request without a bearer are thrown
  at once; a 503 is thrown at once; a named wait over 5 s is thrown at once; six refusals are thrown
  after five waits; three writes keep their order when the first waits; a write stopped during its
  wait ends at once; a declared read is asked again as before; writes held behind one the limiter
  keeps refusing are thrown with it within one bound; a write, a held write, a declared read and a
  resource read waiting at `reset`, and a write and a declared read waiting at `release`, end at
  once and are never sent under the next token; a resource read awaited at `reset` fails before its
  wait ends; a reload of several pages on its way at `reset` asks no further page.
- `packages/sync-engine/test/queue.test.ts`: with a queue attached, a write the limiter refused is
  sent again directly and never queued; a write on its way at sign-out that then fails to reach the
  server is thrown and never pushed for the next account; a push on its way at `release` sends no
  further batch once the next account signed in.
- The walk `whiteboardimport`: a confirmation the limiter refused goes through by itself with
  nothing pressed and nothing on screen; one refused with a use case's 429 says its sentence at
  once; a confirmation refused past the rule offers *Try again*.

**Open.**

- 40 and 60 hubs were modelled, not run. The model, a worst case, still refuses a write 1 s after a
  heavy second load in 37 to 52 % of runs there. Holding back the engine's read retries while a write
  waits removed those in the model; it is the measured next step if workspaces of 40 to 60 hubs need
  it, and fewer reads per page load (D-40's follow-up) is the remedy for the cause.
- A queued change refused at `:push` stays queued until the next trigger (a new change or a
  reconnect), as before; how often that happens after a reconnect was not measured.
- The bytes of an upload (`transfer`) were not looked at under the limiter: with filesystem storage
  `PUT /media/{id}:content` carries no bearer and counts against the address's bucket of 60.
- A refusal by the load shedder (503, `capacity.shed`) is also answered before any work, and stays
  thrown at once: it is not part of this decision.
- Single mode, the installed apps and two browser tabs were not run.
- A held write whose caller passed no signal is still sent after its screen closed. Accepted: a
  scene saved as the board is left should arrive.
- A queued change can overtake a held direct write when the server stops answering meanwhile: the
  write queued then is pushed while the held one waits. No test holds it.
- The fix that gave an upload's stop to its staging and its confirmation (`media.svelte.ts`) changes
  every caller of `media.upload` that passes a signal, nine call sites: the entry import dialog, the
  desk logo, the workspace branding picture, the profile picture, the board's picture and the board's
  PDF pages (`uploads.svelte.ts`, two), the attachment panel, the cover panel, and the board's import
  dialog, which also passes it to `media.confirm`. Cancelling now also aborts the staging and the
  confirmation in flight; a staged object left `PENDING` goes to the server's reconciliation.
- Read in the code and not reproduced, left for a follow-up: the upload of an attachment inside a
  push (installed apps only) checks no session before its confirmation.
- Read in the code and not reproduced, left for a follow-up: a push the next account starts while
  the last account's push still awaits its answer joins that push, and the next account's queue
  waits for the next trigger.

**As J3a built it.** As planned, with these points settled in the build.

- **What counts as the limiter's refusal.** A 429 with `access.rate_limit_exceeded` at the level
  `credential`, `token` or `tenant`, for a request that carried a bearer. The bearer was added: a
  sign-in, an invitation redeemed and a password reset go through `mutate` without one
  (`apps/webapp/src/lib/session.svelte.ts`, `password.svelte.ts`), and the limiter counts them in
  the address's bucket at the level `credential` (`CredentialBucket`), so the level alone would
  have sent a refused sign-in again. `auth`, `public_form` and `public_network` are anonymous
  budgets against guessing; `feed`, `capability` and `media` count downloads, never a write. The
  token exchanges (`/auth/sessions:refresh`, `/oauth/token`) go through the transport, not
  `mutate`, and never met this rule.
- **The order.** A direct write made while one waits waits for it. A write stopped while it waits
  its turn ends at once and still holds the writes after it behind the first. A write already on its
  way when an earlier one is refused is not held back: it left within one round trip of the other.
  Read in the callers: the board's scene save is spaced by its own timer, seconds apart, and a save
  made while one waits goes after it; a form's save ignores a second press while it is busy
  (`BucketDialog.svelte`); no caller was found that sends two writes of the same thing within one
  round trip. Holding every write until the one before is answered was not built.
- **The queue** is unchanged: a direct write the limiter refused is sent again directly and never
  queued (`queue.test.ts`); a push the limiter refused stays queued until the next trigger. A write
  queued while a direct one waits - only when the server stopped answering meanwhile - is not held
  behind it; nothing showed that case.
- **One rule.** The declared read and the write share one loop (`#sendWhileRefused`) and one limit
  (`askAgainAfter`), which a resource's read uses too. A declared read still asks again after any
  429, as before.
- **The bound.** At most five waits of up to 10 s, about 50 s besides the six asks, then the refusal
  is thrown. The writes held behind it share that budget: when a write is thrown for the limiter's
  refusal, those held behind it are thrown at once with the same refusal, and a write made after
  that starts afresh; a write answered lets the next go out with its own six asks. Three writes
  behind a bucket that keeps refusing were first built to spend six asks each, one after the other,
  and were thrown after 50, 100 and 150 s (the review's probe); now all three after 50 s. Meanwhile the import dialog stays at its uploading or reading step with *Cancel* and
  nothing else to press; a form keeps its primary busy; the board's title island keeps its state.
- **A stop.** An upload handed its signal to its bytes only (`media.svelte.ts`), so *Cancel* in the
  import dialog left a refused confirmation waiting, sent after the dialog had moved on. The staging
  and the confirmation now take the signal, and a stop ends the wait at once (a walk holds it).
- **The walk `whiteboardimport`.** Its walk of a confirmation the limiter refused offered *Try
  again*; the refusal's stub carried no detail code. The limiter's refusal for a second now goes
  through by itself, with nothing pressed, no refusal shown and the same key; a refusal for a minute,
  longer than the engine waits, offers *Try again*, which confirms under a new key; a use case's own
  429 is said at once and not sent again; *Cancel* during the wait sends nothing more.
- **The session.** The token is asked for on every send, so a write waiting at sign-out went out
  under the next person's token once they signed in in the same page (the review's probe: Alice's
  write sent again as Bob). `reset` and `release` now end the session: a write or a declared read
  waiting after the limiter's refusal, every write held behind one, and a resource read waiting to
  be asked again fail at once with `timeout`, the failure a stopped request has, and none is sent
  again or queued. A resource read answers the caller still awaiting it with that failure, never with
  the next session's data or copy. A reload asks no further page once its session ended, and a push
  sends no further batch of the queue it started with; at `release` the queue stays in the account's
  store for its next sign-in. A push that stops because its session ended publishes that it is no
  longer pushing, and its answer landing after `release` holds no cursor in the emptied store, so
  that the same account's next sign-in pulls the whole copy (`queue.test.ts`). A direct write on its
  way at sign-out that then fails to reach the server is thrown, not queued into the next account's
  store. In the web app nothing else of the same kind survives a sign-out:
  the board's scene save is cancelled as the board closes and its leave save goes without a bearer,
  and the import dialog closes its flow as it unmounts (`Dialog`'s teardown calls `onClose`), which
  stops its upload.
- The server test that a refused write's body is never read (the dossier's plan) was not added:
  this step changes no server code, and `TestAnExhaustedBudgetIs429WithRetryAfter` holds that the
  handler is not reached.

Measured at the commits of this step on `make dev` (production limits, the demo workspace of 13 hubs,
one machine, Chromium, 65 s idle before each run), the trial's scripts unchanged:

| | 10 imports | 5 runs of the second scenario |
|---|---|---|
| Refusal on screen from a write | 0 | 0 |
| Runs where a write met the limiter | 4: 8 refusals, at most 3 of one write (`:confirm`) | 1 of 4 that ran through: the child's `:reopen`, 1 refusal |
| Sent again with the same key | every refused write | yes |
| Extra wait | 1.5 to 4.1 s from file to preview in those 4 runs; the longest write 4.1 s | answered 1.6 s after the click |
| Left on the server | 10 boards (3 to 13), 10 import files all `READY`, 10 pictures the conversions stored | the child's version 2 to 6 for 4 toggles, its state the last one made |

Every refused write was the limiter's (`access.rate_limit_exceeded`, level `credential`). Read
refusals were 77 to 131 a run in the imports and 167 to 196 in the second scenario, asked again
unseen. Two things were seen that no write caused. In the second scenario's first run "Too many
requests at once. Try again in a moment." stood on the entry page 0.4 s after the child's toggle,
whose write was answered at once; it was gone 15 s later, and which read it came from was not
established. In its fourth run the child's toggle stayed disabled for 20 s after the entry page
loaded, so that run made no toggle; the cause was not established.

After the review (2026-12-06), the two were looked at again. The engine handed a screen that opened
on a refusal nobody saw - a paced read, or one whose screen closed - that refusal before it asked the
read again; it now hands `loading` (engine test). Whether that was the sentence seen is not proven:
in 20 more runs of the second scenario on `make dev` (10 with the engine of `f12e31ced`, 10 with the
fix; a watcher read every text node, hidden ones too, every 250 ms) the sentence never appeared; 152
to 227 refused reads a run were asked again unseen, and one run met no refusal. The child's toggle is disabled while the
entry's role is read: its reason is "Reading what your role may do here…", the read is one the
limiter refused and the engine asks again, so it is D-40's wait, with that reason and no busy sign.
It lasted up to 9.9 s before the fix and 7.8 s after it; the 20 s of the fourth run was not seen
again. The account names (`/accounts:resolve`) are a paced read, so the engine does not ask them
again and the name batch's own retry is the only one.

## D-42 Who may edit an office file that a workspace template holds

**Decision.** A template keeps its own copy of each office file it would hold, and its objects
name the copies. A board made from a template gets its own copy of each of the template's office
files. A file that a living template holds is never edited. Pictures stay shared: nobody can
change a picture. The owner accepted it on 2026-12-07 as proposed.

**Why.** A template held the board's files by reference. Every member reads a template and so
learns its files' ids, and a member who writes a board made from it held the original file there.
`mayWrite` says yes when any one holder's hub is written (UC-MED-06 check 2), so that member could
save over a file of a hub they cannot read, and the edit showed on the original board, in the
template and on every other board made from it. No operation lists or restores a file's earlier
versions, so such an edit could not be undone in the app (P-03). It also broke UC-CNV-12: a
template is the board "as it stood" and "not edited in place".

**Where.** `Scene.WithMedia` (`core/domain/model/whiteboard/Scene.go`); `CopyFiles`
(`core/application/service/media/CopyFiles.go`), the whiteboard module's port `FileCopier` on
`Studio` and `Studio.copyOffice`; `CreateWhiteboardTemplate` and `CreateWhiteboard` with
`template_id`; `reach.template` and `mayWrite` (`core/application/service/media/ReadMedia.go`,
`Wopi.go`); `AttachWhiteboardMedia`, which places an office file a template keeps as the board's
own copy, and the client's `placeTemplateFiles` (`apps/webapp/src/lib/data/whiteboards.ts`), which
`putStart.ts` uses to put a template on an open board; the wiring in `cmd/server/main.go`; the
contract's descriptions of `createWhiteboardTemplate`, `createWhiteboard` and
`attachWhiteboardMedia`, and one new read-only member, `placed_media_id` of
`WhiteboardMediaPlacement`. No migration and no new repository method: a copy is an ordinary
media row (`Objects.Insert`, READY, an attachment of the person who copied), and the storage
ceiling is asked in the transaction that writes it.

**Rules that change.**

- UC-MED-06 check 2: the editor appears only for a person who may change an entry, a board or a
  page holding the file, "never for a file a template of the workspace keeps".
- `docs/architecture/security.md` §8, the WOPI access token's write question: the same exception.
- `specification.md` §7.1, "What it holds", "From a board or a frame", "Making a board from it" and
  "Putting it on a drawn board": office files are copied, pictures placed. The released text stands;
  a note "As D-42 built it" under the table and `build-plan.md` §10 say what holds.
- `docs/privacy/data-catalog.md`: a copy is an upload of the person who copied.
- UC-CNV-12 needs no change: it now holds.

**Tests.**

- `TestWithMediaNamesTheCopies` (`Scene_test.go`).
- `TestAFileATemplateKeepsIsNeverEdited` (`Wopi_test.go`): held by a template, the file is not
  editable, no session starts, CheckFileInfo does not write, lock and save are refused
  `media.edit_forbidden`; the same file without the template is edited. It failed without the
  change.
- `TestOnlyAnOfficeFileIsCopiedAsTheCallersOwn`, `TestCopiesPastTheStorageCeilingAreRefused`
  (`CopyFiles_test.go`); `TestTheStorageCeilingIsAskedWhereTheCopiesAreWritten`: a ceiling that
  writes as it admits is asked outside a read-only transaction. It failed before the move.
- `TestATemplateAndEachBoardMadeFromItKeepTheirOwnOfficeFile` (`Templates_test.go`): the template
  names its own copy and holds it with the shared picture, the board keeps its file, two boards
  made from the template get two different copies. It failed without the copying.
- `TestAnOfficeFileATemplateKeepsIsPlacedAsTheBoardsOwnCopy` (`Templates_test.go`): placed on two
  boards, a template's office file becomes two copies, each named in `placed_media_id`; a
  template's picture, an office file no template keeps and a picture are placed themselves. It
  failed before the change. `TestARefusalBeforeCopyingStoresNoCopy`: a hub that is none and a full
  set of templates are refused before anything is copied.
- `whiteboards.test.ts`: `placeTemplateFiles` places the files first and the objects name the
  board's own copy.
- `TestATemplatesOfficeFileIsItsOwnCopyThatNobodyEdits` (`test/integration`): against PostgreSQL
  and the local store, workspace B copies nothing of A's; the copy holds the same bytes as a READY
  attachment of the keeper; standing on a board the keeper writes, it is refused editing, while the
  original on an entry is opened. It failed without the refusal. Put on boards of two hubs through
  `AttachWhiteboardMedia`, it becomes two copies; after the template is removed, a writer of the
  first hub opens their board's copy and is refused the other's. It failed without the copy.
- The defect N1 found by the research, fixed in its own commit: a file a template holds was read by
  anyone whose token reads files (`served.portrait`); now by a member of the workspace
  (`TestATemplatesFileIsNotReadByWhoIsNoMember`, `ReadMedia_test.go`).

**Open.**

- Placing a template's office file on one board twice stores two copies: a retry is not known as
  the same placing. Both stay on the board; nothing is lost.
- A template refused `whiteboards.template_name_taken`, or a board refused after its copies were
  made, leaves the copies as unplaced uploads; the orphan sweep reclaims them after its grace
  (`MarkMediaOrphans`). Asking the name first needs a repository read the port does not offer.
- A reader of hub P who copies P's office file onto a board of a hub they write may edit it
  (UC-MED-01 check 5 with UC-MED-06 check 2). Older than templates; a finding for the owner.
- No document server runs on `make dev`, so editing was not walked in the app.
- The size of the copies was not measured on real data.

## D-43 What a workspace template keeps of notes that private mode covers

**Decision.** A template saved from a board, from a frame or from objects given leaves out what
private mode covers for the person who saves it: another person's covered note, shape or text,
with the connectors tied to it. The saver's own covered objects go along with their words. No
object in a template keeps `covered_by`, so a board made from it does not start in private mode.
*Save as template* says how many covered notes of other people are left out and draws its picture
without them; where nothing else would be kept, its button waits with the reason. Nothing is
refused while a session goes on, and nobody is pressed to *Reveal*. The owner accepted it on
2026-12-07 as proposed.

**Why.** Every member of the workspace reads a template, also members who cannot read the board's
hub, and the gallery reads each template's objects when it is shown. A template that kept the
covered words widened them from the board's readers to the whole workspace, beyond what private
mode's sentence promises ("in its saved copy", `private_honest`), and the person saving sees bars
and cannot judge what "everything" carries (P-11). Every other way out of the board already leaves
those objects out: the clipboard, the package, an SVG's carried board and the CSV (`leftOut`). The
server applies the same rule, so REST, MCP, `hubctl` and a rule's action do too. Covering stays a
courtesy, not a secret (UC-CNV-05): a reader of the board still reads the words through the board.

**Where.** `Scene.Uncovered` (`core/domain/model/whiteboard/Scene.go`), `CreateWhiteboardTemplate`'s
`source` (`core/application/service/whiteboard/Templates.go`), the dialog
(`apps/webapp/src/lib/whiteboards/chrome/dialogs/SaveTemplateDialog.svelte`, `savetemplate.ts`),
four locale keys (`app.whiteboards.save_template_covered_left_out`, `…_only_covered`,
`…_keeps_board_rest`, `…_keeps_frame_rest`), the contract's description of
`createWhiteboardTemplate`. No migration and no
contract member: templates and private mode are unreleased.

**Rules that change.**

- `specification.md` §7.1, "From a board or a frame": "every object with every member, its words
  included — nothing is stripped" now excepts what private mode covers for the person who saves
  it. The released text stands; a note "As D-43 built it" under the table and `build-plan.md` §10
  say what holds.
- UC-CNV-12 check 1: "… those of the board or frame as it stood" gains "without the notes private
  mode covers for the person who saves it, and the dialog says how many of those are left out".
- `specification-client.md` §10.2: a note "As D-43 built it" adds the template to the ways out.
- No change to UC-CNV-05, `private_honest`, `security.md` or `AGENTS.md`.

**Tests.**

- `TestUncoveredLeavesOutWhatIsCoveredForTheViewer` (`Scene_test.go`): the saver keeps their own
  and drops another's with its connector; the other maker keeps theirs; a third person keeps no
  covered object; a scene without covers is kept whole; no cover is kept; the board's scene is
  unchanged.
- `TestATemplateLeavesOutWhatPrivateModeCoversForItsSaver` (`Templates_test.go`): the whole board,
  a frame and objects given each keep the open note and the saver's own, a member reads no word of
  the other person's and no `covered_by`, a board made from it holds no cover; objects that are all
  covered for the saver are refused `whiteboards.template_empty`. It failed before the service
  line.
- `savetemplate.test.ts`: the dialog's objects and count, and its sentence of what comes along:
  everything, everything else where notes are left out, none where nothing is kept.
- `whiteboardtemplate.test.mjs`, "Save as template says how many notes covered for the person are
  left out…": the line with its count for the whole board under "Everything else on the
  whiteboard…", the request unchanged; a frame holding another person's covered note counting it;
  a frame without covered notes saying no such line and "Everything in the frame…"; a whole board
  holding only another person's covered note, whose button waits with "Everything here is covered
  for you. Save it after Reveal." and says nothing of what comes along.

**Open.**

- `covered_by` names an account. After D-43 no template holds it, but a board's saved scene and
  its versions do, and an erasure reaches neither (`docs/privacy/data-catalog.md`, the whiteboard
  row). A follow-up for the owner.
- An API caller learns how many objects were left out only from `element_count`.
- Before the person's account is known, every covered object counts as covered for them, their own
  too (`specification-client.md` §10.2), so the dialog's count can be one too high for that moment.
- The dialog counts from the live board and the server from the saved one. A writer's dialog saves
  the board before it posts (`store.keep()`), so after *Reveal* both agree. Whoever may shape the
  workspace but only reads the board cannot save it: their dialog shows the live board, the
  template keeps the board as a writer last saved it, for every object and not only covered ones.

## D-44 (N-1) When the pen's options show

**Decision.** The options of the pen and of the marker open on a second press of the chosen pen:
a click on its dock button, its key again (P or M) or Enter on the button. They close when a
stroke starts, on Esc and on a press elsewhere. Decided by the owner on 2026-12-09, "Release as
proposed".

**Why.** The board stays free while drawing, and the dock shows each pen's colour anyway. The
option not taken: the options standing whenever the pen is chosen, as the shape tool's outlines
do; it puts a panel over the board the whole time a person draws.

**Where.** K1a; `specification-client.md` §17.1.

## D-45 (N-2) The marker's colours

**Decision.** The marker draws the deep tone of its colour (the label colour's `fg`, ink's text
colour) at one fixed see-through. The see-through is a design token, `primitive.opacity.marker`,
0.4 as today. Decided on 2026-12-09.

**Why.** Measured in the proposal on the light canvas: the deep tone at 40 % stands out at about
1.9 : 1 and text under it keeps 7.8 : 1; the pale tone stands out at 1.1 : 1 and nearly vanishes.
The option not taken: the pale tone of each colour.

**Where.** K1a; `specification-client.md` §17.1. **Rules that change.** `design-system.md` gains
the token group `opacity` (rule 15 keeps the value in `tokens.json`).

## D-46 (N-3) Widths

**Decision.** Three widths, thin, medium and thick, as today: 1.5, 3 and 6 board units for the
pen, 8, 16 and 32 for the marker. Decided on 2026-12-09.

**Why.** Three match shapes, connectors and frames. The option not taken: four.

## D-47 (N-4) Where each pen's choice is remembered

**Decision.** Each pen keeps its own colour, width and, for the pen, style on the device, as the
theme and the sidebar's width are kept. No server part. Decided on 2026-12-09.

**Why.** No contract change, and a person's device is where the choice is made. The option not
taken: the account, which needs a new preference in the contract.

**Where.** K1a; `specification-client.md` §17.1, "The pen's memory".

## D-48 (N-5) The connector after one line

**Decision.** The connector tool (L) springs back to select after one line, a double click holds
it, and a press that draws nothing keeps the tool. Decided on 2026-12-09. The empty press is
already built (feedback round 1, F4); nothing more is built.

**Why.** It matches every placing tool and UC-CNV-01 check 11. The option not taken: the
connector staying chosen like the pens, which changes check 11.

**Where.** Recorded; nothing to build.

## D-49 (N-6) Variable line width

**Decision.** Later. A width per point, from speed or a pen's pressure, needs a new member on a
stroke and a scene version 3, and is decided with it. Decided on 2026-12-09.

**Why.** A true pressure line needs the member; building it once avoids two looks. The option not
taken: a width computed from speed now, which every client and the export would have to draw
exactly alike.

**Where.** `README.md` §18.5, *Where it ends*.

## D-50 (N-7) Laser pointer

**Decision.** Later, as a tool of presenting and of a session. Decided on 2026-12-09.

**Why.** The presenter's trail exists; a laser outside presenting is not expected of a board. The
option not taken: a laser now, one more tool in the dock.

**Where.** `README.md` §18.5.

## D-51 (N-8) Who the background is for

**Decision.** The background belongs to the board and is the same for everyone. Whoever may write
the board sets it; a reader sees it and is not offered the choice. Decided on 2026-12-09.

**Why.** A team sees one board. The option not taken: a background per person on their device,
which needs no server but shows two people two different boards.

**Where.** K2; `specification.md` §13, `specification-client.md` §17.2. A structural change: its
design brief is `README.md` §18.6.

## D-52 (N-9) Patterns

**Decision.** Three patterns: Dots (today's look and the default of every board), Lines (a
square grid of the same 20-unit step) and None. Decided on 2026-12-09.

**Why.** The owner named a grid or a clean board. The option not taken: ruled and isometric
patterns too.

## D-53 (N-10) Paper colour

**Decision.** No paper colour in this round. The canvas follows light and dark as today. Decided
on 2026-12-09. Replaced on 2026-12-14 by D-78 (N-35) with D-62 to D-74: a board has a colour.

**Why.** A tint makes notes of the same colour lose their edge, and forces a bright page on a
reader in the dark theme. The option not taken: tints from the label colours now.

**Where.** `README.md` §18.5.

## D-54 (N-11) Snap to the grid

**Decision.** Snap to the grid is a switch for each person on their device, kept over a reload,
with the key Ctrl or ⌘ with '. It snaps whatever the pattern, None included. It replaces *Show
the grid*; the pattern no longer darkens when snap is on. Decided on 2026-12-09.

**Why.** Snapping is a way of working, not part of the board; today it is lost at every reload.
The option not taken: snap per board, which makes everyone snap.

**Where.** K2; `specification-client.md` §17.2.

## D-55 (N-12) Where the background is chosen

**Decision.** In the board menu only (⋯ in the title island, on a phone the top bar's ⋯). The
empty board gets no menu. Decided on 2026-12-09.

**Why.** The empty board has no menu by an earlier decision; one place is enough. The option not
taken: a menu on a right click on the empty board.

## D-56 (N-13) The focus key

**Decision.** Ctrl with . enters and leaves Focus, ⌘ with . where the keyboard has ⌘. Decided on
2026-12-09.

**Why.** The key whiteboards use for it, and free on the board and in the app
(`specification-client.md` §17.3 names the check). The options not taken: Ctrl with \ and no key,
which breaks W-12.

**Open.** Whether ⌘ with . is taken by a system dialog of one operating system is not verified;
on the board no dialog of the system is open.

## D-57 (N-14) Browser full screen with Focus

**Decision.** Focus asks the browser for full screen for the whole page, where the browser allows
it. Decided on 2026-12-09.

**Why.** One act gives the most room; full screen ends on reload anyway. The option not taken:
only hiding the app's frame.

**Where.** K3; `specification-client.md` §17.3. Full screen is asked for the page's root, not the
board's element, so the app's messages keep showing (premise KP-17 in `build-plan.md`).

## D-58 (N-15) A second level hiding the islands too

**Decision.** Later. Focus keeps every island and the dock. Decided on 2026-12-09.

**Why.** Presenting already shows the board bare; the tools are what people work with.

**Where.** `README.md` §18.5.

## D-59 (N-16) Remembering Focus

**Decision.** Focus is never remembered. It ends on reload and when the person leaves the board.
Decided on 2026-12-09.

**Why.** A page that opens without its frame confuses, and full screen ends on reload anyway. The
option not taken: Focus kept for the tab across boards.

## D-60 (N-17) Focus on a phone

**Decision.** Focus is offered on a phone too: it hides the phone's top bar, and a small island at
the top start holds *Leave focus*, the title and the board menu. Decided on 2026-12-09.

**Why.** A phone needs the room most, and a function is the same on every device (UX-16). The
option not taken: no Focus on a phone.

## D-61 (N-18) The marker's line style

**Decision.** The marker has no line style. UC-CNV-01 check 16 says so. Decided on 2026-12-09; the
owner's finding F6 of feedback round 1 was built before this round and is recorded here.

**Where.** Built (feedback round 1, F6). The pull request names `UC-CNV-01 — decision #<issue>` for
check 16 (`build-plan.md`, "Notes for the release").

## D-62 (N-19) The board's colours

**Decision.** A board has one of five colours: *Default*, *Amber*, *Blue*, *Green* and *Violet*,
one row of the swatch group. *Default* is the canvas of today. Decided by the owner on
2026-12-14, "Option 1 as proposed", as the orchestrator reads it (the section above).

**Why.** Five keep boards calm, fit the swatch group's five columns, and every pair they carry is
measured. The option not taken: a free colour picker, under which no pair can be measured and no
dark tone derived.

**Where.** B1 to B4; `specification.md` §14, `specification-client.md` §18.2.

## D-63 (N-20) Where the colours come from

**Decision.** In light the colours are the existing steps `amber.100`, `sky.100`, `mint.100` and
`violet.100`, the step the neutral ramp gives `bg.canvas`. In dark they are four new primitive
steps: `amber.1000` #19140A, `sky.1000` #0B1724, `mint.1000` #0B1914 and `violet.1000` #161122.
The semantic tokens are `board.paper.amber`, `board.paper.blue`, `board.paper.green` and
`board.paper.violet` in light and dark (CSS `--board-paper-*`), with the role `surface` in the
design system's contrast test. *Default* is `bg.canvas` and gains no token. Decided on 2026-12-14.

**Why.** The 100 steps stand as far from white notes and from the note colours as today's canvas
does. The existing 950 steps do not: a plain note on them measures 1.04 to 1.10 in dark against
1.38 on today's dark canvas. The option not taken: the label colours' pale tone (`label.*.bg`),
which is the note fill itself, so a note of the board's colour vanishes (ΔE 0).

**Where.** B1. **Rules that change.** `design-system.md` names the board's tokens; rule 15 keeps
every value in `tokens.json`.

## D-64 (N-21) The colour in the dark theme

**Decision.** Each colour keeps its hue in a dark tone; *Default* follows the theme as today. A
person in the dark theme sees a dark board of the chosen hue. Decided on 2026-12-14.

**Why.** Nothing forces a bright page on a reader in the dark theme. The option not taken: one
bright page for everyone, which gives every dark-theme reader a bright board.

## D-65 (N-22) A note of the board's own colour

**Decision.** Nothing extra is drawn round a note whose colour matches the board; the lift shadow
stays as today. Decided on 2026-12-14.

**Why.** Measured from `tokens.json` (OKLab distance × 100): the closest pair on the new colours,
a violet note on *Violet*, is 3.2 apart, a blue note on *Blue* 3.4; today's closest, a slate note
on the light canvas, is 2.8. The option not taken: a hairline round such notes, a defence against a
problem the measurement does not show.

## D-66 (N-23) The model of the colour

**Decision.** A second member of the board, `background_color`, beside `background`: per board,
the same for everyone. Whoever may write the board sets it; a reader sees it (D-51). It travels in
the live document's map `board` beside `background` and is saved by the same saver. Decided on
2026-12-14.

**Why.** Additive: no field is renamed or removed, and an older client ignores the key and the
field. The option not taken: new values of `background` (`AMBER_DOTS` and fourteen more), which an
older client's enumeration does not hold.

**Where.** B2 to B4. A structural change: its design brief is `README.md` §19.6.

## D-67 (N-24) The colour's name

**Decision.** `background_color` in the API, the live document and the database; *Colour*
(*Farbe*) under *Background* on the screen. Decided on 2026-12-14.

**Why.** "Paper" already names a note's plain fill (`SwatchColour` `paper`, `bg.raised`) and an
export's fill (`Colours.paper`, `bg.surface`), and the API spells "color" (`color_token`). The
option not taken: `paper`, which clashes with both meanings.

## D-68 (N-25) The migration

**Decision.** A new migration, `0475_whiteboard_background_color.sql`: a column `text NOT NULL
DEFAULT 'DEFAULT'`, expand only, without a check; the domain's parse holds the values. Decided on
2026-12-14.

**Why.** Rule 12 lets an unmerged migration change, but a database that already ran 0474 — the
demo's — would never get the column. The option not taken: the column added to 0474.

**Where.** B2; `specification.md` §14.3.

## D-69 (N-26) Where the colour and the pattern are chosen

**Decision.** The board menu's group *Background* with its three radio rows becomes one row,
*Background …*, that shows the board's colour and pattern and opens a panel at the menu's button:
the design system's `Popover`, a `Sheet` at phone width. The panel holds *Colour*, a `SwatchGroup`
of the five, and *Pattern*, a `SegmentedControl` of *Dots*, *Lines* and *None*. Decided on
2026-12-14.

**Why.** The pen's options are the precedent (`PenOptions.svelte`); the menu grows two rows
shorter instead of six rows longer. The option not taken: five more radio rows in the menu, each
with a colour mark, which `MenuItem` cannot draw today.

**Where.** B4; `specification-client.md` §18.2. UC-CNV-01 check 32's "in the board menu" stays
true through the row; the walk that pressed the radio rows changes on purpose.

## D-70 (N-27) Keyboard and screen reader in the panel

**Decision.** The `SwatchGroup` as it is: one tab stop, the arrows walk and choose, Home and End
jump; each swatch is named by its word, the chosen one ringed and ticked; the group is named
*Colour*, the panel *Background*. Esc closes the panel and returns the focus to the menu's button.
Nothing is announced beyond the radio's state, as for the pattern today. Decided on 2026-12-14.

**Why.** The same behaviour as the pen's colours; colour is never the only sign. The option not
taken: an announcement "Background: Amber, for everyone", more speech for what the radio says.

## D-71 (N-28) The colour in exports

**Decision.** An export on the *Light* or *Dark* background is drawn on the board's colour in that
tone, in place of `bg.surface`; *Default* keeps today's `bg.surface`; *None* stays transparent; no
export draws the pattern. UC-CNV-03 check 14 changes accordingly. Decided on 2026-12-14.

**Why.** What a person chose is what they send; the export's own choice still decides light or
dark. The option not taken: exports ignoring the colour, which leaves check 14 as it is and
exports an *Amber* board white.

**Where.** B4; `specification-client.md` §18.2, "Exports". The pull request names UC-CNV-03 —
decision for check 14.

## D-72 (N-29) Present, the embed, the minimap and thumbnails

**Decision.** Presenting keeps the colour (the pattern still goes); a board embedded in a page
draws it as it draws the pattern; the minimap, the frames pane and thumbnails stay as they are.
Decided on 2026-12-14.

**Why.** The board looks the same wherever it is shown whole; small pictures are decoration. The
option not taken: the colour on thumbnails too, which needs it in the list's read; nobody asked.

## D-73 (N-30) More contrast and forced colours

**Decision.** Under more contrast the colour stays and the pattern strengthens as today. Under
forced colours the board draws no colour, as it draws no pattern. Decided on 2026-12-14.

**Why.** Measured: no pair the colour carries falls under its floor (ink 15.20 or more, every pen
6.52 or more); forced colours means the system's colours. The option not taken: *Default* under
more contrast, which removes a choice without a measured reason.

## D-74 (N-31) Copies, the archive, templates, versions and files

**Decision.** As the pattern: a copy and the workspace's archive carry the colour; a template, a
version and the native file do not; a board made from a template or a file opens on *Default*; a
change of the colour alone makes no version. Decided on 2026-12-14.

**Why.** One rule for both members of the background (`specification.md` §13.6). The option not
taken: a template carrying its colour, a contract change of its own.

## D-75 (N-32) One board, two lights: the model

**Decision.** Every colour on the board stays a name that each person sees in their own light or
dark tone, as built. The board stores no colour value and never its creator's appearance. The
appearance stays the device's: System, Light or Dark. Decided by the owner on 2026-12-14, "Option 1
as proposed".

**Why.** It is the only model in which nothing drawn vanishes for anyone and nobody is forced onto
a bright or a dark board. Read in the code: ink stores no colour and is drawn in each person's
`text.primary`; pens, notes, shapes, connectors and frames store a label name; the importer maps
every colour to a name or to ink (`infrastructure/boardfile/Colour.go`). Only pictures keep their
own pixels. The options not taken: one light document for everyone (a dark-theme reader gets a
bright board) and a light or dark appearance per board (a light-theme reader gets a dark one, and
it costs a member, a migration and a menu).

**Where.** Built; UC-CNV-01 check 35 holds it with a test (A4).

## D-76 (N-33) A picture that would vanish gets a plate

**Decision.** A picture with see-through areas whose drawn pixels, averaged, stand under 3:1
against the board a person sees stands, for that person, on a plate of its own box in the other
light: the semantic token `board.picture-plate`, `neutral.875` (#242B3E) in light and
`neutral.100` (#E9ECF4) in dark, its corners `r.sm`. A photo and a picture that stands out get
none. No pixel of the picture is changed and nothing is stored: the device reads each picture's
pixels once, from a small copy. Decided on 2026-12-14.

**Why.** Each person gets the plate exactly where they would lose the picture: dark line art on
the dark board 1.18 : 1, on the plate 13.95 : 1; light line art on the light board 1.08 : 1, on the
plate 12.93 : 1. 3:1 is WCAG 1.4.11's floor for graphics. The option not taken: a light plate
under every picture in dark only, which hides light line art that shows today (17.80 : 1 on the
dark board, 1.08 : 1 on the plate) and leaves light line art lost in light.

**Where.** A1 to A3; `specification-client.md` §18.1, where the way the pixels are read is
decided (premise FP-1 in `build-plan.md`).

## D-77 (N-34) The plate in exports

**Decision.** An export draws the plate by the same rule against its own background: an export on
*Light* as the light board shows it, on *Dark* as the dark board, on *None* no plate. Decided on
2026-12-14.

**Why.** A file shows what the board shows in that light. The option not taken: no plate in
exports, which keeps today's invisible line art in a dark export.

**Where.** A3; UC-CNV-03 check 15.

## D-78 (N-35) The board's colour, kept

**Decision.** The board has a colour, as D-62 to D-74 describe: one hue per board for everyone,
shown in each person's light or dark tone, chosen with the pattern in one panel *Background …*.
This replaces D-53. Decided on 2026-12-14: the owner released "Option 1 as proposed", and the
orchestrator reads that as including the colour, which the study recommended with option 1. The
owner may overrule this reading; then D-62 to D-74 fall away, D-53 stands, and package B is not
built.

**Why.** A colour that kept one value for everyone would be a fixed appearance per board, with its
failures for the other light; the tones keep every pen at 6.52 : 1 or more on every colour. The
option not taken: no board colour, the pattern staying the only shared look.

**Where.** Package B in `build-plan.md`.

## D-79 (N-36) No personal light or dark per board

**Decision.** No switch "show this board light or dark for me". The appearance stays the device's
(ADR-0043); a person who wants a dark board sets Dark or System. Decided on 2026-12-14.

**Why.** Platform guidance warns against an app's own appearance setting, and nobody asked for a
board that differs from the app. The option not taken: a device switch in the board menu (follow
the appearance, light, dark), a third place for one setting.

**Where.** `README.md` §19.5.

## D-80 (N-37) The contrast guard

**Decision.** The design system's contrast test holds ink (`text.primary`) and the ten pens (the
label colours' `fg`) at 4.5 : 1 or more on every board base — `bg.canvas` and each
`board.paper.*` — in both themes, the words on a note (`text.primary`) at 4.5 : 1 or more on each
note fill (the label colours' `bg`; a plain note's `bg.raised` is a surface measured already), and
the plate at 3 : 1 or more against each base. Note fills and the marker are not held to 4.5 : 1
against the board: they are below it by design. There is no floor at run time. Decided on
2026-12-14.

**Why.** No fixed colour exists on the board to re-map: imports map to names. A run-time floor
would defend against a case nobody has shown. The option not taken: a run-time floor that re-maps
colours under a threshold.

**Where.** A1 (ink, pens and the plate on `bg.canvas`) and B1 (on each colour, and the words on
each note fill); `packages/design-system/test/contrast.test.js`.

## D-81 (N-38) A transparent export

**Decision.** An export on *None* stays as it is: the light values, no fill, no plate. Decided on
2026-12-14.

**Why.** An export names its own look; nobody asked to change it. The option not taken: *None*
following the device's appearance, under which a file would differ by who saved it.

## D-82 (N-39) No plate choice per picture

**Decision.** The plate is decided by the pixels alone; a person cannot choose it for one
picture. Decided on 2026-12-14.

**Why.** A picture of dark and light parts, or one meant to blend into the board, is the only case
left, and nobody has shown it. The option not taken: a choice per picture (automatic, light, dark,
none) for everyone, a new member on every picture, a contract change and a control in its bar.

**Where.** `README.md` §19.5.
