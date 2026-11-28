---
id: UC-DOC-17
title: Announce news to a hub as a post
context: knowledge
actors: [PE-member, PE-admin]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-08]
state: partial
tasks: []
checked_by: [core/domain/model/knowledge/Post_test.go, core/application/service/knowledge/Posts_test.go, core/application/service/knowledge/FoundPosts_test.go, core/application/service/notification/RecordPost_test.go, test/integration/post_repository_test.go, test/integration/notification_test.go, apps/webapp/e2e/posts.test.mjs]
---

# Announce news to a hub as a post

## Goal

A writer of a hub tells its readers news as a post - a page with a date and an audience - published now or at a moment chosen, kept on top for a while if it matters, and never read by anybody who may not read the hub (work-surface concept E-15, B-1, B-3, B-6).

## Story

Before the release on Monday, the product lead writes the release note from its template on Friday, schedules it for Monday at nine and keeps it on top for a week. On Monday at nine it is there for everybody in the product hub; until then only the hub's writers saw it.

## How to check

1. A writer of the hub writes a post from one of its own templates (announcement, release note, monthly review, welcome) or empty, with the same editor, cover, icon and labels as a page, and publishes it now, schedules it for a day and time, or keeps it as a draft.
2. A scheduled post is seen by the hub's writers alone until its moment; at its moment it is published for its audience without anybody acting, dated at the moment asked.
3. *Feature until* keeps a post on top of the hub's posts until that date; after it, the post stands among the others by its date.
4. *Who sees it* is the hub's readers or those of them in up to 20 groups named; where every member of the workspace reads the hub, the hub's readers are offered as *Everyone in the workspace*. A person outside the audience neither lists the post, nor opens it or its page, nor finds it in a page search - it answers `posts.not_found` or `pages.not_found` as if it were not there.
5. A person follows a hub's posts or stops (an agent or a service account is refused, `posts.person_follows`); when a post asks for it, those of its audience who follow the hub's posts are told once it is published - nobody beyond the audience, and not the writer who published it.
6. Every door does the same (REST, MCP, `hubctl`): a requester who only raises requests and a person without READ on the hub are refused; a service account sees a post for the hub's readers but is in no audience; an agent sees no more than the person it acts for.
7. In the hub column a section *Posts* stands at its foot, newest first, the unread ones with a dot, three and then *N more*, the way to all posts where *Contents* has its own - *All posts* in ⋯ beside the count, *All* at the head on a phone - and *Write the first post* where there is none and the person may write; the hub's posts list narrows to unread, mine and - for writers - scheduled ones.
8. A hub that uses Posts and not the Wiki writes, schedules, publishes and lists its posts as above; Posts need the base's notes, not the Wiki.

## Where it ends

* The audience only narrows: it is the hub's readers, or those of them in the groups named. *Everyone in the workspace* is offered only where the hub itself is readable by every member of the workspace, and there it is the same set as the hub's readers. A post never reaches somebody without read access to its hub.
* A post belongs to one hub and is not moved to another; its page stays off the hub's page tree, the page search and the devices' offline copy, because its audience and moment are judged on the server.
* A published post keeps its publishing moment; a later change of its settings does not publish it again.
* Blog posts stay out of a wiki import (UC-IMP-06).

## Today

* Check 8: not met — the server holds Posts without the Wiki (levels concept, stage S3); the web app still offers posts only where Knowledge is on (`moduleroute.ts`), stage S10.
