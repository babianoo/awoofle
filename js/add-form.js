// "Add something" on a dog's page: choose what you know about the dog, like
// another nickname, a photo or another place, and add it. The backend checks
// the rules and writes the error messages.

import { user } from "/js/header.js";
import { addEarTagChoices } from "/js/ear-tags.js";
import { makeCircle } from "/js/map.js";
import { makePhotoPicker } from "/js/photo-picker.js";
import { makePlacePicker } from "/js/place-picker.js";

const MAX_PHOTOS = 6;

// setUpAddForm makes the form work. getPost returns the post as it is now.
// onAdded gets each new contribution, to show it on the page. It returns false
// if it's there already. onSee opens the panel with everything of one kind: a
// new nickname, for example, isn't on the page itself until it's the best one.
export function setUpAddForm(section, getPost, { onAdded, onSee }) {
  const openButton = section.querySelector(".open-add-form");
  const form = section.querySelector("form");
  const errorBox = form.querySelector(".form-error");
  const doneMessage = form.querySelector(".done-message");
  const seeButton = form.querySelector(".see-added");
  const addButton = form.querySelector(".add-button");
  const groups = form.querySelectorAll("[data-for]"); // the field for each kind
  let sending = false;
  let lastKind = "photo"; // of what you added last, for "See it"
  let placePicker = null;
  let circle = null; // where the dog's pin is now, on the map for a new one

  addEarTagChoices(form.querySelector(".ear-tag-choices"));
  const picker = makePhotoPicker(form.querySelector('[data-for="photo"]'), {
    max: MAX_PHOTOS,
    onChange: refresh,
    onFix: () => (errorBox.textContent = ""),
  });

  openButton.addEventListener("click", async () => {
    if ((await user) === null) {
      location.href = "/login/?next=" + encodeURIComponent(location.pathname + location.search);
      return;
    }
    form.hidden = false;
    openButton.hidden = true;
    refresh(); // the browser may remember a choice from before a reload
    form.querySelector("[name=kind]:checked").focus();
  });

  seeButton.addEventListener("click", () => onSee(lastKind));

  form.addEventListener("change", (event) => {
    if (event.target.name !== "kind") return;
    clearMessages();
    refresh();
  });

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    clearMessages();
    sending = true;
    refresh();
    try {
      const kind = form.elements.kind.value;
      if (kind === "photo") await addPhotos();
      else if (kind === "location") await addLocation();
      else await addText(kind);
      doneMessage.textContent = "Added. Thank you!";
      seeButton.hidden = false;
    } catch (error) {
      if (!(error instanceof AddError)) console.error(error);
      errorBox.textContent =
        error instanceof AddError ? error.message : "Couldn't reach Awoofle. Check your internet and try again.";
    }
    sending = false;
    refresh();
  });

  refresh();

  function clearMessages() {
    errorBox.textContent = doneMessage.textContent = "";
    seeButton.hidden = true;
  }

  async function addText(kind) {
    const field = form.elements[kind]; // for the ear tag, this is all its choices
    if (!onAdded(await send({ kind, body: field.value }))) throw new AddError("You already added that.");
    field.value = "";
  }

  async function addLocation() {
    const place = placePicker.place();
    if (!place) throw new AddError("Tap the map where you saw the dog.");
    const name = form.elements.place;
    const added = await send({ kind: "location", body: name.value, lat: place.lat, lng: place.lng });
    if (!onAdded(added)) throw new AddError("That spot is already there.");
    placePicker.clear();
    name.value = "";
  }

  // The map is only made when someone wants it. A hidden one doesn't know its
  // size, and would load map pictures that nobody looks at.
  function showPlacePicker() {
    const { lat, lng } = getPost();
    if (placePicker) return circle.setLatLng([lat, lng]);
    placePicker = makePlacePicker(form.querySelector('[data-for="location"]'), {
      center: [lat, lng],
      zoom: 15,
      onPlace: clearMessages,
    });
    circle = makeCircle([lat, lng]).addTo(placePicker.map);
  }

  // One request for each photo or video. If one fails, the ones before it are on the
  // page already, and the rest stay in the form.
  async function addPhotos() {
    if (picker.failed()) throw new AddError("One of the photos or videos didn't upload. Try it again or remove it.");
    if (picker.keys().length === 0) throw new AddError("Add a photo or video first.");
    for (const key of picker.keys()) {
      onAdded(await send({ kind: "photo", file: key }));
      picker.remove(key);
    }
  }

  async function send(addition) {
    const response = await fetch(`/api/posts/${getPost().id}/contributions`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(addition),
    });
    const answer = await response.json();
    if (!response.ok) throw new AddError(answer.error);
    lastKind = answer.contribution.kind; // the backend tells videos from photos
    return answer.contribution;
  }

  function refresh() {
    const kind = form.elements.kind.value;
    for (const group of groups) group.hidden = group.dataset.for !== kind;
    if (kind === "location" && !form.hidden) showPlacePicker();
    const uploading = kind === "photo" && picker.busy();
    addButton.disabled = sending || uploading;
    addButton.textContent = sending ? "Adding…" : uploading ? "Waiting for the upload…" : "Add";
  }
}

// AddError has a message that can be shown as it is.
class AddError extends Error {}
