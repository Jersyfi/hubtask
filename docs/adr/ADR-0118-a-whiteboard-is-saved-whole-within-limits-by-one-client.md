# ADR-0118 — A whiteboard is saved whole, within limits, by one client, and names its version

**Status:** accepted · **Date:** 2026-12-08 · **Decided:** 2026-11-29, by the owner, with the release of the whiteboard concept (`docs/backlog/whiteboard/README.md` §11.1, A-2, A-4, A-8, A-10)

**Rule lives in:** [domain-model.md](../architecture/domain-model.md) §3.9, "Whiteboards"; [offline-sync.md](../architecture/offline-sync.md) §13, "Live documents"; [api-guidelines.md](../architecture/api-guidelines.md) §5, "Write semantics", and §8, "Versioning of the interfaces"

## Context

A board is drawn in a live document and saved beside it as a scene, whole, in one request. Before
this concept, a full board of 5,000 objects could outgrow the request bound and was refused without
a sentence; every writer present saved the same scene, each a moment after the drawing stopped; a
client dropped every member it did not know when it saved, so a tab left open over an update would
strip a board of what a newer client had drawn; and a file from another tool could not be read at
all.

## Decision

* **The limits are 5,000 objects, a saved scene of 4 MiB as stored, and 500 files** (A-2). The
  request that saves a board may carry 8 MiB, twice the scene, because a request carries members the
  stored form leaves out. Past a limit the change is refused and nothing is cut; the board says how
  full it is from four fifths.
* **One client saves** (A-4). Among the writers present, the one announcing the highest scene version
  it writes and the lowest client identifier of the document; the others save only when they leave
  with unsaved changes. The larger the scene, the longer the saver waits for a pause: 1.2 seconds up
  to 1 MiB, rising evenly to 10 seconds at 4 MiB, never more than 10 seconds after the first unsaved
  change. Every client reads the same awareness, so no election runs.
* **A file is converted on the server, at once and within bounds** (A-8): one use case,
  `ConvertWhiteboardFile`, behind every door, bounded by what the file yields and by a deadline of
  its own, fetching nothing.
* **A save names the version of the scene its client knows** (A-10). The server accepts a new member
  before any client writes it. A save that does not name version 2 is refused
  `409 whiteboards.scene_version_old` while the board's saved scene holds anything of version 2, and
  stores nothing; the live document keeps the drawing. A client keeps what it does not know and draws
  its place.

## Consequences

* A worker who sees only the rules may be tempted to let the server carry forward what a save leaves
  out instead of refusing it. That needs absence to mean "unknown" for new members only and a merge
  per object on every save; the refusal is one comparison and loses nothing, because the live
  document holds the drawing.
* A script written before version 2 keeps saving every board without version-2 content, and gets a
  clear refusal on any other.
* Who saves is the clients' word: awareness is relayed unjudged, so a changed client can claim to
  save. The saved scene is still the writer's own write under WRITE_ITEMS; a stamp of awareness by
  the relay is a follow-up (`docs/backlog/whiteboard/decisions.md`, D-20).
* The budgets are held by tests: `TestAFullBoardSavesInOneRequest`, `TestTheStoredSizesOfAFullBoard`,
  `TestAFileOfFiveThousandObjectsConvertsInFiveSeconds`, and the performance walk
  `whiteboardframes`, which no gate runs.
