# owstats

Turns screenshots and recordings of your ranked Overwatch matches into stats, to help you see why you are losing. You add the files after you play. Nothing runs during a match.

**Status: early development.** The web page and API run and talk to each other. No features yet.

## Built with

- **API:** Go, standard library only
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

Open `.env` and pick a database password. Nothing starts until it is set. Git ignores `.env`, so it stays out of the repo.

Start the database on port 5433:

```sh
docker compose up -d --wait
```

`docker compose down` stops it and keeps the data. Add `--volumes` to wipe it.

Start the API on port 8000:

```sh
cd server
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

- [x] API with a health check
- [x] Web page that shows whether the API is up
- [ ] Database
- [ ] Sign in with an email link
- [ ] Game profiles
- [ ] Read stats from screenshots
- [ ] Read stats from recordings
- [ ] Trends across matches

Not affiliated with or endorsed by Blizzard Entertainment.
