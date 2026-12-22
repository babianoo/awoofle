// Picks and uploads photos, with a tile for each one that shows how far it is.
// The "New post" form and "Add something" on a dog's page use it.
//
//   const picker = makePhotoPicker(element, { max: 6, onChange: refresh });
//   if (!picker.busy() && !picker.failed()) send(picker.keys());
//
// The element needs these parts:
//
//   <button class="take-photo">, <input type="file">
//   <button class="choose-files">, <input type="file">
//   <ul class="photos">, <p class="photo-message">
//
// Each button opens the file field that comes right after it.

import { shrinkPhoto, uploadFile, UploadError } from "/js/upload.js";

// Shrink one photo at a time: an open photo takes about 50 MB of memory, and
// six at once can crash the page on a phone.
let lastShrink = Promise.resolve();

// onChange is called when a photo is added, removed, uploaded or failed. onFix
// is called when someone removes a photo or tries it again, to clear old error
// messages.
export function makePhotoPicker(element, { max, onChange = () => {}, onFix = () => {} }) {
  const list = element.querySelector(".photos");
  const message = element.querySelector(".photo-message");
  const buttons = element.querySelectorAll(".take-photo, .choose-files");

  // Each photo has a state: "busy" while it shrinks and uploads, then "done"
  // or "failed".
  const photos = [];

  for (const button of buttons) {
    const input = button.nextElementSibling;
    button.addEventListener("click", () => input.click());
    input.addEventListener("change", () => {
      addPhotos([...input.files]);
      input.value = ""; // so that picking the same photo again works
    });
  }

  return {
    busy: () => photos.some((photo) => photo.state === "busy"),
    failed: () => photos.some((photo) => photo.state === "failed"),
    // The names of the uploaded files, to send to the backend.
    keys: () => photos.map((photo) => photo.key),
    // Takes a photo away after it was sent.
    remove: (key) => removePhoto(photos.find((photo) => photo.key === key)),
  };

  function changed() {
    for (const { tile, state } of photos) tile.dataset.state = state;
    for (const button of buttons) button.disabled = photos.length === max;
    onChange();
  }

  function addPhotos(files) {
    const room = max - photos.length;
    message.textContent = files.length > room ? `You can add up to ${max} photos.` : "";
    for (const file of files.slice(0, room)) addPhoto(file);
  }

  async function addPhoto(file) {
    const photo = { state: "busy", stop: new AbortController(), ...makeTile() };
    photo.removeButton.addEventListener("click", () => {
      removePhoto(photo);
      onFix();
    });
    photo.retryButton.addEventListener("click", () => {
      message.textContent = "";
      onFix();
      upload(photo);
    });
    photos.push(photo);
    list.append(photo.tile);
    changed();

    const shrink = lastShrink.then(() => (photo.stop.signal.aborted ? null : shrinkPhoto(file)));
    lastShrink = shrink.catch(() => {});
    try {
      photo.file = await shrink;
    } catch (error) {
      if (photo.stop.signal.aborted) return;
      removePhoto(photo);
      showError(error);
      return;
    }
    if (photo.stop.signal.aborted) return;
    photo.image.src = URL.createObjectURL(photo.file);
    await upload(photo);
  }

  async function upload(photo) {
    photo.state = "busy";
    photo.progress.value = 0;
    changed();
    try {
      photo.key = await uploadFile(photo.file, {
        onProgress: (part) => (photo.progress.value = part),
        signal: photo.stop.signal,
      });
      photo.state = "done";
    } catch (error) {
      if (photo.stop.signal.aborted) return; // it was removed
      photo.state = "failed";
      showError(error);
    }
    changed();
  }

  function removePhoto(photo) {
    photo.stop.abort();
    photos.splice(photos.indexOf(photo), 1);
    photo.tile.remove();
    URL.revokeObjectURL(photo.image.src);
    message.textContent = "";
    changed();
  }

  function showError(error) {
    console.error(error);
    message.textContent =
      error instanceof UploadError ? error.message : "Something went wrong with that photo. Please try another one.";
  }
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

// makeRemoveButton returns a round × button. The label is for screen readers.
export function makeRemoveButton(label) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "remove";
  button.textContent = "×";
  button.setAttribute("aria-label", label);
  return button;
}
