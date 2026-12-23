// One dog's page, like /post/?id=12. It shows the best of what people wrote
// about the dog. Everything else, and the votes on it, are in the side panel
// (js/panel.js). Only the comments have their votes on the page.
//
// People wrote what's shown here, so only put it on the page with textContent,
// never with innerHTML. Otherwise a "nickname" with code in it would run in
// every visitor's browser.

import { setUpAddForm } from "/js/add-form.js";
import { setUpComments } from "/js/comments.js";
import { addedBy, makeText, ofKind, onPage, totalVotes } from "/js/contributions.js";
import { logInFirst } from "/js/log-in.js";
import { createMap, showRough } from "/js/map.js";
import { setUpPanel } from "/js/panel.js";
import { goToMerged, setUpSameVotes } from "/js/same-votes.js";
import { setUpSeen } from "/js/seen.js";
import { timeAgo } from "/js/time.js";
import { makePlayer, makeStill } from "/js/video.js";

const statusText = document.querySelector(".status");
const dog = document.querySelector(".dog");
const address = new URLSearchParams(location.search);
const id = address.get("id") ?? "";

let post; // the dog, as the backend sent it, with what you added since then
let photo; // the photo or video that's shown big
let player; // what plays it, if it's a video

try {
  post = await getPost(id);
  if (post) setUp();
  else if (post === null) statusText.textContent = "There is no such post. Maybe the link is wrong.";
} catch (error) {
  console.error(error);
  statusText.textContent = "We couldn't load this post. Check your internet and reload the page.";
}

// getPost returns null if there is no such post. If it was merged into another
// one, it returns that one. If you aren't logged in, it sends you to log in and
// returns nothing.
async function getPost(id) {
  if (!/^\d+$/.test(id)) return null;
  const response = await fetch(`/api/posts/${id}`);
  if (response.status === 401) return logInFirst();
  if (response.status === 404) return null;
  if (!response.ok) throw new Error(`get post: ${response.status}`);
  return (await response.json()).post;
}

function setUp() {
  statusText.hidden = true;
  dog.hidden = false; // before making the map, which has to know its size
  // The backend sends old links to the right address (see postPage in
  // pkg/router), but not if it had trouble with the database just then.
  if (address.has("from") || post.id !== Number(id)) {
    dog.querySelector(".merged-message").hidden = false;
    history.replaceState(history.state, "", `/post/?id=${post.id}`);
  }
  const showLocation = setUpMap();

  const showComments = setUpComments(dog.querySelector(".comments-part"), post.id, {
    onAdded: add,
    onDelete: remove,
    onVote: showTotal,
  });

  let voted = false;
  const openPanel = setUpPanel(document.querySelector(".panel"), () => post, {
    onVote: () => {
      voted = true;
      showTotal();
    },
    onDelete: remove,
    onClose: () => {
      if (voted) refresh(); // the votes may have changed what's best
      voted = false;
    },
  });
  dog.querySelector(".open-panel").addEventListener("click", () => openPanel());
  setUpAddForm(dog.querySelector(".add-part"), () => post, { onAdded: add, onSee: openPanel });
  const showSuggestions = setUpSameVotes(dog, () => post);
  const showSeen = setUpSeen(dog.querySelector(".seen-part"), () => post);

  show();

  function show() {
    document.title = `${post.title} – Awoofle`;
    dog.querySelector("h1").textContent = post.title;
    dog.querySelector(".byline").replaceChildren(`Posted by ${post.username}, `, timeAgo(post.createdAt));
    showTotal();
    showSeen();
    showSuggestions();
    showPhotos();
    showLocation();
    for (const section of dog.querySelectorAll("[data-kind]")) showTexts(section);
    showComments(ofKind(post, "comment"));
  }

  // add shows something you just added. It returns false if it's there already.
  function add(contribution) {
    if (post.contributions.some(({ id }) => id === contribution.id)) return false;
    // Comments show the newest first, and everything else the oldest first.
    if (contribution.kind === "comment") post.contributions.unshift(contribution);
    else post.contributions.push(contribution);
    if (contribution.kind === "photo" || contribution.kind === "video") photo = contribution;
    show();
    // If people dislike the old location, the new one can be the best already.
    if (contribution.kind === "location") refresh();
    return true;
  }

  function remove(contribution) {
    post.contributions = post.contributions.filter(({ id }) => id !== contribution.id);
    show();
    refresh(); // something else may be the best one now
  }

  // refresh gets the dog again. If that doesn't work, the page is still fine:
  // it only misses the newest order.
  async function refresh() {
    try {
      const newest = await getPost(post.id);
      if (!newest) return;
      if (newest.id !== post.id) return goToMerged(newest.id, post.id);
      post = newest;
      show();
    } catch (error) {
      console.error(error);
    }
  }
}

function showTotal() {
  const { likes, dislikes } = totalVotes(post);
  dog.querySelector(".total-likes").textContent = likes;
  dog.querySelector(".total-dislikes").textContent = -dislikes; // like on the buttons of js/votes.js
  dog.querySelector(".open-panel").setAttribute("aria-label", `All votes: ${likes} likes, ${dislikes} dislikes`);
}

// showPhotos shows one photo or video big. With more than one, small ones below
// it choose which one that is. The videos come after the photos.
function showPhotos() {
  const photos = [...onPage(post, "photo"), ...onPage(post, "video")];
  photo = photos.find(({ id }) => id === photo?.id) ?? photos[0];

  const list = dog.querySelector(".thumbnails"); // hidden while there's only one
  list.replaceChildren(
    ...photos.map((other, i) => {
      const button = document.createElement("button");
      button.type = "button";
      if (other.kind === "video") {
        button.className = "video-thumbnail";
        button.setAttribute("aria-label", `Show video, number ${i + 1}`);
        button.append(makeStill(other.url));
      } else {
        const image = document.createElement("img");
        image.src = other.url;
        image.alt = `Show photo ${i + 1}`;
        button.append(image);
      }
      button.addEventListener("click", () => {
        photo = other;
        showBigPhoto(photos, list);
      });
      const item = document.createElement("li");
      item.append(button);
      return item;
    }),
  );
  showBigPhoto(photos, list);
}

function showBigPhoto(photos, list) {
  const image = dog.querySelector(".big-photo img");
  const isVideo = photo?.kind === "video";
  image.hidden = !photo || isVideo;
  // Keep the player if it's still the same video. Someone may be watching it
  // while the page changes, for example after a vote.
  if (player && player.dataset.id !== String(photo?.id)) {
    player.remove();
    player = null;
  }
  dog.querySelector(".no-photo").hidden = Boolean(photo);
  dog.querySelector(".photo-by").replaceChildren(...(photo ? addedBy(photo, post) : []));
  if (!photo) return;

  const number = photos.indexOf(photo);
  if (!isVideo) {
    image.src = photo.url;
    image.alt = `Photo ${number + 1} of ${photos.length}`;
  } else if (!player) {
    player = makePlayer(photo.url, `Video by ${photo.username}`);
    player.dataset.id = photo.id;
    dog.querySelector(".big-photo").append(player);
  }
  list.querySelectorAll("button").forEach((button, i) => button.setAttribute("aria-pressed", i === number));
}

// showTexts fills one part of the page, like the tendencies, or hides it if
// there is nothing to show.
function showTexts(section) {
  const contributions = onPage(post, section.dataset.kind);
  section.hidden = contributions.length === 0;
  section.querySelector("ul").replaceChildren(
    ...contributions.map((contribution) => {
      const item = document.createElement("li");
      item.append(makeText(contribution), ...addedBy(contribution, post));
      return item;
    }),
  );
}

// setUpMap makes the map. It returns a function that shows where the dog is
// now, for when the best location changed.
function setUpMap() {
  const section = dog.querySelector(".location-part");
  let shown = [post.lat, post.lng];
  const map = createMap(section.querySelector(".map")).setView(shown, 15);
  const movePin = showRough(map, shown);

  return () => {
    const place = [post.lat, post.lng];
    // Only move the map if the pin did. Someone may be looking around on it.
    if (String(place) !== String(shown)) {
      movePin(place);
      map.setView(place, 15);
      shown = place;
    }
    const [current] = onPage(post, "location");
    section.querySelector(".location-by").replaceChildren(...(current ? addedBy(current, post) : []));
    // See readAddress in js/big-map.js. 15 shows the whole circle.
    section.querySelector(".big-map-link").href = "/map/#" + [15, ...place].join("/");
  };
}
