<p align="center">
  <img src="logo/master-files/logo-optimized.svg" width="160">
</p>
<h1 align="center">Awoofle</h1>
<p align="center">For shelterless dogs.</p>

# Group Project for Introduction to Algorithms & Data Structures
### Project Idea:
- Website where people publish **statistics**, **location**, **etc**. about **shelterless** dogs. Offering people to take them into their **care**. New problem, might include brawling with the government. I like this one.

# Awoofle: Expanded
Simple **user-driven** website with a couple or few pages.
People can create *posts* or edit existing ones with additional stuff.
Users can submit information such as:
- Nickname
- Dog breed (as much as the user can tell)
- Tendencies
- Rough location
- Photo/Video (uploaded straight from the device)
- Notes
- Comments

Every user must first sign-up to an account using an email/username.
The security doesn't really have to be anything **otherworldy**. This is a *hobby-ish* project, either way.

Every post's title will be nickname + area.

A nickname AND area are required when making a post.

The nickname the original poster picked keeps a "first" badge, so everyone can see it was the original name, even if another nickname becomes more popular.

### Moderation:
Having most edits/posts go through **human moderation** requires a sizeable team of mostly Discord moderators, maybe Redditors too. There are probably algorithms that **score** edits by *popularity* or something and update each post with the most *popular* stuff.

Using this approach means also offloading the "*moderation*" to the users.
The most ***liked*** posts will be the most ***visible*** ones.

### Ranking: The Wilson Score:
Posts and everything users add to them (nicknames, comments, photos, etc.) can be **liked** or **disliked**, and are sorted by their **Wilson score**.

Why not just sort by the percentage of likes? With few votes it's misleading: 1 like and 0 dislikes is 100%, but that's one person's opinion. The Wilson score asks a more careful question: *"Given these votes, what is the **lowest** share of people we can be 95% sure actually like this?"* With few votes it's cautious; with many votes it trusts the percentage.

```math
\text{score} = \frac{\hat{p} + \dfrac{z^2}{2n} - z\sqrt{\dfrac{\hat{p}(1-\hat{p})}{n} + \dfrac{z^2}{4n^2}}}{1 + \dfrac{z^2}{n}}
```

- $n$ is the total number of votes (likes + dislikes).
- $\hat{p}$ is the share of likes (likes ÷ $n$).
- $z = 1.96$ is the number for "95% sure".
- With no votes ($n = 0$) the score is $0$.

For example, three nicknames suggested for the same dog:

| Nickname | Likes | Dislikes | % liked | Wilson score |
|---|---|---|---|---|
| "Buddy" | 40 | 10 | 80% | **0.67** |
| "Rex" | 3 | 0 | 100% | **0.44** |
| "Max" | 1 | 0 | 100% | **0.21** |

Sorting by % liked would put "Max" (a single vote) first. The Wilson score puts "Buddy" first, because 40 out of 50 is much stronger evidence than 1 out of 1.

Where Awoofle uses it:
- **On a post:** the best-scored nickname, breed, location and notes are shown, and comments, tendencies and photos are sorted by score. Another nickname needs at least 3 likes to replace the first one, so that nobody can rename a dog alone. Everything else people suggested, with its votes, is in a side panel. Comments have their votes on the page.
- **In the feed and the map's list:** posts are sorted by the score of the dog itself under **Best**. A **Newest** tab sorts them by date instead, for recent sightings.

Reddit uses the same formula for its "Best" comment sort. Further reading: [How Not To Sort By Average Rating](https://www.evanmiller.org/how-not-to-sort-by-average-rating.html) by Evan Miller.

### Finding the Best 20: A Heap:
The **Best** tab shows 20 dogs at a time. Sorting all $n$ dogs for that would be a waste, because the order of the ones that aren't shown doesn't matter. Instead, `pkg/rank/top.go` looks at every dog once and only remembers the $k$ best ones so far, in a **heap**: a tree where the worst of them is always at the top. Most dogs are worse than that one, and are done after a single comparison. A better one takes its place and sinks to where it belongs.

This takes $O(n \log k)$ time, and sorting takes $O(n \log n)$. Measured on a PC, finding the best 20:

| Dogs | With the heap | Sorting everything |
|---|---|---|
| 1,000 | 0.03 ms | 0.32 ms |
| 10,000 | 0.18 ms | 3.4 ms |
| 100,000 | 1.5 ms | 38 ms |

Measure it yourself with `go test ./pkg/rank -bench . -run XXX`.

### Map:
Every post has a **rough location**, picked by clicking on a map in the "New post" form. It's required, because the "Is this the same dog?" check needs it to find nearby posts.

The map uses **Leaflet** with **OpenStreetMap**, which is free and needs no API key. (The **Google Maps** JavaScript API was ruled out: it needs a key and a billing account.) The map runs in the visitor's browser, so the free Vercel plan doesn't restrict it.
- Each post is a pin on the map. Clicking a pin opens a small card, and clicking the card opens the post.
- The name in the title ("near Central Park") is what the poster calls the place, or else the nearest bigger street or neighborhood from OpenStreetMap's free lookup service (**Nominatim**). It's looked up once when the post is created and used in the post's title.

### Finding What's Near: Grids and Hash Maps:
Awoofle has to find things that are close together in two places. Both work the same way: divide the space into squares, and use a **hash map** from each square to what's in it. To find what's near a place, look in its own square and the 8 around it. That's always 9 lookups, however many dogs there are.

Looking in the 8 squares around it matters. Two dogs can be right next to each other, but on two sides of a square's edge.

**1. On the ground: "Is this the same dog?"** (`pkg/grid`) The world is divided into squares of about 500 m, and every post is saved with the key of its square, like `9270:37293`. The hash map is a hash index in the database. Rows of squares get shorter towards the poles, because the Earth is round, so each row has its own number of squares.

**2. On the map: pins that are close together** (`js/groups.js`) The map picture is divided into squares of 50 pixels, and dogs within 50 pixels of each other share one round pin with a number. The hash map is a JavaScript `Map`. The dogs are looked at one by one: each one joins the nearest group, or starts a new one.

Each dog only looks at 9 squares, and only a few groups fit in a square, so grouping $n$ dogs takes $O(n)$ time. Comparing every dog with every group takes $O(n^2)$. Measured on a PC, with the dogs spread out over a big map:

| Dogs | With the grid | Comparing everything |
|---|---|---|
| 1,000 | 1.5 ms | 12 ms |
| 10,000 | 17 ms | 960 ms |
| 40,000 | 86 ms | 15,600 ms |

There is a ready-made library for grouping pins (Leaflet.markercluster), but ours is short and shows how it works.

### Database and Storing Information:
The free Vercel plan deletes any files the app saves, so everything is stored in outside services:
- **Neon** (free Postgres) for users, sessions, posts, contributions and votes. It connects through Vercel's storage marketplace.
- **Cloudflare R2** for photos and videos. The browser uploads them straight to R2 with a one-time upload link from the backend, because the free plan can't take big files through the server.

The backend is written in **Go** and runs as Vercel server functions. Sign-up and log in are our own code: passwords are hashed with **bcrypt**, and after logging in a random session token is saved in the database and in a browser cookie. So Awoofle can be a working app with real users, not just a presentation.

# Restrictions Imposed By The Required Free Vercel Plan
A free Vercel account works great for some apps and badly for others:
- The server can't keep running in the background or do work on its own.
- No live connections. Chat apps, multiplayer games and anything that pushes updates instantly won't work without paying another service.
- It doesn't keep files. Anything the app saves gets deleted.
- You can't set up the server machine yourself, unlike a VPS.
- Each request has to finish quickly. Long tasks like processing a video will be cut off.
- You can't upload big files through it.
- No commercial use. The free plan is for personal, non-commercial projects. A school project is fine.

None of these restrictions stop the app from working with real users.
Posts, likes and comments only happen when someone makes a request, so nothing has to run in the background or update live.
Data lives in an outside database and file store (see **Database and Storing Information**), not on Vercel's server.

# Other Ideas
- See [ideas.txt](ideas.txt) for some other rough outlines for the project that were not used.
