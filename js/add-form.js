// "Add something" on a dog's page: a list of what you can add, like a photo,
// another nickname or another place. Each button does its thing right away: the
// photo ones open the camera or your files, and the others show their field.
// The backend checks the rules and writes the error messages.

import { user } from "/js/header.js";
import { addEarTagButtons } from "/js/ear-tags.js";
import { makeCircle } from "/js/map.js";
import { makePhotoPicker } from "/js/photo-picker.js";
import { makePlacePicker } from "/js/place-picker.js";
import { UploadError } from "/js/upload.js";

const MAX_PHOTOS = 6;

// setUpAddForm makes the form work. getPost returns the post as it is now.
// onAdded gets each new contribution, to show it on the page. It returns false
// if it's there already. onSee opens the panel with everything of one kind: a
// new nickname, for example, isn't on the page itself until it's the best one,
// and the panel is where you can delete it again.
export function setUpAddForm(section, getPost, { onAdded, onSee }) {
  const openButton = section.querySelector(".open-add-form");
  const form = section.querySelector("form");
  const list = form.querySelector(".add-list");
  const question = list.querySelector(".add-question");
  const errorBox = form.querySelector(".form-error");
  const doneMessage = form.querySelector(".done-message");
  const seeButton = form.querySelector(".see-added");
  const fieldButtons = form.querySelector(".field-buttons");
  const addButton = form.querySelector(".add-button");
  const backButton = form.querySelector(".add-back");
  const earTags = form.querySelector(".ear-tag-buttons");
  const groups = form.querySelectorAll("[data-for]"); // the field for each kind
  let kind = null; // whose field is showing, or null for the list
  let sending = false; // a text or a location; photos have their own tiles
  let added = null; // what you added last
  let lastPhoto = Promise.resolve();
  let placePicker = null;
  let circle = null; // where the dog's pin is now, on the map for a new one

  addEarTagButtons(earTags, (tag) => add(() => addText("ear_tag", tag)));
  const picker = makePhotoPicker(form, {
    max: MAX_PHOTOS,
    onChange: refresh,
    onFix: clearMessages,
    onUploaded: addPhoto,
  });

  openButton.addEventListener("click", async () => {
    if ((await user) === null) {
      location.href = "/login/?next=" + encodeURIComponent(location.pathname + location.search);
      return;
    }
    form.hidden = false;
    openButton.hidden = true;
    question.focus();
  });

  for (const button of list.querySelectorAll("[data-add]")) {
    button.addEventListener("click", () => {
      clearMessages();
      show(button.dataset.add);
      // Right now and not later: iPhones only open the keyboard during a tap.
      const group = [...groups].find((group) => !group.hidden);
      group.querySelector(".field, .add-question").focus();
    });
  }

  backButton.addEventListener("click", () => {
    const button = list.querySelector(`[data-add="${kind}"]`);
    clearMessages();
    show(null);
    button.focus();
  });

  seeButton.addEventListener("click", () => onSee(added.kind));

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (kind === "location") add(addLocation);
    else if (kind !== null && kind !== "ear_tag") add(() => addText(kind, form.elements[kind].value));
  });

  refresh();

  function show(newKind) {
    kind = newKind;
    refresh();
    if (kind === "location") showPlacePicker();
  }

  function clearMessages() {
    errorBox.textContent = "";
    added = null;
    refresh();
  }

  // add sends a text or a location and goes back to the list. If it doesn't
  // work, the field stays as it is, with the reason under it.
  async function add(sendIt) {
    if (sending) return;
    clearMessages();
    sending = true;
    refresh();
    try {
      added = await sendIt();
      kind = null;
    } catch (error) {
      errorBox.textContent = explain(error);
    }
    sending = false;
    refresh();
    if (kind !== null) return;
    question.focus({ preventScroll: true }); // the button that had the focus is gone
    form.scrollIntoView({ block: "nearest" }); // to see "Added", which is at the top
  }

  async function addText(kind, body) {
    const contribution = await send({ kind, body });
    if (!onAdded(contribution)) throw new AddError("You already added that.");
    if (form.elements[kind]) form.elements[kind].value = "";
    return contribution;
  }

  async function addLocation() {
    const place = placePicker.place();
    if (!place) throw new AddError("Tap the map where you saw the dog.");
    const name = form.elements.place;
    const contribution = await send({ kind: "location", body: name.value, lat: place.lat, lng: place.lng });
    if (!onAdded(contribution)) throw new AddError("That spot is already there.");
    placePicker.clear();
    name.value = "";
    return contribution;
  }

  // Photos and videos go on the page by themselves, as soon as they're
  // uploaded: you already chose them in the camera or in your files. This sends
  // one at a time. If it fails, the photo's tile offers to try again.
  function addPhoto(file) {
    const sent = lastPhoto.then(async () => {
      try {
        const contribution = await send({ kind: "photo", file });
        onAdded(contribution);
        added = contribution;
      } catch (error) {
        throw new UploadError(explain(error));
      }
    });
    lastPhoto = sent.catch(() => {});
    return sent;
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

  async function send(addition) {
    const response = await fetch(`/api/posts/${getPost().id}/contributions`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(addition),
    });
    const answer = await response.json();
    if (!response.ok) throw new AddError(answer.error);
    return answer.contribution; // its kind can be "video": the backend knows for sure
  }

  function refresh() {
    list.hidden = kind !== null;
    for (const group of groups) group.hidden = group.dataset.for !== kind;
    fieldButtons.hidden = kind === null;
    addButton.hidden = kind === "ear_tag"; // tapping a color adds it
    addButton.textContent = sending ? "Adding…" : "Add";
    for (const button of [addButton, backButton, ...earTags.children]) button.disabled = sending;

    const uploading = picker.busy();
    doneMessage.textContent = uploading ? "Uploading…" : added ? thankFor(added) : "";
    seeButton.hidden = uploading || !added;
  }
}

function thankFor({ kind }) {
  if (kind === "photo") return "Photo added. Thank you!";
  if (kind === "video") return "Video added. Thank you!";
  return "Added. Thank you!";
}

// explain returns what to tell people about an error.
function explain(error) {
  if (error instanceof AddError) return error.message;
  console.error(error);
  return "Couldn't reach Awoofle. Check your internet and try again.";
}

// AddError has a message that can be shown as it is.
class AddError extends Error {}
