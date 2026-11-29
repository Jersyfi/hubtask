---
id: UC-SVC-09
title: Approve or decline, with a reason
context: servicedesk
actors: [PE-handler, PE-requester]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-11, P-18]
state: partial
tasks: []
checked_by: [core/domain/model/servicedesk/Approval_test.go, core/application/service/servicedesk/Approvals_test.go, test/integration/service_desk_approval_test.go, core/application/service/notification/RecordApproval_test.go, apps/webapp/src/lib/servicedesk/approvals.test.ts, core/application/service/servicedesk/PortalApprovals_test.go, core/domain/model/integration/ChatLink_test.go, core/application/service/chatbot/Approvals_test.go, infrastructure/chatbot/Tell_test.go, presentation/worker/ChatApprovalCard_test.go, test/integration/chat_bot_test.go, apps/webapp/e2e/servicedeskwalk.test.mjs, apps/webapp/src/lib/portal/portal.test.ts, apps/webapp/e2e/portal-frame.test.mjs, core/application/service/setting/ModuleGate_test.go, core/application/service/servicedesk/ApprovalReminders_test.go]
---

# Approve or decline, with a reason

## Goal

Somebody asked for their yes finds what waits for them, approves or declines with a reason, and everybody who reads the entry sees who decided what, when and on which version of it.

## Story

Mehmet is the manager named on Jonas's laptop request. His list shows it waiting. He approves; the next level, finance, is asked. Anna of finance declines: "Over this quarter's budget." The request moves to *Declined*, and its trail names Mehmet's yes and Anna's no with her reason and the version of the request they saw.

## How to check

1. A person lists the approvals waiting for them: those whose current level counts them or names a role they hold there, oldest first, each with the entry's title and number.
2. They approve or decline at the current level; a decline without a reason is `approvals.reason_required`, a second answer at the level is `approvals.already_decided`, and somebody who is no approver is told the approval is not found.
3. An entry's readers read its approvals, each with its levels, the people counted, where it stands and its trail: who decided, for whom, when, why and on which version of the entry.
4. The people a level begins to count are told by mail that it waits for their yes, with a link to the app's *Waiting for your yes* that opens the app and signs nobody in (P-02); there they approve, or decline with a reason, and an entry's readers see its approvals and trail beside it.
5. A requester counted at a level finds what waits for their yes in the portal and approves or declines there, the entry's title shown and the team's entry not opened; being counted is what lets them, not a permission on the entry. It stands on top of the portal's start and in a tab of its own with its count (work-surface concept, PO-3).
6. A person links their chat account to a hub's chat bot on Matrix, Slack, Teams or Mattermost by a one-time code from the app said to the bot, `!link <code>`; a level that begins counting them then posts them a card there - the entry's title only where they alone read it, and the approval's reference - and they approve with `!approve <ref>` or decline with `!decline <ref> <reason>` there as themselves, the decision and its trail with the entry's version as in the app; a decline without a reason is refused, an unlinked chat account or somebody who is no approver decides nothing and is told nothing about the approval.
7. In a hub that uses Workflows' option *Approvals* and not the Service desk, a person lists, approves and declines the approvals waiting for them as above, in the app and by mail; the portal's part needs the Service desk.

## Where it ends

* The portal shows what waits for the reader's yes and the trail of those approvals; it opens no entry of the team's.
* Chat decides by command; a platform's own buttons on the card are not built.

## Today

* Check 7: not met — the web app still lists approvals only where the Service desk is on, levels concept stage S9.
