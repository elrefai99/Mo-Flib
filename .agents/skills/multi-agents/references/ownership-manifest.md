# Ownership manifest

Rule: every file or directory has exactly one owner. Shared files have one
owner; everyone else files a request.

| Path / glob | Owner | Notes |
|---|---|---|
| contract.md, docs/adr/** | A1 | |
| src/api/**, src/middleware/** | A2 | |
| src/ui/**, src/client/** | A3 | |
| db/migrations/**, src/cache/**, src/jobs/** | A4 | |
| tests/**, fixtures/** | A5 | |
| package.json, routing/DI root | (pick one) | others send change requests |

Pre-launch check: no path matches two rows.
