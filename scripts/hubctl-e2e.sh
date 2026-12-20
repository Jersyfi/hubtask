#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Jérôme Bastian Winkel
#
# The end-to-end session: a person's whole first hour with Hubtask, run against the
# reference Compose stack from a real image - sign in, build a hierarchy, do some work, delete it,
# get it back.
#
# Why a session rather than a set of unit tests: hubctl's tests already prove what it sends and
# what it makes of an answer, against a stub that answers what the specification says it will. What
# no stub can prove is that the specification and the server agree - that the path hubctl builds is
# a route, that the field it reads is the field that arrives, that a token minted the way the
# domain mints one is a token the server accepts. That is what this checks, and it is why it uses
# the published image rather than `go run`.
#
# The session's own credential is minted through the API it tests, which makes the auth
# surface the first thing it proves rather than something it works around. The installation
# starts the way a self-hoster's does (UC-INS-01): its first start prints a one-time setup code,
# the route the *Set up Hubtask* card uses spends it on the workspace and its owner, and the owner's
# session mints one narrow, ten-minute bootstrap token that `hubtask token create` then replaces with
# the working one. Nothing here writes a credential into the database.

set -euo pipefail

cd "$(dirname "$0")/.."

TAG="${1:?usage: hubctl-e2e.sh <image tag>}"
COMPOSE="${HUBTASK_COMPOSE:-docker compose}"
IMAGE="${HUBTASK_IMAGE:-ghcr.io/jersyfi/hubtask}"
PROJECT="hubtask-e2e"
# Ports of its own, so the session does not collide with a development stack or with the Compose
# smoke check running beside it.
HTTP_PORT=18081
OPS_PORT=19091
DEADLINE_SECONDS=300

# The owner the first start's setup creates, and the password they set there.
OWNER_EMAIL="e2e@example.org"
SETUP_PASSWORD='seven blue lanterns above the harbour'

# The closing act runs against a second stack, because the tenancy mode is read once at start-up
# and the hour above is spent in single mode (compose-smoke.sh does the same for its control plane).
# Ports of its own again, distinct from every other stack this repository starts.
MULTI_PROJECT="hubtask-e2e-multi"
MULTI_HTTP_PORT=18082
MULTI_OPS_PORT=19092

WORK_DIR="$(mktemp -d)"
ENV_FILE="$WORK_DIR/env"
MULTI_ENV_FILE="$WORK_DIR/multi-env"
# The stack goes at the end, and what it was saying goes with it - so anything but a clean exit
# prints the server's own account first.
#
# It exists because of what a failure used to look like: `set -e` aborts on the first command that
# returns non-zero, the counted-failure summary below never runs, and the whole report is one
# sentence from hubctl. A sentence is what a person needs and a code is what a maintainer needs,
# and the code was in a container that had already been removed.
cleanup() {
	local status=$?
	if [ "$status" -ne 0 ]; then
		echo "--- the session ended with status $status; the server's last words follow ---"
		(cd deploy/docker && $COMPOSE --env-file "$ENV_FILE" -p "$PROJECT" logs app --tail 120) 2>&1 || true
	fi
	$COMPOSE --env-file "$ENV_FILE" -p "$PROJECT" down -v --remove-orphans >/dev/null 2>&1 || true
	# The second stack of the closing act, whether or not the run reached it: the file it needs
	# exists from the moment the act starts, and `down` on a project that was never up is silent.
	if [ -f "$MULTI_ENV_FILE" ]; then
		$COMPOSE --env-file "$MULTI_ENV_FILE" -p "$MULTI_PROJECT" down -v --remove-orphans >/dev/null 2>&1 || true
	fi
	rm -rf "$WORK_DIR"
}
trap cleanup EXIT

failures=0
fail() {
	echo "FAILED: $*"
	failures=$((failures + 1))
}

# expect_contains and expect_missing are the whole assertion vocabulary. A session reads better as
# a story with checks in it than as a test suite that happens to make HTTP calls.
expect_contains() {
	local what="$1" haystack="$2" needle="$3"
	if ! grep -qF -- "$needle" <<< "$haystack"; then
		fail "$what: expected to find '$needle' in:"
		echo "$haystack"
	fi
}
expect_missing() {
	local what="$1" haystack="$2" needle="$3"
	if grep -qF -- "$needle" <<< "$haystack"; then
		fail "$what: expected not to find '$needle' in:"
		echo "$haystack"
	fi
}

# run_hubctl runs a command, prints what it said whichever way it went, and records a failure
# rather than ending the session.
#
# `set -e` inside a command substitution is the right default for the sections that build on each
# other - a hub that was not created makes everything below it meaningless - and the wrong one for
# a section that checks several independent verbs: the first failure would hide the rest, one CI
# run at a time.
run_hubctl() {
	local output status
	set +e
	output="$("$WORK_DIR/hubctl" "$@" 2>&1)"
	status=$?
	set -e
	if [ "$status" -ne 0 ]; then
		fail "hubctl $* exited $status: $output"
	fi
	printf '%s\n' "$output"
}

# first_id reads the identifier out of a hubctl table: a header, then one row per entry, the
# identifier in the first column. That layout is a contract of the CLI, so reading it here is a
# check of it as much as a convenience. The client's own diagnostics - "waiting 1s" while the
# installation limits the credential - go to standard error and are captured beside the table
# where a call is captured whole, so they are skipped: a session that has spent its budget would
# otherwise read the header as the identifier.
first_id() { grep -v '^hubctl: ' | awk 'NR==2 {print $1}'; }

# Drawn rather than written down, as in compose-smoke.sh: a literal here would be a credential in
# the repository even though it protects nothing, and the secret scanner is right not to know the
# difference (SG-7).
cat > "$ENV_FILE" <<ENV
POSTGRES_PASSWORD=$(head -c 24 /dev/urandom | base64 | tr -d '/+=')
HUBTASK_DB_APP_PASSWORD=$(head -c 24 /dev/urandom | base64 | tr -d '/+=')
HUBTASK_SECRET_KEY=$(head -c 32 /dev/urandom | base64)
HUBTASK_ENCRYPTION_KEYS=k1
HUBTASK_ENCRYPTION_KEY_K1=$(head -c 32 /dev/urandom | base64)
HUBTASK_IMAGE=$IMAGE
HUBTASK_VERSION=$TAG
HUBTASK_PORT=$HTTP_PORT
HUBTASK_OPS_PORT=$OPS_PORT
# The AI stub this session configures as a provider sits on the compose network, which is a private
# address. This is an operator switch the project documents and warns about at start-up, and
# it is on here for the reason the load-test stack sets it: what is being reached is inside the
# test's own network.
HUBTASK_HTTP_ALLOW_PRIVATE_NETWORKS=true
ENV
# The address clients reach the installation under, not the container's own. The media upload
# target is minted from this (infrastructure/storage/LocalTransfers.go), and the compose default
# of localhost:8080 would hand hubctl a URL that nothing on the host answers.
echo "HUBTASK_BASE_URL=http://127.0.0.1:$HTTP_PORT" >> "$ENV_FILE"

echo "--- bringing up the reference stack from $IMAGE:$TAG ---"
(
	cd deploy/docker
	$COMPOSE --env-file "$ENV_FILE" -p "$PROJECT" down -v --remove-orphans >/dev/null 2>&1 || true
	$COMPOSE --env-file "$ENV_FILE" -p "$PROJECT" up -d
)

compose_in_place() { (cd deploy/docker && $COMPOSE --env-file "$ENV_FILE" -p "$PROJECT" "$@"); }

started=$SECONDS
ready=""
while [ $((SECONDS - started)) -lt $DEADLINE_SECONDS ]; do
	if curl -fsS -o /dev/null "http://127.0.0.1:$OPS_PORT/readyz" 2>/dev/null; then
		ready="yes"
		break
	fi
	sleep 2
done
if [ -z "$ready" ]; then
	echo "FAILED: /readyz did not turn green within ${DEADLINE_SECONDS}s"
	compose_in_place ps
	compose_in_place logs --tail 50
	exit 1
fi
echo "ready after $((SECONDS - started))s"

echo "--- the first start: the printed setup code makes the workspace and its owner ---"
# One field of a JSON answer.
answer_field() { python3 -c "import json,sys; print(json.load(sys.stdin).get('$1',''))"; }
# The code the server printed on its console (UC-INS-01), read where an operator reads it: the
# container's output, anchored on the banner's own words.
setup_code() {
	local logs
	logs="$("$@" logs app 2>&1)"
	grep -o 'setup code [0-9A-Z]\{4\}-[0-9A-Z]\{4\}-[0-9A-Z]\{4\}' <<< "$logs" | tail -1 | cut -d' ' -f3
}
in_ten_minutes() {
	python3 -c "import datetime; print((datetime.datetime.now(datetime.timezone.utc)+datetime.timedelta(minutes=10)).strftime('%Y-%m-%dT%H:%M:%SZ'))"
}
# A session for the owner, by password, on the single-workspace installation.
sign_in() {
	curl -sS -X POST "$1/api/v1/auth/sessions" -H 'Content-Type: application/json' \
		-d "{\"email\":\"$2\",\"password\":\"$3\"}" | answer_field access_token
}
# A token minted through the API on a session - behind a step-up with the session's password, which
# `admin:tenants` demands and the other scopes accept. Prints "<id> <token>".
mint_on() {
	local base="$1" access="$2" password="$3" name="$4" scopes="$5" proof minted
	proof="$(curl -sS -X POST "$base/api/v1/auth/step-up" -H "Authorization: Bearer $access" \
		-H 'Content-Type: application/json' -d "{\"password\":\"$password\"}" | answer_field step_up_token)"
	minted="$(curl -sS -X POST "$base/api/v1/auth/tokens" -H "Authorization: Bearer $access" \
		-H "X-Hubtask-Step-Up: $proof" -H 'Content-Type: application/json' \
		-d "{\"name\":\"$name\",\"scopes\":$scopes,\"expires_at\":\"$(in_ten_minutes)\"}")"
	printf '%s %s\n' "$(answer_field id <<< "$minted")" "$(answer_field token <<< "$minted")"
}

CODE="$(setup_code compose_in_place)"
[ -n "$CODE" ] || { echo "FAILED: the first start printed no setup code"; compose_in_place logs app --tail 50; exit 1; }
set_up="$(curl -sS -X POST "http://127.0.0.1:$HTTP_PORT/api/v1/auth/installation:set-up" \
	-H 'Content-Type: application/json' \
	-d "{\"code\":\"$CODE\",\"display_name\":\"End to end\",\"owner_email\":\"$OWNER_EMAIL\",\"password\":\"$SETUP_PASSWORD\"}")"
SETUP_ACCESS="$(answer_field access_token <<< "$set_up")"
[ -n "$SETUP_ACCESS" ] || { echo "FAILED: the setup answered $set_up"; exit 1; }
TENANT_ID="$(compose_in_place exec -T db psql -U hubtask -d hubtask -tA -c "SELECT id FROM tenant" | tr -d '[:space:]')"
ACCOUNT_ID="$(compose_in_place exec -T db psql -U hubtask -d hubtask -tA \
	-c "SELECT id FROM account WHERE lower(email) = '$OWNER_EMAIL'" | tr -d '[:space:]')"

# The bootstrap, and deliberately the smallest one that can do its one job: mint a token. Ten
# minutes and two scopes, so that a run which dies before revoking it leaves behind a credential
# that could not have done anything anyway.
read -r TOKEN_ROW_ID BOOTSTRAP_TOKEN < <(mint_on "http://127.0.0.1:$HTTP_PORT" "$SETUP_ACCESS" \
	"$SETUP_PASSWORD" 'the end-to-end bootstrap' '["accounts:read","accounts:write"]')
[ -n "$BOOTSTRAP_TOKEN" ] || { echo "FAILED: the owner could not mint the bootstrap token"; exit 1; }

echo "--- building hubctl ---"
go build -trimpath -o "$WORK_DIR/hubctl" ./cmd/hubctl
hubctl() { "$WORK_DIR/hubctl" "$@"; }

export HUBTASK_PROFILE="$WORK_DIR/profile.json"
INSTALLATION="http://127.0.0.1:$HTTP_PORT"

echo "--- signing in with the bootstrap, and minting the session's own token through the API ---"
# Through the pipe, which is the documented path: an argument would be visible in `ps`. The
# credential then lives in the profile, so nothing below carries it - which is the point of the
# profile and worth exercising rather than short-circuiting with HUBTASK_TOKEN.
printf '%s\n' "$BOOTSTRAP_TOKEN" | hubctl auth login --url "$INSTALLATION"
status="$(hubctl --json auth status)"
expect_contains "auth status" "$status" '"token_source": "profile"'
expect_contains "auth status" "$status" '"signed_in": true'

# The first thing the session does with the API is ask it for a credential. Everything after this
# line runs on a token this installation minted, hashed and can revoke - which is what makes the
# rest of the session a test of the product rather than of a row somebody wrote by hand.
#
# The scopes are every one this build declares. A name the catalogue does not carry is refused as
# a field error, so the list is checked by being used rather than by being maintained.
SESSION_SCOPES='accounts:read,accounts:write,audit:export,audit:read,backup:manage,backup:read'
SESSION_SCOPES="$SESSION_SCOPES,comments:write,containers:read,containers:write,items:read,items:write"
SESSION_SCOPES="$SESSION_SCOPES,jobs:cancel,jobs:read,media:read,media:write,members:read,members:write"
SESSION_SCOPES="$SESSION_SCOPES,privacy:manage,privacy:read,recurrence:write,reminders:write"
SESSION_SCOPES="$SESSION_SCOPES,retention:manage,retention:read,templates:read,templates:write,trash:read"
# The automation surface, which the mail demo below needs: minting the jumble's intake address is
# the same power as pointing an inbound webhook at the workspace, and it asks for the same scope.
# One scope rather than a pair: automation has no read of its own, because reading a rule is
# reading what it may do (core/domain/event/ReadScope.go).
SESSION_SCOPES="$SESSION_SCOPES,automation:manage"
# The AI surface. Configuring a provider is its own scope because it is its own power -
# where a workspace's content may be sent - while asking for a suggestion and deciding one are
# reads and writes of the entry they are about, and need nothing beyond items:read/write.
SESSION_SCOPES="$SESSION_SCOPES,ai:manage"
# The health report's own scope. Not `admin:...` on purpose: every admin scope is withheld
# from a session, and the reader this answer exists for is a signed-in workspace administrator.
SESSION_SCOPES="$SESSION_SCOPES,ops:read"
minted="$(hubctl --json token create --name 'the end-to-end session' --days 1 --scope "$SESSION_SCOPES")"
TOKEN="$(printf '%s\n' "$minted" | sed -n 's/.*"token": *"\([^"]*\)".*/\1/p')"
[ -n "$TOKEN" ] || { echo "FAILED: the mint answered no credential"; echo "$minted"; exit 1; }

printf '%s\n' "$TOKEN" | hubctl auth login --url "$INSTALLATION"
# Everything the credentials still owe - the listing, the revocation, the service account - is
# checked at the end of the session rather than here. The rate limiter's burst is what a client
# firing a whole first hour in two seconds runs into, and the calls that have to be *here* are
# only the ones without which nothing else can run.

echo "--- how the installation says it is, to somebody who is not the operator ---"
# `/api/v1/meta/health` answers in a running container, not only in a unit test.
#
# This session's credential is a workspace administrator's, not the installation's, so what comes
# back is the reduced answer: the status, the version and what is degraded. The dependency names,
# the backlogs and the configuration warnings are the operator's and must not be here - the
# assertion below is what keeps that from quietly changing.
health="$(curl -s -H "Authorization: Bearer $TOKEN" "$INSTALLATION/api/v1/meta/health")"
expect_contains "the report under /api/v1" "$health" '"status"'
expect_contains "the report's version" "$health" '"version"'
expect_missing "the installation's internals" "$health" '"dependencies"'
expect_missing "the installation's backlogs" "$health" '"backlogs"'
expect_missing "the installation's warnings" "$health" '"warnings"'

echo "--- a hub, and a collection inside it ---"
HUB_ID="$(hubctl container create --type HUB --name 'The end-to-end hub' | first_id)"
[ -n "$HUB_ID" ] || { echo "FAILED: creating the hub produced no identifier"; exit 1; }
COLLECTION_ID="$(hubctl container create --type COLLECTION --parent "$HUB_ID" --name 'Errands' | first_id)"
[ -n "$COLLECTION_ID" ] || { echo "FAILED: creating the collection produced no identifier"; exit 1; }

# A listing is one level, here as everywhere: without --parent it is the top of the tree, which
# is the hubs. The collection is one level down.
top_level="$(hubctl container ls)"
expect_contains "container ls" "$top_level" "$HUB_ID"
expect_missing "container ls" "$top_level" "Errands"
expect_contains "container ls --parent" "$(hubctl container ls --parent "$HUB_ID")" "Errands"

echo "--- three levels of work: a task, a work package, an activity ---"
# The levels are what the capability profiles allow: a task takes work packages and activities, a
# work package takes activities, an activity takes nothing (db/migrations/0002 and 0185).
TASK_ID="$(hubctl item create --collection "$COLLECTION_ID" --type TASK --title 'Buy milk' | first_id)"
[ -n "$TASK_ID" ] || { echo "FAILED: creating the task produced no identifier"; exit 1; }
PACKAGE_ID="$(hubctl item create --parent "$TASK_ID" --type WORK_PACKAGE --title 'Go to the shop' | first_id)"
[ -n "$PACKAGE_ID" ] || { echo "FAILED: creating the work package produced no identifier"; exit 1; }
STEP_ID="$(hubctl item create --parent "$PACKAGE_ID" --type ACTIVITY --title 'Find the aisle' | first_id)"
[ -n "$STEP_ID" ] || { echo "FAILED: creating the activity produced no identifier"; exit 1; }
DIRECT_ID="$(hubctl item create --parent "$TASK_ID" --type ACTIVITY --title 'Check the receipt' | first_id)"
[ -n "$DIRECT_ID" ] || { echo "FAILED: creating an activity directly under the task produced no identifier"; exit 1; }

items="$(hubctl item ls --collection "$COLLECTION_ID")"
expect_contains "item ls" "$items" "Buy milk"
expect_missing "item ls" "$items" "Go to the shop"
expect_contains "item ls --parent" \
	"$(hubctl item ls --collection "$COLLECTION_ID" --parent "$TASK_ID")" "Go to the shop"
expect_contains "item ls --parent, the task's own activity" \
	"$(hubctl item ls --collection "$COLLECTION_ID" --parent "$TASK_ID")" "Check the receipt"

echo "--- completing ---"
# The contract declares cascade_children and this installation does not serve it yet. That
# split is the right one and worth checking from the outside: the client offers what the contract
# offers, and what an installation can actually do is the installation's to say - in a sentence
# from the catalogue rather than in a document.
set +e
cascade="$(hubctl item complete "$TASK_ID" --cascade 2>&1 >/dev/null)"
cascade_code=$?
set -e
if [ "$cascade_code" -ne 1 ]; then
	fail "the refused cascade exited $cascade_code, want 1"
fi
expect_contains "the cascade refusal" "$cascade" "cannot complete a whole subtree"
expect_missing "the cascade refusal" "$cascade" '{'

# So the levels are completed one at a time, from the bottom. The collection's policy is MANUAL by
# default, so nothing rolls up and each level is completed because somebody completed it.
hubctl item complete "$STEP_ID" >/dev/null
hubctl item complete "$PACKAGE_ID" >/dev/null
hubctl item complete "$TASK_ID" >/dev/null
completed="$(hubctl --json item ls --collection "$COLLECTION_ID" --parent "$PACKAGE_ID")"
expect_contains "the activity is done" "$completed" '"is_completed": true'
expect_contains "the task is done" \
	"$(hubctl --json item ls --collection "$COLLECTION_ID")" '"is_completed": true'

echo "--- an assignee ---"
# The seeded account holds the tenant's OWNER membership, so it can see everything and the
# assignment sticks. Unassigned again right away: the watch below wants its first assignment to
# be a real transition, because an idempotent assign announces nothing.
assigned="$(hubctl item assign "$TASK_ID" --account "$ACCOUNT_ID")"
expect_contains "item assign" "$assigned" "$ACCOUNT_ID"
hubctl item unassign "$TASK_ID" >/dev/null

echo "--- a collection narrowed to List keeps what it hides, and gives it back ---"
# UC-WRK-24 check 3 from the outside: narrowing deletes nothing, the read marks what is hidden, a
# write of it is refused with the same answer every door gives, and widening makes it writable.
# A collection of its own, so that nothing below depends on what this one shows.
LIST_ID="$(hubctl container create --type COLLECTION --parent "$HUB_ID" --name 'The shopping list' | first_id)"
[ -n "$LIST_ID" ] || { echo "FAILED: creating the list produced no identifier"; exit 1; }
KEPT_ID="$(hubctl item create --collection "$LIST_ID" --type TASK --title 'Oat milk' | first_id)"
hubctl item assign "$KEPT_ID" --account "$ACCOUNT_ID" >/dev/null
hubctl container structure "$LIST_ID" --preset LIST >/dev/null
narrowed="$(hubctl --json item ls --collection "$LIST_ID")"
expect_contains "the narrowed read keeps the assignee" "$narrowed" "$ACCOUNT_ID"
expect_contains "the narrowed read marks it hidden" "$narrowed" '"ASSIGNMENT"'
set +e
refused="$(hubctl item unassign "$KEPT_ID" 2>&1 >/dev/null)"
refused_code=$?
set -e
if [ "$refused_code" -eq 0 ]; then
	fail "taking a hidden assignee away was not refused"
fi
expect_contains "the hidden assignee's refusal" "$refused" "does not show assignees"
hubctl container structure "$LIST_ID" --preset PROJECT >/dev/null
expect_missing "the widened read" "$(hubctl --json item ls --collection "$LIST_ID")" '"ASSIGNMENT"'
hubctl item unassign "$KEPT_ID" >/dev/null

echo "--- the stream, watched ---"
# A beat first, and it is not padding. The rate limiter's burst is a minute's budget that may be
# spent at once (HUBTASK_RATE_LIMIT_BURST, 60 by default; a token takes a third of its minute), and everything above spends it in about
# half a second - a script compressing a person's first hour into one. Every command so far can be
# refused and retried; the watch cannot, because it opens a stream that starts "from now", so a
# refusal there loses the events the loop below is waiting for rather than delaying them. Two
# seconds refills the bucket at either level (10/s per credential, 50/s per tenant).
sleep 2

# The binary itself rather than the shell function, so that the SIGINT below reaches hubctl and
# not a subshell wrapped around it - the clean exit on Ctrl-C is exactly what is under test.
WATCH_LOG="$WORK_DIR/watch.log"
"$WORK_DIR/hubctl" watch > "$WATCH_LOG" 2> "$WORK_DIR/watch.err" &
WATCH_PID=$!
# The stream starts "from now", so an event fired before the connection stands would be lost and
# the check would hang. Rather than trusting a sleep to cover the connection time, keep causing
# real transitions until one is seen through the stream.
event_seen=""
for i in $(seq 1 15); do
	if [ $((i % 2)) -eq 1 ]; then
		hubctl item assign "$TASK_ID" --account "$ACCOUNT_ID" >/dev/null
	else
		hubctl item unassign "$TASK_ID" >/dev/null
	fi
	sleep 2
	if grep -q "$TASK_ID" "$WATCH_LOG"; then
		event_seen="yes"
		break
	fi
done
if [ -z "$event_seen" ]; then
	fail "hubctl watch saw no event caused by a second hubctl invocation"
	cat "$WORK_DIR/watch.err"
fi
kill -INT "$WATCH_PID"
set +e
wait "$WATCH_PID"
watch_code=$?
set -e
if [ "$watch_code" -ne 0 ]; then
	fail "hubctl watch exited $watch_code on SIGINT, want a clean 0"
	cat "$WORK_DIR/watch.err"
fi

echo "--- a date, a reminder, a series ---"
# The scheduling verbs, on an entry of their own so that the trash section
# below still has one clean task to work with.
DATED_ID="$(hubctl item create --collection "$COLLECTION_ID" --type TASK --title 'Water the plants' \
	--due "$(date -u -d '1 day ago' +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u -v-1d +%Y-%m-%dT%H:%M:%SZ)" | first_id)"
[ -n "$DATED_ID" ] || { echo "FAILED: creating the dated entry produced no identifier"; exit 1; }

# A day rather than a moment is the other spelling, and it comes back as an all-day date.
all_day="$(hubctl --json due set "$DATED_ID" --at 2026-12-24 --zone Europe/Berlin)"
expect_contains "due set --at <day>" "$all_day" '"due_date_only": true'
expect_contains "due set --at <day>" "$all_day" '"due_time_zone": "Europe/Berlin"'

reminder="$(hubctl remind add "$DATED_ID" --at -PT30M)"
expect_contains "remind add" "$reminder" "REL:-PT30M"
expect_contains "remind add" "$reminder" "PENDING"
expect_contains "remind ls" "$(hubctl remind ls "$DATED_ID")" "REL:-PT30M"
REMINDER_ID="$(hubctl remind ls "$DATED_ID" | first_id)"
hubctl remind rm "$DATED_ID" "$REMINDER_ID"
expect_missing "remind ls after the removal" "$(hubctl remind ls "$DATED_ID")" "$REMINDER_ID"

echo "--- the scheduler, seen from a client ---"
# What no unit test can show: an entry arriving at a client that nobody typed. hubctl asks for a
# series and then does nothing at all; the scheduler materialises the occurrences the horizon
# reaches, the outbox announces them, the stream carries them, and the watch below prints one.
#
# The watch is connected before the rule is written, because the stream starts "from now" and an
# occurrence materialised before the connection stands would be a proof nobody could see.
OCCURRENCE_LOG="$WORK_DIR/occurrence.log"
"$WORK_DIR/hubctl" watch > "$OCCURRENCE_LOG" 2> "$WORK_DIR/occurrence.err" &
OCCURRENCE_PID=$!
sleep 3

# Back on the day it was due, so that a daily rule owes occurrences the horizon already reaches.
hubctl due set "$DATED_ID" \
	--at "$(date -u -d '1 day ago' +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u -v-1d +%Y-%m-%dT%H:%M:%SZ)" >/dev/null
series="$(hubctl recur set "$DATED_ID" --rule 'FREQ=DAILY' --zone UTC --horizon 2)"
expect_contains "recur set" "$series" "FREQ=DAILY"
expect_contains "recur show" "$(hubctl recur show "$DATED_ID")" "ON_SCHEDULE"

occurrence_seen=""
for _ in $(seq 1 20); do
	sleep 2
	# An entry the session did not create: every identifier it made is known, so a row naming
	# another one is the scheduler's work rather than an echo of a command.
	# The row is `date time entity op id container`: the timestamp is two fields, not one.
	while read -r _ _ entity op entity_id _; do
		[ "$entity" = "item" ] && [ "$op" = "UPSERT" ] || continue
		case "$entity_id" in
			"$TASK_ID" | "$PACKAGE_ID" | "$STEP_ID" | "$DIRECT_ID" | "$DATED_ID" | ID | "") continue ;;
		esac
		occurrence_seen="$entity_id"
		break
	done < "$OCCURRENCE_LOG"
	[ -n "$occurrence_seen" ] && break
done
kill -INT "$OCCURRENCE_PID" 2>/dev/null || true
wait "$OCCURRENCE_PID" 2>/dev/null || true

if [ -z "$occurrence_seen" ]; then
	fail "no materialised occurrence reached hubctl watch"
	cat "$OCCURRENCE_LOG" "$WORK_DIR/occurrence.err"
else
	# And it is a real entry, with the series' own title, that a person can see in the collection.
	expect_contains "the occurrence is in the collection" \
		"$(hubctl item ls --collection "$COLLECTION_ID")" "$occurrence_seen"
fi

# Skipping moves the series on without touching what it already produced.
skipped="$(hubctl recur skip "$DATED_ID")"
expect_contains "recur skip" "$skipped" "FREQ=DAILY"
hubctl recur rm "$DATED_ID"
set +e
gone="$(hubctl recur show "$DATED_ID" 2>&1 >/dev/null)"
gone_code=$?
set -e
if [ "$gone_code" -ne 1 ]; then
	fail "reading a removed series exited $gone_code, want 1"
fi
expect_missing "the removed series" "$gone" '{'

echo "--- a template, stamped out ---"
cat > "$WORK_DIR/tree.json" <<'TREE'
[{"type":"TASK","title":"Move house","children":[
  {"type":"WORK_PACKAGE","title":"Book the van"},
  {"type":"WORK_PACKAGE","title":"Pack the kitchen","due_offset":"P3D","due_date_only":true}]}]
TREE
TEMPLATE_ID="$(hubctl template create --name 'Move house' --scope COLLECTION \
	--container "$COLLECTION_ID" --root-type TASK --nodes "$WORK_DIR/tree.json" | first_id)"
[ -n "$TEMPLATE_ID" ] || { echo "FAILED: defining the template produced no identifier"; exit 1; }
expect_contains "template ls" "$(hubctl template ls --container "$COLLECTION_ID")" "Move house"

instance="$(hubctl template instantiate "$TEMPLATE_ID" --collection "$COLLECTION_ID" \
	--anchor 2026-12-01 --title 'Move to the new flat')"
ROOT_ID="$(printf '%s\n' "$instance" | first_id)"
[ -n "$ROOT_ID" ] || { echo "FAILED: the instantiation produced no root"; exit 1; }
expect_contains "template instantiate" "$instance" "3"
expect_contains "the instantiated tree" \
	"$(hubctl item ls --collection "$COLLECTION_ID")" "Move to the new flat"
# The relative date resolved against the anchor: three days on from the first of December, on the
# node that carries the offset - which is a child, so the check looks under the root.
stamped="$(hubctl --json item ls --collection "$COLLECTION_ID" --parent "$ROOT_ID")"
expect_contains "the instantiated children" "$stamped" "Pack the kitchen"
expect_contains "the resolved due date" "$stamped" '2026-12-04'

echo "--- the offline synchronisation, as a device ---"
# hubctl is the reference client: it synchronises as one device, minted on the first
# `sync` and kept in the profile, and stamps its readings from a hybrid clock of its own. The
# identifiers a client assigns are UUIDv7 (offline-sync.md §9), spelled here from the clock and
# /dev/urandom - a version nibble of 7 and a variant of 8..b are all the server checks.
uuid7() {
	local ms hex rand
	ms=$(( $(date +%s) * 1000 + RANDOM % 1000 ))
	hex="$(printf '%012x' "$ms")"
	rand="$(od -An -N10 -tx1 /dev/urandom | tr -d ' \n')"
	printf '%s-%s-7%s-%x%s-%s\n' "${hex:0:8}" "${hex:8:4}" "${rand:0:3}" $(( 8 + RANDOM % 4 )) "${rand:3:3}" "${rand:6:12}"
}
# The initial synchronisation: from nothing, everything the account may read, the cursor last.
initial="$(hubctl sync pull --all)"
expect_contains "sync pull walks the collection" "$initial" "$COLLECTION_ID"
expect_contains "sync pull walks the template" "$initial" "$TEMPLATE_ID"
SYNC_CURSOR="$(printf '%s\n' "$initial" | tail -n 1 | sed -n 's/.*"cursor":"\([^"]*\)".*/\1/p')"
[ -n "$SYNC_CURSOR" ] || { echo "FAILED: the pull ended without a cursor"; exit 1; }
if ! grep -q '"has_more":false' <<< "$(printf '%s\n' "$initial" | tail -n 1)"; then
	fail "sync pull --all stopped with more to come"
fi
# The same walk as one stream (offline-sync.md §3.1): the same records, the cursor last, kept in the
# profile for the delta.
hubctl sync snapshot --out "$WORK_DIR/snapshot.ndjson" --apply 2>/dev/null
snapshot_records="$(grep -c '"entity"' "$WORK_DIR/snapshot.ndjson")"
paged_records="$(printf '%s\n' "$initial" | grep -c '"entity"')"
[ "$snapshot_records" = "$paged_records" ] || { echo "FAILED: the snapshot streamed $snapshot_records records, the pages $paged_records"; exit 1; }
expect_contains "the snapshot ends on its cursor" "$(tail -n 1 "$WORK_DIR/snapshot.ndjson")" '"cursor"'
expect_contains "the delta continues from the snapshot's cursor" "$(hubctl sync pull --continue)" '"cursor"'

# A queue of three kinds, written the way a client writes it: a creation, a patch of the entry
# just created, and a comment on it - each with its own op_id, none with a reading, so that the
# readings are hubctl's own, three hours out.
SYNC_ITEM="$(uuid7)"; OP_CREATE="$(uuid7)"; OP_PATCH="$(uuid7)"; OP_COMMENT="$(uuid7)"
cat > "$WORK_DIR/mutations.jsonl" <<MUTATIONS
{"op_id":"$OP_CREATE","kind":"ITEM_CREATE","item_id":"$SYNC_ITEM","payload":{"type":"TASK","collection_id":"$COLLECTION_ID","title":"Written on the train"}}
{"op_id":"$OP_PATCH","kind":"ITEM_PATCH","item_id":"$SYNC_ITEM","fields":{"title":{"value":"Written on the train, edited"}}}
{"op_id":"$OP_COMMENT","kind":"COMMENT_ADD","item_id":"$SYNC_ITEM","payload":{"body":"Typed in the tunnel"}}
MUTATIONS
pushed="$(hubctl sync push --file "$WORK_DIR/mutations.jsonl" --clock-offset 3h)"
expect_contains "the creation was applied" "$pushed" "\"op_id\":\"$OP_CREATE\",\"result\":\"APPLIED\""
expect_contains "the patch was applied" "$pushed" "\"op_id\":\"$OP_PATCH\",\"result\":\"APPLIED\""
expect_contains "the comment was added" "$pushed" "\"op_id\":\"$OP_COMMENT\",\"result\":\"APPLIED\""
if [ "$(printf '%s\n' "$pushed" | wc -l | tr -d ' ')" -ne 3 ]; then
	fail "sync push printed $(printf '%s\n' "$pushed" | wc -l | tr -d ' ') lines for three mutations"
fi
# The same file again answers the same results: the operation log, not a second application.
again="$(hubctl sync push --file "$WORK_DIR/mutations.jsonl" --clock-offset 3h)"
if [ "$again" != "$pushed" ]; then
	fail "a second push of the same file answered differently:"
	printf '%s\n' "$again"
fi
expect_contains "the entry pushed exists once, edited" \
	"$(hubctl item ls --collection "$COLLECTION_ID")" "Written on the train, edited"
# The clock offset is visible in the change the push recorded: the delta since the cursor carries
# the device's reading, three hours ahead of the server - bounded by the server to its own time,
# which is §4.1's rule, and named under the device that made it either way.
delta="$(hubctl sync pull --cursor "$SYNC_CURSOR" --all)"
expect_contains "the delta carries the pushed entry" "$delta" "$SYNC_ITEM"
device_line="$(printf '%s\n' "$delta" | grep -F "$SYNC_ITEM" | head -n 1)"
expect_contains "the change names hubctl's device" "$device_line" '"device_id"'
# The device is listed, and forgotten.
DEVICE_ID="$(hubctl sync devices ls | first_id)"
[ -n "$DEVICE_ID" ] || { echo "FAILED: sync devices ls lists no device"; exit 1; }
expect_contains "the device says what it is" "$(hubctl sync devices ls)" "hubctl"
# Forgotten is blocked, not erased: the row stays, marked, so that a push from the device is
# refused as sync.device_revoked until the client mints a new one (offline-sync.md §6), and the
# retention sweep takes the row after its period.
hubctl sync devices forget "$DEVICE_ID" 2>/dev/null
expect_contains "the device is blocked" "$(hubctl sync devices ls | grep -F "$DEVICE_ID")" "true"

echo "--- the client requirements of offline-sync.md §9, checked ---"
# The conformance runner: the server driven through the protocol as two devices, each of
# §9's eight requirements answered by its number. What it cannot test from outside it says so
# about - the sixth is a client's alone - and a broken server fails exactly the check it breaks,
# which cmd/hubctl/Conformance_test.go proves against a stub with one switch per requirement,
# because a running instance has no switch to flip.
conformance="$(hubctl sync-conformance --report "$WORK_DIR/conformance.md")"
expect_contains "the conformance report" "$conformance" "| Checks | 8, 0 failed"
expect_contains "requirement 3" "$conformance" "| 3 | After ACCESS_REVOKED or sync.gone, local data is deleted | **pass** |"
expect_contains "requirement 6 is a client's alone" "$conformance" "| 6 | Local storage is encrypted and discarded on sign-out | **not-tested** |"
expect_missing "no check failed" "$conformance" "**fail**"
if [ ! -s "$WORK_DIR/conformance.md" ]; then
	fail "sync-conformance wrote no report"
fi

echo "--- a saved view, and the file it becomes ---"
cat > "$WORK_DIR/query.json" <<QUERY
{"scope_container_id":"$COLLECTION_ID",
 "filter":{"op":"NOT","nodes":[{"field":"due_at","op":"IS_NULL"}]}}
QUERY
# Captured whole, standard error included: a command that fails inside a substitution under
# `set -e` would otherwise take the session down with nothing to read.
set +e
saved="$(hubctl view create --name 'Everything dated' --scope COLLECTION \
	--container "$COLLECTION_ID" --layout LIST_EXPANDED --query "$WORK_DIR/query.json" 2>&1)"
saved_code=$?
set -e
if [ "$saved_code" -ne 0 ]; then
	echo "FAILED: saving the view exited $saved_code: $saved"
	exit 1
fi
VIEW_ID="$(printf '%s\n' "$saved" | first_id)"
[ -n "$VIEW_ID" ] || { echo "FAILED: saving the view produced no identifier: $saved"; exit 1; }
expect_contains "view ls" "$(hubctl view ls --container "$COLLECTION_ID")" "Everything dated"

hubctl view export "$VIEW_ID" --format CSV --out "$WORK_DIR/export.csv"
expect_contains "the CSV export" "$(head -1 "$WORK_DIR/export.csv")" "id,type,title"
hubctl view export "$VIEW_ID" --format ICS --out "$WORK_DIR/export.ics"
expect_contains "the ICS export" "$(cat "$WORK_DIR/export.ics")" "BEGIN:VCALENDAR"

echo "--- a calendar somebody can subscribe to ---"
minted="$(hubctl calendar mint --view "$VIEW_ID")"
FEED_ID="$(printf '%s\n' "$minted" | first_id)"
FEED_URL="$(printf '%s\n' "$minted" | tail -1)"
[ -n "$FEED_ID" ] || { echo "FAILED: minting the feed produced no identifier"; exit 1; }
expect_contains "the feed URL" "$FEED_URL" ".ics"
# The list knows the feed exists and cannot show its token, because the server keeps none.
feeds="$(hubctl calendar ls)"
expect_contains "calendar ls" "$feeds" "$FEED_ID"
expect_missing "calendar ls" "$feeds" "hbt_cal_"

# Fetched the way a calendar client fetches it: the URL, and no credential beside it.
calendar="$(hubctl calendar fetch --url "$FEED_URL")"
expect_contains "the feed" "$calendar" "BEGIN:VCALENDAR"
# What a calendar carries is the dated entries and only those, which is why the tree's root - it
# has no date of its own - is not in it and its dated child is. The child's date is the template's
# P3D resolved against the anchor and rendered as a day rather than as a moment, which is the
# whole chain from the template's offset through the date-only flag to the feed's renderer in one
# line.
expect_contains "the feed" "$calendar" "SUMMARY:Pack the kitchen"
expect_contains "the feed" "$calendar" "DTSTART;VALUE=DATE:20261204"
expect_missing "the feed" "$calendar" "Move to the new flat"
# And the occurrences the scheduler made, as moments rather than days.
expect_contains "the feed" "$calendar" "SUMMARY:Water the plants"

hubctl calendar revoke "$FEED_ID"
set +e
revoked="$(hubctl calendar fetch --url "$FEED_URL" 2>&1 >/dev/null)"
revoked_code=$?
set -e
if [ "$revoked_code" -ne 1 ]; then
	fail "fetching a revoked feed exited $revoked_code, want 1"
fi
expect_missing "the revoked feed" "$revoked" "BEGIN:VCALENDAR"

echo "--- the conversation ---"
COMMENT_ID="$(hubctl comment add "$TASK_ID" --body 'Skimmed or whole?' | first_id)"
[ -n "$COMMENT_ID" ] || { echo "FAILED: adding the comment produced no identifier"; exit 1; }
hubctl comment add "$TASK_ID" --body 'Whole.' --reply-to "$COMMENT_ID" >/dev/null
conversation="$(hubctl comment ls "$TASK_ID")"
expect_contains "comment ls" "$conversation" "Skimmed or whole?"
expect_contains "comment ls" "$conversation" "Whole."
# The reply carries its parent in the reply-to column, so a thread is readable from the listing.
expect_contains "the reply names its parent" \
	"$(printf '%s\n' "$conversation" | grep 'Whole.')" "$COMMENT_ID"

echo "--- a file, uploaded and attached ---"
printf 'the shopping list' > "$WORK_DIR/list.txt"
uploaded="$(hubctl media upload "$WORK_DIR/list.txt")"
expect_contains "media upload" "$uploaded" "READY"
expect_contains "media upload" "$uploaded" "list.txt"
MEDIA_ID="$(printf '%s\n' "$uploaded" | first_id)"
[ -n "$MEDIA_ID" ] || { echo "FAILED: the upload produced no identifier"; exit 1; }
attached="$(hubctl media attach "$TASK_ID" --media "$MEDIA_ID")"
expect_contains "media attach" "$attached" "$MEDIA_ID"

echo "--- a CSV, imported under the hub ---"
printf 'title,due,labels,bucket\nImported one,2026-09-20,rot;blau,Doing\nImported two,2026-09-21 10:00,rot,Done\nBroken,nope,,\n' > "$WORK_DIR/tasks.csv"
imported="$(hubctl import csv "$WORK_DIR/tasks.csv" --hub "$HUB_ID" --wait 2m)"
expect_contains "import csv" "$imported" "SUCCEEDED"
# The import's own table: two rows landed beside the collection, its buckets and its labels; one
# row was refused by its date and the rest of the file landed anyway.
expect_contains "import csv" "$imported" "CSV"
imported_again="$(hubctl import csv "$WORK_DIR/tasks.csv" --hub "$HUB_ID" --wait 2m)"
expect_contains "import csv, again" "$imported_again" "SUCCEEDED"
IMPORTED_JSON="$(hubctl --json import csv "$WORK_DIR/tasks.csv" --hub "$HUB_ID" --wait 2m)"
case "$IMPORTED_JSON" in
	*'"new": 0'*) ;;
	*) echo "FAILED: the same file a third time created something: $IMPORTED_JSON"; exit 1 ;;
esac
# The collection is named after the file, and a *different* file under the same name
# is a refusal in the import's own words rather than a retried database error: the run fails with
# its code, and the job that carried it is over.
expect_contains "import csv names the collection after the file" "$(hubctl container ls --parent "$HUB_ID")" "tasks"
printf 'title\nA different file under the same name\n' > "$WORK_DIR/tasks.csv"
collided="$(hubctl import csv "$WORK_DIR/tasks.csv" --hub "$HUB_ID" --wait 2m)"
expect_contains "import csv, a different file under a taken name" "$collided" "FAILED"
expect_contains "import csv, a different file under a taken name" "$collided" "imports.collection_exists"

echo "--- a Trello board, imported under the hub ---"
cat > "$WORK_DIR/board.json" <<'BOARD'
{"id":"e2e0000000000000000000b1","name":"Imported board","desc":"","lists":[{"id":"l1","name":"To do","pos":1},{"id":"l2","name":"Done","pos":2}],
 "labels":[{"id":"lb1","name":"Urgent","color":"red"}],"members":[{"id":"m1","fullName":"Alex Example"}],
 "cards":[{"id":"c1","name":"Imported card","desc":"From Trello.","idList":"l1","pos":1,"due":"2026-09-20T09:00:00.000Z","dueComplete":false,"idLabels":["lb1"],"idMembers":["m1"],"attachments":[]},
          {"id":"c2","name":"Imported done card","desc":"","idList":"l2","pos":1,"due":"2026-09-01T09:00:00.000Z","dueComplete":true,"idLabels":[],"idMembers":[],"attachments":[]}],
 "checklists":[{"id":"k1","name":"Steps","idCard":"c1","pos":1,"checkItems":[{"id":"i1","name":"First","state":"complete","pos":1},{"id":"i2","name":"Second","state":"incomplete","pos":2}]}],
 "actions":[{"type":"commentCard","date":"2026-09-02T10:00:00.000Z","memberCreator":{"fullName":"Alex Example","username":"alex"},"data":{"text":"Nearly there.","card":{"id":"c1"}}}]}
BOARD
board_imported="$(hubctl --json import trello "$WORK_DIR/board.json" --hub "$HUB_ID" --wait 2m)"
expect_contains "import trello" "$board_imported" "SUCCEEDED"
expect_contains "import trello" "$board_imported" "TRELLO"
# The member's assignment has no place here and is counted rather than lost silently.
expect_contains "import trello counts the unmapped members" "$board_imported" '"unmapped_members": 1'

echo "--- a Google Tasks Takeout and a Microsoft To Do dump, imported ---"
cat > "$WORK_DIR/Tasks.json" <<'TAKEOUT'
{"kind":"tasks#taskLists","items":[{"kind":"tasks#taskList","id":"e2elist1","title":"Imported list","items":[
 {"kind":"tasks#task","id":"e2etask1","title":"Imported Google task","status":"needsAction","due":"2026-09-25T00:00:00.000Z","position":"0"},
 {"kind":"tasks#task","id":"e2etask2","title":"Its child","status":"completed","completed":"2026-09-02T10:00:00.000Z","parent":"e2etask1","position":"0"}]}]}
TAKEOUT
takeout_imported="$(hubctl --json import google-tasks "$WORK_DIR/Tasks.json" --hub "$HUB_ID" --wait 2m)"
expect_contains "import google-tasks" "$takeout_imported" "SUCCEEDED"
expect_contains "import google-tasks" "$takeout_imported" "GOOGLE_TASKS"
cat > "$WORK_DIR/todo.json" <<'GRAPH'
{"value":[{"id":"e2egraph1","displayName":"Imported To Do","wellknownListName":"defaultList","tasks":{"value":[
 {"id":"e2egraphtask1","title":"Imported Graph task","status":"notStarted","importance":"high","isReminderOn":true,
  "body":{"content":"From Graph.","contentType":"text"},
  "dueDateTime":{"dateTime":"2026-09-26T00:00:00.0000000","timeZone":"Pacific Standard Time"},
  "reminderDateTime":{"dateTime":"2036-09-25T09:00:00.0000000","timeZone":"Pacific Standard Time"},
  "checklistItems":[{"id":"e2echk1","displayName":"A step","isChecked":false}],"linkedResources":[]}]}}]}
GRAPH
graph_imported="$(hubctl --json import microsoft-todo "$WORK_DIR/todo.json" --hub "$HUB_ID" --wait 2m)"
expect_contains "import microsoft-todo" "$graph_imported" "SUCCEEDED"
expect_contains "import microsoft-todo" "$graph_imported" "MICROSOFT_TODO"
# The reminder landed beside the task: one record of its kind in the report.
expect_contains "import microsoft-todo lands the reminder" "$graph_imported" '"reminders": 1'
# The file is what two Graph requests answer; the verb without a file says which.
expect_contains "import microsoft-todo explains itself" "$(hubctl import microsoft-todo)" "/me/todo/lists"

echo "--- a custom field, defined and written ---"
defined="$(hubctl field define --key urgency --kind SELECT --collection "$COLLECTION_ID" --options low,high)"
expect_contains "field define" "$defined" "urgency"
expect_contains "field ls" "$(hubctl field ls --collection "$COLLECTION_ID")" "urgency"
written="$(hubctl --json field set "$TASK_ID" urgency --value high)"
expect_contains "field set" "$written" '"urgency": "high"'

echo "--- found by a word ---"
found="$(hubctl search milk)"
expect_contains "search" "$found" "$TASK_ID"
expect_missing "search" "$(hubctl search aisle)" "$TASK_ID"

echo "--- to the trash, and back ---"
hubctl item rm "$TASK_ID" 2>/dev/null
after_delete="$(hubctl item ls --collection "$COLLECTION_ID")"
expect_missing "item ls after the deletion" "$after_delete" "$TASK_ID"

trash="$(hubctl trash ls)"
expect_contains "trash ls" "$trash" "$TASK_ID"
expect_contains "trash ls" "$trash" "ITEM"

hubctl trash restore "$TASK_ID" --kind ITEM >/dev/null
restored="$(hubctl item ls --collection "$COLLECTION_ID")"
expect_contains "item ls after the restore" "$restored" "$TASK_ID"
# The whole deletion comes back, not only its root.
expect_contains "the subtree came back too" \
	"$(hubctl item ls --collection "$COLLECTION_ID" --parent "$PACKAGE_ID")" "Find the aisle"

echo "--- a place to write copies to ---"
# No passphrase: the contract has one and this version refuses it, because an archive is written
# under a key derived from the installation's master key (security.md §8). A target created with one would
# answer 400, which is what makes this worth a line rather than a silence.
target="$(hubctl backup target add --name 'the local target' --kind LOCAL --config path=e2e)"
TARGET_ID="$(printf '%s\n' "$target" | first_id)"
[ -n "$TARGET_ID" ] || { echo "FAILED: creating the target produced no identifier: $target"; exit 1; }
expect_contains "backup target add" "$target" "AES256_GCM"
# A target nobody has tested says so, and one that has been says when and whether it worked.
expect_contains "backup target ls" "$(hubctl backup target ls)" "never"
# The probe answers what happened rather than the target's row: whether it worked, whether the
# *write* half worked, how long it took, how much room is left.
probe="$(hubctl backup target test "$TARGET_ID")"
expect_contains "backup target test" "$probe" "WRITABLE"
expect_contains "backup target test" "$probe" "yes"

echo "--- the restore drill: a backup, verified, and read back ---"
# What the source holds, straight from the database. The comparison below is against this number
# rather than against a screenful of output: `backup-restore.md` §10 asks for a drill whose result
# is checkable, and "it looked right" is not.
count_rows() {
	compose_in_place exec -T db psql -U hubtask -d hubtask -tAq \
		-c "SELECT count(*) FROM $1 WHERE tenant_id = '$TENANT_ID'" | tr -d '[:space:]'
}
SOURCE_ITEMS="$(count_rows work_item)"
[ "$SOURCE_ITEMS" -gt 0 ] || { echo "FAILED: the source workspace holds no entries to back up"; exit 1; }

run="$(hubctl backup run --target "$TARGET_ID" --follow --wait 5m)"
BACKUP_ID="$(printf '%s\n' "$run" | first_id)"
[ -n "$BACKUP_ID" ] || { echo "FAILED: the backup produced no identifier: $run"; exit 1; }
expect_contains "backup run --follow" "$run" "SUCCEEDED"

# The listing reads the target rather than the database - the reading that survives losing the
# installation - and it answers archives rather than runs, so the archive's path is what a restore
# names. It is also where "complete" and "encrypted" are visible, which is what makes the archive
# worth anything at all.
archives="$(hubctl backup ls --target "$TARGET_ID")"
ARCHIVE="$(printf '%s\n' "$archives" | awk 'NR==2 {print $1}')"
[ -n "$ARCHIVE" ] || { echo "FAILED: nothing is lying at the target: $archives"; exit 1; }
# The sixth column is COMPLETE: whether checksums.txt is there.
expect_contains "backup ls, complete" "$(printf '%s\n' "$archives" | awk 'NR==2 {print $6}')" "true"

verified="$(hubctl backup verify "$BACKUP_ID" --follow --wait 5m)"
expect_contains "backup verify" "$verified" "ok"

# Read before it is used, which is what §8.3 asks of a caller. Against the workspace it came from,
# every record in the archive collides with the live one - so `new` is nought and the collisions
# are the archive's own contents. That is the assertion the drill is for: what came back is what
# went in, counted on both sides rather than looked at.
inspected="$(hubctl --json restore inspect --target "$TARGET_ID" --archive "$ARCHIVE" \
	--tenant "$TENANT_ID" --wait 5m)"
expect_contains "restore inspect" "$inspected" '"status": "SUCCEEDED"'
read_number() { printf '%s\n' "$1" | grep -o "\"$2\": [0-9]*" | head -1 | awk '{print $2}'; }
NEW_RECORDS="$(read_number "$inspected" new)"
CONFLICTS="$(read_number "$inspected" conflicts)"
if [ "${NEW_RECORDS:-x}" != "0" ]; then
	fail "the archive holds $NEW_RECORDS record(s) the workspace does not - it is not a copy of it"
fi
if [ "${CONFLICTS:-0}" -lt "$SOURCE_ITEMS" ]; then
	fail "the archive collides with $CONFLICTS record(s), fewer than the $SOURCE_ITEMS entries the workspace holds"
else
	echo "the drill holds: $CONFLICTS records read back, against $SOURCE_ITEMS entries in the source"
fi

# And the round trip backup-restore.md §10 recommends: the archive read back into a workspace of
# its own. The minted workspace's identifier comes back on the run, and the comparison is
# the drill's whole point - the new workspace holds exactly as many entries as the source did,
# counted in the database on both sides rather than looked at.
#
# A new workspace is the installation operator's (§8.2), so the session's own credential - a
# workspace administrator's - is refused, and the drill runs on one that carries `admin:tenants`
# as well. The owner mints it behind a step-up with their password: the first start put them in
# the operator register.
set +e
refused="$(hubctl --json restore run --target "$TARGET_ID" --archive "$ARCHIVE" \
	--mode NEW_TENANT --apply 2>&1)"
refused_status=$?
set -e
if [ "$refused_status" -eq 0 ]; then
	fail "a workspace administrator's credential started a NEW_TENANT restore: $refused"
fi
expect_contains "restore run --mode NEW_TENANT without admin:tenants" "$refused" "admin:tenants"

read -r OPERATOR_DRILL_TOKEN_ROW OPERATOR_DRILL_TOKEN < <(mint_on "http://127.0.0.1:$HTTP_PORT" \
	"$(sign_in "http://127.0.0.1:$HTTP_PORT" "$OWNER_EMAIL" "$SETUP_PASSWORD")" "$SETUP_PASSWORD" 'the restore drill' \
	'["backup:manage","backup:read","jobs:read","admin:tenants"]')
[ -n "$OPERATOR_DRILL_TOKEN" ] || fail "the owner could not mint the restore drill's token"
new_tenant="$(HUBTASK_TOKEN="$OPERATOR_DRILL_TOKEN" hubctl --json restore run --target "$TARGET_ID" \
	--archive "$ARCHIVE" --mode NEW_TENANT --apply --wait 5m)"
hubctl token revoke "$OPERATOR_DRILL_TOKEN_ROW" >/dev/null
expect_contains "restore run --mode NEW_TENANT" "$new_tenant" '"status": "SUCCEEDED"'
NEW_TENANT_ID="$(printf '%s\n' "$new_tenant" | grep -o '"tenant_id": "[0-9a-f-]*"' | head -1 | cut -d'"' -f4)"
[ -n "$NEW_TENANT_ID" ] || { echo "FAILED: the NEW_TENANT restore named no workspace: $new_tenant"; exit 1; }
if [ "$NEW_TENANT_ID" = "$TENANT_ID" ]; then
	fail "the NEW_TENANT restore landed in the source workspace itself"
fi
RESTORED_ITEMS="$(compose_in_place exec -T db psql -U hubtask -d hubtask -tAq \
	-c "SELECT count(*) FROM work_item WHERE tenant_id = '$NEW_TENANT_ID'" | tr -d '[:space:]')"
if [ "$RESTORED_ITEMS" != "$SOURCE_ITEMS" ]; then
	fail "the new workspace holds $RESTORED_ITEMS entries, the source held $SOURCE_ITEMS - the round trip lost or invented data"
else
	echo "the round trip holds: $RESTORED_ITEMS entries in the new workspace, $SOURCE_ITEMS in the source"
fi

echo "--- how long things are kept ---"
policy="$(hubctl retention add --kind COMPLETED_ITEM --days 90 --action TRASH)"
POLICY_ID="$(printf '%s\n' "$policy" | first_id)"
[ -n "$POLICY_ID" ] || { echo "FAILED: creating the rule produced no identifier: $policy"; exit 1; }
expect_contains "retention ls" "$(hubctl retention ls)" "COMPLETED_ITEM"
# The preview is what makes a rule safe to switch on: how much it would take, and what stops it.
expect_contains "retention preview" "$(hubctl retention preview "$POLICY_ID")" "MATCHED"
# And the other half of a retention rule: taking one entry out of the period running against it.
# Nothing has announced anything yet - the sweep marks entries when a period actually elapses, and
# this session is minutes old - so what is checked here is the refusal, and that it arrives as the
# catalogue's sentence rather than as a problem document. The same shape as the `--cascade` check
# above: the client offers what the contract offers, and what the state of the workspace allows is
# the server's to say.
set +e
retain="$(hubctl retention retain "$TASK_ID" 2>&1 >/dev/null)"
retain_code=$?
set -e
if [ "$retain_code" -ne 1 ]; then
	fail "retaining an unmarked entry exited $retain_code, want 1"
fi
expect_contains "retention retain" "$retain" "not in a retention period"

echo "--- an instruction not to delete something ---"
hold="$(hubctl hold place --scope CONTAINER --id "$COLLECTION_ID" --reason 'the end-to-end drill')"
HOLD_ID="$(printf '%s\n' "$hold" | first_id)"
[ -n "$HOLD_ID" ] || { echo "FAILED: placing the hold produced no identifier: $hold"; exit 1; }
# Without --include-released the list holds only the holds in force.
expect_contains "hold ls" "$(hubctl hold ls)" "$HOLD_ID"
hubctl hold release "$HOLD_ID" --reason 'the drill ended' >/dev/null
# A released hold is only visible when asked for, and it carries why it was lifted.
expect_missing "hold ls" "$(hubctl hold ls)" "$HOLD_ID"
expect_contains "hold ls --include-released" \
	"$(hubctl hold ls --include-released)" "the drill ended"

echo "--- the evidence trail, and whether it holds ---"
TODAY="$(date -u +%Y-%m-%d)"
TOMORROW="$(date -u -d '+1 day' +%Y-%m-%d 2>/dev/null || date -u -v+1d +%Y-%m-%d)"
trail="$(hubctl audit query --from "$TODAY" --to "$TOMORROW" --action lifecycle.hold)"
# Everything above was auditable, so the trail has to know about the hold that was just released.
expect_contains "audit query" "$trail" "lifecycle.hold_placed"
expect_contains "audit query" "$trail" "lifecycle.hold_released"
# A read that succeeds is not itself recorded (audit.md §5), so nothing here is about reading.
expect_missing "audit query" "$trail" "audit.read"
# Read as the document rather than the table, because a chain that does not hold has to say which
# entry it is: the failure below prints this, and `first_broken_seq` is where an investigation
# starts. `|| true` because a broken chain is a failed command, which is the point of it.
chain="$(hubctl --json audit verify --from "$TODAY" --to "$TOMORROW" || true)"
expect_contains "audit verify" "$chain" '"valid": true'
expect_contains "audit verify" "$chain" '"gap_count": 0'
# Nothing anchors a chain outside the database yet, and the answer says so rather than being blank -
# the check proves the chain intact *inside* the database and no more.
expect_contains "audit verify" "$chain" '"sealed_until": null'
if ! grep -q '"valid": true' <<< "$chain"; then
	echo "--- the trail, so that the entry the break names can be read ---"
	hubctl audit query --from "$TODAY" --to "$TOMORROW" --limit 60 || true
fi

echo "--- a right somebody exercised ---"
dsr="$(hubctl dsr create --kind RECTIFICATION --subject "$ACCOUNT_ID" --notes 'asked by email')"
CASE_ID="$(printf '%s\n' "$dsr" | first_id)"
[ -n "$CASE_ID" ] || { echo "FAILED: raising the case produced no identifier: $dsr"; exit 1; }
# The deadline is the point of the resource: one calendar month from the day of receipt, to the end
# of that day, unless somebody said another: never sooner than 28 days, always within 32.
expect_contains "dsr ls" "$(hubctl dsr ls --due-within 32)" "$CASE_ID"
expect_missing "dsr ls" "$(hubctl dsr ls --due-within 27)" "$CASE_ID"
# `RECEIVED → COMPLETED` is not a step the state machine has: a case is taken on first, and that is
# the transition that would run the work if the kind had any (data-protection.md §4).
hubctl dsr start "$CASE_ID" >/dev/null
completed="$(hubctl dsr complete "$CASE_ID" --notes 'the correction was made')"
expect_contains "dsr complete" "$completed" "COMPLETED"
# And the case is out of the open list once it is answered.
expect_missing "dsr ls" "$(hubctl dsr ls)" "$CASE_ID"

echo "--- what a pipe gets ---"
page="$(hubctl --json item ls --collection "$COLLECTION_ID")"
expect_contains "the JSON page" "$page" '"data"'
expect_contains "the JSON page" "$page" '"has_more"'
# Exactly one document, and nothing but the document: the property a script depends on.
if [ "$(head -c 1 <<< "$page")" != "{" ]; then
	fail "the JSON output does not begin with a document: $page"
fi

echo "--- people: an invitation, a role, an account without an address ---"
# UC-ID-14 check 7 and UC-ID-20 check 9 at the terminal, against the real use cases: the invitation
# and its grant are the web app's two calls, a role is taken away again, and a managed account's
# start password is shown once - on standard output, with the warning on standard error.
invited="$(hubctl people invite --email newcomer@example.org --name 'A newcomer' --role MEMBER 2>/dev/null)"
INVITED_ID="$(printf '%s\n' "$invited" | first_id)"
[ -n "$INVITED_ID" ] || { echo "FAILED: the invitation produced no account"; echo "$invited"; exit 1; }
roles="$(hubctl people ls)"
expect_contains "people ls" "$roles" "account $INVITED_ID"
MEMBERSHIP_ID="$(printf '%s\n' "$roles" | grep "account $INVITED_ID" | awk '{print $1}')"
hubctl people revoke "$MEMBERSHIP_ID" 2>/dev/null
expect_missing "people ls after revoke" "$(hubctl people ls)" "account $INVITED_ID"

managed_err="$(mktemp)"
managed="$(hubctl people add-managed --name 'Lena' --sign-in lena-e2e --role MEMBER 2>"$managed_err")"
expect_contains "the managed account's warning" "$(cat "$managed_err")" "shown once"
START_PASSWORD="$(printf '%s\n' "$managed" | tail -1)"
[ -n "$START_PASSWORD" ] || { echo "FAILED: no start password was printed"; exit 1; }
expect_missing "the warning" "$(cat "$managed_err")" "$START_PASSWORD"
rm -f "$managed_err"
# And a refusal reaches the terminal as the server's sentence: the sign-in name is taken now.
taken="$(hubctl people add-managed --name 'Lena again' --sign-in lena-e2e --role MEMBER 2>&1 || true)"
expect_contains "a sign-in name taken" "$taken" "already signs in with that name"

echo "--- what the credentials still owed ---"
# The credential is answered once and nowhere else. A listing that carried it would make "shown
# once" a sentence in the documentation rather than a property of the server.
listed="$(hubctl --json token ls)"
expect_contains "token ls" "$listed" "the end-to-end session"
expect_missing "token ls" "$listed" "$TOKEN"

# A service account: no address, nothing to accept, active from the moment it exists. A rule's
# run_as points at one of these, so that a rule outlives its author.
MACHINE_ID="$(hubctl --json service-account create --display-name 'the nightly export' | answer_field id)"
[ -n "$MACHINE_ID" ] || { echo "FAILED: creating the service account produced no identifier"; exit 1; }
expect_contains "service-account ls" "$(hubctl service-account ls)" "$MACHINE_ID"

# Its credentials are administered by whoever answers for access, and it starts with none.
machine_token="$(hubctl --json token create --account "$MACHINE_ID" --name 'the export job' \
	--days 30 --scope 'items:read')"
expect_contains "token create --account" "$machine_token" '"account_id": "'"$MACHINE_ID"'"'

# And the bootstrap goes. Revocation takes effect on the next call, because the hash is checked
# against the row on every request - so proving it costs one call with the withdrawn credential.
hubctl token revoke "$TOKEN_ROW_ID"
refused="$(HUBTASK_TOKEN="$BOOTSTRAP_TOKEN" hubctl container ls 2>&1 || true)"
expect_contains "a revoked token" "$refused" "revoked"

echo "--- a mail becomes a task ---"
# The one thing no unit test can show: a message arrives from
# outside over a credential the workspace minted, and a rule turns it into work without anybody
# touching it. Through curl rather than hubctl, because the intake is a public route with no client
# behind it - what a bridge does here is exactly this.
# --retry is not politeness, it is the session's own shape: a whole first hour fired in two seconds
# spends the rate limiter's burst, and this section is at the end of it. curl treats 429 as the
# transient error it is and waits, which is what any bridge posting into this intake would do.
api() {
	local method="$1" path="$2" body="${3-}" type="${4:-application/json}"
	if [ -z "$body" ]; then
		curl -fsS --retry 5 --retry-delay 2 -X "$method" \
			-H "Authorization: Bearer $TOKEN" "$INSTALLATION/api/v1$path"
	else
		curl -fsS --retry 5 --retry-delay 2 -X "$method" \
			-H "Authorization: Bearer $TOKEN" -H "Content-Type: $type" \
			--data-binary "$body" "$INSTALLATION/api/v1$path"
	fi
}

json_field() { sed -n "s/.*\"$1\": *\"\([^\"]*\)\".*/\1/p" <<< "$2" | head -1; }

# The address, shown once - through the client. Rotating is how one
# is revoked, so minting and rotating are one call.
intake="$(hubctl --json jumble intake rotate-token)"
INTAKE_TOKEN="$(json_field token "$intake")"
[ -n "$INTAKE_TOKEN" ] || { echo "FAILED: the intake was minted without a token: $intake"; exit 1; }

# The rule: every arrival in the jumble becomes a task in the collection this session built. Written
# switched off, as every rule is, and enabled by its own call - which is the point of that split,
# and which the client refuses to smooth over.
rule="$(hubctl --json rule add --name 'mail becomes a task' --trigger JUMBLE_ENTRY \
	--run-as "$ACCOUNT_ID" \
	--action "CONVERT_JUMBLE_ENTRY:{\"collection_id\":\"$COLLECTION_ID\"}")"
RULE_ID="$(json_field id "$rule")"
[ -n "$RULE_ID" ] || { echo "FAILED: writing the rule produced no identifier: $rule"; exit 1; }
# A rule nobody switched on does nothing, and the listing says so before it is switched on.
expect_contains "rule ls" "$(hubctl rule ls --disabled)" "$RULE_ID"
# The dry run first: what it would do, with nothing done - the restore's discipline
# (backup-restore.md §8.3) from a terminal.
expect_contains "rule test" \
	"$(hubctl rule test "$RULE_ID" --event de.hubtask.jumble.entry.received.v1)" "conditions"
hubctl rule enable "$RULE_ID" >/dev/null
expect_contains "rule ls --enabled" "$(hubctl rule ls --enabled)" "$RULE_ID"

# And the mail itself: RFC 5322 bytes, the shape any bridge can forward. Multipart, because the
# ordinary mail is - a plain part, an HTML alternative, and a file.
MAIL_SUBJECT="Order #42 needs a call back"
mail_file="$WORK_DIR/message.eml"
{
	printf 'From: Orders <orders@example.org>\r\n'
	printf 'Subject: %s\r\n' "$MAIL_SUBJECT"
	printf 'Content-Type: multipart/mixed; boundary="outer"\r\n\r\n'
	printf -- '--outer\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n'
	printf 'The customer asked for a call back.\r\n'
	printf -- '--outer\r\nContent-Type: text/html; charset=utf-8\r\n\r\n'
	printf '<p>The customer asked for a call back.</p>\r\n'
	printf -- '--outer\r\nContent-Type: application/pdf\r\n'
	printf 'Content-Disposition: attachment; filename="invoice.pdf"\r\n\r\n'
	printf '%%PDF-1.4 invoice\r\n'
	printf -- '--outer--\r\n'
} > "$mail_file"

delivered="$(curl -fsS --retry 5 --retry-delay 2 -X POST -H 'Content-Type: message/rfc822' \
	--data-binary "@$mail_file" "$INSTALLATION/api/v1/jumble/mail/$INTAKE_TOKEN")"
ENTRY_ID="$(json_field entry_id "$delivered")"
[ -n "$ENTRY_ID" ] || { echo "FAILED: the mail was accepted without an entry: $delivered"; exit 1; }

# A wrong token is the same 404 as everything else the intake refuses, and it stores nothing. The
# loop is the rate limiter again: this call wants the status rather than the body, so it cannot ask
# curl to retry for it - a 429 here would be the session's own budget answering, not the intake.
refused_code=""
for _ in 1 2 3 4 5; do
	refused_code="$(curl -s -o /dev/null -w '%{http_code}' -X POST \
		-H 'Content-Type: message/rfc822' --data-binary "@$mail_file" \
		"$INSTALLATION/api/v1/jumble/mail/$TENANT_ID.wrongsecret")"
	[ "$refused_code" = "429" ] || break
	sleep 2
done
if [ "$refused_code" != "404" ]; then
	fail "a wrong intake token answered $refused_code, want 404"
fi

# The rule runs on the worker, so this is the one place the session waits. Sixty seconds is far
# past what an idle stack needs and short enough that a broken engine fails the job rather than
# hanging it.
converted=""
for _ in $(seq 1 60); do
	# Tolerant of a call that does not answer: what is being waited for is the engine, and a
	# hiccup on the way to it is not the failure this loop is looking for.
	entry="$(hubctl --json jumble ls --status PROCESSED 2>/dev/null || true)"
	if grep -qF "$ENTRY_ID" <<< "$entry"; then
		converted="$entry"
		break
	fi
	sleep 1
done
if [ -z "$converted" ]; then
	fail "the arriving mail was never converted: $(hubctl jumble ls || true)"
else
	# The provenance pair: the entry names the item it became, and the item is in the collection
	# the rule named, titled from the subject the mail carried.
	ITEM_ID="$(json_field target_item_id "$converted")"
	if [ -z "$ITEM_ID" ]; then
		fail "the converted entry names no item: $converted"
	else
		item="$(api GET "/items/$ITEM_ID")"
		expect_contains "the mail's task" "$item" "$MAIL_SUBJECT"
		expect_contains "the mail's task" "$item" "$COLLECTION_ID"
		# The provenance, from the item's side: the pair points both ways.
		expect_contains "the item's origin" "$item" "$ENTRY_ID"
	fi
fi

# And the run log, which is the other half of "it happened": a person who was not watching reads
# what the engine did, step by step, rather than a log line the server happened to print.
runs="$(run_hubctl rule runs --rule "$RULE_ID")"
expect_contains "rule runs" "$runs" "$RULE_ID"
expect_contains "rule runs" "$runs" "JUMBLE_ENTRY"
RUN_ID="$(printf '%s\n' "$runs" | first_id)"
if [ -n "$RUN_ID" ]; then
	run="$(run_hubctl rule run show "$RUN_ID")"
	expect_contains "rule run show" "$run" "CONVERT_JUMBLE_ENTRY"
fi

# A beat, for the reason the watch above has one: the session compresses a first hour into
# seconds, and the sections below are at the end of the rate limiter's budget.
sleep 2

echo "--- the inbox's own verbs ---"
# The near channel, and the decision that is not a deletion. Both through the client, because an
# inbox somebody cannot empty from a terminal is an inbox they will empty in the database.
captured="$(run_hubctl --json jumble submit --raw-subject 'Call the printer' --channel QUICK_CAPTURE)"
CAPTURED_ID="$(json_field id "$captured")"
[ -n "$CAPTURED_ID" ] || fail "the quick capture produced no entry: $captured"
expect_contains "jumble ls" "$(run_hubctl jumble ls --status NEW)" "Call the printer"
if [ -n "$CAPTURED_ID" ]; then
	dismissed="$(run_hubctl jumble dismiss "$CAPTURED_ID")"
	expect_contains "jumble dismiss" "$dismissed" "DISMISSED"
	# A state rather than a deletion: the entry is still there, in the state that says so.
	expect_contains "jumble ls --status DISMISSED" \
		"$(run_hubctl jumble ls --status DISMISSED)" "$CAPTURED_ID"
fi

sleep 2

echo "--- who else is told, and what reached them ---"
# The outbound half, as far as it goes today. The target is a host nothing answers on purpose: what
# a subscription is for is being written, read back, and told apart from a paused one. The
# signature is proved where a real one exists, against a real receiver, in infrastructure/webhook's
# TestASubscriberReceivesASignedCloudEventThatVerifies - a host listener is not something this
# stack's outbound guard may call (T-07), so a session cannot be the place for it.
# Standard error is kept apart from the answer, because the identifier is read out of the table's
# second line and a note printed beside it would be the line that is read.
subscribed="$(hubctl webhook add --url https://webhook.invalid/hooks \
	--event de.hubtask.work.item.completed.v1 2> "$WORK_DIR/webhook.err" || true)"
WEBHOOK_ID="$(printf '%s\n' "$subscribed" | first_id)"
[ -n "$WEBHOOK_ID" ] || fail "the subscription produced no identifier: $subscribed"
# The secret is answered once, and the client says so where somebody can read it.
expect_contains "webhook add" "$(cat "$WORK_DIR/webhook.err")" "shown once"
expect_contains "webhook ls" "$(run_hubctl webhook ls)" "webhook.invalid"

# What this section stops at, and why it is written down rather than left out. Two things in the
# outbound path are broken in a way only this end-to-end use could show, and both have issues of
# their own: a `webhook.deliver` job fails with `webhooks.delivery_incomplete` before it writes a
# delivery row, so there is nothing to read back or replay; and `:rotate-secret` answers 500. Both
# are the webhook surface's, both are reproduced by exactly the two commands that would go here, and asserting
# around them would be this session pretending they work.
#
# What is proved above is what a person meets first: the subscription is written, its secret is
# answered once with the sentence that makes "once" true, and the listing reads it back.

echo "--- the platforms that cannot receive a call ---"
# The polling trigger's cursor from a terminal: a poll without one asks the unbounded question, so the client
# prints the next one after every call. The type is one this workspace has certainly produced.
# The assertion is the cursor rather than a particular event: what a poller needs is the answer's
# shape and somewhere to continue from, and which events are inside the window at this second is
# the outbox's business rather than this check's.
polled="$(run_hubctl events poll de.hubtask.work.item.completed.v1 --limit 5)"
expect_contains "events poll" "$polled" "TYPE"
expect_contains "events poll" "$polled" "--since"

echo "--- what a refusal looks like ---"
# A collection that does not exist, so the answer is a problem document - and what a person sees
# has to be the catalogue's sentence rather than the document (ADR-0011).
set +e
refusal="$(hubctl item ls --collection '01936f2a-7c1e-7000-8000-0000000000ff' 2>&1 >/dev/null)"
refusal_code=$?
set -e
if [ "$refusal_code" -ne 1 ]; then
	fail "a refused command exited $refusal_code, want 1"
fi
expect_missing "the refusal" "$refusal" '{'
expect_missing "the refusal" "$refusal" 'detail_code'
expect_contains "the refusal" "$refusal" 'hubctl: '
# The sentence itself, straight out of locales/en.json.
expect_contains "the refusal" "$refusal" 'does not exist'

# ============ The AI verbs, against a provider that answers ============
# The sequence: a provider configured, an entry submitted, a suggestion received
# and accepted, a search that runs the semantic half, and the agent interface listed from outside
# the process.
#
# The provider is a stub in a container rather than a real endpoint, and the reason is not thrift:
# a session that called somebody's model would be a session whose result depended on what that
# model said today, and what is under test here is the *plumbing* - the consent, the job, the
# record, the acceptance - not whether a model is any good. The stub answers the OpenAI-compatible
# wire format with a fixed document, which is exactly as much as the adapter reads.
#
# It sits on the compose network, which is a private address - so the app is started with
# HUBTASK_HTTP_ALLOW_PRIVATE_NETWORKS. That is an operator switch this project already documents
# and warns about at start-up, and it is on here for the same reason the load-test stack sets it:
# the thing being reached is inside the test's own network. Nothing else in this session depends on
# it being off.

# QS-09's half of this section. With HUBTASK_E2E_WITHOUT_AI set, no provider is configured
# and no stub is started: what runs instead is the refusal every asking route owes an installation
# that has none. Everything *else* in this session is unchanged and is the rest of the claim - the
# verbs of every earlier milestone, against a stack with `NoopAi` and nothing else.
if [ -n "${HUBTASK_E2E_WITHOUT_AI:-}" ]; then
	echo "--- the product without AI: what the asking routes answer ---"

	# The entry exists; it is the asking that is refused. A workspace with no provider is not a
	# workspace with no jumble.
	NOAI_ENTRY_ID="$(hubctl --json jumble submit --raw-subject 'Order 42' --raw-body 'please send the invoice' | answer_field id)"
	[ -n "$NOAI_ENTRY_ID" ] || fail "the jumble entry was not created on an installation without AI"

	# Every route that asks a provider something, by hand rather than through the client: what is
	# under test is the *status and the code*, and the client renders both as one sentence.
	refuse() {
		local what="$1" path="$2"
		local answer status
		answer="$(curl -s -o "$WORK_DIR/refusal.json" -w '%{http_code}' -X POST \
			-H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
			--data-binary '{}' "$INSTALLATION/api/v1$path")"
		status="$answer"
		if [ "$status" = "500" ]; then
			# The distinction QS-09 exists for: an installation that was never configured is not
			# an installation that is broken.
			fail "$what answered 500 on an installation with no AI: $(cat "$WORK_DIR/refusal.json")"
			return
		fi
		if [ "$status" != "503" ]; then
			fail "$what answered $status, want 503: $(cat "$WORK_DIR/refusal.json")"
			return
		fi
		expect_contains "$what" "$(cat "$WORK_DIR/refusal.json")" '"detail_code":"ai.unavailable"'
	}

	refuse "asking about a jumble entry" "/jumble/entries/$NOAI_ENTRY_ID:suggest"
	refuse "asking for an entry's fields" "/items/$TASK_ID:suggest-fields"
	refuse "asking for a summary"         "/items/$TASK_ID:summarize"
	refuse "asking for a classification"  "/items/$TASK_ID:classify"
	refuse "asking for a decomposition"   "/items/$TASK_ID:decompose"

	# What the installation says about itself before anybody asks for anything. This is the half
	# QS-09 exists for: a client renders no control for a feature that is not there, and it learns
	# that from the manifest rather than from a refusal.
	manifest="$(curl -s -H "Authorization: Bearer $TOKEN" "$INSTALLATION/api/v1/meta/capabilities")"
	expect_contains "the manifest's suggestions" "$manifest" '"ai_suggestions":false'
	# Both halves, and the second is the one a store-only answer gets wrong: this stack runs
	# pgvector/pgvector:pg16, so the store is here and nothing will ever fill it.
	expect_contains "the manifest's semantic search" "$manifest" '"semantic_search":false'

	# And the distinction the whole task turns on: never configured is not broken. An installation
	# that never wanted AI must not report itself degraded forever
	# (observability-reliability.md 7).
	# On the internal port: this asks for the whole report, and the reduced answer under /api/v1
	# carries no dependency rows to read `ai_provider` out of. The internal listener needs
	# no token, which is what makes it the right door for a question about the installation rather
	# than about a workspace.
	report="$(curl -s "http://127.0.0.1:$OPS_PORT/meta/health")"
	expect_contains "the installation's own state" "$report" '"status":"ok"'
	# The provider is named and switched off rather than absent, so an operator asking why there
	# are no suggestions gets an answer - and `disabled` is not `down`.
	expect_contains "the provider's row" "$report" '"ai_provider"'
	expect_contains "a dependency nobody configured" "$report" '"status":"disabled"'
	# `ai_suggestions` is the name the report degrades under and the name an impact carries. On an
	# installation that never wanted AI it appears nowhere at all: nothing is lost, so nothing is
	# named as lost.
	expect_missing "the degradation report" "$report" 'ai_suggestions'

	# And the reads, which are not refusals: a workspace with no provider still has an inbox of
	# proposals, and it is empty rather than broken.
	standing="$(run_hubctl suggestion ls --target-id "$NOAI_ENTRY_ID" --target-type JUMBLE_ENTRY)"
	expect_contains "the suggestions of a workspace with no provider" "$standing" "ID"

	# The search still answers, both ways round: no provider means a lexical search rather than an
	# error, which is the same degradation an outage produces.
	run_hubctl search "Order 42" --mode AUTO
	run_hubctl search "Order 42" --mode LEXICAL

else

echo "--- a provider that answers, and the suggestion it produces ---"

# The canned answer, in the shape core/port/ai's adapters read: a completion whose content is the
# JSON the suggest-fields prompt asks for, and a usage the budget can count.
cat > "$WORK_DIR/ai-stub.conf" <<'NGINX'
server {
  listen 80;
  default_type application/json;

  location /v1/chat/completions {
    # The backslashes are doubled because nginx unescapes a quoted string before it writes it: a
    # single \" here would reach the wire as a bare quote and break the JSON the adapter parses -
    # which fails as "the provider is unavailable", which the job treats as "AI was switched off"
    # and swallows without a word. That is a quiet failure worth one comment.
    return 200 '{"model":"stub-1","usage":{"prompt_tokens":120,"completion_tokens":30},"choices":[{"message":{"role":"assistant","content":"{\\"title\\":\\"Order 42, from the stub\\",\\"notes\\":\\"what the stub proposed\\"}"}}]}';
  }

}
NGINX

AI_STUB="$PROJECT-ai-stub"
# The runtime is whatever $COMPOSE's first word is, so a runner using podman is not told it must
# have docker as well.
RUNTIME="${COMPOSE%% *}"
$RUNTIME rm -f "$AI_STUB" > /dev/null 2>&1 || true
$RUNTIME run -d --name "$AI_STUB" --network "${PROJECT}_default" \
	-v "$WORK_DIR/ai-stub.conf:/etc/nginx/conf.d/default.conf:ro" \
	nginx:alpine > /dev/null
# The stub's removal is added to the cleanup, never put in its place: an EXIT trap replaces the one
# before it, and this one used to - so the stack and the work directory with the session's generated
# credentials outlived every run, and a local `gate-compose` after it found port 18081 taken. The
# status is handed on so that `cleanup` still sees a failure and prints the server's last words.
trap 'status=$?; $RUNTIME rm -f "$AI_STUB" > /dev/null 2>&1 || true; (exit "$status"); cleanup' EXIT

# The provider, set through the client. `--allow-processing` is its own flag because consent is its
# own decision: configuring a provider and agreeing to send this workspace's content to it
# are two acts.
# No embedding model, deliberately. A stub that answers one fixed document cannot serve a batch of
# fifty texts with fifty vectors, and the adapter refuses an unalignable batch rather than guessing
# which vector belongs to which entry - so an embedding model here would leave a job failing for the
# rest of the session over a limitation of the stub. The semantic half is proved where it can be, in
# test/integration against a real pgvector database; what this section is about is the
# suggestion and the agent interface.
run_hubctl ai config-set --kind OPENAI_COMPATIBLE --jurisdiction SELF_HOSTED \
	--base-url "http://$AI_STUB/v1" \
	--completion-model stub-1 --allow-processing

configured="$(run_hubctl ai config show)"
expect_contains "the provider" "$configured" "OPENAI_COMPATIBLE"
expect_contains "the provider" "$configured" "SELF_HOSTED"
expect_contains "the provider" "$configured" "stub-1"
# The stub needs no key, so the KEY column reads `no` - which is the whole of what this surface
# says about one either way, because the API answers no key and the client has none to print. That
# the client never echoes a key it *was* given is asserted where a key exists to echo, in
# cmd/hubctl/Ai_test.go; a needle here would only ever match the project's own name.
expect_contains "the provider" "$configured" "KEY"

# The rule from the mail demo turns every arrival in the jumble into a task, and a converted entry
# is settled - so accepting a proposal about one is refused, correctly, as "decided about exactly
# once". It is switched off for this section rather than worked around, because what is under test
# here is the suggestion and not the rule, and a session that raced its own fixture would fail for
# a reason nobody could act on.
hubctl rule disable "$RULE_ID" > /dev/null
expect_contains "rule ls --disabled" "$(hubctl rule ls --disabled)" "$RULE_ID"

# An entry, and the ask. The ask is answered 202: an AI call reaches somebody else's machine, so
# the suggestion appears when the provider has answered rather than in the response.
AI_ENTRY_ID="$(hubctl --json jumble submit --raw-subject 'Order 42' --raw-body 'please send the invoice' | answer_field id)"
[ -n "$AI_ENTRY_ID" ] || fail "the jumble entry the suggestion is about was not created"
run_hubctl suggestion ask --target "$AI_ENTRY_ID" --target-type JUMBLE_ENTRY

# Polled rather than slept on, for the reason every wait in this script is: a fixed sleep is a
# guess that is either too short on a loaded runner or wasted on a fast one.
SUGGESTION_ID=""
waited=0
while [ "$waited" -lt 90 ]; do
	# stderr kept rather than dropped: a listing that is *refused* looks exactly like one that is
	# empty once its error is thrown away, and ninety seconds of that is a wait with no answer at
	# the end of it.
	standing="$(hubctl --json suggestion ls --target-id "$AI_ENTRY_ID" --target-type JUMBLE_ENTRY 2>&1 || true)"
	SUGGESTION_ID="$(json_field id "$standing")"
	[ -n "$SUGGESTION_ID" ] && break
	sleep 2
	waited=$((waited + 2))
done

if [ -z "$SUGGESTION_ID" ]; then
	fail "no suggestion arrived within 90s of asking"
	# The job row and the record it should have produced, because "nothing appeared" has three quite
	# different causes - the job was never queued, it ran and failed, or it succeeded and wrote
	# nothing - and the log alone does not tell them apart. One line each: a continuation inside a
	# failure branch is a second thing that can go wrong while something already has.
	job_state="$(compose_in_place exec -T db psql -U hubtask -d hubtask -tAq -c "SELECT kind || ' ' || state || ' attempts=' || attempts || ' ' || coalesce(last_error, '-') FROM job WHERE kind = 'ai.suggest' ORDER BY created_at DESC LIMIT 3" 2>&1 || true)"
	echo "the ai.suggest jobs: $job_state"
	stored="$(compose_in_place exec -T db psql -U hubtask -d hubtask -tAq -c "SELECT id || ' ' || status || ' ' || model FROM ai_suggestion ORDER BY created_at DESC LIMIT 3" 2>&1 || true)"
	echo "the suggestions stored: $stored"
	echo "what the listing answered: $standing"
else
	listed="$(run_hubctl suggestion ls --target-id "$AI_ENTRY_ID" --target-type JUMBLE_ENTRY)"
	# The provenance is what makes a suggestion traceable a year later, and it is what the table
	# is for. The payload is model output about somebody's content and stays in --json.
	expect_contains "the suggestion" "$listed" "stub-1"
	expect_contains "the suggestion" "$listed" "suggest-fields"
	expect_contains "the suggestion" "$listed" "PROPOSED"
	expect_missing "the suggestion" "$listed" "what the stub proposed"

	# Accepting a proposal about a jumble entry is *converting* it, and a model cannot name a
	# destination collection - so the one thing only a person knows is passed as an override, and
	# checked by the conversion with the accepting person's own rights.
	set +e
	accepted="$(hubctl suggestion accept "$SUGGESTION_ID" --override "collection_id=$COLLECTION_ID" 2>&1)"
	accept_code=$?
	set -e
	if [ "$accept_code" -ne 0 ]; then
		fail "accepting the suggestion failed: $accepted"
		# The problem document itself, which the client renders as a sentence: a detail code is
		# what says whether the payload, the override or the conversion refused.
		echo "the API's own answer: $(curl -s -X POST -H "Authorization: Bearer $TOKEN" \
			-H 'Content-Type: application/json' \
			--data-binary "{\"overrides\":{\"collection_id\":\"$COLLECTION_ID\"}}" \
			"$INSTALLATION/api/v1/suggestions/$SUGGESTION_ID:accept" || true)"
		echo "what was proposed: $(compose_in_place exec -T db psql -U hubtask -d hubtask -tAq -c "SELECT payload::text FROM ai_suggestion WHERE id = '$SUGGESTION_ID'" 2>&1 || true)"
	else
		echo "$accepted"
		expect_contains "the acceptance" "$accepted" "ACCEPTED"
	fi
fi

echo "--- the search runs its semantic half, and its lexical one ---"
# The words the model proposed, searched for in the entry the acceptance created - which closes the
# loop: the suggestion was accepted, the conversion wrote an item with that title, and the search
# index has it.
#
# Both modes are asked and both must find it. What is *not* asserted is that the semantic half
# contributed: an installation may have no pgvector, no provider or no consent, and every one of
# those is a lexical search rather than an error, so demanding a semantic hit would be
# asserting the opposite of the design.
for mode in AUTO LEXICAL; do
	found="$(run_hubctl search "Order 42" --mode "$mode")"
	expect_contains "search --mode $mode" "$found" "Order 42, from the stub"
done

echo "--- the agent interface, from outside the process ---"
# The smallest honest proof that the inbound half works: the handshake, the three lists, and a read
# of one resource and one prompt.
tools="$(run_hubctl mcp tools)"
expect_contains "the tool list" "$tools" "create_container"
# The hints agree with the enforcement. Asserted on a row rather than on the column header,
# because a header proves the table has a column and this has to prove a tool carries the hint -
# an agent token without the capability is refused by the server whatever the hint said.
if ! grep -qE '^(purge_work_item|trash_work_item|delete_container|empty_trash)[[:space:]]+no[[:space:]]+yes' <<< "$tools"; then
	fail "no destructive tool carries the destructive hint"
	grep -E '^(purge|trash|delete|empty)' <<< "$tools" || true
fi

resources="$(run_hubctl mcp resources)"
expect_contains "the resource list" "$resources" "hubtask://containers/"
templates="$(run_hubctl mcp resources --templates)"
expect_contains "the resource templates" "$templates" "hubtask://items/{id}"

read_back="$(run_hubctl mcp read "hubtask://containers/$COLLECTION_ID")"
expect_contains "the resource" "$read_back" "Errands"

prompts="$(run_hubctl mcp prompts)"
expect_contains "the prompt list" "$prompts" "weekly-review@"
rendered="$(run_hubctl mcp prompt weekly-review --argument "collection=$COLLECTION_ID")"
expect_contains "the prompt" "$rendered" "resource_link"

# The stub has done its work; the multi-mode stack below brings up its own everything.
$RUNTIME rm -f "$AI_STUB" > /dev/null 2>&1 || true
trap cleanup EXIT
fi

# ============ The multi-tenant installation's proof ============
# One sequence against a real stack: a workspace
# provisioned by a control plane, its owner signing in with a password, a second factor the tenant
# demands, a third-party app allowed and calling the API with what it was issued, a destructive
# restore through a real step-up, the workspace exported
# whole and the archive read against the document that defines it, and a second workspace that is
# never once visible.
#
# It runs against a stack of its own because the tenancy mode is read at start-up and the hour
# above was spent in single mode. That also means a fresh rate-limit budget: the `curl --retry`
# discipline below is about the calls this act makes, not about what the session already spent.
#
# The order is not arbitrary. Everything the owner's own session can prove happens *before* the
# destructive restore, because that act does not leave the credential that started it alive - see
# the section itself.

echo "--- the milestone's proof: a second stack, in multi mode ---"
MULTI_SECRET="$(head -c 32 /dev/urandom | base64)"
cat > "$MULTI_ENV_FILE" <<ENV
POSTGRES_PASSWORD=$(head -c 24 /dev/urandom | base64 | tr -d '/+=')
HUBTASK_DB_APP_PASSWORD=$(head -c 24 /dev/urandom | base64 | tr -d '/+=')
HUBTASK_SECRET_KEY=$MULTI_SECRET
HUBTASK_ENCRYPTION_KEYS=k1
HUBTASK_ENCRYPTION_KEY_K1=$(head -c 32 /dev/urandom | base64)
HUBTASK_IMAGE=$IMAGE
HUBTASK_VERSION=$TAG
HUBTASK_PORT=$MULTI_HTTP_PORT
HUBTASK_OPS_PORT=$MULTI_OPS_PORT
HUBTASK_TENANCY_MODE=multi
HUBTASK_BACKUP_TENANT_TARGETS=true
HUBTASK_BASE_URL=http://127.0.0.1:$MULTI_HTTP_PORT
ENV

(
	cd deploy/docker
	$COMPOSE --env-file "$MULTI_ENV_FILE" -p "$MULTI_PROJECT" down -v --remove-orphans >/dev/null 2>&1 || true
	$COMPOSE --env-file "$MULTI_ENV_FILE" -p "$MULTI_PROJECT" up -d
)
multi_compose() { (cd deploy/docker && $COMPOSE --env-file "$MULTI_ENV_FILE" -p "$MULTI_PROJECT" "$@"); }
multi_psql() {
	multi_compose exec -T db psql -U hubtask -d hubtask -v ON_ERROR_STOP=1 -tAq -c "$1"
}

multi_started=$SECONDS
multi_ready=""
while [ $((SECONDS - multi_started)) -lt $DEADLINE_SECONDS ]; do
	if curl -fsS -o /dev/null "http://127.0.0.1:$MULTI_OPS_PORT/readyz" 2>/dev/null; then
		multi_ready="yes"
		break
	fi
	sleep 2
done
if [ -z "$multi_ready" ]; then
	echo "FAILED: the multi-mode stack did not turn ready within ${DEADLINE_SECONDS}s"
	multi_compose ps
	multi_compose logs --tail 50
	exit 1
fi
echo "multi mode ready after $((SECONDS - multi_started))s"

MULTI="http://127.0.0.1:$MULTI_HTTP_PORT"

echo "--- the control plane's credential, and two workspaces ---"
# `admin:tenants` is the one scope no session carries (api-guidelines.md §7), so the control plane is
# reached with a personal access token minted for exactly this. The multi-mode installation starts
# like the other one: its printed code sets up the operator's own workspace, whose owner is the
# installation's operator and mints the token behind a step-up.
MULTI_CODE="$(setup_code multi_compose)"
[ -n "$MULTI_CODE" ] || { echo "FAILED: the multi-mode first start printed no setup code"; exit 1; }
operator_setup="$(curl -sS -X POST "$MULTI/api/v1/auth/installation:set-up" -H 'Content-Type: application/json' \
	-d "{\"code\":\"$MULTI_CODE\",\"display_name\":\"Operations\",\"slug\":\"operations\",\"owner_email\":\"ops@example.org\",\"password\":\"$SETUP_PASSWORD\"}")"
OPERATOR_ACCESS="$(answer_field access_token <<< "$operator_setup")"
[ -n "$OPERATOR_ACCESS" ] || { echo "FAILED: the multi-mode setup answered $operator_setup"; exit 1; }
# The operator at a terminal, as a person (UC-INS-04 check 6, UC-ID-17 check 3): signed in with a
# password, the session raised for an hour behind a step-up, and the control plane's token minted
# with `hubctl token create` behind another - nothing here talks to the API but hubctl.
OPERATOR_PROFILE="$WORK_DIR/operator-session.json"
operator() { HUBTASK_PROFILE="$OPERATOR_PROFILE" HUBTASK_PASSWORD="$SETUP_PASSWORD" "$WORK_DIR/hubctl" "$@"; }
OPERATIONS_ID="$(multi_psql "SELECT id FROM tenant WHERE slug = 'operations'" | tr -d '[:space:]')"
operator login --url "$MULTI" --email 'ops@example.org' --tenant "$OPERATIONS_ID" >/dev/null
raised="$(operator --json admin elevate)"
expect_contains "admin elevate" "$raised" '"elevated_until"'
expect_contains "the raised session reaches the control plane" "$(operator --json admin tenant ls)" '"operations"'
minted="$(operator --json token create --name 'the control plane' --scope admin:tenants --days 1)"
ADMIN_TOKEN="$(json_field token "$minted")"
[ -n "$ADMIN_TOKEN" ] || { echo "FAILED: the operator could not mint the control plane's credential: $minted"; exit 1; }

# Two identities, two profiles. The operator holds a token and the owner holds a session, and the
# whole point of the act is that they are different credentials with different powers - so they
# must not share a file.
ADMIN_PROFILE="$WORK_DIR/operator.json"
OWNER_PROFILE="$WORK_DIR/owner.json"
# Deliberately not the phrase every strength meter's documentation prints: that one is in the
# embedded list of refused passwords (ADR-0068 §7), and a fixture using it would be one the
# product is right to refuse.
OWNER_PASSWORD='seven blue lanterns above the harbour'
REDIRECT_URI='https://app.example/callback'

# The stand-in authenticator, built once. Empty until the enrolment answers a secret, which is
# what lets `owner` compute a code unconditionally: a code nobody asked for is an unset variable.
go build -trimpath -o "$WORK_DIR/totp" ./test/e2e/totp
TOTP_SECRET=""
totp() {
	[ -n "$TOTP_SECRET" ] || return 0
	HUBTASK_TOTP_SECRET="$TOTP_SECRET" "$WORK_DIR/totp"
}
# A code verifies once, and never again at or below the step it was accepted at - "a code that
# worked twice is a code somebody shoulder-read" (identity.md §8, VerifyTotp). A person meets that rule
# once a minute at most; a session that compresses their afternoon into thirty seconds meets it
# every time, because its second code falls inside the same window as its first. So a command
# that will be asked for a code waits for the next window first, which is what a person does by
# looking at their phone again. It cost this session two green runs to find out.
next_code_window() { sleep $((31 - $(date -u +%s) % 30)); }
admin() { HUBTASK_PROFILE="$ADMIN_PROFILE" "$WORK_DIR/hubctl" "$@"; }
owner() {
	HUBTASK_PROFILE="$OWNER_PROFILE" HUBTASK_PASSWORD="$OWNER_PASSWORD" \
		HUBTASK_TOTP="$(totp)" "$WORK_DIR/hubctl" "$@"
}

printf '%s\n' "$ADMIN_TOKEN" | admin auth login --url "$MULTI"

provisioned="$(admin --json admin tenant create --slug acme --name 'Acme' \
	--owner-email 'eva@acme.example' --owner-name 'Eva' --locale de --zone Europe/Berlin)"
ACME_ID="$(json_field id "$provisioned")"
OWNER_REDEMPTION="$(json_field owner_redemption_token "$provisioned")"
[ -n "$ACME_ID" ] && [ -n "$OWNER_REDEMPTION" ] ||
	{ echo "FAILED: provisioning answered '$provisioned'"; exit 1; }
# The workspace arrives furnished: a hub and an example collection, which is what the owner's
# first commands - and the backup below - have to work with.
expect_contains "admin tenant create" "$provisioned" '"default_hub_id"'

# The second workspace exists to be invisible. Nothing below it is about it, which is the point.
others="$(admin --json admin tenant create --slug others --name 'Others' \
	--owner-email 'sam@others.example')"
OTHERS_ID="$(json_field id "$others")"
[ -n "$OTHERS_ID" ] || { echo "FAILED: the second workspace was not provisioned: $others"; exit 1; }

# The control plane sees its rows - it is the one legitimate tenant enumerator, and this is the
# only place in the whole product where two workspaces appear in one answer.
tenants="$(admin admin tenant ls)"
expect_contains "admin tenant ls" "$tenants" "$ACME_ID"
expect_contains "admin tenant ls" "$tenants" "$OTHERS_ID"

echo "--- the owner sets a password, under a workspace that demands a second factor ---"
# Through curl, because the redemption is the one call made before there is anybody to sign in:
# every sign-in verb the client has starts from a password that already exists. --retry for the
# discipline the budget taught, even on a stack whose budget is untouched.
redeemed="$(curl -fsS --retry 5 --retry-delay 2 -X POST -H 'Content-Type: application/json' \
	-d "{\"token\":\"$OWNER_REDEMPTION\",\"password\":\"$OWNER_PASSWORD\"}" \
	"$MULTI/api/v1/auth/invitations:redeem")"
expect_contains "the redemption" "$redeemed" '"access_token"'

# The enforcement switch lives in the tenant's settings document and has no endpoint of its own
# (multi-tenancy.md §4's home for per-tenant knobs), so it is written the way the bootstrap
# credential is. What is being proved is the sign-in it produces, not the write.
multi_psql "UPDATE tenant SET settings = settings || '{\"require_admin_totp\": true}'::jsonb
            WHERE id = '$ACME_ID'" > /dev/null

# The password is right and the answer is still not a session: an administrator a tenant switch
# routes into enrolment gets a credential that can do nothing but finish the enrolment.
challenge="$(owner --json login --url "$MULTI" --email 'eva@acme.example' --tenant "$ACME_ID")"
expect_contains "login under enforcement" "$challenge" '"ENROLL"'
PENDING="$(json_field pending_token "$challenge")"
[ -n "$PENDING" ] || { echo "FAILED: the enforcement sign-in answered no credential: $challenge"; exit 1; }
expect_contains "auth status after an unfinished sign-in" \
	"$(owner --json auth status)" '"signed_in": false'

enrolment="$(owner --json mfa enroll --pending "$PENDING")"
TOTP_SECRET="$(json_field secret "$enrolment")"
[ -n "$TOTP_SECRET" ] || { echo "FAILED: the enrolment answered no secret: $enrolment"; exit 1; }
expect_contains "mfa enroll" "$enrolment" '"otpauth_uri"'
expect_contains "mfa enroll" "$enrolment" '"recovery_codes"'

# And the confirmation is where the sign-in finally lands, because by now both factors are proved.
owner mfa confirm --pending "$PENDING"
status="$(owner --json auth status)"
expect_contains "auth status" "$status" '"token_source": "session"'
expect_contains "auth status" "$status" '"signed_in": true'

# The session the person is holding, seen from the listing that exists to show it, and the walls
# the workspace is inside.
expect_contains "session ls" "$(owner session ls)" "true"
expect_contains "quota show" "$(owner quota show)" "items"

echo "--- and the second workspace, invisible ---"
# Never in a read of the first, and the control plane is not reachable from a session however
# privileged the person holding it - api-guidelines.md §7 seen from the other side.
expect_missing "container ls" "$(owner --json container ls)" "$OTHERS_ID"
set +e
reached="$(owner admin tenant ls 2>&1 >/dev/null)"
reached_code=$?
set -e
if [ "$reached_code" -eq 0 ]; then
	fail "the owner's session reached the control plane"
fi
expect_missing "the refusal" "$reached" "$OTHERS_ID"

echo "--- suspended, and back ---"
admin admin tenant suspend "$ACME_ID"
set +e
suspended="$(owner container ls 2>&1 >/dev/null)"
set -e
# The middleware flips on the very next request, and what the person reads is the catalogue's
# sentence rather than the code.
expect_contains "a suspended workspace" "$suspended" "suspended"
expect_missing "a suspended workspace" "$suspended" "{"
admin admin tenant resume "$ACME_ID"
expect_contains "the workspace after one write" "$(owner container ls)" "HUB"

echo "--- a third-party app, consented to and calling the API with what it was issued ---"
# The whole authorization code flow with PKCE, headless (identity.md §15.3). A public client, so
# there is no secret and the verifier is the whole of what the exchange proves - which is why the
# consent answers both halves and this is three commands rather than a browser.
registered="$(owner --json oauth client add --name 'the kanban board' --redirect "$REDIRECT_URI")"
APP_ID="$(json_field id "$registered")"
[ -n "$APP_ID" ] || { echo "FAILED: the app was not registered: $registered"; exit 1; }
expect_contains "oauth client ls" "$(owner oauth client ls)" "the kanban board"

consent="$(owner --json oauth authorize --client "$APP_ID" --redirect "$REDIRECT_URI" \
	--scope items:read,containers:read --state 'the-apps-own-state')"
APP_CODE="$(json_field code "$consent")"
APP_VERIFIER="$(json_field code_verifier "$consent")"
[ -n "$APP_CODE" ] && [ -n "$APP_VERIFIER" ] ||
	{ echo "FAILED: the consent answered no code: $consent"; exit 1; }
# The state comes back untouched, which is the app's own CSRF binding.
expect_contains "oauth authorize" "$consent" 'the-apps-own-state'

exchanged="$(owner --json oauth token --client "$APP_ID" --redirect "$REDIRECT_URI" \
	--code "$APP_CODE" --verifier "$APP_VERIFIER")"
APP_ACCESS="$(json_field access_token "$exchanged")"
[ -n "$APP_ACCESS" ] || { echo "FAILED: the exchange answered no pair: $exchanged"; exit 1; }

# The app's own call, with the app's own credential and nothing of the person's: a profile of its
# own, so that nothing here can be answered by the session in the owner's file.
app() {
	HUBTASK_PROFILE="$WORK_DIR/app.json" HUBTASK_URL="$MULTI" HUBTASK_TENANT="$ACME_ID" \
		HUBTASK_TOKEN="$APP_ACCESS" "$WORK_DIR/hubctl" "$@"
}
expect_contains "the app's own call" "$(app container ls)" "HUB"
# And bounded by exactly what was consented to: writing was never allowed, so it is refused with
# the sentence that names the scope it would need.
set +e
unallowed="$(app container create --type HUB --name 'not the apps to make' 2>&1 >/dev/null)"
unallowed_code=$?
set -e
if [ "$unallowed_code" -eq 0 ]; then
	fail "the app wrote with a credential that was only allowed to read"
fi
expect_contains "the app's bound" "$unallowed" "scope"

# The person's side of it: what they allowed, and withdrawing it. Immediate, like a revoked
# session's pair - which is what the grant's pair is.
grants="$(owner oauth grant ls)"
expect_contains "oauth grant ls" "$grants" "the kanban board"
GRANT_ID="$(printf '%s\n' "$grants" | first_id)"
if [ -n "$GRANT_ID" ]; then
	owner oauth grant revoke "$GRANT_ID"
	set +e
	withdrawn="$(app container ls 2>&1 >/dev/null)"
	withdrawn_code=$?
	set -e
	if [ "$withdrawn_code" -eq 0 ]; then
		fail "the app still worked after its grant was withdrawn"
	fi
fi

echo "--- a place for the workspace to write copies to ---"
# The target belongs to the workspace, which in provider operation is a decision the operator
# makes: `HUBTASK_BACKUP_TENANT_TARGETS` is off by default and this stack turns it on. It has to.
# An installation-wide target is invisible inside a workspace - `backup_target`'s policy is
# `tenant_id = current_tenant_id()`, and both the backup and the export open the target in the
# workspace's own scope - so with the switch off a workspace can name no target at all, and can
# therefore be neither backed up nor exported.
target="$(owner backup target add --name 'the workspace target' --kind LOCAL --config path=acme)"
ACME_TARGET="$(printf '%s\n' "$target" | first_id)"
[ -n "$ACME_TARGET" ] || { echo "FAILED: the workspace's target was not created: $target"; exit 1; }

backup="$(owner backup run --target "$ACME_TARGET" --follow --wait 5m)"
expect_contains "backup run" "$backup" "SUCCEEDED"
archives="$(owner backup ls --target "$ACME_TARGET")"
ACME_ARCHIVE="$(printf '%s\n' "$archives" | awk 'NR==2 {print $1}')"
[ -n "$ACME_ARCHIVE" ] || { echo "FAILED: nothing is lying at the workspace's target: $archives"; exit 1; }

echo "--- the destructive restore, through a real step-up ---"
# The round trip through a real step-up, and the last thing the owner's session can do -
# because the mode does not leave the credential that started it alive. REPLACE_TENANT empties the
# workspace's tables before it writes the archive's rows back, the accounts go with them, and the
# sessions and tokens cascade off the accounts; the archive carries no credentials to put back,
# because an archive never does (tenant-export.md §9). So the client is refused part-way through
# following its own job, and that refusal is the mode working rather than failing.
#
# Which is why the assertions are where they are: the step-up on standard error, and the run's own
# outcome from the database - the one place still readable once the credential that asked for it
# has ceased to exist.
next_code_window
set +e
owner --json restore run --target "$ACME_TARGET" --archive "$ACME_ARCHIVE" \
	--mode REPLACE_TENANT --tenant "$ACME_ID" --confirm 'Acme' --apply --wait 10m \
	> "$WORK_DIR/restore.out" 2> "$WORK_DIR/restore.err"
set -e

# Demanded and given: the client was refused for want of a proof, asked the authenticator, and
# sent the same request again. Without this line the mode would have run without proving anything,
# and nothing below it would be worth asserting - which is why it decides whether to.
if ! grep -qF "proved again" "$WORK_DIR/restore.err"; then
	fail "the step-up was not demanded and given: $(cat "$WORK_DIR/restore.err")"
else
	restore_row=""
	for _ in $(seq 1 90); do
		restore_row="$(multi_psql "SELECT status || '|' || mode || '|' || dry_run::text || '|' ||
		    (safety_backup_run_id IS NOT NULL)::text
		  FROM restore_run WHERE tenant_id = '$ACME_ID' AND mode = 'REPLACE_TENANT'
		  ORDER BY started_at DESC LIMIT 1")"
		case "$restore_row" in
			SUCCEEDED* | FAILED* | CANCELLED*) break ;;
		esac
		sleep 2
	done
	# Succeeded, in the destructive mode, for real, with the copy §8.3 step 4 takes before it.
	if [ "$restore_row" != "SUCCEEDED|REPLACE_TENANT|false|true" ]; then
		fail "the destructive restore ended as '$restore_row', want SUCCEEDED|REPLACE_TENANT|false|true"
		cat "$WORK_DIR/restore.err"
	fi

	# And the credential really did go with the workspace it replaced. This is the assertion the
	# section is named for: a mode that claimed to replace a workspace and left its sessions
	# standing would not have replaced it.
	set +e
	owner container ls > /dev/null 2>&1
	after_code=$?
	set -e
	if [ "$after_code" -eq 0 ]; then
		fail "the session survived a restore that replaced the workspace it belonged to"
	fi
	if [ "$(multi_psql "SELECT count(*) FROM session WHERE tenant_id = '$ACME_ID'")" != "0" ]; then
		fail "sessions of the replaced workspace are still standing"
	fi
fi

echo "--- the workspace, exported whole and read against its format document ---"
# No `--follow`: the job an export becomes belongs to the workspace, and the credential that asked
# for it belongs to the operator - so there is nothing here for this caller to poll. What says the
# archive is finished is the archive: `checksums.txt` is written last and is the commit point
# (tenant-export.md §3), which is what the loop below waits for.
accepted="$(admin admin tenant export "$ACME_ID" --target "$ACME_TARGET")"
expect_contains "admin tenant export" "$accepted" "JOB"

ARCHIVE_DIR=""
for _ in $(seq 1 90); do
	rm -rf "$WORK_DIR/archives"
	# Out of the volume and onto the host, because verifying an archive means reading its bytes:
	# the checksums are over what is stored, and a check made through the API would be the writer
	# marking its own work.
	multi_compose cp app:/var/lib/hubtask/backups "$WORK_DIR/archives" > /dev/null 2>&1 || true
	candidate="$(find "$WORK_DIR/archives" -type d -name "hubtask-export-$ACME_ID-*" | head -1)"
	if [ -n "$candidate" ] && [ -f "$candidate/checksums.txt" ]; then
		ARCHIVE_DIR="$candidate"
		break
	fi
	sleep 2
done

if [ -z "$ARCHIVE_DIR" ]; then
	fail "no committed export archive is lying at the target"
	find "$WORK_DIR/archives" -maxdepth 3 -type d 2>/dev/null || true
	multi_psql "SELECT id, kind, state, last_error FROM job ORDER BY created_at DESC LIMIT 5" || true
else
	# tenant-export.md §8, in the order the document gives. Step 2 is what `sha256sum -c` is: the
	# manifest lists `<sha256>  <path>` with two spaces, which is that tool's own format, and the
	# document says so rather than this script assuming it.
	sha_check() {
		if command -v sha256sum > /dev/null 2>&1; then
			(cd "$1" && sha256sum -c checksums.txt)
		else
			(cd "$1" && shasum -a 256 -c checksums.txt)
		fi
	}
	if ! sha_check "$ARCHIVE_DIR" > "$WORK_DIR/checksums.log" 2>&1; then
		fail "a member of the archive does not match its digest (§8.2)"
		cat "$WORK_DIR/checksums.log"
	else
		echo "the archive is committed and every member matches its digest"
	fi

	# Steps 3 to 5, which need arithmetic rather than a substring: the manifest's counts against
	# the line counts, the media against what is actually there, and the scope the format gives
	# teeth by omission - no record carries a tenant_id, so the archive has one workspace by
	# construction.
	if ! python3 scripts/verify-tenant-export.py "$ARCHIVE_DIR" "$ACME_ID"; then
		fail "the archive does not read as the format document describes it"
	fi

	# T-20 from the outside: the other workspace's identifier appears nowhere in the bytes.
	if grep -rqF "$OTHERS_ID" "$ARCHIVE_DIR"; then
		fail "the other workspace's identifier is in Acme's archive"
	fi
fi

# The stack goes now rather than at exit, so that a run which gets this far frees the ports and
# the volumes before the summary below decides what the exit code is.
multi_compose down -v --remove-orphans > /dev/null 2>&1 || true

if [ "$failures" -ne 0 ]; then
	echo
	echo "$failures check(s) failed"
	compose_in_place logs app --tail 80
	exit 1
fi

echo "hubctl: the end-to-end session is green against $IMAGE:$TAG"
