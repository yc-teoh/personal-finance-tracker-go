# Coding agent guide

Read the relevant code before making changes, follow existing patterns where appropriate, and keep changes focused on the request. Check existing callers and response shapes before changing an API contract.

## Project structure

- `backend/` contains the Go API. Routes are in `main.go`, handlers in `controllers/`, shared logic in `helpers/`, authentication in `middlewares/`, and database types in `models/`.
- `backend/migrations/` contains Goose SQL migrations.
- `frontend/` contains the Next.js application. Follow `frontend/AGENTS.md` when working there.

## Development

- For user-specific API routes, use the existing authentication middleware and scope database operations to the current user, including records reached through associations.
- Validate inputs, handle database errors, and keep passwords and tokens out of responses and logs.
- For all current and future financial records, including accounts, transactions, and spending categories, removal must retain the row and set its `status` to `inactive` or an equivalent inactive state. Apply this regardless of the HTTP method used. Exclude inactive records from normal queries unless the requested behavior explicitly requires them. Define how removal affects related records when implementing that behavior. Ask for clarification if the effect on related records is unclear.
- When changing the schema, update the relevant models and add a Goose migration with an appropriate rollback. Store monetary values in integer cents, consistent with the existing transaction model.
- Add or update focused tests when the behavior warrants them. Run checks relevant to the change; common commands are `go test ./...` and `go vet ./...` from `backend/`, and `npm run lint` and `npm run build` from `frontend/`.
- Report what changed, the checks performed, and any relevant limitations or checks that could not be run.
