---
id: UC-INS-03
title: Get back into an installation nobody can run
context: admin
actors: [PE-operator, PE-selfhoster]
deployments: [D1, D4, D5, D6, D7]
serves: [P-08, P-09, P-11]
state: verified
tasks: [SC-04]
checked_by: [cmd/server/Operator_test.go, cmd/server/Workspace_test.go, core/application/service/admin/GrantOwnerFromMachine_test.go, test/integration/workspace_owner_grant_test.go, core/application/service/admin/RestoreOperator_test.go, core/application/service/admin/OperatorsFromEnvironment_test.go, core/application/service/identity/AuthenticateRegister_test.go, test/integration/first_start_test.go, docs/evidence/SC-04-2026-10-12.md]
---

# Get back into an installation nobody can run

## Goal

When no operator is left — the register is empty on an installation with several workspaces, the
only operator left the company, an upgrade predates the register — the person with access to the
machine restores an operator with one documented command, and nobody else can.

## Story

On the machine: `hubtask operator add --workspace demo --email jerome@example.eu`. The binary uses
the database connection the server already has, adds the entry, writes it into the instance journal
as done from the machine, and says so. The person signs in, opens *Installation*, and is in.

Where the workspace itself is locked — a household's only workspace suspended or set for deletion,
so the operator's own sign-in is refused — `hubtask workspace cancel-deletion --workspace demo` and
`hubtask workspace resume --workspace demo` bring it back first, the same acts as *Cancel deletion*
and *Resume* ([UC-INS-08](UC-INS-08-suspend-resume-and-delete-a-workspace.md)), recorded as the
machine's.

Where the workspace has no owner who counts — its only owner's erasure was applied — `hubtask
workspace grant-owner --workspace demo --email mia@example.com` makes Mia, an active member, its
owner, recorded as the machine's.

## How to check

1. The command exists in the server binary (not `hubctl`), needs only the server's own
   configuration, and names the account by workspace and address.
2. It adds the account to the register, records it in the instance journal, and prints what it did.
3. It refuses an address that matches no account, without saying anything about other workspaces.
4. The health report says when an installation with more than one workspace has an empty register,
   and names this command.
5. A token with an administrative scope held by an account outside the register is refused with a
   sentence that says the register is the reason, not with a generic scope refusal.
6. Where a workspace has no owner who counts, `hubtask workspace grant-owner --workspace <short
   name> --email <address>` makes one of its active members its owner, records it in the
   workspace's trail and the instance journal as the machine's, and refuses while the workspace
   still has an owner who counts.

## Where it ends

* No web route for this: whoever can reach the machine can run it; nobody else should be able to.
* Not a replacement for UC-INS-01 or UC-INS-02 — it is the way back when those were skipped.
* The machine names an owner only among the workspace's own active members, never an account of
  another workspace or a new one, and never while an owner who counts remains.
