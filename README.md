muh website [pedrobinotto.xyz](https://www.pedrobinotto.xyz/)

## Build

### Requirements

- [Tailwind CSS (v3\*)](https://v3.tailwindcss.com/);
- [sqlc](https://sqlc.dev/);
- [templ](https://templ.guide/);
- [air](https://github.com/air-verse/air) (live reloading);
- make;
- go;

The `sqlc`, `templ` and `air` packages can be installed directly via Go (recommended):

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/a-h/templ/cmd/templ@latest
go install github.com/air-verse/air@latest
```

The TailwindCSS CLI (MUST be 3.X.X; the Docker build uses v3.4.16) tool can be installed via the [Node Package Manager](https://tailwindcss.com/docs/installation/tailwind-cli) (_ewwww_) or [as a standalone binary](https://tailwindcss.com/blog/standalone-cli):

```bash
# v3.4.16 Latest v3 release as of writing
curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v3.4.16/tailwindcss-linux-x64
chmod +x tailwindcss-linux-x64
mv tailwindcss-linux-x64 /opt/tailwindcss # assuming /opt is in your $PATH
```

## Configuration

All configuration is done via `.env`; an example file can be found in `.env.example`

```bash
DB_HOST=website-db
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=app_db
DB_PORT=5432
# Optional
# SITE_URL=https://pedrobinotto.xyz      # base URL used in /sitemap.xml
# APP_IMAGE=pedrobinotto/website:dev     # image used by `docker compose`
```

## Execution

Run it natively:

```bash
# Builds the binary
make build
# Creates and migrates the database containers for the app
docker compose up -d migrate
# Runs app with `air` (live reload) for development
make start
```

Run it in a container:

```bash
docker compose up -d
```

Both will run on port 8080 by default.

## Blog

Posts live in the `blog` table. `url` is the post's slug (served at `/blog/{url}`)
and `body` is Markdown, rendered with [goldmark](https://github.com/yuin/goldmark)
(GitHub-flavoured; raw HTML is not rendered). Images go under `static/` and are
referenced with plain Markdown, e.g. `![figure](/static/blog/my-post/figure.png)`.
Tags work the same way: `tag.url` is the slug served at `/tags/{url}`.

`/blogs` and `/tags/{url}` load 10 posts at a time and fetch more with HTMX as you
scroll. `/sitemap.xml` is generated on request and includes every post.

The mock posts seeded by `20250410215907_insert` use negative IDs so they never
clash with real posts; migrating that step down removes only them.

### TODO:

- [x] Automate `sitemap.xml` generation;
- [x] `/blog/{X}` route;
- [ ] setup blogs repo + CI actions to sync Markdown posts into the DB;

---

