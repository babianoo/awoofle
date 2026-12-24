# Presentation plan

The plan for Awoofle's final presentation and its speaker notes. All of it is built, and the files are in this folder.

> **The site is offline since December 2026**, so the QR code and the address on slide 12 lead to an error page. The slides stay the way we submitted them.

## What we're making

| File | What it is |
|---|---|
| `presentation/awoofle-presentation.pptx` | The slides, with each slide's notes also in PowerPoint's own notes field |
| `presentation/awoofle-presentation.pdf` | A backup that looks the same on every computer, whatever fonts it has |
| `presentation/awoofle-speaker-notes.docx` and `.pdf` | The notes, one section per slide, with a name on each. The grey boxes that say OPTIONAL are from the first, longer plan, for when there's time left. They aren't in the slides' own notes |

## What was asked for

- 8 to 9 minutes, because there are 4 of us. The lecturer's email says 6 to 7, so ask if that's fine.
- The website's colors and look.
- Little text: pictures, headlines and big words. The talking does the rest.
- The order: the group (very short), what Awoofle is and how it helps people in Georgia, then how it's built, with the algorithms as the main part.
- 4 people. Saba has the start, the most slides and the most talking.
- Notes are divided by slide, and each slide has a name.

## What we take from the Kodama presentations

Keep:
- A headline that says the point ("One missed sound, a different word"), not the topic ("Problem").
- One concrete example first, then the explanation.
- Dark first and last slides with the logo, light ones in between, and a small label above each headline.
- Notes in full, spoken sentences that also say where to look on the slide.
- Being honest about what we don't know or didn't do.

Change:
- Those slides mostly had 85 to 225 words, in 10 to 18 pt. Here it's **at most about 25 words, and nothing under 20 pt** (code and chart labels: 16 pt).
- Fewer boxes with text in them. One big picture per slide.

## The look

| Part | How |
|---|---|
| Dark slides (2 and 4) | `#23232A` background, `#E9E6DA` text |
| Light slides | The site's gradient, `#E9E6DA` on the left to white on the right |
| Accent | `#A6768E`, for the one thing to look at. Only for shapes and big text, because it's hard to read when small |
| Second color in diagrams | `#80664B` |
| Panels | `#F4F2EB`, with the site's thick black line |
| Labels and buttons | Fully rounded, like on the site |
| Headlines and big numbers | Sniglet |
| Longer text and code | Sniglet too, so that only one font has to be installed. The formula is a picture |
| The dog | `logo/master-files/logo-optimized.svg`, large and cut off at the bottom left, like on the landing page |

Diagrams are made of PowerPoint shapes, so that they can still be edited. No animations: "before" and "after" stand next to each other, so the PDF loses nothing.

## The slides

The talk is **8 to 9 minutes**. This is 12 slides and 8:30.

| # | Headline | What's on the slide | What gets said | Time |
|---|---|---|---|---|
| 1 | **Awoofle** | The big dog, "For shelterless dogs", the four names | Who we are, in one sentence, and what this is | 0:20 |
| 2 | **29,676** | The number, and under it "street dogs registered in Tbilisi, 2025". Below that a row of dog outlines with one missing | Many have no papers, so when one disappears, it's hard to show that it was ever there. The law on them is changing right now. Awoofle gives each dog a record that its neighbors keep together | 0:40 |
| 3 | **Every post is one dog** | A real dog's page, with 4 labels: nickname, ear tag, photos, last seen | Anyone can add to a dog, and nobody edits. There are no moderators, so votes decide what shows. One sentence on how it's built: Go, a Postgres database, plain web pages, all on free plans | 0:50 |
| 4 | **Four questions** | Which is best? · Which 20? · What's nearby? · Is it the same dog? | Each question is one algorithm. This is the map for the rest of the talk | 0:30 |
| 5 | **Which name wins?** | Buddy 40 likes and 10 dislikes, Rex 3 and 0, Max 1 and 0. Under each, a bar from the lowest to the highest believable share: 0.67–0.89, 0.44–1, 0.21–1. The low ends are marked, and the formula is small in a corner | By percentage, Max wins with a single vote. The Wilson score asks how low the real share could be, and takes the low end of the bar. Few votes make a long bar. `O(1)` for each score | 0:55 |
| 6 | **The best 20 of 100,000** | A small tree with the worst dog on top, and a new dog knocking. "25× faster than sorting" | A heap only remembers the best 20. Most dogs are done after one comparison. A better one takes the top place and sinks. `O(n log k)`, not `O(n log n)`. We wrote it ourselves, and a test checks it against sorting everything | 0:55 |
| 7 | **Who's within 300 m?** | Left: lines from one dog to every other dog. Right: the same dogs with 9 squares marked, and one key, `9270:37293`. "45× faster" | Measuring every dog is `O(n)`. We cut the ground into squares of 500 m, and a hash map knows which dogs are in which square. So it's 9 lookups: the dog's own square and the 8 around it, because two dogs can stand on two sides of an edge | 1:10 |
| 8 | **Same trick, on the map** | The big map twice: pins on top of each other, and grouped pins with numbers. "56× faster" | The same grid, but on the screen, with squares of 50 pixels. Each pin only looks at 9 squares, so it's `O(n)`, not `O(n²)`. 10,000 pins: 17 ms, not 960 | 0:40 |
| 9 | **Two posts, one dog** | Three shops with "we moved" notes: C → B → A | 3 more votes for "same dog" than against it merge the newer post into the older one. Old links still have to work, and a chain of notes gets longer and longer | 0:40 |
| 10 | **Every note leads home** | Before: C → B → A. After: C → A and B → A | A union-find: find and union. We change the notes while merging, because people open links far more often than posts get merged. Find is one step, `O(1)` | 1:00 |
| 11 | **What it saves** | Three pairs of bars: best 20, dogs nearby, pins on the map | One sentence for each. The common idea: don't look at what you don't need | 0:30 |
| 12 | **Thank you** | The dog again, a QR code, awoofle.vercel.app | Back to the missing dog from slide 2. Questions | 0:20 |

**If it has to be 6 to 7 minutes after all:** drop slides 8 and 11, which saves 1:10, and put slides 9 and 10 together, which saves about 0:40 more. That's about 6:40.

**No live demo.** Even a short one takes 90 seconds. The screenshots on slides 3 and 8 do that job. The site can be open in another tab for questions.

**Hidden slides after the end, for questions:** the Wilson formula with every symbol explained, the heap as a list (`2i+1` and `2i+2`), the round Earth and the haversine formula, merging with a hash map, locks, the README's big table, the database tables, and a screenshot of the feed.

### Who says what

There are 4 handovers.

| Who | Slides | Time |
|---|---|---|
| Saba | 1–4, 11, 12 (6 slides) | 3:10 |
| Liza | 5–6 (2 slides) | 1:50 |
| Giorgi | 7–8 (2 slides) | 1:50 |
| Mariam | 9–10 (2 slides) | 1:40 |

## Every algorithm, and where it goes

| Algorithm or data structure | Where in the code | In the talk |
|---|---|---|
| Wilson score | `pkg/rank/rank.go` | **Main**, 5 |
| Heap, top k | `pkg/rank/top.go` | **Main**, 6 |
| Grid + hash map, on the ground | `pkg/grid/grid.go`, `pkg/posts/near.go` | **Main**, 7 |
| Union-find | `pkg/posts/merge.go` | **Main**, 9–10 |
| Grid + hash map, for pins | `js/groups.js` | Short, 8 |
| Hash map for doubles | `findDoubles` in `pkg/posts/merge.go` | Hidden slide |
| Haversine formula | `Distance` in `pkg/grid/grid.go` | Hidden slide |
| Locks and transactions | `pkg/posts/merge.go`, `pkg/posts/pin.go` | Hidden slide |
| Tree of boxes in a video, walked with recursion | `js/video.js` | Only for questions |
| Filtering a sorted list keeps it sorted | `js/map-list.js` | Only for questions |
| Asking for "older than this dog", not "page 2" | `Newest` in `pkg/posts/feed.go` | Only for questions |
| B-tree indexes, for ids and one vote per person | `db/migrations/` | Only for questions |
| bcrypt with a salt, SHA-256 for session tokens | `pkg/auth/` | Only for questions |

Why these four are the main ones: each answers a question that anyone understands, each has a slow way to compare with, and each can be drawn.

## The numbers

From the README. "Again" is a new measurement from December 23, 2026, on the Windows PC.

| What | Ours | The simple way | Faster | Again |
|---|---|---|---|---|
| Best 20 of 100,000 dogs | 1.5 ms | 38 ms | 25× | 2.4 and 56 ms: 23× |
| Dogs nearby, of 100,000 | 0.73 ms | 33 ms | 45× | Not measured again, it needs a Postgres |
| Grouping 10,000 pins | 17 ms | 960 ms | 56× | 22 and 1,223 ms: 55× |
| Grouping 40,000 pins | 86 ms | 15,600 ms | 181× | Not measured again |

Milliseconds change with the computer, but how many times faster it is stays about the same. So the big numbers on the slides are "25×", and not milliseconds. The notes say that the dogs in these tests were made up.

## Facts about Georgia

| Fact | Source |
|---|---|
| 29,676 street dogs were registered in Tbilisi in 2025 | The city's Animal Monitoring Agency, in [JAMnews](https://jam-news.net/why-stray-dogs-vanish-in-georgia-and-why-activists-distrust-the-authorities-answers/), May 25, 2026 |
| Nobody knows the number for the whole country. Officials said 300,000 to 350,000 in 2025 | [JAMnews](https://jam-news.net/stray-dogs-in-georgia-law-that-divided-public-opinion/), December 15, 2026 |
| Caretakers looked for dogs that vanished, and got no records of what happened. The agency denies taking them | The first JAMnews article |
| The law was changed on December 10, 2026, and starts in steps on January 2, February 1 and March 1, 2027 | `help/index.html`, which links to the law itself |
| Others ask for a record for each dog too | An opinion piece in [Georgia Today](https://georgiatoday.ge/georgias-stray-animal-reform-needs-a-record-that-follows-each-dog/), December 17, 2026 |

Rules for this part:
- Say what the law changes, and only what `help/` says. People argue about it, so don't take a side or guess why dogs disappear.
- Say "registered" with the 29,676. It isn't a count of all dogs.
- Say that Awoofle **could** help. It's a class project, and we have no proof that it has helped a dog.
- Check the law's dates again the day before. Slide 2 also needs other words if January 2 has passed by then.

## Questions we might get

The notes document ends with these and their answers.

- **Isn't the hash map `O(1)`?** The 9 lookups are always 9. But the dogs in those squares still have to be measured, so with more dogs in the same city it gets a bit slower: 0.15 ms with 1,000, 0.73 ms with 100,000.
- **Is that really path compression?** Textbooks do it during find. We do it during union, so that find is always one step. That version is usually called **quick-find**. Better to say this ourselves on slide 10, in one sentence, than to be corrected.
- **What does a union cost, then?** It has to change every post that pointed to the newer one. `merged_into` has no index, so Postgres looks through all posts for them: `O(n)`. Merges are rare, so that's fine.
- **Does the heap make the whole page 25× faster?** No, only choosing the best 20. The database still counts the votes of every dog first, which is `O(n)`.
- **Why not just `ORDER BY ... LIMIT 20`?** It would work, and Postgres uses a heap for that too. We wrote our own because the class is about this, and so the score is only written in one place.
- **Why not a k-d tree or a quadtree?** Squares fit in a normal database column, and Vercel keeps nothing in memory between requests.
- **Can someone cheat?** Yes, with three accounts. We don't check emails yet.
- **Why can't a merge be undone?** Votes get added together, so we couldn't tell anymore which came from where. That's why it takes 3 votes.
- **Did you use AI?** Yes, and it was completely allowed by the lecturer. The roadmap and the commits show where we used it.

## The speaker notes

- One section per slide: number, headline, who says it, how long, and what to say.
- Full sentences that sound spoken, in the user's own voice (the `write-like-me` skill). Casual about the dogs, exact about the algorithms.
- About 130 words for each minute, so around 1,100 words for the whole talk. Every sentence has to earn its place.
- Each one says what to point at, and ends with a sentence that leads to the next slide. So it can be split anywhere.
- Every algorithm in the same order: the problem, the simple way, our way, how fast.
- Say it before using the word: first "a tree with the worst dog on top", then "that's a heap".

A sample, for slide 10:

> So here's what we do. When B moves to A, we also go to everyone who has a note that says "go to B", and change it to "go to A". Look at the right side: every note goes straight to the right post, and it's always one step. This is called a union-find. Find means: which post does this link lead to? Union means: these two are the same dog. Most textbooks fix the notes while finding. We do it while merging, because people open links all the time, but two posts only get merged once in a while.

## Watch out

- **Merges can't be undone**, and everything posted while practicing shows up on the live site.
- **The design brief is old.** It says 500 m, one like for a new nickname, and that visitors can look around without an account. Now it's 300 m, 3 likes, and only people with an account see the dogs. Use the README.
- **The QR code** leads to the landing page. People need an account to see any dogs, so say that out loud.
- **Georgian letters** aren't in Sniglet, and neither are arrows. So don't type them on a slide.
- **This folder goes online** with the next push, like everything in the repo's root. Add a `.vercelignore` with `presentation/` in it if the notes shouldn't be on the website.
- **Real dogs only** on the live site. The example dogs only exist in the screenshots.

## Presenting it

December 24, 2026, 15:00, on the Arch Linux laptop with LibreOffice.

1. Install the font from `presentation/fonts/`, or the headlines look wrong: `install -Dm644 presentation/fonts/*.ttf -t ~/.local/share/fonts/ && fc-cache -f`. Then restart LibreOffice.
2. Click through all slides once on that laptop.
3. With a projector as a second screen, LibreOffice shows the notes and a clock on the laptop.
4. For a hidden slide, type its number (13 to 18) and press Enter. Try this before the talk too.
5. If anything looks wrong, use the PDF. It has the font in it, and the hidden slides are at its end.

## What's different from the plan

- Slides 1 and 12 are light and not dark, like the first screen of the website. The dog's fur is the same color as the dark background.
- The dogs on slides 3 and 8 are examples, shown on the real pages. To use a real dog, right-click the picture and choose **Replace**.
- The hidden slides are 13 to 18: the formula, the heap as a list, the round Earth, the merging hash map, locks, and the table of all algorithms.

## Still open

1. Is 8 to 9 minutes fine with the lecturer? The email says 6 to 7.
