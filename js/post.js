// One dog's page, like /post/?id=12.
//
// People wrote what's shown here, so only put it on the page with textContent,
// never with innerHTML. Otherwise a "nickname" with code in it would run in
// every visitor's browser.

import { setUpAddForm } from "/js/add-form.js";
import { showComments } from "/js/comments.js";
import { makeDeleteButton } from "/js/delete-button.js";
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

  const showPhoto = setUpPhotos(post);
  const shown = new Set(); // the ids of the contributions on the page
  // Returns false if the contribution is there already.
  const showContribution = (contribution) => {
    if (shown.has(contribution.id)) return false;
    shown.add(contribution.id);
    if (contribution.kind === "photo") showPhoto(contribution);
    else showText(contribution, post);
    return true;
  };

  const { contributions } = post;
  contributions.filter(({ kind }) => kind !== "comment").forEach(showContribution);
  dog.querySelector(".thumbnails button")?.click(); // start with the first photo

  showMap([post.lat, post.lng]);
  setUpAddForm(dog.querySelector(".add-part"), post.id, showContribution);
  showComments(
    dog.querySelector(".comments-part"),
    post.id,
    contributions.filter(({ kind }) => kind === "comment"),
  );
}

// setUpPhotos returns a function that adds a photo to the page and shows it
// big. The small ones below it choose which photo is the big one; the votes
// are for that one. Without photos, the page says "No photo yet".
function setUpPhotos(post) {
  const big = document.createElement("img");
  const bigPhoto = dog.querySelector(".big-photo");
  const noPhoto = [...bigPhoto.children];
  const list = dog.querySelector(".thumbnails"); // hidden while there's only one
  const details = dog.querySelector(".photo-details");
  let number = 0;

  return (photo) => {
    number++;
    const name = `photo ${number}`; // number itself changes with the next photo
    const image = document.createElement("img");
    image.src = photo.url;
    image.alt = `Show ${name}`;
    const button = document.createElement("button");
    button.type = "button";
    button.append(image);
    const item = document.createElement("li");
    item.append(button);
    list.append(item);

    const about = [votesOn(photo, name), ...addedBy(photo, post)];
    if (photo.mine) about.push(makeDeleteButton(photo, name, remove));
    button.addEventListener("click", () => {
      if (!big.isConnected) bigPhoto.replaceChildren(big);
      big.src = photo.url;
      big.alt = `This is ${name}`;
      for (const other of list.querySelectorAll("button")) other.setAttribute("aria-pressed", other === button);
      details.replaceChildren(...about);
    });
    button.click();

    function remove() {
      item.remove();
      const other = list.querySelector("button");
      if (other) return other.click();
      bigPhoto.replaceChildren(...noPhoto);
      details.replaceChildren();
    }
  };
}

// showText puts a nickname, breed, ear tag, tendency or notes in its part of
// the page. A part is hidden while there's nothing in it. Locations don't have
// one: the map shows where the dog is.
function showText(contribution, post) {
  const section = dog.querySelector(`[data-kind="${contribution.kind}"]`);
  if (!section) return;
  section.hidden = false;

  const text = document.createElement("div");
  text.className = "entry-text";
  if (contribution.kind === "ear_tag") text.append(...earTagLabel(contribution.body));
  else text.textContent = contribution.body;
  const name = contribution.kind === "notes" ? "these notes" : text.textContent;
  if (contribution.isFirst) {
    const badge = document.createElement("span");
    badge.className = "badge";
    badge.textContent = "first";
    text.append(" ", badge);
  }

  const main = document.createElement("div");
  main.className = "entry-main";
  main.append(text, ...addedBy(contribution, post));
  const item = document.createElement("li");
  item.className = "entry";
  item.append(main, votesOn(contribution, name));
  // The title needs the poster's own nickname, so that one stays.
  if (contribution.mine && !contribution.isFirst) {
    main.append(
      makeDeleteButton(contribution, name, () => {
        item.remove();
        section.hidden = section.querySelectorAll("li").length === 0;
      }),
    );
  }
  section.querySelector("ul").append(item);
}

// addedBy returns "by Rexy" for what someone other than the poster added, or
// nothing.
function addedBy(contribution, post) {
  if (contribution.username === post.username) return [];
  const by = document.createElement("span");
  by.className = "added-by";
  by.textContent = `by ${contribution.username}`;
  return [by];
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
