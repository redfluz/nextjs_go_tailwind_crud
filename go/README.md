# Go API for Next.js

This code is compiled into the Next.js application through the experimental Go Route Handler convention. It follows the same separation as the earlier Go CRUD project: HTTP route wiring, handlers, services, repositories, models, configuration, and database setup.

```text
app/api/[...path]/route.go
go/internal/apps/route
go/internal/apps/handler
go/internal/apps/service
go/internal/apps/repository
go/internal/apps/realtime/{handler,route}
go/internal/models
go/internal/apps/config
go/internal/apps/db
go/cmd/realtime
```

The API provides authentication/session, users, roles, pages, page permissions, activity, profile updates, and direct messages. API startup only connects to MySQL; it does not create or change tables.

Create the database first, configure the project `.env`, then apply migrations and optional demo data from the project root:

```sh
go run ./go/cmd/migrate up
go run ./go/cmd/seed
```

Numbered SQL files are embedded from `go/internal/apps/db/migrations/` and tracked in `schema_migrations`.

WebSocket upgrades run in a separate Go process because the Next.js native route runtime does not accept upgrades. The realtime feature has its own handler and route, and uses the existing message service and repository. It checks the same signed session cookie and polls MySQL for new messages and conversation-deleted events every 750 ms. The HTTP API remains responsible for sending and storing messages. Attachments are private files under `storage/messages/`; `MESSAGE_UPLOAD_DIR` can change that location.

Run the realtime server in a second terminal from the project root:

```sh
go run ./go/cmd/realtime
```

The `github.com/coder/websocket` dependency is in the root `go.mod`. The server listens on `:8081` by default; configure `REALTIME_ADDR`, `REALTIME_ALLOWED_ORIGINS`, and the shared database/session environment values as needed.
