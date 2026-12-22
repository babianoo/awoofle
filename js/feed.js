// The feed, 20 posts at a time. It has two tabs: /feed/ shows the best posts
// first, and /feed/?sort=newest the newest ones.
//
// People wrote what's shown here, so only use textContent, never innerHTML.
// See js/post.js.

import { logInFirst } from "/js/log-in.js";
import { timeAgo } from "/js/time.js";

const list = document.querySelector(".cards");
const statusText = document.querySelector(".status");
const moreButton = document.querySelector(".show-more");
const newest = new URLSearchParams(location.search).get("sort") === "newest";
const shown = new Set(); // the ids of the posts on the page
let last = null; // the id of the last post we got
let received = 0; // how many posts we got, also the ones that were there already

document.querySelector(newest ? ".tab-newest" : ".tab-best").setAttribute("aria-current", "page");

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
    statusText.textContent = received === 0 ? "No dogs here yet. Be the first to post one!" : "";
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
  if (!newest) return `/api/posts?sort=best&skip=${received}`;
  return last === null ? "/api/posts?sort=newest" : `/api/posts?sort=newest&before=${last}`;
}

function makeCard(post) {
  const photo = document.createElement("div");
  photo.className = "card-photo";
  if (post.photo) {
    const image = document.createElement("img");
    image.loading = "lazy"; // only load photos that are about to be seen
    image.src = post.photo;
    image.alt = "";
    photo.append(image);
  } else {
    photo.textContent = "No photo yet";
  }

  const title = document.createElement("h2");
  title.textContent = post.title;

  const byline = document.createElement("p");
  byline.append(`${post.username}, `, timeAgo(post.createdAt));
  if (post.likes > 0) {
    const thumb = document.createElement("span");
    thumb.className = "thumb";
    const likes = document.createElement("span");
    likes.className = "likes";
    likes.title = post.likes === 1 ? "1 like" : `${post.likes} likes`;
    likes.append(thumb, String(post.likes));
    byline.append(" · ", likes);
  }

  const link = document.createElement("a");
  link.href = `/post/?id=${post.id}`;
  link.append(photo, title, byline);

  const card = document.createElement("li");
  card.append(link);
  return card;
}
