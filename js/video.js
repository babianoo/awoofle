// Checks videos before they're uploaded, and plays them on a dog's page.

import { UploadError } from "/js/upload.js";

const MAX_SECONDS = 30;
const MAX_MB = 50; // pkg/storage has the same limit

// The videos we accept, by the end of the file's name. Some computers don't
// tell the browser what type a file is.
const TYPES = { mp4: "video/mp4", m4v: "video/mp4", mov: "video/quicktime", webm: "video/webm" };

function typeOf(file) {
  if (Object.values(TYPES).includes(file.type)) return file.type;
  return TYPES[file.name.split(".").pop().toLowerCase()];
}

export function isVideo(file) {
  return file.type.startsWith("video/") || (file.type === "" && typeOf(file) !== undefined);
}

// prepareVideo checks a video and returns the file to upload. It fails with an
// UploadError if the video is too long or too big, or something we can't use.
export async function prepareVideo(file) {
  const type = typeOf(file);
  if (!type) throw new UploadError("We can't use this kind of video. Try an MP4, MOV or WebM.");
  const mb = file.size / 1024 / 1024;
  if (mb > MAX_MB) {
    throw new UploadError(`That video is ${Math.ceil(mb)} MB. Videos can be up to ${MAX_MB} MB.`);
  }

  const movie = type === "video/webm" ? { parts: [file], seconds: 0 } : await cleanMovie(file);
  const seconds = movie.seconds || (await measure(file));
  // Phones stop a bit after 30 seconds if you ask them for 30.
  if (seconds >= MAX_SECONDS + 1) {
    throw new UploadError(`That video is ${Math.floor(seconds)} seconds long. Videos can be up to ${MAX_SECONDS} seconds.`);
  }
  return new Blob(movie.parts, { type });
}

// measure asks the browser how long a video is.
function measure(file) {
  return new Promise((resolve, reject) => {
    const video = document.createElement("video");
    const url = URL.createObjectURL(file);
    const done = (finish, value) => {
      URL.revokeObjectURL(url);
      finish(value);
    };
    const fail = () => done(reject, new UploadError("We can't tell how long that video is. Please try another one."));
    video.preload = "metadata";
    video.addEventListener("loadedmetadata", () => (Number.isFinite(video.duration) ? done(resolve, video.duration) : fail()));
    video.addEventListener("error", fail);
    video.src = url;
  });
}

/* ---- Removing the place from MP4 and MOV ---- */

// Phones save the exact place where a video was recorded in the file, like they
// do with photos. Our videos are public, and an exact place could help someone
// who wants to hurt the dog.
//
// An MP4 or MOV is made of boxes, which can have more boxes in them. Each one
// starts with its size (4 bytes) and its name (4 letters). The picture and the
// sound are in "mdat". The place is in "udta", "meta" or "uuid", which players
// don't need. Taking those out would move everything after them, and the video
// has a list of where everything is. So we keep their size, fill them with
// zeros and call them "free", which means "nothing here".
const PRIVATE = new Set(["udta", "meta", "uuid"]);
const OUTER = new Set(["moov", "trak"]); // the boxes that can have those in them

// cleanMovie returns the parts of the cleaned file and how long the video is,
// or 0 if the file doesn't say.
async function cleanMovie(file) {
  const parts = [];
  let seconds = null;
  for (let start = 0; start < file.size; ) {
    // 16 bytes, because a very big box has its size after the name.
    const head = new DataView(await file.slice(start, start + 16).arrayBuffer());
    const box = readBox(head, 0, file.size - start);
    if (!box) break; // some files have a few loose bytes at the end
    const end = start + box.size;
    if (box.name === "moov" || PRIVATE.has(box.name)) {
      const view = new DataView(await file.slice(start, end).arrayBuffer());
      if (box.name === "moov") seconds = readSeconds(view);
      blank(view, 0, view.byteLength);
      parts.push(view.buffer);
    } else {
      parts.push(file.slice(start, end));
    }
    start = end;
  }
  if (seconds === null) throw new UploadError("That video looks broken. Please try another one.");
  return { parts, seconds };
}

// readBox reads the start of a box. most is how many bytes are left. It returns
// null if there is no box there.
function readBox(view, start, most) {
  if (most < 8 || view.byteLength < start + 8) return null;
  let size = view.getUint32(start);
  let header = 8;
  if (size === 1 && view.byteLength >= start + 16) {
    size = Number(view.getBigUint64(start + 8));
    header = 16;
  } else if (size === 0) {
    size = most; // until the end
  }
  if (size < header || size > most) return null;
  const letters = [4, 5, 6, 7].map((i) => view.getUint8(start + i));
  return { name: String.fromCharCode(...letters), size, header };
}

// blank empties the private boxes between start and end, also the ones inside
// others.
function blank(view, start, end) {
  while (start < end) {
    const box = readBox(view, start, end - start);
    if (!box) return;
    if (PRIVATE.has(box.name)) {
      [..."free"].forEach((letter, i) => view.setUint8(start + 4 + i, letter.charCodeAt(0)));
      new Uint8Array(view.buffer, start + box.header, box.size - box.header).fill(0);
    } else if (OUTER.has(box.name)) {
      blank(view, start + box.header, start + box.size);
    }
    start += box.size;
  }
}

// readSeconds finds the length of the video, which is in the box "mvhd" in
// "moov". Unlike asking the browser, this works for videos that it can't play.
function readSeconds(view) {
  const moov = readBox(view, 0, view.byteLength);
  for (let start = moov.header; start < moov.size; ) {
    const box = readBox(view, start, moov.size - start);
    if (!box) break;
    if (box.name === "mvhd" && box.size >= 100) {
      const at = start + box.header;
      const long = view.getUint8(at) === 1; // a newer version, with bigger numbers
      const perSecond = view.getUint32(at + (long ? 20 : 12));
      const length = long ? Number(view.getBigUint64(at + 24)) : view.getUint32(at + 16);
      return perSecond > 0 ? length / perSecond : 0;
    }
    start += box.size;
  }
  return 0;
}

/* ---- Playing ---- */

// makePlayer returns a video with buttons to play it. Not every browser can
// play what every phone records: many iPhone videos don't work in some browsers
// on Windows. Then it shows a link to the file. label is for screen readers.
export function makePlayer(url, label) {
  const video = document.createElement("video");
  video.controls = true;
  video.playsInline = true; // or iPhones play it on the whole screen
  video.preload = "metadata"; // not the whole video until someone plays it
  video.setAttribute("aria-label", label);

  const note = document.createElement("p");
  note.className = "cant-play";
  note.hidden = true;
  const link = document.createElement("a");
  link.href = url;
  link.target = "_blank";
  link.rel = "noopener";
  link.textContent = "Open or download it";
  note.append("Your browser can't play this video. ", link, " instead.");

  const giveUp = () => {
    video.hidden = true;
    note.hidden = false;
  };
  video.addEventListener("error", giveUp);
  // Some browsers play only the sound of a video they don't understand.
  video.addEventListener("loadedmetadata", () => {
    if (video.videoWidth === 0) giveUp();
  });
  video.src = firstFrame(url);

  const player = document.createElement("div");
  player.className = "player";
  player.append(video, note);
  return player;
}

// makeStill returns a video that only shows its first frame, for small tiles.
export function makeStill(url) {
  const video = document.createElement("video");
  video.muted = true;
  video.playsInline = true;
  video.preload = "metadata";
  if (url) video.src = firstFrame(url);
  return video;
}

// makePicture returns a dog's picture for the feed and other lists: its photo,
// or the first frame of its video if it has no photo. It returns nothing if the
// dog has neither. onFail is called if this browser can't show the video.
export function makePicture({ photo, video }, onFail = () => {}) {
  if (photo) {
    const image = document.createElement("img");
    image.loading = "lazy"; // only load photos that are about to be seen
    image.src = photo;
    image.alt = "";
    return image;
  }
  if (!video) return undefined;

  const still = makeStill("");
  const fail = () => {
    still.remove();
    onFail();
  };
  still.addEventListener("error", fail);
  still.addEventListener("loadedmetadata", () => {
    if (still.videoWidth === 0) fail(); // see makePlayer
  });
  addresses.set(still, video);
  nearScreen.observe(still);
  return still;
}

// Not every browser has loading="lazy" for videos, so this does the same.
const addresses = new WeakMap(); // the videos that aren't loaded yet
const nearScreen = new IntersectionObserver(
  (entries) => {
    for (const { target, isIntersecting } of entries) {
      if (!isIntersecting) continue;
      nearScreen.unobserve(target);
      target.src = firstFrame(addresses.get(target));
    }
  },
  { rootMargin: "300px" },
);

// iPhones show nothing before playing, unless you ask for a certain moment.
function firstFrame(url) {
  return url + "#t=0.1";
}
