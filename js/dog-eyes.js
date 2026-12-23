// Makes the dog on the landing page look at the mouse.

// How far a pupil can go from the middle of its eye, in the logo's own units.
// At the end it touches the eye's black outline, but doesn't leave it.
const REACH_X = 4.5;
const REACH_Y = 3;

// The mouse is treated as if it were this many pixels in front of the dog.
// With a smaller number the eyes turn all the way sooner.
const DEPTH = 200;

// Phones have no mouse to look at, so they keep the plain image.
const canFollow = matchMedia("(hover: hover) and (prefers-reduced-motion: no-preference)");

const img = document.querySelector(".logo img");
if (img && canFollow.matches) follow(await inline(img));

// Scripts can't reach inside an <img>, so replace it with the same SVG as a
// part of the page. If that fails, the image just stays.
async function inline(img) {
  try {
    const response = await fetch(img.src);
    if (!response.ok) return null;
    const file = new DOMParser().parseFromString(await response.text(), "image/svg+xml");
    const svg = file.documentElement;
    if (svg.nodeName !== "svg") return null;

    // The same as the image's object-position: left bottom.
    svg.setAttribute("preserveAspectRatio", "xMinYMax meet");
    svg.setAttribute("role", "img");
    svg.setAttribute("aria-label", img.alt);
    img.replaceWith(svg);
    return svg;
  } catch {
    return null;
  }
}

function follow(svg) {
  if (!svg) return;

  // The logo has no ids, but only the eyes use these colors. From left to
  // right, so that the parts of one eye have the same index.
  const parts = (color) =>
    [...svg.querySelectorAll(`ellipse[fill="${color}"]`)].sort((a, b) => middle(a).x - middle(b).x);
  const pupils = parts("#060403");
  const glints = parts("#e3f3ff");
  const eyes = parts("#80664b").map((iris, i) => {
    // In the drawing the pupils aren't exactly in the middle of the eyes.
    const scale = svg.getScreenCTM().a;
    const from = middle(pupils[i]);
    const to = middle(iris);
    return {
      iris,
      moving: [pupils[i], glints[i]],
      offsetX: (to.x - from.x) / scale,
      offsetY: (to.y - from.y) / scale,
    };
  });

  for (const part of eyes.flatMap((eye) => eye.moving)) {
    part.style.transition = "translate 120ms ease-out";
  }

  let mouse = null;

  function look() {
    for (const { iris, moving, offsetX, offsetY } of eyes) {
      let translate = "0px 0px";    // how the logo was drawn
      if (mouse) {
        const eye = middle(iris);
        const dx = mouse.x - eye.x;
        const dy = mouse.y - eye.y;
        const distance = Math.hypot(dx, dy, DEPTH);
        const x = offsetX + (dx / distance) * REACH_X;
        const y = offsetY + (dy / distance) * REACH_Y;
        translate = `${x}px ${y}px`;
      }
      for (const part of moving) part.style.translate = translate;
    }
  }

  addEventListener("pointermove", (event) => {
    if (event.pointerType === "touch") return;
    mouse = { x: event.clientX, y: event.clientY };
    look();
  });

  // Scrolling moves the dog, even when the mouse stays where it is.
  addEventListener("scroll", look, { passive: true });

  document.documentElement.addEventListener("pointerleave", () => {
    mouse = null;
    look();
  });
}

// The middle of an element on the screen.
function middle(element) {
  const box = element.getBoundingClientRect();
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}
