# ADR-0117 — Levels over three shapes, and products with options

**Status:** accepted · **Date:** 2026-11-26 · **Decided:** 2026-11-26, by the owner's release of the levels concept · **Supersedes in part:** [ADR-0006](./ADR-0006-generalized-workitem.md), its fixed list of levels; [ADR-0100](./ADR-0100-a-hub-level-in-the-navigation-and-one-content-tree.md), its consequence that pages and boards cannot move to another hub · **Extends:** [ADR-0109](./ADR-0109-a-product-switched-on-at-the-workspace-is-offered-to-hubs.md)

**Rule lives in:** [domain-model.md](../architecture/domain-model.md) §2, "The capability matrix"; [domain-model.md](../architecture/domain-model.md) §3.8, "Pages" (a note moves to another hub after a pre-check); [user-experience.md](../architecture/user-experience.md) §2.10, "Creating, ordering and moving in the sidebar" (*Move to…*)

## Context

An entry is one of three item types in a closed set: the enum `item_type`, the Go array and the
contract's `ItemType`. The subject document called them "a closed set of three that no workspace
configures", while the README, the website and arc42 called a new level "configuration, not a
migration". Teams need their own levels: an epic over stories, an initiative over epics across
teams, a phase that nests. Extending the enum rewrites the largest table under an exclusive lock
and gives every workspace the same levels.

A module was on or off for a hub as a whole, so a hub that wanted sprints took baselines and the
rest with them; and a page, a personal note and their versions were refused while Knowledge was
off, so a workspace that switched nothing on could not write anything down.

The full reasoning is the levels concept, [`docs/backlog/levels/README.md`](../backlog/levels/README.md).

## Decision

* **A level is a named row over one of three shapes.** The shapes are today's `TASK`,
  `WORK_PACKAGE` and `ACTIVITY` (*Work*, *Part*, *Step*); the enum stays and `type` keeps meaning
  the shape. A workspace names its own levels, a hub or a collection works with a ladder of one to
  eight of them, an entry nests up to twelve deep, and the three system levels are the default
  that a workspace changing nothing keeps.
* **A parent in another place** is one column of the child, `work_item.part_of_id`, to an entry of
  a strictly higher level in another collection or hub; it is never a tree parent and never a link
  of a seventh system type.
* **Lists and Notes are the base of every hub.** Eleven products stand on them, each with a core
  and options in a standard set, allowed per installation, plan and workspace and in use per hub,
  an option marked *collection* per collection (extending ADR-0109). Views are free in every
  collection.
* **Notes and boards move to another hub** through an operation with a pre-check that names what
  would change, as ADR-0100 decision 5 requires of any move.

## Consequences

* A semantic widening of API v1: an entry of type `TASK` may have a parent and one of type
  `WORK_PACKAGE` may stand alone; the structure setting keeps its old members (C-3) and gains
  `ladder[]`. Both are named in the release notes.
* Levels of a workspace's own wait for the release gate: an older binary could break the row's
  constraints, so a database that existed before the release has them with the following one.
* A hub that had a module on keeps every option of that product on, except that agents keep their
  policy.
* ADR-0006's guiding idea, one `WorkItem` with capability profiles, stands; only its list of
  levels is superseded.
