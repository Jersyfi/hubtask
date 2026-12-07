# The local demo

1. Build it fresh on the pushed head: a new database, a newly built server and web app, and every
   workspace seeded again (`make demo` makes one workspace). Seed through the real templates on a
   fresh installation, never through rows made by hand. The seed has no refused write.
2. Seed several workspaces, each configured differently, with realistic content for each way of
   working and each use case the concept touches: for example an iterative team, a portfolio, a
   classic project, an empty first start, and a large workspace with every product.
3. Provide roles to switch: the owner, an administrator with another language, and a member
   without the right to shape. Give the e-mail pattern and the one demo password in the
   conversation only. The password lives in a file outside the repository, which briefs name.
4. Click through it yourself before you present it: sign in to several workspaces and follow the
   owner's last reported steps. Verify motion with Playwright where the browser at hand renders no
   animation frames.
5. Present it (`owner-messages.md`, "Demo presentation") and leave it running until the owner
   answers.
6. After every round, rebuild and seed again, and repeat your own walk of the steps the owner
   reported.
