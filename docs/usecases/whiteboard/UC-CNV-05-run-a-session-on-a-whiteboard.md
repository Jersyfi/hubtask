---
id: UC-CNV-05
title: Run a session on a whiteboard
context: whiteboard
actors: [PE-member]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-01, P-05, P-18]
state: partial
tasks: []
checked_by: [packages/whiteboard/test/tools.test.ts, apps/webapp/src/lib/data/whiteboards.test.ts, apps/webapp/src/lib/whiteboards/peers.test.ts, presentation/realtime/Handler_test.go, apps/webapp/e2e/whiteboardpeers.test.mjs, packages/editor/test/live.test.ts, apps/webapp/e2e/whiteboardwork.test.mjs, packages/whiteboard/test/facilitation.test.ts, apps/webapp/src/lib/whiteboards/store/votes.test.ts, apps/webapp/src/lib/whiteboards/store/cover.test.ts, apps/webapp/src/lib/whiteboards/store/present.test.ts, apps/webapp/src/lib/whiteboards/stage/render/trail.test.ts, apps/webapp/src/lib/whiteboards/store/sound.test.ts, apps/webapp/e2e/whiteboardsession.test.mjs, apps/webapp/e2e/pagewhiteboard.test.mjs, core/application/service/whiteboard/Cover_test.go, infrastructure/postgres/WhiteboardScene_test.go, apps/webapp/src/lib/whiteboards/store/livescene.test.ts]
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
5. Votes and the timer are Whiteboards' option *Sessions*, not in the standard set: where a hub does not use it, the board offers no vote and no timer, and cursors and the list of who is there (check 3) stay.
6. A vote started with *show at the end* (on by default) shows each person only their own votes
   and how many people voted until it ends, and everyone's at the end.
7. Whoever may write the board switches private mode on: from then each person's new notes show
   their words to that person only and are covered for everyone else, until *Reveal*; the pane
   says the words are in the live board every participant holds.
8. *Present* shows the board without its chrome, frame by frame in the frames' order, stepped with
   the arrows and the space bar, with a counter; Esc ends it, and the pointer leaves a short
   trail everyone sees.
9. *Bring everyone to me* makes every participant's board follow the caller until they move it.
10. The timer plays a short sound when the time is up, which each person can mute.

## Where it ends

* No visitors by link, reactions or polls - the research's *Should* and *Later* rows. Private mode
  is a courtesy of the screen, not a secret.
* Votes and the timer live with the board's live drawing, not in its saved objects or its history.

## Today

* Check 5: not met — the web app offers votes and the timer whether or not *Sessions* is in use; the server cannot hold the option (`known-traps.md`).
