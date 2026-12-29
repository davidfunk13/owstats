# owstats

Turns screenshots and recordings of your ranked Overwatch matches into stats, to help you see why you are losing. You add the files after you play. Nothing runs during a match.

**Status: early development.** The web page and API run and talk to each other. No features yet.

## Built with

- **API:** Go, standard library, pgx for Postgres
- **Web:** React, TypeScript, Vite, TanStack Query
- **Database:** Postgres 19, in Docker
- **Tests:** Go `testing`, Vitest
- **Linting and formatting:** golangci-lint, gofmt, ESLint, Prettier
- **Checks on commit:** Lefthook
- **Checks on push:** GitHub Actions, with govulncheck, pnpm audit and gitleaks
- **Package updates:** Dependabot, once a week

## Run it

You need Go 1.27, Node 24, pnpm, golangci-lint and Docker.

Make your own settings file:

```sh
cp .env.example .env
```

Open `.env` and pick two different passwords, using only letters, numbers and dashes:

| Setting | What it is for |
|---|---|
| `POSTGRES_PASSWORD` | The database owner, `owstats_owner`. Full control. Used to set up and change the database, never by the API. |
| `API_DATABASE_PASSWORD` | The API's own login, `owstats_api`. Limited: it cannot create tables or skip the row rules. |

`DATABASE_URL` is the address the API connects to. It fills in the API password by itself, so leave it as it is.

Nothing starts until both passwords are set. Git ignores `.env`, so they stay out of the repo.

Start the database on port 5433:

```sh
docker compose up -d --wait
```

`docker compose down` stops it and keeps the data. Add `--volumes` to wipe it. The passwords are set when the database is first created, so changing them later needs a wipe.

Start the API on port 8000:

```sh
cd server
set -a; source ../.env; set +a
go run ./cmd/api
```

In a second terminal, start the web page on port 3000:

```sh
cd web
pnpm install
pnpm dev
```

Open http://localhost:3000. It should say "Server is up".

## Check it

`pnpm install` also turns on the commit check, which lints and type-checks the side you changed.

The server tests need the database running and `DATABASE_URL` set, as above.

```sh
cd server
golangci-lint run
go test -race ./...
```

```sh
cd web
pnpm check
pnpm build
```

## Progress

- [x] API with a health check that covers the database
- [x] Web page that shows whether the API is up
- [x] API connected to a database
- [ ] Sign in with an email link
- [ ] Game profiles
- [ ] Read stats from screenshots
- [ ] Read stats from recordings
- [ ] Trends across matches

Not affiliated with or endorsed by Blizzard Entertainment.
