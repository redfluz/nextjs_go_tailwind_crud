# Redflux Admin

Redflux Admin is a Next.js and React application styled with Tailwind CSS, backed by Go and MySQL. The React screens are organized in `app/pages/` and reused by the Next.js routes in `app/`. The Go backend is part of this project and keeps the existing feature-based layers: routes, handlers, services, repositories, and models.

This project does not depend on the separate Laravel CRUD sample or the separate Go sample project.

## Project structure

```text
app/
  api/[...path]/route.go       Next.js native Go API entry point
  components/                  Shared navigation and UI
  lib/                         API client, types, and Laravel-compatible helpers
  pages/                       React page implementations
  users/, roles/, pages/, ...  Next.js routes that load and render those pages
go/
  api/                         API handler wired into the Next.js Go route
  cmd/migrate/                 Versioned database migrations
  cmd/seed/                    Demo accounts and starting data
  cmd/realtime/                Separate WebSocket server
  internal/apps/               Feature routes, handlers, services, repositories
  internal/models/              Shared data models
storage/messages/              Private uploaded message attachments
```

## Requirements

- Node.js supported by the installed Next.js release
- Go 1.25 or newer
- MySQL 8 or a compatible MySQL server

Next.js uses its experimental native Go route support for `/api/...`. The separate realtime server handles WebSocket upgrades, which the Next.js native route runtime does not handle.

## Local setup

1. Start MySQL and create the database:

   ```sql
   CREATE DATABASE nextjs_admin CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

2. Copy `.env.example` to `.env`. Set the database connection values and replace `APP_KEY` with a long random value. Keep `.env` private.

3. From the project root, apply migrations and optionally seed the demo data:

   ```sh
   go run ./go/cmd/migrate up
   go run ./go/cmd/seed
   ```

   Migrations are versioned under `go/internal/apps/db/migrations/`. The seed command can be run again safely; it does not reset existing passwords or data.

4. Install JavaScript dependencies without creating or updating a package lock file:

   ```sh
   npm install --package-lock=false
   ```

5. For local development, start Next.js in one terminal:

   ```sh
   npm run dev
   ```

6. Start the realtime server in another terminal, also from the project root:

   ```sh
   go run ./go/cmd/realtime
   ```

7. Open [http://localhost:3000](http://localhost:3000).

For a local production run, build the app and then start it:

```sh
npm run build
npm start
```

Keep the realtime server running in a separate terminal with either command. `npm start` serves the production build; it does not build the app or start the realtime server.

The native Go API is served through Next.js at `/api/...`; it is not a separately started API process. The realtime server listens on port `8081` by default.

The `admin_session` cookie is marked `Secure` only when the request arrives over HTTPS (`Request.TLS`, or `X-Forwarded-Proto: https` behind a proxy). Browsers such as Safari refuse to store `Secure` cookies on plain HTTP, so if you run behind a TLS-terminating proxy, forward the original scheme.

## Demo accounts

After seeding, these local demo accounts use the password `password`:

| Role | Email |
| --- | --- |
| Administrator | `admin@example.com` |
| Content manager | `manager@example.com` |
| Read only | `viewer@example.com` |

Use demo credentials only in local development. Change them before exposing an instance outside your machine.

## Environment settings

`.env.example` lists the required database and session settings. Optional settings:

| Variable | Default | Purpose |
| --- | --- | --- |
| `REALTIME_ADDR` | `:8081` | WebSocket listener address |
| `REALTIME_ALLOWED_ORIGINS` | `localhost:3000,127.0.0.1:3000` | Comma-separated browser origins allowed to connect |
| `MESSAGE_UPLOAD_DIR` | `storage/messages` | Private message attachment directory |
| `NEXT_PUBLIC_REALTIME_URL` | Derived from the current host, port `8081` | WebSocket server URL when it runs at a different address |

If Next.js uses a different port, add its browser origin (for example, `localhost:3001`) to `REALTIME_ALLOWED_ORIGINS`, then restart the realtime server. Both servers need the same database settings and `APP_KEY`.

## Messages and realtime updates

Messages are sent and stored through the Go HTTP API. The separate WebSocket server watches the shared database and delivers new messages, conversation deletion events, unread counts, and a selectable list of unread messages. The Messages navigation badge opens that list; each item links to the sender’s conversation and message.

Images, PDFs, Office documents, and ZIP files up to 10 MB are stored under `storage/messages/` by default. Attachments are served only to the sender and recipient. Do not commit uploaded files or `.env` values.

## PDF exports

The Users page's **Print PDF** button downloads `GET /api/users/export/pdf`, a PDF of the user directory generated by the Go API with `github.com/go-pdf/fpdf`. The endpoint uses the same `/users` read permission as the users list and returns the file as an attachment.

## Database commands

```sh
go run ./go/cmd/migrate up
go run ./go/cmd/seed
```

The migration command records applied versions in `schema_migrations`. Starting the API does not apply migrations automatically.
