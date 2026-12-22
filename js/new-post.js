// The "New post" form: a map to pick the place, photos that upload while you
// type, and a list of tendencies. The backend checks the rules and writes the
// error messages.

import { user } from "/js/header.js";
import { earTagLabel, earTags } from "/js/ear-tags.js";
import { createMap, TBILISI } from "/js/map.js";
import { shrinkPhoto, uploadFile, UploadError } from "/js/upload.js";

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
}

map.on("click", (event) => placePin(event.latlng));
map.on("keydown", ({ originalEvent }) => {
  if (originalEvent.key === "Enter" && originalEvent.target === mapElement) placePin(map.getCenter());
});

// This only moves the map and doesn't place the pin. Otherwise people who post
// from home would put their home on the map without noticing.
locationButton.addEventListener("click", () => {
  locationMessage.textContent = "";
  locationButton.disabled = true;
  const done = (message) => {
    locationMessage.textContent = message;
    locationButton.disabled = false;
  };
  navigator.geolocation.getCurrentPosition(
    ({ coords }) => {
      map.setView([coords.latitude, coords.longitude], 16);
      done("Now tap the map where you saw the dog.");
    },
    (error) => {
      console.error(error);
      done("We couldn't get your location. You can find the place on the map yourself.");
    },
    { timeout: 10_000, maximumAge: 60_000 },
  );
});

/* ---- Photos ---- */

const photoList = form.querySelector(".photos");
const photoMessage = form.querySelector(".photo-message");
const photoButtons = form.querySelectorAll(".take-photo, .choose-files");

// Each photo has a state: "busy" while it shrinks and uploads, then "done" or
// "failed".
const photos = [];

for (const button of photoButtons) {
  const input = button.nextElementSibling;
  button.addEventListener("click", () => input.click());
  input.addEventListener("change", () => {
    addPhotos([...input.files]);
    input.value = ""; // so that picking the same photo again works
  });
}

function addPhotos(files) {
  const room = MAX_PHOTOS - photos.length;
  photoMessage.textContent = files.length > room ? `A post can have up to ${MAX_PHOTOS} photos.` : "";
  for (const file of files.slice(0, room)) addPhoto(file);
}

let lastShrink = Promise.resolve();

async function addPhoto(file) {
  const photo = { state: "busy", stop: new AbortController(), ...makeTile() };
  photo.removeButton.addEventListener("click", () => removePhoto(photo));
  photo.retryButton.addEventListener("click", () => {
    clearPhotoErrors();
    upload(photo);
  });
  photos.push(photo);
  photoList.append(photo.tile);
  refresh();

  // Shrink one photo at a time: an open photo takes about 50 MB of memory,
  // and six at once can crash the page on a phone.
  const shrink = lastShrink.then(() => (photo.stop.signal.aborted ? null : shrinkPhoto(file)));
  lastShrink = shrink.catch(() => {});
  try {
    photo.file = await shrink;
  } catch (error) {
    if (photo.stop.signal.aborted) return;
    removePhoto(photo);
    showPhotoError(error);
    return;
  }
  if (photo.stop.signal.aborted) return;
  photo.image.src = URL.createObjectURL(photo.file);
  await upload(photo);
}

async function upload(photo) {
  photo.state = "busy";
  photo.progress.value = 0;
  refresh();
  try {
    photo.key = await uploadFile(photo.file, {
      onProgress: (part) => (photo.progress.value = part),
      signal: photo.stop.signal,
    });
    photo.state = "done";
  } catch (error) {
    if (photo.stop.signal.aborted) return; // it was removed
    photo.state = "failed";
    showPhotoError(error);
  }
  refresh();
}

function removePhoto(photo) {
  photo.stop.abort();
  photos.splice(photos.indexOf(photo), 1);
  photo.tile.remove();
  URL.revokeObjectURL(photo.image.src);
  clearPhotoErrors();
  refresh();
}

// The box above the Post button can be about a photo too.
function clearPhotoErrors() {
  photoMessage.textContent = "";
  errorBox.textContent = "";
}

function showPhotoError(error) {
  console.error(error);
  photoMessage.textContent =
    error instanceof UploadError ? error.message : "Something went wrong with that photo. Please try another one.";
}

function makeTile() {
  const tile = document.createElement("li");
  tile.className = "photo";

  const image = document.createElement("img");
  image.alt = "";

  const progress = document.createElement("progress");
  progress.max = 1;
  progress.value = 0;
  progress.setAttribute("aria-label", "Uploading");

  const retryButton = document.createElement("button");
  retryButton.type = "button";
  retryButton.className = "small-button retry";
  retryButton.textContent = "Try again";

  const removeButton = makeRemoveButton("Remove this photo");
  tile.append(image, progress, retryButton, removeButton);
  return { tile, image, progress, retryButton, removeButton };
}

function makeRemoveButton(label) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "remove";
  button.textContent = "×";
  button.setAttribute("aria-label", label);
  return button;
}

/* ---- Ear tag ---- */

for (const tag of earTags) {
  const input = document.createElement("input");
  input.type = "radio";
  input.name = "earTag";
  input.value = tag;
  const label = document.createElement("label");
  label.append(input, ...earTagLabel(tag));
  form.querySelector(".tag-choices").append(label);
}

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
  for (const { tile, state } of photos) tile.dataset.state = state;
  for (const button of photoButtons) button.disabled = photos.length === MAX_PHOTOS;
  tendencyInput.disabled = tendencyButton.disabled = tendencies.length === MAX_TENDENCIES;

  const uploading = photos.some((photo) => photo.state === "busy");
  postButton.disabled = sending || uploading;
  postButton.textContent = sending ? "Posting…" : uploading ? "Waiting for the photos…" : "Post";
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  errorBox.textContent = "";
  if (!pin) {
    locationMessage.textContent = "Tap the map where you saw the dog.";
    mapElement.scrollIntoView({ block: "center" });
    return;
  }
  if (photos.some((photo) => photo.state === "failed")) {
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
        nickname: form.elements.nickname.value,
        lat,
        lng,
        place: form.elements.place.value,
        breed: form.elements.breed.value,
        earTag: form.elements.earTag.value,
        tendencies: tendencies.map((tendency) => tendency.text),
        notes: form.elements.notes.value,
        files: photos.map((photo) => photo.key),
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
