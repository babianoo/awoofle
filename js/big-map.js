// The big map: a pin for every dog. Tapping a pin opens a small card, and
// tapping the card opens the dog's page.
//
// People wrote what's on the cards, so only use textContent, never innerHTML.
// See js/post.js. Leaflet reads a text as HTML too, so always give it an
// element.

import { createMap, findMe, TBILISI } from "/js/map.js";
import { timeAgo } from "/js/time.js";

const map = createMap(document.querySelector(".map"), { wheelZoom: true }).setView(TBILISI, 12);
const message = document.querySelector(".map-message");
const locationButton = document.querySelector(".use-location");

locationButton.addEventListener("click", async () => {
  message.textContent = "";
  locationButton.disabled = true;
  try {
    await findMe(map);
  } catch (error) {
    console.error(error);
    message.textContent = "We couldn't get your location. You can find the place on the map yourself.";
  }
  locationButton.disabled = false;
});

try {
  const response = await fetch("/api/pins");
  if (!response.ok) throw new Error(`get pins: ${response.status}`);
  const { pins } = await response.json();
  for (const pin of pins) addPin(pin);
  message.textContent = pins.length === 0 ? "No dogs here yet. Be the first to post one!" : "";
} catch (error) {
  console.error(error);
  message.textContent = "We couldn't load the dogs. Check your internet and reload the page.";
}

function addPin(pin) {
  L.marker([pin.lat, pin.lng], { alt: pin.title })
    // A function, so that the card and its photo are only made and loaded
    // when someone opens it.
    .bindPopup(() => makeCard(pin), { className: "dog-popup", minWidth: 210, maxWidth: 210 })
    .addTo(map);
}

function makeCard(pin) {
  const card = document.createElement("a");
  card.className = "map-card";
  card.href = `/post/?id=${pin.id}`;

  if (pin.photo) {
    const image = document.createElement("img");
    image.src = pin.photo;
    image.alt = "";
    card.append(image);
  }
  const title = document.createElement("strong");
  title.textContent = pin.title;
  card.append(title, timeAgo(pin.createdAt));
  return card;
}
