// The feed, 20 posts at a time. It has three tabs: /feed/ shows the best posts
// first, /feed/?sort=newest the newest ones, and /feed/?sort=unseen only the
// dogs that nobody saw lately.
//
// People wrote what's shown here, so only use textContent, never innerHTML.
// See js/post.js.

import { logInFirst } from "/js/log-in.js";
import { lastSeen } from "/js/seen.js";
import { timeAgo } from "/js/time.js";
import { makePicture } from "/js/video.js";
import { makeLikes } from "/js/votes.js";

const NO_PHOTO = "No photo yet";

const list = document.querySelector(".cards");
const statusText = document.querySelector(".status");
const moreButton = document.querySelector(".show-more");
const asked = new URLSearchParams(location.search).get("sort");
const sort = ["newest", "unseen"].includes(asked) ? asked : "best";
const shown = new Set(); // the ids of the posts on the page
let last = null; // the id of the last post we got
let received = 0; // how many posts we got, also the ones that were there already

document.querySelector(`.tab-${sort}`).setAttribute("aria-current", "page");
document.querySelector(".unseen-note").hidden = sort !== "unseen";

const NO_DOGS = sort === "unseen" ? "Someone saw every dog in the last 2 weeks." : "No dogs here yet. Be the first to post one!";

moreButton.addEventListener("click", loadPosts);
loadPosts();

async function loadPosts() {
  moreButton.disabled = true;
  statusText.textContent = "Loading…";
  try {
    const response = await fetch(nextPage());
    if (response.status === 401) return logInFirst();
    if (!response.ok) throw new Error(`list posts: ${response.status}`);
    const { posts, more } = await response.json();

    for (const post of posts) {
      received++;
      last = post.id;
      // Votes can change the order while you scroll, and then a post can come
      // a second time.
      if (shown.has(post.id)) continue;
      shown.add(post.id);
      list.append(makeCard(post));
    }
    statusText.textContent = received === 0 ? NO_DOGS : "";
    moreButton.textContent = "Show more";
    moreButton.hidden = !more;
  } catch (error) {
    console.error(error);
    statusText.textContent = "We couldn't load the dogs. Check your internet and try again.";
    moreButton.textContent = "Try again";
    moreButton.hidden = false;
  }
  moreButton.disabled = false;
}

function nextPage() {
  if (sort !== "newest") return `/api/posts?sort=${sort}&skip=${received}`;
  return last === null ? "/api/posts?sort=newest" : `/api/posts?sort=newest&before=${last}`;
}

function makeCard(post) {
  const photo = document.createElement("div");
  photo.className = "card-photo";
  photo.append(makePicture(post, () => photo.append(NO_PHOTO)) ?? NO_PHOTO);

  const title = document.createElement("h2");
  title.textContent = post.title;

  const byline = document.createElement("p");
  byline.append(`${post.username}, `, timeAgo(post.createdAt));
  if (post.likes > 0) byline.append(" · ", makeLikes(post.likes));

  const link = document.createElement("a");
  link.href = `/post/?id=${post.id}`;
  link.append(photo, title, byline);
  if (post.notSeenLately) {
    const seen = document.createElement("p");
    seen.className = "card-seen";
    seen.append(...lastSeen(post));
    link.append(seen);
  }

  const card = document.createElement("li");
  card.append(link);
  return card;
}
