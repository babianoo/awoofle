// The "New post" form: a map to pick the place, photos that upload while you
// type, and a list of tendencies. The backend checks the rules and writes the
// error messages.

import { user } from "/js/header.js";
import { addEarTagChoices } from "/js/ear-tags.js";
import { createMap, findMe, TBILISI } from "/js/map.js";
import { makePhotoPicker, makeRemoveButton } from "/js/photo-picker.js";
import { setUpSameDog } from "/js/same-dog.js";

const MAX_PHOTOS = 6;
const MAX_TENDENCIES = 10;

const form = document.querySelector(".post-form");
const errorBox = form.querySelector(".form-error");
const postButton = form.querySelector(".submit-button");

// Only people with an account can post. Log in, then come back here. If the
// backend can't be reached, user is undefined, and the form stays.
user.then((user) => {
  if (user === null) location.replace("/login/?next=/new/");
});

// Posts can't be edited, so don't let the Enter key send a half-finished one.
form.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && event.target.matches("input")) event.preventDefault();
});

/* ---- Location ---- */

const mapElement = form.querySelector(".map");
const locationMessage = form.querySelector(".location-message");
const locationButton = form.querySelector(".use-location");

const map = createMap(mapElement).setView(TBILISI, 12);
let pin = null;

function placePin(place) {
  locationMessage.textContent = "";
  if (pin) pin.setLatLng(place);
  else pin = L.marker(place, { keyboard: false, interactive: false }).addTo(map);
  askSameDog(pin.getLatLng());
}

map.on("click", (event) => placePin(event.latlng));
map.on("keydown", ({ originalEvent }) => {
  if (originalEvent.key === "Enter" && originalEvent.target === mapElement) placePin(map.getCenter());
});

// This only moves the map and doesn't place the pin. Otherwise people who post
// from home would put their home on the map without noticing.
locationButton.addEventListener("click", async () => {
  locationMessage.textContent = "";
  locationButton.disabled = true;
  try {
    await findMe(map);
    locationMessage.textContent = "Now tap the map where you saw the dog.";
  } catch (error) {
    console.error(error);
    locationMessage.textContent = "We couldn't get your location. You can find the place on the map yourself.";
  }
  locationButton.disabled = false;
});

/* ---- Is this the same dog? ---- */

let sameAs = null; // the dog that this is, if it's there already

// Then the form only adds to that dog, which has a nickname and a place.
const askSameDog = setUpSameDog(form.querySelector(".same-dog"), (dog) => {
  sameAs = dog;
  form.elements.nickname.required = dog === null;
  form.querySelector(".nickname-optional").hidden = dog === null;
  form.querySelector(".place-group").hidden = dog !== null;
  errorBox.textContent = "";
  refresh();
});

/* ---- Photos ---- */

const picker = makePhotoPicker(form.querySelector(".photo-picker"), {
  max: MAX_PHOTOS,
  onChange: () => refresh(),
  // The box above the Post button can be about a photo too.
  onFix: () => (errorBox.textContent = ""),
});

/* ---- Ear tag ---- */

addEarTagChoices(form.querySelector(".tag-choices"));

/* ---- Tendencies ---- */

const tendencyInput = form.querySelector("#tendency");
const tendencyButton = form.querySelector(".add-tendency");
const tendencyList = form.querySelector(".tendencies");
const tendencies = [];

tendencyButton.addEventListener("click", () => {
  addTendency();
  tendencyInput.focus();
});
tendencyInput.addEventListener("keydown", (event) => {
  // isComposing: Enter can also mean "use this word" on some keyboards.
  if (event.key === "Enter" && !event.isComposing) addTendency();
});

function addTendency() {
  const text = tendencyInput.value.trim();
  tendencyInput.value = "";
  if (!text || tendencies.length === MAX_TENDENCIES) return;

  const tendency = { text };
  tendencies.push(tendency);

  const item = document.createElement("li");
  const name = document.createElement("span");
  name.textContent = text;
  const removeButton = makeRemoveButton(`Remove "${text}"`);
  removeButton.addEventListener("click", () => {
    tendencies.splice(tendencies.indexOf(tendency), 1);
    item.remove();
    refresh();
  });
  item.append(name, removeButton);
  tendencyList.append(item);
  refresh();
}

/* ---- Posting ---- */

// One id for this form, however many times it's sent. If the answer gets lost
// on a bad connection, sending it again finds the post that was already made.
const formId = crypto.randomUUID();
let sending = false;

// refresh updates everything that depends on what's in the form.
function refresh() {
  tendencyInput.disabled = tendencyButton.disabled = tendencies.length === MAX_TENDENCIES;

  const uploading = picker.busy();
  postButton.disabled = sending || uploading;
  const post = sameAs ? `Add to ${sameAs.nickname}` : "Post";
  postButton.textContent = sending ? "Posting…" : uploading ? "Waiting for the photos…" : post;
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  errorBox.textContent = "";
  if (!pin) {
    locationMessage.textContent = "Tap the map where you saw the dog.";
    mapElement.scrollIntoView({ block: "center" });
    return;
  }
  if (picker.failed()) {
    errorBox.textContent = "One of the photos didn't upload. Try it again or remove it.";
    return;
  }
  addTendency(); // in case they typed one and didn't press Add

  const { lat, lng } = pin.getLatLng();
  sending = true;
  refresh();
  try {
    const response = await fetch(form.action, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        formId,
        sameAs: sameAs?.id ?? 0,
        nickname: form.elements.nickname.value,
        lat,
        lng,
        place: form.elements.place.value,
        breed: form.elements.breed.value,
        earTag: form.elements.earTag.value,
        tendencies: tendencies.map((tendency) => tendency.text),
        notes: form.elements.notes.value,
        files: picker.keys(),
      }),
    });
    const answer = await response.json();
    if (response.ok) {
      // replace: the Back button shouldn't lead to a form that's already sent.
      location.replace("/post/?id=" + answer.id);
      return; // leave the button off while the next page loads
    }
    errorBox.textContent = answer.error;
  } catch (error) {
    console.error(error);
    errorBox.textContent = "Couldn't reach Awoofle. Check your internet and try again.";
  }
  sending = false;
  refresh();
});

refresh();
