// The big map: a pin for every dog. Tapping a pin opens a small card, and
// tapping the card opens the dog's page. Dogs that are close together get one
// round pin with a number. Tapping that zooms in until they come apart. Next to
// the map is a list of the dogs on the screen (js/map-list.js).
//
// People wrote what's on the cards, so only use textContent, never innerHTML.
// See js/post.js. Leaflet reads a text as HTML too, so always give it an
// element.

import { groupPins } from "/js/groups.js";
import { logInFirst } from "/js/log-in.js";
import { createMap, findMe, TBILISI } from "/js/map.js";
import { setUpMapList } from "/js/map-list.js";
import { timeAgo } from "/js/time.js";

const map = createMap(document.querySelector(".map"), { wheelZoom: true });
const start = readAddress() ?? { place: TBILISI, zoom: 12 };
map.setView(start.place, start.zoom);

const markers = L.layerGroup().addTo(map);
let groups = []; // all of them, at the current zoom
const shown = new Map(); // the ones on the map: group → its marker
const message = document.querySelector(".map-message");
const locationButton = document.querySelector(".use-location");
const list = setUpMapList(document.querySelector(".dog-list"), { onPoint: lightUp });

// How the cards look (Leaflet calls them popups).
const CARD = { className: "dog-popup", minWidth: 210, maxWidth: 210 };

/* ---- The address ---- */

// The address says which part of the map you see: /map/#15/41.711/44.8 is the
// zoom, the latitude and the longitude. So the Back button returns to where
// you were, and you can share a part of the map.
function readAddress() {
  const [zoom, lat, lng] = location.hash.slice(1).split("/").map(Number);
  // Parts that are missing or aren't numbers fail these checks too.
  const good = zoom >= 0 && zoom <= 19 && Math.abs(lat) <= 85 && Math.abs(lng) <= 180;
  return good ? { place: [lat, lng], zoom: Math.round(zoom) } : null;
}

// replaceState and not a normal link, or the Back button would go through
// every single move of the map.
map.on("moveend", () => {
  const { lat, lng } = map.getCenter().wrap(); // wrap: the world repeats sideways
  const parts = [map.getZoom(), Number(lat.toFixed(5)), Number(lng.toFixed(5))];
  history.replaceState(history.state, "", "#" + parts.join("/"));
});

// Opening the list on a phone makes the map smaller. Leaflet only notices when
// the whole window changes. This also slides the map up a bit, so that the dogs
// in the middle stay in the middle.
new ResizeObserver(() => map.invalidateSize({ animate: true })).observe(map.getContainer());

// Someone changed the address by hand, or opened a link to another part.
window.addEventListener("hashchange", () => {
  const view = readAddress();
  // Leaflet ignores a jump while it's still animating the last one.
  if (view) map.setView(view.place, view.zoom, { animate: false });
});

// Vercel's visitor counter sends the address of the page. Leave the place out:
// after "Use my location", that's where the visitor is.
window.va ??= (...what) => (window.vaq ??= []).push(what);
window.va("beforeSend", (event) => ({ ...event, url: event.url.split("#")[0] }));

/* ---- Use my location ---- */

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

/* ---- Pins ---- */

try {
  await loadPins();
} catch (error) {
  console.error(error);
  message.textContent = "We couldn't load the dogs. Check your internet and reload the page.";
  list.say("No dogs to show");
}

async function loadPins() {
  const response = await fetch("/api/pins");
  if (response.status === 401) return logInFirst();
  if (!response.ok) throw new Error(`get pins: ${response.status}`);
  const { pins } = await response.json();
  regroup(pins);
  showGroups();
  // After zooming, the dogs are further apart or closer together. Leaflet
  // sends "moveend" after zooming too, right after "zoomend".
  map.on("zoomend", () => regroup(pins));
  map.on("moveend", showGroups);
  list.setPins(pins);
  list.showArea(map.getBounds());
  map.on("moveend", () => list.showArea(map.getBounds()));
  message.textContent = pins.length === 0 ? "No dogs here yet. Be the first to post one!" : "";
}

function regroup(pins) {
  groups = groupPins(pins, (pin) => map.project([pin.lat, pin.lng]));
  markers.clearLayers();
  shown.clear();
}

// showGroups shows the groups on the screen and half a screen around it.
// Showing all of them makes zooming slow on phones once there are hundreds.
function showGroups() {
  const area = map.getBounds().pad(0.5);
  for (const group of groups) {
    const [first] = group.pins;
    const inside = area.contains([first.lat, first.lng]);
    if (inside && !shown.has(group)) {
      const marker = group.pins.length === 1 ? makePin(first) : makeGroup(group.pins);
      shown.set(group, marker);
      markers.addLayer(marker);
    } else if (!inside && shown.has(group)) {
      markers.removeLayer(shown.get(group));
      shown.delete(group);
    }
  }
}

// lightUp shows which pin belongs to a dog in the list. With null, none is lit.
function lightUp(pin) {
  for (const [group, marker] of shown) {
    marker.getElement()?.classList.toggle("lit", pin !== null && group.pins.includes(pin));
  }
}

function makePin(pin) {
  // The card comes from a function, so that it and its photo are only made
  // and loaded when someone opens it.
  return L.marker([pin.lat, pin.lng], { alt: pin.title }).bindPopup(() => makeCard(pin), CARD);
}

function makeGroup(pins) {
  const [first] = pins;
  const marker = L.marker([first.lat, first.lng], {
    title: `${pins.length} dogs`,
    icon: L.divIcon({
      className: "group-pin",
      html: String(pins.length),
      iconSize: [44, 44],
      popupAnchor: [0, -20], // so that the list doesn't cover the number
    }),
  });

  // Zooming in can't separate dogs at exactly the same spot, so list them.
  if (pins.every((pin) => pin.lat === first.lat && pin.lng === first.lng)) {
    return marker.bindPopup(() => makeList(pins), { ...CARD, maxHeight: 280 });
  }
  const zoomIn = () => {
    const area = L.latLngBounds(pins.map((pin) => [pin.lat, pin.lng]));
    const zoom = map.getBoundsZoom(area, false, L.point(60, 60)); // 60: not right at the edge
    map.setView(area.getCenter(), Math.min(Math.max(zoom, map.getZoom() + 1), map.getMaxZoom()));
    map.getContainer().focus({ preventScroll: true }); // the pin that had it is gone after zooming
  };
  // Leaflet only sends "click" for the mouse and for touch.
  return marker.on("click", zoomIn).on("keypress", ({ originalEvent }) => {
    if (originalEvent.key === "Enter") zoomIn();
  });
}

function makeList(pins) {
  const list = document.createElement("div");
  const heading = document.createElement("h2");
  heading.textContent = `${pins.length} dogs here`;
  list.append(heading, ...pins.map(makeCard));
  list.className = "map-list";
  return list;
}

function makeCard(pin) {
  const card = document.createElement("a");
  card.className = "map-card";
  card.href = `/post/?id=${pin.id}`;

  if (pin.photo) {
    const image = document.createElement("img");
    image.src = pin.photo;
    image.alt = "";
    image.loading = "lazy"; // for long lists
    card.append(image);
  }
  const title = document.createElement("strong");
  title.textContent = pin.title;
  card.append(title, timeAgo(pin.createdAt));
  return card;
}
