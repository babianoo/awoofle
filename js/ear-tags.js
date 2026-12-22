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

// addEarTagChoices adds a radio button for each tag to a <fieldset>.
export function addEarTagChoices(fieldset) {
  for (const tag of Object.keys(NAMES)) {
    const input = document.createElement("input");
    input.type = "radio";
    input.name = fieldset.dataset.name;
    input.value = tag;
    const label = document.createElement("label");
    label.append(input, ...earTagLabel(tag));
    fieldset.append(label);
  }
}

// addEarTagButtons adds a button for each tag to an element. onPick gets the
// tag you tapped.
export function addEarTagButtons(element, onPick) {
  for (const tag of Object.keys(NAMES)) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "small-button";
    button.append(...earTagLabel(tag));
    button.addEventListener("click", () => onPick(tag));
    element.append(button);
  }
}

// earTagLabel returns what to put in an element to show a tag: a colored dot
// and the name, or only the name for "No tag".
export function earTagLabel(tag) {
  if (tag === "none") return [NAMES.none];
  const dot = document.createElement("span");
  dot.className = `tag-dot tag-${tag}`;
  return [dot, NAMES[tag] ?? tag];
}
