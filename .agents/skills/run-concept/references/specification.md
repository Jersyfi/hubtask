# Preparing the build before the owner's release

Wherever the concept reaches, the system is analysed completely before the concept's release.
No question arises during the build, and the build leaves nothing out.

Four read-only analyses run in parallel, each reading the code, the migrations, `api/openapi.yaml`
and the subject documents: the data; the contract and the doors; the application, the clients and
security; and the detailed catalogue or model, where the concept has one.

A writer then turns them into `docs/backlog/<topic>/specification/`:

| File | Holds |
|---|---|
| `README.md` | the index, the choices made, the open items, and the traceability from concept section and use-case check to specification, stage and test |
| `data.md` | each table today and as targeted, the DDL, the migrations per table with the argument for rolling updates, backfills, an index per new query, row-level security, budgets, export, retention and erasure |
| `contract.md` | each operation with its OpenAPI excerpt, rights, gate, problem codes with their messages in every locale, events, the other doors and sync, and a compatibility list (nothing renamed or removed) |
| `application.md` | domain types, use cases, how each gate resolves, findings in today's code |
| `clients.md` | each component against its mockup scene, stores, locale keys, the offline replica, walks per check |
| `security-performance.md` | each leak and its defence, budgets against the service objectives |
| `build.md` | the stages in order, what each delivers and its checkpoint |

A fresh reviewer then reads the concept and the specification against the code. Every finding is
decided and written in, and the fixes are reviewed again.
