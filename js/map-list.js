// The list next to the big map, with the dogs that are on the screen. On phones
// it's under the map: only a bar shows, and tapping it or swiping it up opens
// the list.
//
// People wrote what's shown here, so only use textContent, never innerHTML.
// See js/post.js.

import { timeAgo } from "/js/time.js";
import { makeLikes } from "/js/votes.js";

// How many dogs show at first, and how many more with each "Show more".
// Hundreds of photos at once would make dragging the map slow.
const PAGE = 30;

// setUpMapList makes the list work. onPoint is called with a pin when someone
// points at its dog in the list, and with null when they stop.
//
// It returns two functions: setPins, to call once with all the pins, and
// showArea, to call with the part of the map on the screen when that changes.
export function setUpMapList(section, { onPoint }) {
  const bar = section.querySelector(".list-bar");
  const counts = section.querySelectorAll(".list-count");
  const content = section.querySelector(".list-content");
  const tabs = section.querySelectorAll(".tabs button");
  const emptyText = section.querySelector(".list-empty");
  const list = section.querySelector("ul");
  const moreButton = section.querySelector(".show-more");

  const items = new Map(); // id → the list item, so that photos load only once
  let orders = { best: [], newest: [] }; // all pins, in both orders
  let sort = new URLSearchParams(location.search).get("sort") === "newest" ? "newest" : "best";
  let area = null;
  let dogs = []; // the ones on the screen
  let most = PAGE;

  /* ---- Best and Newest ---- */

  // The address remembers the tab, like in the feed. So it's still the same one
  // when you come back from a dog's page.
  for (const tab of tabs) {
    tab.addEventListener("click", () => {
      sort = tab.dataset.sort;
      const search = sort === "newest" ? "?sort=newest" : location.pathname;
      history.replaceState(history.state, "", search + location.hash);
      showTabs();
      update();
    });
  }
  showTabs();

  function showTabs() {
    for (const tab of tabs) tab.setAttribute("aria-pressed", tab.dataset.sort === sort);
  }

  /* ---- Opening it on phones ---- */

  let startY = 0;
  let swiped = false;
  bar.addEventListener("pointerdown", (event) => {
    bar.setPointerCapture(event.pointerId); // the finger may leave the bar
    startY = event.clientY;
    swiped = false;
  });
  bar.addEventListener("pointerup", (event) => {
    const distance = event.clientY - startY;
    if (Math.abs(distance) < 20) return; // a tap; "click" comes next
    swiped = true;
    setOpen(distance < 0);
  });
  bar.addEventListener("click", () => {
    if (!swiped) setOpen(!section.classList.contains("open"));
    swiped = false;
  });
  // The browser's history remembers it for when you come back from a dog's page.
  setOpen(history.state?.listOpen === true);

  function setOpen(open) {
    section.classList.toggle("open", open);
    bar.setAttribute("aria-expanded", open);
    history.replaceState({ ...history.state, listOpen: open }, "");
  }

  /* ---- The dogs ---- */

  moreButton.addEventListener("click", () => {
    const next = most;
    most += PAGE;
    showDogs();
    list.children[next]?.querySelector("a").focus({ preventScroll: true });
  });

  for (const type of ["mouseover", "focusin"]) list.addEventListener(type, point);
  for (const type of ["mouseleave", "focusout"]) list.addEventListener(type, () => onPoint(null));

  function point(event) {
    const id = Number(event.target.closest("li")?.dataset.id);
    onPoint(dogs.find((dog) => dog.id === id) ?? null);
  }

  // The backend sorted both orders already. Picking the ones on the screen out
  // of a sorted list keeps them sorted, so moving the map never has to sort.
  function update() {
    if (!area) return;
    const before = dogs;
    dogs = orders[sort].filter(({ lat, lng }) => area.contains([lat, lng]));
    // Without a change, keep the place where someone scrolled to.
    if (dogs.length > 0 && dogs.length === before.length && dogs.every((dog, i) => dog === before[i])) return;

    most = PAGE;
    showDogs();
    content.scrollTop = 0;
  }

  function showDogs() {
    say(dogs.length === 1 ? "1 dog on the screen" : `${dogs.length} dogs on the screen`);
    emptyText.hidden = dogs.length > 0;
    list.replaceChildren(...dogs.slice(0, most).map(getItem));
    moreButton.hidden = dogs.length <= most;
  }

  function say(text) {
    for (const count of counts) count.textContent = text;
  }

  function getItem(dog) {
    if (!items.has(dog.id)) items.set(dog.id, makeItem(dog));
    return items.get(dog.id);
  }

  return {
    setPins(pins) {
      orders = { newest: pins, best: pins.toSorted((a, b) => a.best - b.best) };
      update();
    },
    showArea(newArea) {
      area = newArea;
      update();
    },
    // Says something instead of the number of dogs, like that loading failed.
    say,
  };
}

function makeItem(dog) {
  const photo = document.createElement("div");
  photo.className = "list-photo";
  if (dog.photo) {
    const image = document.createElement("img");
    image.loading = "lazy";
    image.src = dog.photo;
    image.alt = "";
    photo.append(image);
  }

  const title = document.createElement("strong");
  title.textContent = dog.title;
  const byline = document.createElement("p");
  byline.append(timeAgo(dog.createdAt));
  if (dog.likes > 0) byline.append(" · ", makeLikes(dog.likes));
  const text = document.createElement("div");
  text.append(title, byline);

  const link = document.createElement("a");
  link.href = `/post/?id=${dog.id}`;
  link.append(photo, text);
  const item = document.createElement("li");
  item.dataset.id = dog.id;
  item.append(link);
  return item;
}
