# Awoofle Plan: Phase 1 (Project setup)

The step-by-step plan for Phase 1 of [ROADMAP.md](ROADMAP.md). At the end of Phase 1, Awoofle is online on Vercel, the Go backend answers requests, it can talk to the Neon database, the tables exist, and a test file can be uploaded to Cloudflare R2. There are no accounts, posts or pages beyond the landing page yet; those are Phases 2–4.

## What we're building on

| Part | Choice |
|---|---|
| Pages | Plain HTML/CSS/JS. The landing page (`index.html`) stays as it is |
| Backend | Go, running as a Vercel function |
| Database | Neon (free Postgres) |
| Photos and videos | Cloudflare R2 |
| Hosting | Vercel, free Hobby plan |

## Folder layout

```
/
├── index.html            landing page (unchanged)
├── logo/                 (unchanged)
├── api/
│   └── index.go          the one Vercel function: hands every /api/... request to the router
├── pkg/                  (not internal/: Vercel builds the function from outside our module, and Go forbids that from importing internal/)
│   ├── router/           decides which code handles which path (/api/health, ...)
│   ├── db/               connects to Neon
│   └── storage/          makes one-time R2 upload links
├── cmd/
│   └── dev/main.go       local test server: the landing page + the same router on localhost:3000
├── db/
│   └── migrations/
│       └── 001_init.sql  the tables
├── go.mod / go.sum
├── vercel.json           sends every /api/... request to api/index.go
├── .env.example          the names of the secret settings, without values (committed)
└── .gitignore            keeps .env.local (the real values) out of git
```

Why **one** function instead of one file per endpoint: Vercel turns every `.go` file in `/api` into its own separate function. With one function and a router inside it, all the Go code lives in normal packages, shares one database connection, and works exactly the same locally and on Vercel.

> ⚠️ Don't name the local server `cmd/server/main.go` or `cmd/api/main.go`, and don't put a `main.go` in the root. Vercel treats those names as "run this whole program as one server", a different mode from the one this plan uses.

## Step 1: Accounts

- [x] **Vercel:** sign up with GitHub on the free **Hobby** plan, using the account that owns `babianoo/awoofle`. Hobby can't connect to GitHub *organizations*, so the repo must stay under a personal account.
- [x] **Cloudflare:** sign up and turn on **R2**. It may ask for a card even on the free plan.
- [x] **Neon:** nothing yet. It's created from inside Vercel in Step 4, which also makes the account.

## Step 2: Go skeleton and a health check

- [x] Install the current Go release (1.26 or later). [Vercel's Go runtime](https://vercel.com/docs/functions/runtimes/go) downloads and caches whichever Go version `go.mod` names (the `go` line, or the `toolchain` line if there is one), so local and Vercel builds use the same version.
- [x] `go mod init github.com/babianoo/awoofle`
- [x] `pkg/router`: a `http.ServeMux` with one route, `GET /api/health`, which returns `{"ok": true}`.
- [x] `api/index.go`: the only function. It passes every request to the router:

  ```go
  package handler

  import (
      "net/http"

      "github.com/babianoo/awoofle/pkg/router"
  )

  func Handler(w http.ResponseWriter, r *http.Request) {
      router.Mux().ServeHTTP(w, r)
  }
  ```

- [x] `vercel.json`: send every `/api/...` path to that one function:

  ```json
  {
    "$schema": "https://openapi.vercel.sh/vercel.json",
    "rewrites": [{ "source": "/api/(.*)", "destination": "/api/index" }]
  }
  ```

- [x] `cmd/dev/main.go`: a local server for development. It serves the landing page and `logo/` from the repo root, sends `/api/...` to the same router, and reads settings from `.env.local`. Run it with `go run ./cmd/dev` and open http://localhost:3000.
- [x] `.gitignore`: ignore `.env*` except `.env.example`.

**Done when:** http://localhost:3000 shows the landing page, and http://localhost:3000/api/health shows `{"ok": true}`.

## Step 3: Deploy to Vercel

- [x] In Vercel, **Add New → Project**, import `babianoo/awoofle`. Framework preset: **Other**. No build command. Output directory: the repo root.
- [x] Deploy. Live at https://awoofle.vercel.app

**Done when:** `https://<project>.vercel.app` shows the landing page and `https://<project>.vercel.app/api/health` shows `{"ok": true}`.

From now on, every push to `main` updates the live site, and a push to any other branch makes a separate **preview** link to try changes on.

> ⚠️ **Check here first:** Vercel's Go support is marked **Beta**, and its docs don't say whether `api/index.go` can import our own packages, or exactly what path Go sees after the rewrite. (The first deploy showed it can't import `internal/...`, hence `pkg/`. With `pkg/` it works, and Go sees the original path, `/api/health`, after the rewrite. ✅ Checked.) Make the health check also return the path it received (`r.URL.Path`), and confirm both on this first deploy. If the import doesn't work, switch to Vercel's "whole program as one server" mode (`cmd/server/main.go` listening on `PORT`) before writing more code.

## Step 4: Connect Neon

- [x] In the Vercel project: **Storage → Create → Neon**, free plan, and connect it to the project. Vercel adds the connection settings (`DATABASE_URL` and others) to the project automatically.
- [x] Copy them into `.env.local` for local development, from the dashboard or with `vercel env pull .env.local` if you have the Vercel CLI.
- [x] `pkg/db`: connect with [pgx](https://github.com/jackc/pgx) (`pgxpool`). Use the **pooled** connection address (the host with `-pooler` in it), because many short-lived functions may connect at once. Keep the pool small (2–4 connections). Create the pool once per function instance and reuse it while the instance is warm.
- [x] Extend `/api/health` to run `SELECT 1` and report `"db": "ok"`. Until `DATABASE_URL` is set it answers `503` with `"db": "not configured"`; if the database can't be reached, `"db": "error"`, with the reason in the logs only.

**Done when:** `/api/health` reports `"db": "ok"` both locally and on Vercel.

## Step 5: Create the tables

- [x] Write `db/migrations/001_init.sql` (draft below; the file is now the real version).
- [x] Run it in Neon's **SQL Editor**. Later changes go in new numbered files (`002_...sql`), never by editing an old one, so the database can always be rebuilt from scratch in order.

```sql
-- Accounts
CREATE TABLE users (
  id            bigserial PRIMARY KEY,
  email         text NOT NULL UNIQUE,        -- stored lowercased
  username      text NOT NULL UNIQUE,
  password_hash text NOT NULL,               -- bcrypt
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
  token_hash bytea PRIMARY KEY,              -- SHA-256 of the cookie's token, never the token itself
  user_id    bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL
);

-- Posts: one row per dog
CREATE TABLE posts (
  id          bigserial PRIMARY KEY,
  user_id     bigint NOT NULL REFERENCES users(id),
  lat         double precision NOT NULL,     -- current location
  lng         double precision NOT NULL,
  cell        text NOT NULL,                 -- grid square key, for "Is this the same dog?"
  area        text NOT NULL,                 -- "near Central Park", from Nominatim
  merged_into bigint REFERENCES posts(id),   -- set when this post was merged as a duplicate
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX posts_cell_idx ON posts USING hash (cell);

-- Everything users add to a post
CREATE TABLE contributions (
  id         bigserial PRIMARY KEY,
  post_id    bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  user_id    bigint NOT NULL REFERENCES users(id),
  kind       text NOT NULL CHECK (kind IN
               ('nickname', 'breed', 'location', 'notes', 'tendency', 'comment', 'photo', 'video')),
  body       text,                           -- the text (nickname, comment, ...)
  lat        double precision,               -- only for 'location'
  lng        double precision,
  media_key  text,                           -- R2 file name, only for 'photo' / 'video'
  is_first   boolean NOT NULL DEFAULT false, -- the poster's original nickname
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX contributions_post_idx ON contributions (post_id, kind);

-- Likes (+1) and dislikes (-1), on a post or on a contribution
CREATE TABLE votes (
  user_id         bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  post_id         bigint REFERENCES posts(id) ON DELETE CASCADE,
  contribution_id bigint REFERENCES contributions(id) ON DELETE CASCADE,
  value           smallint NOT NULL CHECK (value IN (-1, 1)),
  created_at      timestamptz NOT NULL DEFAULT now(),
  CHECK (num_nonnulls(post_id, contribution_id) = 1),  -- exactly one target
  UNIQUE (user_id, post_id),                           -- one vote per user per post
  UNIQUE (user_id, contribution_id)                    -- one vote per user per contribution
);
CREATE INDEX votes_post_idx ON votes (post_id);
CREATE INDEX votes_contribution_idx ON votes (contribution_id);

-- "Same dog as..." / "Not the same dog" votes
CREATE TABLE duplicate_votes (
  user_id      bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  post_id      bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,  -- the newer post
  duplicate_of bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,  -- the older post
  same         boolean NOT NULL,              -- true = "Same dog", false = "Not the same dog"
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, post_id, duplicate_of)
);
```

Notes on the design:
- **Sessions store a hash of the token, not the token.** If someone ever reads the database, they still can't log in as anyone.
- **The `UNIQUE` rules on `votes` make "one vote per user" a database rule**, not just something the Go code has to remember. They also handle the tricky part of merging duplicates: moving a vote that would give someone two votes on the same post fails, so the merge keeps just one.
- **`posts.cell` has a hash index.** That's the hash map from the "Is this the same dog?" check, kept in the database because Vercel forgets everything between requests. The grid's square size and key format get decided in Phase 6; the column is ready now.

**Done when:** all six tables show up in Neon's **Tables** view.

## Step 6: Connect Cloudflare R2

- [x] Create a bucket. Ours is called `awoofle`.
- [x] Create an **R2 API token** with *Object Read & Write* on that bucket only. Note the **Access Key ID**, **Secret Access Key** and your **Account ID**.
- [x] Add a **CORS policy** to the bucket, so browsers on our site are allowed to upload to it:

  ```json
  [
    {
      "AllowedOrigins": ["http://localhost:3000", "https://awoofle.vercel.app"],
      "AllowedMethods": ["PUT"],
      "AllowedHeaders": ["Content-Type"],
      "MaxAgeSeconds": 3600
    }
  ]
  ```

- [x] Turn on the bucket's public **r2.dev** address so uploaded files can be viewed. Cloudflare limits how fast it serves files, so it's for development; a custom domain can replace it later.
- [x] `pkg/storage`: use the [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2) S3 client with region `auto` and endpoint `https://<account-id>.r2.cloudflarestorage.com`. Make one-time upload links with `PresignPutObject`, valid for 10 minutes.
- [x] A **temporary** route, `POST /api/uploads/test`, only in the local server (`cmd/dev/uploadtest.go`), that returns `{ "uploadUrl": ..., "key": ..., "publicUrl": ... }`. Test it with:

  ```powershell
  curl.exe -X PUT -H "Content-Type: image/png" --upload-file logo/exported/logo-64.png "<uploadUrl>"
  ```

- [ ] Add the five `R2_...` settings to Vercel too. Nothing on the live site uses them until Phase 3.

**Done when:** the test image opens at its `publicUrl`. (Checked locally.)

> ⚠️ Never move the test route into `pkg/router`: that would put it on the live site, where anyone who finds it could upload files to your bucket. Remove it when Phase 3 adds real uploads.

## Settings (environment variables)

Real values go in Vercel's **Settings → Environment Variables** and in your own `.env.local`. Never commit them. `.env.example` lists just the names:

```
DATABASE_URL=            # added by the Neon integration (use the pooled one)
R2_ACCOUNT_ID=
R2_ACCESS_KEY_ID=
R2_SECRET_ACCESS_KEY=
R2_BUCKET=awoofle
R2_PUBLIC_URL=           # the bucket's r2.dev address
```

## Vercel Hobby limits that matter for this phase

- **Deploys:** at most 100 per day, 100 per hour and 60 per 5 minutes, one building at a time. A build can take at most 45 minutes.
- **Request size:** 4.5 MB per request and per response. That's why uploads go straight to R2.
- **Function time:** up to 300 seconds per request, which is plenty.
- **Logs:** runtime logs (what the Go code prints) are kept for **1 hour** only, so check them soon after something breaks.

## Open questions for later phases

- **Location contributions:** when a different `location` contribution becomes the best-scored one, should the post's `lat`, `lng`, `cell` and `area` follow it? Then the pin and title move too. Decide in Phase 6.
- **Vote counts:** to start, count likes and dislikes with a query each time. If pages get slow, keep running totals on `posts` and `contributions` instead.
- **⏳ Double-post guard** (from the roadmap): if we build it, `posts` gets one more column for the form's random id.
