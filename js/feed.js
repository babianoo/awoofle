// The feed: the newest posts, 20 at a time.
//
// People wrote what's shown here, so only use textContent, never innerHTML.
// See js/post.js.

import { timeAgo } from "/js/time.js";

const list = document.querySelector(".cards");
const statusText = document.querySelector(".status");
const moreButton = document.querySelector(".show-more");
let last = null; // the id of the last post on the page

moreButton.addEventListener("click", loadPosts);
loadPosts();

async function loadPosts() {
  moreButton.disabled = true;
  statusText.textContent = "Loading…";
  try {
    const response = await fetch(last === null ? "/api/posts" : `/api/posts?before=${last}`);
    if (!response.ok) throw new Error(`list posts: ${response.status}`);
    const { posts, more } = await response.json();

    for (const post of posts) {
      list.append(makeCard(post));
      last = post.id;
    }
    statusText.textContent = last === null ? "No dogs here yet. Be the first to post one!" : "";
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
