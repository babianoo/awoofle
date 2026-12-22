// The ear tags a dog can have, with the name to show. The backend has the
// same list in pkg/posts/form.go, and the colors are in css/ear-tags.css: to
// add a color, add it in all three.
//
// What we know about each color is on the page /ear-tags/. No good source
// says that a color means friendly, so never show it as a sign of that:
// someone could get bitten.
const NAMES = {
  yellow: "Yellow",
  green: "Green",
  blue: "Blue",
  red: "Red",
  orange: "Orange",
  black: "Black",
  white: "White",
  none: "No tag",
};

export const earTags = Object.keys(NAMES);

// earTagLabel returns what to put in an element to show a tag: a colored dot
// and the name, or only the name for "No tag".
export function earTagLabel(tag) {
  if (tag === "none") return [NAMES.none];
  const dot = document.createElement("span");
  dot.className = `tag-dot tag-${tag}`;
  return [dot, NAMES[tag] ?? tag];
}
