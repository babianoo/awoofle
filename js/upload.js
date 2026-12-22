// Uploads photos and videos. The file goes straight from the browser to Cloudflare R2:
// the backend only hands out a link for it, because Vercel doesn't let big
// files through.
//
//   const photo = await shrinkPhoto(file);
//   const key = await uploadFile(photo, { onProgress: (part) => ... });
//
// The key is the file's name in R2. Send it along with the post.

// The longest side of a photo after shrinking. Sharp enough to fill a laptop
// screen, but a photo becomes a few hundred KB instead of 5 MB.
const MAX_SIDE = 1600;
const JPEG_QUALITY = 0.85;

// UploadError has a message that can be shown to the user as it is.
export class UploadError extends Error {}

// shrinkPhoto turns any photo the browser can open into a smaller JPEG.
//
// It draws the photo and saves the drawing, so everything hidden in the
// original file is gone. That matters: phones save the exact place where a
// photo was taken in it, and our photos are public.
export async function shrinkPhoto(file) {
  let image;
  try {
    // Phones save photos sideways, with a note saying how to turn them. That
    // note gets lost too, so turn the photo now.
    image = await createImageBitmap(file, { imageOrientation: "from-image" });
  } catch (error) {
    console.error(error);
    throw new UploadError("This browser can't open that file as a photo. Try a JPEG or PNG.");
  }

  const scale = Math.min(1, MAX_SIDE / Math.max(image.width, image.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(image.width * scale));
  canvas.height = Math.max(1, Math.round(image.height * scale));

  const context = canvas.getContext("2d");
  context.fillStyle = "white"; // JPEG has no see-through parts; they'd turn black
  context.fillRect(0, 0, canvas.width, canvas.height);
  context.imageSmoothingQuality = "high";
  context.drawImage(image, 0, 0, canvas.width, canvas.height);
  image.close(); // big photos take a lot of memory on phones

  const blob = await new Promise((done) => canvas.toBlob(done, "image/jpeg", JPEG_QUALITY));
  if (!blob) throw new UploadError("Something went wrong with that photo. Please try another one.");
  return blob;
}

// uploadFile uploads a file and returns its key. onProgress is called with a
// number from 0 to 1. To cancel, abort the signal (from an AbortController);
// the promise then fails with an "AbortError".
export async function uploadFile(file, { onProgress = () => {}, signal } = {}) {
  const { uploadUrl, key } = await askForLink(file, signal);
  await send(file, uploadUrl, onProgress, signal);
  return key;
}

async function askForLink(file, signal) {
  let response, answer;
  try {
    response = await fetch("/api/uploads", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ type: file.type, size: file.size }),
      signal,
    });
    answer = await response.json();
  } catch (error) {
    if (signal?.aborted) throw error;
    console.error(error);
    throw new UploadError("Couldn't reach Awoofle. Check your internet and try again.");
  }
  if (!response.ok) throw new UploadError(answer.error);
  return answer;
}

// send uses the old XMLHttpRequest, because fetch can't tell how much of an
// upload is done.
function send(file, url, onProgress, signal) {
  return new Promise((resolve, reject) => {
    const failed = () => reject(new UploadError("The upload didn't work. Check your internet and try again."));
    const cancelled = () => reject(new DOMException("Upload cancelled", "AbortError"));
    if (signal?.aborted) return cancelled();

    const request = new XMLHttpRequest();
    request.upload.addEventListener("progress", (event) => onProgress(event.loaded / event.total));
    request.addEventListener("load", () => (request.status === 200 ? resolve() : failed()));
    request.addEventListener("error", failed);
    request.addEventListener("abort", cancelled);
    signal?.addEventListener("abort", () => request.abort(), { once: true });

    request.open("PUT", url);
    request.setRequestHeader("Content-Type", file.type);
    request.send(file);
  });
}
