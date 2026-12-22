// The side panel on a dog's page, with everything people suggested about the
// dog and the votes on it. The comments aren't in it: they have their votes on
// the page itself. It starts with the votes on the dog itself and a list
// of categories, like "Photos". Each category lists all its entries.
//
// The browser's Back button works in it too: from a category to the list, and
// from the list back to the page. For that, each step is an entry in the
// browser's history, with the category in its state ("" is the list).

import { isCurrent, makeBadge, makeText, ofKind } from "/js/contributions.js";
import { makeDeleteButton } from "/js/delete-button.js";
import { createMap, showRough } from "/js/map.js";
import { timeAgo } from "/js/time.js";
import { makePlayer } from "/js/video.js";
import { makeVoteButtons } from "/js/votes.js";

const CATEGORIES = {
  photo: "Photos",
  video: "Videos",
  nickname: "Nicknames",
  breed: "Breeds",
  ear_tag: "Ear tags",
  tendency: "Tendencies",
  notes: "Notes",
  location: "Locations",
};

// setUpPanel returns a function that opens the panel. With a kind, like
// "photo", it opens that category right away.
//
// getPost returns the post as it is now. onVote is called after every vote,
// onDelete after something was deleted, and onClose when the panel closes.
export function setUpPanel(dialog, getPost, { onVote, onDelete, onClose }) {
  const title = dialog.querySelector(".panel-title");
  const backButton = dialog.querySelector(".panel-back");
  const content = dialog.querySelector(".panel-content");
  let closing = false;

  backButton.addEventListener("click", () => history.back());
  dialog.querySelector(".panel-close").addEventListener("click", close);
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) close(); // the dark part next to the panel
  });
  dialog.addEventListener("cancel", (event) => {
    event.preventDefault(); // the Escape key; close it our own way
    close();
  });

  window.addEventListener("popstate", showState);
  showState(); // after a reload, the panel may have to be open

  return (kind) => {
    go("", 1);
    if (kind) go(kind, 2);
  };

  function go(panel, depth) {
    history.pushState({ panel, depth }, "");
    showState();
  }

  // Goes back to the page itself. showState then closes the panel. That takes a
  // moment, and a second tap in the meantime would go back too far.
  function close() {
    if (closing) return;
    closing = true;
    history.go(-history.state.depth);
  }

  function showState() {
    closing = false;
    const panel = history.state?.panel;
    if (panel === undefined) {
      if (!dialog.open) return;
      dialog.close();
      onClose();
      return;
    }
    if (panel === "") showCategories();
    else showCategory(panel);
    backButton.hidden = panel === "";
    if (!dialog.open) dialog.showModal();
    content.scrollTop = 0;
    title.focus(); // screen readers then say where you are
  }

  function showCategories() {
    const post = getPost();
    title.textContent = "All votes";

    const dog = document.createElement("div");
    dog.className = "panel-dog";
    const name = document.createElement("span");
    name.textContent = "This dog";
    dog.append(name, makeVoteButtons(`/api/posts/${post.id}`, post, "this dog", onVote));

    const list = document.createElement("ul");
    list.className = "panel-list";
    for (const [kind, heading] of Object.entries(CATEGORIES)) {
      const count = ofKind(post, kind).length;
      if (count === 0) continue;
      const button = document.createElement("button");
      button.type = "button";
      const number = document.createElement("span");
      number.className = "panel-count";
      number.textContent = count;
      button.append(heading, number);
      button.addEventListener("click", () => go(kind, 2));
      const item = document.createElement("li");
      item.append(button);
      list.append(item);
    }
    content.replaceChildren(dog, list);
  }

  function showCategory(kind) {
    const post = getPost();
    title.textContent = CATEGORIES[kind];
    const list = document.createElement("ul");
    list.className = "panel-list";
    const contributions = ofKind(post, kind);
    // The ones that the page hides go last.
    for (const hidden of [false, true]) {
      for (const contribution of contributions) {
        if (Boolean(contribution.hidden) === hidden) list.append(makeEntry(post, contribution));
      }
    }
    content.replaceChildren(list);
  }

  function makeEntry(post, contribution) {
    const item = document.createElement("li");
    item.className = `panel-entry panel-${contribution.kind}`;

    let name;
    if (contribution.kind === "photo") {
      const image = document.createElement("img");
      image.src = contribution.url;
      image.alt = `Photo by ${contribution.username}`;
      image.loading = "lazy";
      item.append(image);
      name = `the photo by ${contribution.username}`;
    } else if (contribution.kind === "video") {
      name = `the video by ${contribution.username}`;
      item.append(makePlayer(contribution.url, name));
    } else {
      const text = makeText(contribution);
      name = contribution.kind === "notes" ? `the notes by ${contribution.username}` : contribution.body;
      if (isCurrent(post, contribution)) text.append(" ", makeBadge("current"));
      item.append(text);
    }
    if (contribution.kind === "location") item.append(makeMapButton(contribution));
    if (contribution.hidden) {
      const why = document.createElement("p");
      why.className = "why-hidden";
      why.textContent = "Not on the page, because more people dislike it than like it.";
      item.append(why);
    }

    const by = document.createElement("p");
    by.className = "added-by";
    by.append(`by ${contribution.username}, `, timeAgo(contribution.createdAt));
    const actions = document.createElement("div");
    actions.className = "panel-actions";
    actions.append(makeVoteButtons(`/api/contributions/${contribution.id}`, contribution, name, onVote));
    // The dog always needs a nickname and a location, so the poster's own ones
    // stay.
    if (contribution.mine && !contribution.isFirst) {
      actions.append(
        makeDeleteButton(contribution, name, () => {
          onDelete(contribution);
          if (ofKind(getPost(), contribution.kind).length === 0) history.back();
          else showCategory(contribution.kind);
        }),
      );
    }
    item.append(by, actions);
    return item;
  }
}

// makeMapButton returns a button that turns into a small map of a location. A
// map for each entry right away would load many pictures that nobody looks at.
function makeMapButton({ lat, lng, body }) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "small-button show-map";
  button.textContent = "Show on a map";
  button.setAttribute("aria-label", `Show ${body} on a map`);
  button.addEventListener("click", () => {
    const element = document.createElement("div");
    element.className = "map";
    element.setAttribute("role", "application");
    element.setAttribute("aria-label", `Map of ${body}`);
    button.replaceWith(element); // before making the map, which has to know its size
    showRough(createMap(element).setView([lat, lng], 15), [lat, lng]);
    element.focus(); // the button that had the focus is gone
  });
  return button;
}
