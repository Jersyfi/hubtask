# Contributing

Thanks for your interest. Hubtask's architecture is documented in full, and that is the basis you
work from. The rules for changing anything — for a person and for an AI coding agent of any make —
are in [`AGENTS.md`](AGENTS.md). This file is the human way in.

## Quick start

With Go, Docker, Node.js, `git`, `python3`, `curl` and `openssl` installed ("Working from a new
machine" below):

```bash
make tools && make dev   # a database, the server, a demo workspace with content, the web app
make check               # checks what you changed: one to two minutes, a few for a wide change
make dev-down            # stops the server and the web app, removes the database and .dev/
```

`make dev` prints the address to open and the demo people's password, drawn at that start unless
`HUBTASK_DEMO_PASSWORD` names one. It uses its own database, ports and `.dev/` directory, so it runs
beside anything else on your machine. A second checkout's `make dev` beside the first needs its own
Compose project and ports: set `HUBTASK_DEV_PROJECT` and `HUBTASK_DEV_DB_PORT`, `_API_PORT`,
`_OPS_PORT` and `_WEB_PORT`, or both share one database and either `make dev-down` removes it.
`make demo-ladders` adds a workspace per ladder; it needs a database made on this release, so run
`make dev-down && make dev` first where the database is older.
`make dev-down` leaves what the build made outside `.dev/`: `node_modules`, the packages' build
output and `.tools/`.

## Ways to contribute

- **Report a bug** with the bug form. It becomes a `finding`; the next milestone takes it in.
- **Propose a feature** with the feature form, or start with a
  [discussion](https://github.com/Jersyfi/hubtask/discussions) while it is an idea. A feature
  enters the product through a milestone cut ([docs/backlog/README.md](docs/backlog/README.md)).
- **Fix something** with a pull request from your fork. Its description says `Closes #n`, or
  `No issue:` and why.
- **Translate** — see below.
- **Work closely on a part of Hubtask** with your own tools: you take a milestone of your own, follow
  `AGENTS.md`, and put questions for the owner as `decision` issues.

## What to expect

**What is welcome.** A bug fix, a translation, documentation and a test are welcome without asking
first. A feature starts as an issue, and so does anything the owner decides
([`AGENTS.md`](AGENTS.md), "What you do not decide yourself").

**What happens to your pull request.** An AI coding agent that works for the maintainer — a
worker — reads it first and runs a review. The maintainer merges. No time is promised: Hubtask has one maintainer.

**Work done with an AI tool** is welcome on the same terms as any other work. You answer for it,
and it passes the same gates.

**The description.** `make gate-pr` holds a description to the template. When it refuses yours, a
maintainer completes it; the template does not stop a contribution.

## Governance

- Hubtask has one maintainer, the owner.
- A decision is an issue labelled `decision`, visible to everyone.
- A pull request merges on the owner's word.
- [`.github/CODEOWNERS`](.github/CODEOWNERS) names who answers for each part of the repository.
- When a second maintainer joins, the parts are shared along those lines, and this section says
  how decisions and merges are taken from then on.

## Working from a new machine

Any machine works, with any coding tool; nothing depends on one in particular or on notes kept
outside this repository.

- Go (the version in `go.mod`), Docker with Compose (running — the container gates and
  `make db-up` need it), `git`, and the GitHub CLI `gh`.
- Node.js (the version in `.nvmrc`) only for `apps/` and `packages/`.
- `python3`, `curl` and `openssl` for `make dev` and the scripts that seed a workspace.
- `gh auth login` once, as the GitHub account you work with; `gh` opens draft pull requests and
  reads issues, and `make gate-numbers` asks it for the open pull requests.

```bash
make tools          # the Go tools, pinned, into .tools
make tools-node     # pnpm into .tools, only for apps/ and packages/
make db-up && make migrate
make verify         # the fast gates
```

A new worktree has no `.tools`: run `make tools` (and `make tools-node`) in it. A copied
`.tools/pnpm` is a shim that breaks outside its checkout.

Building, testing and running Hubtask locally needs no secret. The accesses beyond that are the
maintainers', handed over by the owner on request and never written into this repository:

- **The integration environment:** an SSH key for its host; what runs there and how to rebuild it
  is in [deploy/integration/README.md](deploy/integration/README.md). Its deploy credential lives
  only in the GitHub environment `integration`, for CI.
- **The repository's settings, secrets and environments on GitHub:** the owner's account.
- **Production:** no credential exists in this repository or its workflows; the cluster pulls a
  published release ([deployment.md](docs/architecture/deployment.md) §4).

## Signing in locally

`make dev` does all of this for a demo workspace of its own. By hand, against the development
database: `make db-up && make migrate` gives you a database and a schema, but no workspace and
nobody to be. Four things, once:

**1. The application role needs its login.** `make migrate` creates the role without a password;
the migrator binary grants it:

```bash
HUBTASK_DB_DSN=postgres://hubtask:hubtask-dev@localhost:5432/hubtask?sslmode=disable \
HUBTASK_DB_APP_PASSWORD=local-development-only \
go run ./cmd/migrate up
```

**2. Run the server as the application role, never as the database owner.** The owner role carries
`BYPASSRLS`: a server connected as it reads every workspace's rows, and the screens fill with other
people's data while looking entirely plausible. If a listing shows more than you created, check the
role before the code.

```bash
export HUBTASK_DB_DSN=postgres://hubtask_app:local-development-only@localhost:5432/hubtask?sslmode=disable
export HUBTASK_SECRET_KEY=local-development-only-not-a-secret-000000
export HUBTASK_TENANCY_MODE=multi
export HUBTASK_BASE_URL=http://localhost
make run
```

`multi` because single mode resolves "the only workspace", and a database with several resolves
nothing.

**3. Make a workspace and somebody who can sign in.** A server that finds no workspace prints a
one-time setup code on its console when it starts (`Set up Hubtask: … enter the setup code …`).
Spend it in the browser on the *Set up Hubtask* card, or with the script, which does the same and
then mints the control plane's token for provisioning more workspaces:

```bash
export HUBTASK_DEMO_PASSWORD='seven blue lanterns above the harbour'
HUBTASK_SETUP_CODE=XXXX-XXXX-XXXX scripts/dev-workspace.sh --bootstrap   # once per database; prints a token

export HUBTASK_ADMIN_TOKEN=…                  # the token it printed
scripts/dev-workspace.sh --slug acme --name Acme --email eva@acme.example
```

The code works for thirty minutes; restarting the server prints a new one while nothing is set up.

**4. Open the workspace, not the bare host.**

```bash
.tools/pnpm --filter @hubtask/webapp dev
# http://demo.localhost:5173/
```

An installation that serves several workspaces tells them apart by the subdomain, here as in
production; `*.localhost` resolves to your machine without configuration. The same script points
at the integration environment with `--api`.

## A pull request

- Start it as a draft (`gh pr create --draft`), its description copied from
  `.github/PULL_REQUEST_TEMPLATE.md`, its title a Conventional Commit;
  `make gate-pr BODY=<file> TITLE="<title>"` checks both; with `DRAFT=1` its *Review*
  may still say `not yet: <why>`.
- Small commits, one concern each, with a Conventional Commit title in English.
- Before `gh pr ready`, a fresh agent that has not seen the build reviews the change
  (`.agents/skills/review-change/SKILL.md`), each finding is fixed or answered, and the description
  reports it under *Review*. For a pull request from a fork, the maintainer's worker runs this
  review.
- `make check`, on the last fix too, and a push before `gh pr ready`: a draft runs no CI; CI runs
  once when it is ready
  ([ci-cd.md](docs/architecture/ci-cd.md)). Most jobs skip themselves when their part of the tree
  did not change — that is normal. `CI required` is the one required check.

Everything else — the rules and the loop — is in [`AGENTS.md`](AGENTS.md).

## Merging a stack of pull requests (maintainers)

A pull request merges without being brought up to date with `main` ([ci-cd.md](docs/architecture/ci-cd.md) §3.5); only a conflict, or a base that was squash-merged,
needs `main` merged in. A squash merge rewrites the base of every pull request stacked on it. Merge
in order, and after each merge bring the next one up to date on the server — `gh api repos/Jersyfi/hubtask/merges -f
base=<branch> -f head=main` — rather than rebasing locally. Two workers merging at once race on the
same `main`: merge from one place at a time. A `BEHIND` or `DIRTY` read right after a push is stale;
read it again half a minute later.

The server merge answers 409 on a conflict, which needs a checkout, and an empty answer when the
branch already contains `main`. Its commit exists only on the remote: a checkout of that branch
merges `origin/<branch>` before it pushes, or the push is rejected. A pull request whose base was
squash-merged is retargeted to `main` and moved with `git rebase --onto origin/main <old-base>
<branch>` and a force-push. Before calling a push done, `git status -sb` shows no divergence.

After a squash, git has no common base for the next branch: every file the previous pull request
touched comes back as a conflict.

- Check the cheap case first: if the previous branch was up to date with `main` before it was
  squashed, `git diff <previous tip> origin/main` is empty, and `git merge -s ours origin/main` on
  the next branch loses nothing. The previous tip is `refs/pull/<n>/head` — head branches are
  deleted on merge.
- Otherwise resolve each file three-way against the fork point (`git merge-file` with
  `git merge-base <branch> <previous tip>`), never "ours wins": that drops what `main` gained.
  `rerere` does not replay across a squash, because the base differs.
- Afterwards `git diff origin/main --stat` shows only the branch's own change.
- A change that lands on `main` mid-stack (a lint, a catalogue entry) is fixed on every remaining
  branch at once.
- `gh pr merge --delete-branch` fails in a worktree while `main` is checked out elsewhere, after
  the merge already happened: read the pull request's state, not the command's exit status.

## Translating

A translation is one file: `locales/<tag>.json`, named with a BCP 47 tag (`de`, `pt-BR`,
`zh-Hans`), mapping the message codes of `locales/en.json` to sentences. The binary embeds every
file in that directory, and `/meta/capabilities` lists a locale the moment its file exists
([i18n-l10n.md](docs/architecture/i18n-l10n.md) §2). An operator can lay a file over an
installation through `HUBTASK_LOCALE_DIR`; a pull request is how it reaches everybody.

**A partial file is welcome.** A missing code renders in English. Translate the families people
meet first (`email.*`, `errors.*`, `seed.*`, `app.*`). Two things hold a file to its source, both
in `make gate-architecture`: a key the source does not have fails, and so does a placeholder that
differs from the source's; a missing key is only reported.

```bash
make locales                              # how complete each translation is, per family
make gate-architecture                    # what is wrong with it, by key
.tools/pnpm --filter @hubtask/webapp test   # the browser's renderer parses every catalogue too
```

Use the ICU subset both renderers implement — simple arguments, `plural` with `offset:` and `=n`,
`selectordinal`, `select`, `#`, nesting, ICU's apostrophe rule — and nothing else. Write the
source's register ([voice-and-tone.md](docs/design/voice-and-tone.md)); German is *du*. A key
beginning with `_` is a note to translators and is never rendered. Edit the file by hand: it is
grouped, not sorted, and re-dumping it buries the change.

## Language

Everything is in English: documentation, code, identifiers, comments, commits. The backend never
contains display text; `locales/en.json` is the source for translations.

## Licence

Hubtask is licensed under the [Apache License 2.0](LICENSE)
([ADR-0080](docs/adr/ADR-0080-hubtask-is-apache-2-0.md)). Contributions are inbound = outbound:
what you submit is licensed under Apache-2.0, as section 5 of the licence says. There is no
Contributor License Agreement and no sign-off. You keep the copyright in your work. The name and
the logo are not covered by the licence — see [TRADEMARK.md](TRADEMARK.md).

## Security

Please do not report vulnerabilities as issues — see [SECURITY.md](SECURITY.md).
