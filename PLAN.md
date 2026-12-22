# Awoofle Plan: Phase 2 (Accounts)

The step-by-step plan for Phase 2 of [ROADMAP.md](ROADMAP.md). At the end of Phase 2, people can sign up, log in and log out on the live site, stay logged in for 30 days, and the backend has a check that later phases use to allow only logged-in users to post, contribute and vote. There are no posts yet; those are Phase 3.

Phase 1 (project setup) is done. Its steps are in this file's git history.

## What we decided

| Question | Decision |
|---|---|
| Login system | Our own, in Go. Passwords hashed with bcrypt, sessions in the database, a random token in a cookie |
| `Saba` and `saba` | The same username. It's shown the way it was typed at sign up |
| Logging in | One box that takes an email or a username. If it has an `@`, it's an email |
| Staying logged in | 30 days from logging in |
| Checking that emails are real | Not for now: it needs an email-sending service. So there's no "forgot password" either |

The rules for what people can type:

| Field | Rule | Why |
|---|---|---|
| Username | 3–20 characters: `a–z`, `A–Z`, `0–9`, `_` | No `@`, so it can't be mistaken for an email. No letters from other alphabets that look the same (a Cyrillic `а` for a Latin `a`), so nobody can copy someone's name |
| Email | Looks like an email. Stored in lowercase | `A@x.com` and `a@x.com` are one account |
| Password | 8 characters or more, up to 72 **bytes** | bcrypt can't take more than 72 bytes |

## New files

```
├── db/migrations/
│   └── 002_accounts.sql      usernames ignore upper/lowercase
├── pkg/
│   ├── auth/                 passwords, sessions, checking what people typed
│   └── router/
│       └── accounts.go       the sign up, log in, log out and "who am I" routes
├── signup/index.html         the sign up page, at /signup/
├── login/index.html          the log in page, at /login/
├── css/
│   ├── site.css              the colors, header, buttons and dog that all pages share
│   └── account.css           the sign up and log in forms
└── js/
    ├── header.js             shows "Sign up / Log in" or your username
    └── account-form.js       sends the sign up and log in forms
```

A page is a folder with an `index.html` in it, because both Vercel and the local server then show it at `/signup/` with no extra settings.

## Step 1: Database changes

- [x] Write `db/migrations/002_accounts.sql`:

  ```sql
  BEGIN;

  -- "Saba" and "saba" are the same username, so compare them in lowercase.
  CREATE UNIQUE INDEX users_username_lower_idx ON users (lower(username));
  ALTER TABLE users DROP CONSTRAINT users_username_key;

  -- 001 says emails are stored lowercased. Make the database insist on it.
  ALTER TABLE users ADD CONSTRAINT users_email_lower CHECK (email = lower(email));

  -- For clearing out a user's expired sessions when they log in.
  CREATE INDEX sessions_user_idx ON sessions (user_id);

  COMMIT;
  ```

- [x] Run it in Neon's **SQL Editor**.

**Done when:** adding `Saba` and then `saba` by hand in the SQL Editor fails the second time. Delete the test row afterwards.

## Step 2: Passwords and sessions (`pkg/auth`)

- [x] Hash and check passwords with [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt).
- [x] Check usernames, emails and passwords against the rules above, with a clear message for each.
- [x] Sessions:
  - **Create:** make a random token, save its SHA-256 hash with an end date 30 days away, and return the token for the cookie. Also delete that user's expired sessions, because the free plan has no background jobs to do it.
  - **Look up:** find the user for a token, if the session hasn't expired.
  - **Delete:** for logging out.
- [x] Tests for the parts that don't need a database: the rules, and that a password matches its own hash and no other. These are the project's first tests.

**Done when:** `go test ./...` passes.

Why a slow hash (bcrypt) for passwords but a fast one (SHA-256) for tokens: people choose passwords that can be guessed, so each guess has to be slow. A token is random and far too long to guess, so slowing it down would only slow down every page.

## Step 3: The routes

| Route | Takes | Answers |
|---|---|---|
| `POST /api/signup` | `email`, `username`, `password` | `201` and the user, already logged in |
| `POST /api/login` | `login` (email or username), `password` | `200` and the user |
| `POST /api/logout` | nothing | `204`, session deleted, cookie cleared |
| `GET /api/me` | nothing | `200` with the user, or `{"user": null}` |

- [x] Write them in `pkg/router/accounts.go`. The password hash and email never appear in an answer.
- [x] Mistakes come back as `{"error": "..."}` with a sentence the page can show: `400` for a broken rule, `409` for a username or email that's taken, `401` for a wrong login.
- [x] Let the database decide whether a name is taken: try to add the user and handle the "already exists" error. Checking first and adding after would let two people sign up with one name at the same moment.
- [x] A wrong login always says "Wrong email/username or password", never which one. Check a made-up hash when the user doesn't exist, so the answer takes as long either way.
- [x] The cookie: `HttpOnly` (the page's JavaScript can't read it), `SameSite=Lax`, 30 days, and `Secure` (HTTPS only). Browsers accept `Secure` cookies on localhost too, except Safari.
- [x] Wrap the router in Go's [`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection), so other websites can't send requests as a logged-in visitor.
- [x] Limit how much a request may send (a few KB is plenty here).
- [x] `requireUser`: wraps a route and answers `401` if you're not logged in. Phases 3 and 5 put it around posting, contributing and voting.

**Done when:** signing up, `/api/me`, logging out and logging in again all work locally with `curl.exe`, including with the username in different upper/lowercase.

## Step 4: The pages

- [x] Move what every page needs (the color variables, header and buttons) from `index.html` into `css/site.css`. The landing page must look the same afterwards. Also fix its "Awoofle" header button, which is closed with `</p>` instead of `</button>`.
- [x] `signup/index.html` and `login/index.html`: real `<form>`s with labels, so Enter works, and the right `autocomplete` values, so password managers work.
- [x] `js/account-form.js`: sends the form, shows the error under it, turns the button off while waiting, and goes to the landing page when it works.
- [x] `js/header.js`: asks `/api/me`, then shows either the **Sign up** and **Log in** buttons, which now open their pages, or the username and a **Log out** button.
- [x] Say on the sign up page that a forgotten password can't be reset yet.

**Done when:** the whole thing works by clicking, on a computer and on a phone-sized window.

## Step 5: Put it online

- [ ] Push to `main`.
- [ ] On the live site: sign up, log out, log in, close the browser and check you're still logged in.
- [ ] Delete the test accounts in Neon.

> ⚠️ If `.env.local` has the same `DATABASE_URL` as Vercel, your computer and the live site share **one database**: accounts made while testing are real accounts, and deleting rows deletes them for everyone.

**Done when:** you have an account on https://awoofle.vercel.app.

## Settings (environment variables)

Phase 2 needs no new ones. Real values go in Vercel's **Settings → Environment Variables** and in your own `.env.local`. Never commit them. `.env.example` lists just the names:

```
DATABASE_URL=            # added by the Neon integration (use the pooled one)
R2_ACCOUNT_ID=
R2_ACCESS_KEY_ID=
R2_SECRET_ACCESS_KEY=
R2_BUCKET=awoofle
R2_PUBLIC_URL=           # the bucket's r2.dev address
```

## The R2 bucket's settings

These live in Cloudflare, not in our code, so they're written down here in case the bucket ever has to be made again:
- **Name:** `awoofle`, with its public **r2.dev** address turned on. Cloudflare limits how fast that address serves files; a custom domain can replace it later.
- **API token:** *Object Read & Write*, on that bucket only.
- **CORS policy**, so browsers on our site may upload to it:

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

> ⚠️ The upload test route, `POST /api/uploads/test`, exists only in the local server (`cmd/dev/uploadtest.go`). Never move it into `pkg/router`: anyone who found it on the live site could upload files to the bucket. Remove it when Phase 3 adds real uploads.

## Vercel Hobby limits that matter

- **Deploys:** at most 100 per day, 100 per hour and 60 per 5 minutes, one building at a time. A build can take at most 45 minutes.
- **Request size:** 4.5 MB per request and per response. That's why uploads go straight to R2.
- **Function time:** up to 300 seconds per request, which is plenty.
- **Logs:** runtime logs (what the Go code prints) are kept for **1 hour** only, so check them soon after something breaks.

## Open questions for later phases

- **⏳ Forgotten passwords and real emails:** both need an email-sending service. Until then, a forgotten password means a new account, or changing the hash by hand in Neon.
- **⏳ Password guessing:** nothing stops someone from trying many passwords on one account, except that bcrypt makes each try slow. Before sharing the site widely, limit the tries, either in Vercel's firewall (check what the free plan allows) or by counting them in the database.
- **Deleting an account:** the database refuses to delete a user who has posts or contributions. Decide what should happen to those first.
- **Photo location data (Phase 3):** phone photos can contain the GPS spot where they were taken, and our photos are public. Remove it in the browser before uploading.
- **Upload links (Phase 3):** a link works until it expires, not just once, and each upload replaces the file. Give every upload its own random name.
- **Location contributions:** when a different `location` contribution becomes the best-scored one, should the post's `lat`, `lng`, `cell` and `area` follow it? Then the pin and title move too. Decide in Phase 6.
- **Vote counts:** to start, count likes and dislikes with a query each time. If pages get slow, keep running totals on `posts` and `contributions` instead.
- **⏳ Double-post guard** (from the roadmap): if we build it, `posts` gets one more column for the form's random id.
