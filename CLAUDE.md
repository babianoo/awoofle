# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Awoofle is a school group project (Intro to Algorithms & Data Structures): a user-driven site where people post about shelterless dogs, add contributions to posts and vote on them. It must run on Vercel's **free Hobby plan**, which shapes most technical decisions.

**The project is finished and offline** (December 2026). The Vercel project still exists, but it's paused: https://awoofle.vercel.app answers 503, and pushes don't deploy. The Neon database, the R2 bucket and its API token are deleted, so everything with accounts, dogs or uploads fails, locally too, until new ones are made ("Bringing it back" in `PLAN.md`). The rest of this file describes how it works when it's running.

Planning docs, read these before starting new work:
- `ROADMAP.md`: phases 0–7 with ✅ Decided / ❓ Undecided / ⏳ Revisit later / 💡 Optional markers. Don't re-decide ✅ items.
- `PLAN.md`: how to bring the site back, and the step-by-step checklist of the last big phase (Phase 6, ranking and duplicate dogs), including the limits on posts, the map services' usage rules, env var names and the R2 bucket's settings. Finished phases' steps are in its git history. Check off steps (`- [x]`) as they're completed.
- `README.md`: the product idea, including the Wilson score ranking and the map/storage choices.

## Commands

```sh
go run ./cmd/dev        # local server on http://localhost:3000 (landing page + /api/...); reads .env.local
go build ./...
go vet ./...
go test ./...           # single test: go test ./pkg/auth -run TestName
```

There is no frontend build step: pages are plain HTML/CSS/JS served from the repo root.

## Development machines

Work happens on two machines, which may have different Go versions and quirks. Keep commands, scripts and instructions working on both:
- **Arch Linux laptop** (bash). Go comes from Arch's package and may be behind `go.mod`; `GOTOOLCHAIN=auto` then downloads the version `go.mod` names (e.g. system 1.27.4 → downloads 1.27.5 on first build).
- **Windows 10 PC** (PowerShell). Go is installed with **scoop** (`scoop update go` to upgrade). In Windows PowerShell, `curl` is an alias for `Invoke-WebRequest`, so use `curl.exe` (as `PLAN.md` does).

Don't raise the `go` line in `go.mod` casually: it forces both machines (and Vercel) onto that version. Use `filepath` instead of hardcoded `/` for OS file paths in Go. The repo has no `.gitattributes`, so watch for CRLF line endings coming in from Windows commits.

## Architecture

- **One Vercel function.** `vercel.json` rewrites every `/api/(.*)` to `api/index.go`, whose `Handler` passes the request to `router.Mux()` (`pkg/router`). Add new endpoints as routes in `pkg/router` (Go 1.22+ `"METHOD /path"` patterns), never as new files in `api/`: Vercel turns each `.go` file in `api/` into a separate function. After the rewrite, Go still sees the original path (e.g. `/api/health`). `/post/` goes to the same function, see **Pages**.
- **`pkg/`, not `internal/`.** Vercel builds the function from outside this module, so it can't import `internal/` packages. All shared Go code goes under `pkg/` (`pkg/db` for Neon via pgxpool, `pkg/storage` for R2 presigned uploads, `pkg/auth` for passwords and sessions, `pkg/grid` for finding nearby posts, `pkg/geocode` for area names from Nominatim, `pkg/posts` for making and reading posts, `pkg/votes` for likes and dislikes, `pkg/rank` for the Wilson score, `pkg/pages` for pages that Go fills in).
- **Local dev mirrors Vercel.** `cmd/dev` mounts the same router at `/api/` and `/post/`, and serves static files from the repo root, refusing any dot-file path so `.env.local` and `.git` are never served. Run it from the repo root.
- **Don't** create `cmd/server/main.go`, `cmd/api/main.go` or a root `main.go`: Vercel treats those as "run the whole program as a server", a different deployment mode.
- **Free-plan constraints:** no background work, no persistent files, no websockets, 4.5 MB request/response limit. So all data lives in Neon Postgres, and photos/videos upload from the browser straight to Cloudflare R2 via one-time presigned PUT links from the backend.
- **Database migrations:** `db/migrations/NNN_name.sql`, run by hand in Neon's SQL editor. Never edit an old migration; add a new numbered file.
- **The pin:** a dog can have many locations, and `posts` has a copy of the best one (`lat`, `lng`, `cell`, `area`). Whatever can change which one is best has to call `movePin` (`pkg/posts/pin.go`).
- **Where a dog is:** the database has it to about 100 m, for finding dogs nearby. Never send that to a browser: use `grid.Middle`, or `blur` for a contribution, which give the middle of the 500 m square. Sightings (`pkg/posts/seen.go`) only have a day. Don't add a place or a time to them, and don't add reports of bites.
- **Pages:** the landing page is `index.html`; every other page is a folder with its own `index.html` (`signup/`, `login/`, `feed/`, `map/`, `new/`, `ear-tags/`, `help/`), so its address is `/signup/` both on Vercel and locally. The one exception is a dog's page, `/post/?id=12`: it's `pkg/pages/post.html`, and Go puts the dog's name, details and photo in its `<meta>` tags, but only for logged-in users. Visitors, and Discord, WhatsApp and others that make a card of a link, get general ones. So never let Vercel cache that page. Everything that shows dogs needs an account: its routes use `requireUser`, and its page calls `logInFirst` (`js/log-in.js`) when the backend answers 401. Don't make a `post/` folder again: Vercel would serve it instead of asking Go. A page like that needs a route in `pkg/router`, and its path in both `vercel.json` and `cmd/dev`. After changing `post.html`, restart `cmd/dev`. Other pages that people may share have the same tags with a fixed text. `css/site.css` has what all pages share (colors, header, buttons, the `.hero` with the dog); The header and its menu are copied into every page, so change them in all of them. `css/form.css` has what all forms share, `css/tabs.css` the tabs of the feed and the map's list, and `css/article.css` is for pages that are mostly text (people may act on `help/`, so only write there what its sources say); styles for one page stay with that page. Maps are made with `js/map.js` and Leaflet (`js/place-picker.js` for picking a place), which is in `lib/leaflet/` (don't edit it, and never name a folder `vendor/`: Go would stop building). Every page loads the Google Font "Sniglet", the Vercel Analytics script and `js/header.js`, which opens the header's menu and shows who is logged in. Put what users wrote on a page only with `textContent`, never `innerHTML`. Use `/`-absolute paths for CSS, JS and images. Logos live in `logo/` (SVG masters + exported PNGs).

## Conventions

- Go module is `github.com/babianoo/awoofle`; Go version is pinned by `go.mod`, which Vercel also uses.
- Code comments and docs are written in plain, simple English explaining *why*, matching the existing files.
- Commit messages use conventional prefixes (`feat:`, `fix:`, `docs:`, `chore:`).
- Secrets go in `.env.local` (git-ignored) and Vercel's env settings; only `.env.example` with names is committed.

## Frontend colors

New pages should reuse the palette from `css/site.css`, defined as CSS variables on `:root`. Use the variables instead of raw hex values.

| Variable | Hex | Used for |
|---|---|---|
| `--charcoal` | `#23232A` | Header and dark section backgrounds, main text color, scrollbar thumb |
| `--cream` | `#E9E6DA` | Text and buttons on dark backgrounds, hover states, chips, boxes behind photos, left end of the page gradient, scrollbar track |
| `--mauve` | `#A6768E` | Accent: tagline text, text selection highlight |
| `--brown` | `#80664B` | Defined but not used yet |
| `--cream-light` | `#F4F2EB` | Panels and boxes on the page, hover on white cards |

Other colors in use:
- `black` for the 4px borders between the header and sections.
- `white` as the end of the left-to-right gradient behind every page except the big map (`--cream` 5% → `white` 67.5%). On small screens it goes from top to bottom, `white` 40% → `--cream`.
- `rgba(0, 0, 0, 0.25)` fading to `transparent` for the soft shadows above dark sections and under the landing page's header. Under the header of the other pages it's lighter, `0.1` (`--header-shadow`).
- Hover states swap `--charcoal` and `--cream` (background ↔ text).
