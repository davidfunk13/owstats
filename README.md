# owstats

Turns screenshots and recordings of your ranked Overwatch matches into stats, to help you see why you are losing. You add the files after you play. Nothing runs during a match.

**Status: early development.**

## Built with

- **API:** Go, standard library, pgx for Postgres
- **Web:** React, TypeScript, Vite, TanStack Query, Zod, Sass
- **Database:** Postgres 19, in Docker, goose for migrations
- **Tests:** Go `testing`, Vitest, React Testing Library
- **Linting and formatting:** golangci-lint, gofmt, ESLint, Prettier
- **Checks on commit:** Lefthook
- **Checks on push:** GitHub Actions, with govulncheck, pnpm audit and gitleaks
- **Package updates:** Dependabot, once a week

## Run it

You need Go 1.27, Node 24, pnpm, golangci-lint and Docker.

```sh
cp .env.example .env
```

Set two different passwords in `.env`. They end up in a URL, so stick to letters, numbers and dashes.

| Setting | Used by |
|---|---|
| `POSTGRES_PASSWORD` | `owstats_owner`, the database owner, used by migrations and tests |
| `API_DATABASE_PASSWORD` | `owstats_api`, the API's database user |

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

Open http://localhost:3000.

| Command | What it does |
|---|---|
| `make database` | Starts Postgres on port 5433 |
| `make migrate` | Runs new migrations |
| `make rollback` | Undoes the last migration |
| `make api` | Starts the database and the API on port 8000 |
| `make web` | Installs packages and starts the page on port 3000 |
| `make test` | Runs the server tests |

`docker compose down` stops the database and keeps the data. Add `--volumes` to wipe it. The passwords are set when the database is first created, so changing them later needs a wipe.

## Test and lint

The server tests need the database running and migrated.

```sh
make test
cd server
golangci-lint run
```

```sh
cd ../web
pnpm check
pnpm build
```

## Planned

- Sign in with an email link
- Game profiles
- Stats from screenshots
- Stats from recordings
- Trends across matches

Not affiliated with or endorsed by Blizzard Entertainment.
