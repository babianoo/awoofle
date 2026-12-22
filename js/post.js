// One dog's page, like /post/?id=12.
//
// People wrote what's shown here, so only put it on the page with textContent,
// never with innerHTML. Otherwise a "nickname" with code in it would run in
// every visitor's browser.

import { showComments } from "/js/comments.js";
import { earTagLabel } from "/js/ear-tags.js";
import { createMap } from "/js/map.js";
import { timeAgo } from "/js/time.js";
import { makeVoteButtons } from "/js/votes.js";

const statusText = document.querySelector(".status");
const dog = document.querySelector(".dog");

const id = new URLSearchParams(location.search).get("id") ?? "";
try {
  const post = await getPost(id);
  if (post) show(post);
  else statusText.textContent = "There is no such post. Maybe the link is wrong.";
} catch (error) {
  console.error(error);
  statusText.textContent = "We couldn't load this post. Check your internet and reload the page.";
}

// getPost returns null if there is no such post.
async function getPost(id) {
  if (!/^\d+$/.test(id)) return null;
  const response = await fetch(`/api/posts/${id}`);
  if (response.status === 404) return null;
  if (!response.ok) throw new Error(`get post: ${response.status}`);
  return (await response.json()).post;
}

function show(post) {
  statusText.hidden = true;
  dog.hidden = false; // before making the map, which has to know its size
  document.title = `${post.title} – Awoofle`;
  dog.querySelector("h1").textContent = post.title;
  dog.querySelector(".byline").append(`Posted by ${post.username}, `, timeAgo(post.createdAt));
  dog.querySelector(".dog-votes").append(makeVoteButtons(`/api/posts/${post.id}`, post, "this dog"));

  const ofKind = (kind) => post.contributions.filter((contribution) => contribution.kind === kind);
  showPhotos(ofKind("photo"));
  for (const section of dog.querySelectorAll("[data-kind]")) {
    showTexts(section, ofKind(section.dataset.kind));
  }
  showMap([post.lat, post.lng]);
  showComments(dog.querySelector(".comments-part"), post.id, ofKind("comment"));
}

// showPhotos shows the first photo big. With more than one, small ones below
// it choose which photo is the big one. The votes are for the big one.
function showPhotos(photos) {
  if (photos.length === 0) return; // leaves "No photo yet"

  const big = document.createElement("img");
  dog.querySelector(".big-photo").replaceChildren(big);
  const list = dog.querySelector(".thumbnails");
  const votes = photos.map((photo, i) => votesOn(photo, `photo ${i + 1}`));

  const choose = (number) => {
    big.src = photos[number].url;
    big.alt = `Photo ${number + 1} of ${photos.length}`;
    [...list.children].forEach((item, i) => item.firstChild.setAttribute("aria-pressed", i === number));
    dog.querySelector(".photo-votes").replaceChildren(votes[number]);
  };

  if (photos.length > 1) {
    photos.forEach((photo, i) => {
      const image = document.createElement("img");
      image.src = photo.url;
      image.alt = `Show photo ${i + 1}`;
      const button = document.createElement("button");
      button.type = "button";
      button.append(image);
      button.addEventListener("click", () => choose(i));
      const item = document.createElement("li");
      item.append(button);
      list.append(item);
    });
  }
  choose(0);
}

// showTexts fills one part of the page, like the tendencies, or hides it if
// there is nothing to show.
function showTexts(section, contributions) {
  section.hidden = contributions.length === 0;
  const list = section.querySelector("ul");
  for (const contribution of contributions) {
    const text = document.createElement("div");
    text.className = "entry-text";
    if (contribution.kind === "ear_tag") text.append(...earTagLabel(contribution.body));
    else text.textContent = contribution.body;
    const name = text.textContent; // without the badge
    if (contribution.isFirst) {
      const badge = document.createElement("span");
      badge.className = "badge";
      badge.textContent = "first";
      text.append(" ", badge);
    }

    const item = document.createElement("li");
    item.className = "entry";
    item.append(text, votesOn(contribution, contribution.kind === "notes" ? "these notes" : name));
    list.append(item);
  }
}

function votesOn(contribution, name) {
  return makeVoteButtons(`/api/contributions/${contribution.id}`, contribution, name);
}

function showMap(place) {
  const map = createMap(dog.querySelector(".map")).setView(place, 15);
  // The circle shows that the dog is somewhere around here, not exactly at
  // the pin: the location was rounded to about 100 meters.
  L.circle(place, { radius: 100, color: "#23232A", weight: 2, fillColor: "#A6768E", fillOpacity: 0.35, interactive: false }).addTo(map);
  L.marker(place, { keyboard: false, interactive: false }).addTo(map);
  // See readAddress in js/big-map.js. 17 is close enough to tell streets apart.
  dog.querySelector(".big-map-link").href = "/map/#" + [17, ...place].join("/");
}
