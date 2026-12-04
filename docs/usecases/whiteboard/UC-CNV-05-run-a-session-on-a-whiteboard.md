---
id: UC-CNV-05
title: Run a session on a whiteboard
context: whiteboard
actors: [PE-member]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-01, P-05, P-18]
state: partial
tasks: []
checked_by: [packages/whiteboard/test/tools.test.ts, apps/webapp/src/lib/data/whiteboards.test.ts, apps/webapp/src/lib/whiteboards/peers.test.ts, presentation/realtime/Handler_test.go, apps/webapp/e2e/whiteboardpeers.test.mjs, apps/webapp/e2e/whiteboardwork.test.mjs, packages/whiteboard/test/facilitation.test.ts, apps/webapp/src/lib/whiteboards/store/votes.test.ts, apps/webapp/src/lib/whiteboards/store/cover.test.ts, apps/webapp/src/lib/whiteboards/store/present.test.ts, apps/webapp/src/lib/whiteboards/store/sound.test.ts, apps/webapp/e2e/whiteboardsession.test.mjs, apps/webapp/e2e/pagewhiteboard.test.mjs, core/application/service/whiteboard/Cover_test.go, infrastructure/postgres/WhiteboardScene_test.go]
---

# Run a session on a whiteboard

## Goal

A facilitator runs a workshop on a board: the participants see each other, can be brought to the same place, vote on the notes - openly or anonymously - and work against a timer everyone sees.

## Story

Bert opens the retro board; the cursors of Anna and Carla move across it with their names. He follows Anna while she walks through the frames, then starts an anonymous vote with three votes each and a five-minute timer. When the time is up, the three notes with the most votes are on top of the results, and nobody can tell who voted for what.

## How to check

1. Whoever may write the board starts a vote with a number of votes for each person, open or anonymous; each person gives at most that many votes, several on one object if they like, and takes one back; the board shows each object's votes and how many people voted, most votes first; an anonymous vote keeps no person's account with their votes; a vote ended takes no more votes and keeps its results until the next starts or they are cleared.
2. Whoever may write the board starts a timer every participant sees count down; it pauses, goes on and stops for everyone, and says when the time is up.
3. Everyone on the board - a reader as well - sees the others' cursors with their names and the list of who is there, and may follow one person's view until they move the board themselves.
4. A running timer stands as one bar at the top centre of the board, where whoever may write the board adds a minute.
5. A vote started with *show at the end* (on by default) shows each person only their own votes
   and how many people voted until it ends, and everyone's at the end.
6. Whoever may write the board switches private mode on: from then each person's new notes show
   their words to that person only and are covered for everyone else, until *Reveal*; the pane
   says the words are in the live board every participant holds.
7. *Present* shows the board without its chrome, frame by frame in the frames' order, stepped with
   the arrows and the space bar, with a counter; Esc ends it, and the pointer leaves a short
   trail everyone sees.
8. *Bring everyone to me* makes every participant's board follow the caller until they move it.
9. The timer plays a short sound when the time is up, which each person can mute.

## Where it ends

* No visitors by link, reactions or polls - the research's *Should* and *Later* rows. Private mode
  is a courtesy of the screen, not a secret.
* Votes and the timer live with the board's live drawing, not in its saved objects or its history.

## Today

* Check 1: not met — not re-walked since the whiteboard concept's stage G changed the pane and the bar; `facilitation.test.ts` and the walks from before stand, no walk shows it on stage G's screen.
* Check 2: not met — not re-walked since stage G; `whiteboardpeers` from before stands.
* Check 3: not met — not re-walked since stage G; `whiteboardpeers` from before stands.
* Check 6: not met — the board, the embed, the clipboard, a duplicate and the SVG export are walked (`whiteboardsession`, `pagewhiteboard`); the list view, the CSV and the package under private mode are proven by unit tests only (`cover.test.ts`), and the boards' home line of a comment on a covered note by none.
