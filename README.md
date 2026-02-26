# Gator CLI

Gator is a small RSS feed aggregator CLI. It lets you register/login a user, add and follow feeds, list what you follow, and run a background-style fetch loop to collect posts.

## Requirements

- Go: Install Go (1.20+ recommended). Verify with `go version`.
- Postgres: A running PostgreSQL instance you can connect to.

## Install

From the repository root, install the CLI to your `GOBIN` (or `$GOPATH/bin`):

```sh
go install .
```

Notes:
- Ensure `GOBIN` is in your `PATH` so you can run the binary directly.
- Depending on your environment/module path, the installed binary name may reflect the module directory. If in doubt, you can also build a local binary explicitly: `go build -o gator .` and run it as `./gator`.

## Database Setup

This project uses goose-compatible migration files in `sql/schema`.

### Option A — goose (recommended)

- Install goose:

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
```

- Run all migrations:

```sh
goose -dir sql/schema postgres "<postgres_connection_url>" up
# Example
goose -dir sql/schema postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" up
```

- If the database does not exist yet, create it first:

```sh
createdb gator
```

### Option B — psql (manual)

- Create a database (example):

```sh
createdb gator
```

- Apply the SQL files in order:

```sh
psql -d gator -f sql/schema/001_users.sql
psql -d gator -f sql/schema/002_feeds.sql
psql -d gator -f sql/schema/003_feed_follows.sql
psql -d gator -f sql/schema/004_add_last_fetched_at.sql
psql -d gator -f sql/schema/005_posts.sql
```

## Configuration

Gator reads config from `~/.gatorconfig.json`. Create this file with your Postgres connection URL and (optionally) the current user:

Example `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Fields:
- `db_url`: Standard Postgres connection string.
- `current_user_name`: The currently logged-in username. You can leave this blank and set it via `login` later.

## Usage

Once installed and configured, run the CLI via the installed binary (e.g., `gator`) or a locally built one (`./gator`). The general pattern is:

- `gator <command> [args...]`

## Common Commands

- `register <name>`: Create a new user and set it as current.
  - Example: `gator register alice`

- `login <name>`: Switch the current user to an existing one.
  - Example: `gator login alice`

- `users`: List all users, marking the current one.
  - Example: `gator users`

- `addfeed <name> <url>`: Add a feed and auto-follow it (requires a logged-in user).
  - Example: `gator addfeed golang https://go.dev/blog/feed.atom`

- `feeds`: List all feeds with their owners.
  - Example: `gator feeds`

- `follow <feed_url>`: Follow an existing feed by URL (requires a logged-in user).
  - Example: `gator follow https://go.dev/blog/feed.atom`

- `following`: List feeds the current user follows.
  - Example: `gator following`

- `unfollow <feed_url>`: Unfollow a feed by URL (requires a logged-in user).
  - Example: `gator unfollow https://go.dev/blog/feed.atom`

- `agg <duration>`: Continuously fetch new posts on an interval (e.g., `10s`, `1m`).
  - Example: `gator agg 1m`

- `reset`: Danger! Deletes all users (and cascades related rows) from the database.
  - Example: `gator reset`

## Tips

- If `go install .` doesn’t place a `gator` binary on your `PATH`, use `go build -o gator .` and run `./gator` from the repo.
- Ensure the Postgres URL in `~/.gatorconfig.json` points to a database with the schema applied.
- Some commands require a current user; use `register` or `login` first.
