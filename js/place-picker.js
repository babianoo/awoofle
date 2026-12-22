// Picking the place where you saw a dog, by tapping a map. The "New post" form
// uses it, and "Seen somewhere else" on a dog's page.

import { createMap, findMe } from "/js/map.js";

// makePlacePicker makes the map in a part of a form work, together with its
// "Use my location" button and its message. center and zoom are what the map
// shows first. onPlace is called with the place, every time the pin moves.
export function makePlacePicker(section, { center, zoom, onPlace }) {
  const element = section.querySelector(".map");
  const message = section.querySelector(".location-message");
  const findButton = section.querySelector(".use-location");
  const map = createMap(element).setView(center, zoom);
  let pin = null;

  function placePin(place) {
    message.textContent = "";
    if (pin) pin.setLatLng(place);
    else pin = L.marker(place, { keyboard: false, interactive: false }).addTo(map);
    onPlace(pin.getLatLng());
  }

  map.on("click", (event) => placePin(event.latlng));
  map.on("keydown", ({ originalEvent }) => {
    if (originalEvent.key === "Enter" && originalEvent.target === element) placePin(map.getCenter());
  });

  // This only moves the map and doesn't place the pin. Otherwise people who post
  // from home would put their home on the map without noticing.
  findButton.addEventListener("click", async () => {
    message.textContent = "";
    findButton.disabled = true;
    try {
      await findMe(map);
      message.textContent = "Now tap the map where you saw the dog.";
    } catch (error) {
      console.error(error);
      message.textContent = "We couldn't get your location. You can find the place on the map yourself.";
    }
    findButton.disabled = false;
  });

  return {
    map,
    // The place of the pin, or undefined if there is none yet.
    place: () => pin?.getLatLng(),
    // Tells people that they forgot the pin.
    ask() {
      message.textContent = "Tap the map where you saw the dog.";
      element.scrollIntoView({ block: "center" });
    },
    // Takes the pin away again.
    clear() {
      pin?.remove();
      pin = null;
      message.textContent = "";
    },
  };
}
