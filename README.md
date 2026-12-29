# owstats

Turns screenshots and recordings of your ranked Overwatch matches into stats, to help you see why you are losing. You add the files after you play. Nothing runs during a match.

**Status: early development.** The web page and API run and talk to each other. No features yet.

## Built with

- **API:** Go, standard library, pgx for Postgres
- **Web:** React, TypeScript, Vite, TanStack Query
- **Database:** Postgres 19, in Docker, goose for migrations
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

The two addresses below them fill in the passwords by themselves, so leave them as they are. The API is only given `DATABASE_URL`, and the migrations only `OWNER_DATABASE_URL`.

Nothing starts until both passwords are set. Git ignores `.env`, so they stay out of the repo.

Start the database and create the tables:

```sh
make database
make migrate
```

Then start the API and the web page, each in its own terminal:

```sh
make api
```

```sh
make web
```

Open http://localhost:3000. It should say "Server is up".

| Command | What it does |
|---|---|
| `make database` | Starts Postgres on port 5433 |
| `make migrate` | Runs the new files in `server/internal/migrations` |
| `make rollback` | Undoes the last one |
| `make api` | Starts the API on port 8000 |
| `make web` | Installs packages and starts the page on port 3000 |
| `make test` | Runs the server tests. The database must be running with its tables |

`docker compose down` stops the database and keeps the data. Add `--volumes` to wipe it. The passwords are set when the database is first created, so changing them later needs a wipe.

## Check it

`pnpm install` also turns on the commit check, which lints and type-checks the side you changed.

```sh
make test
cd server
golangci-lint run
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
