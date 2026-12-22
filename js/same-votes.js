// "Same dog as…" on a dog's page. Anyone can say that another dog nearby is
// the same one. Everyone then sees that on both pages and can vote on it, and
// if enough people agree, the backend makes one post out of the two.
//
// People wrote what's shown here, so only use textContent, never innerHTML.
// See js/post.js.

import { user } from "/js/header.js";
import { logIn } from "/js/log-in.js";
import { makeDogItem } from "/js/same-dog.js";

const SAME = 1;
const NOT_SAME = -1;
const NONE = 0;

// goToMerged opens the page of the post that has everything after a merge.
export function goToMerged(id, from) {
  location.replace(`/post/?id=${id}&from=${from}`);
}

// setUpSameVotes makes both parts work: the suggestions at the top of the
// page, and the button that makes a new one. getPost returns the post as it is
// now. It returns a function that shows the post's suggestions again.
export function setUpSameVotes(dog, getPost) {
  const suggestions = dog.querySelector(".suggestions");
  const openButton = dog.querySelector(".open-same");
  const chooser = dog.querySelector(".choose-same");
  const question = chooser.querySelector(".same-question");
  let sending = false;

  openButton.addEventListener("click", openChooser);
  chooser.querySelector(".close-same").addEventListener("click", () => {
    closeChooser();
    openButton.focus();
  });

  return showSuggestions;

  function showSuggestions() {
    const { sameDog } = getPost();
    suggestions.hidden = sameDog.length === 0;
    suggestions.querySelector("ul").replaceChildren(
      ...sameDog.map((other) => {
        const buttons = document.createElement("div");
        buttons.className = "votes";
        buttons.append(
          makeButton(other, SAME, "Same dog", other.same),
          makeButton(other, NOT_SAME, "Not the same dog", other.notSame),
        );
        return makeDogItem(other, buttons);
      }),
    );
  }

  function makeButton(other, vote, text, count) {
    const mine = other.mySame === vote;
    const button = document.createElement("button");
    button.type = "button";
    button.className = "vote";
    button.textContent = `${text}: ${count}`;
    button.setAttribute("aria-pressed", mine);
    // Tapping your vote again takes it back.
    button.addEventListener("click", () => send(other, mine ? NONE : vote, suggestions));
    return button;
  }

  async function openChooser() {
    if ((await user) === null) return logIn();
    openButton.hidden = true;
    chooser.hidden = false;
    chooser.querySelector(".form-error").textContent = "";
    chooser.querySelector("ul").replaceChildren();
    question.textContent = "Loading…";
    question.focus(); // the button that had the focus is gone
    try {
      const { id, lat, lng, sameDog } = getPost();
      const response = await fetch(`/api/posts/near?lat=${lat}&lng=${lng}`);
      if (response.status === 401) return logIn(); // logged out in the meantime
      if (!response.ok) throw new Error(`dogs nearby: ${response.status}`);
      const known = new Set([id, ...sameDog.map((other) => other.id)]);
      const others = (await response.json()).posts.filter((other) => !known.has(other.id));
      question.textContent = others.length > 0 ? "Which of these is the same dog?" : "There are no other dogs near here.";
      chooser.querySelector("ul").replaceChildren(...others.map(makeChoice));
    } catch (error) {
      console.error(error);
      question.textContent = "We couldn't load the dogs near here. Check your internet and try again.";
    }
  }

  function closeChooser() {
    chooser.hidden = true;
    openButton.hidden = false;
  }

  function makeChoice(other) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "small-button";
    button.textContent = "It's this one";
    button.addEventListener("click", async () => {
      if (!(await send(other, SAME, chooser))) return;
      closeChooser();
      suggestions.scrollIntoView({ block: "center" });
      suggestions.querySelector(`[data-id="${other.id}"] button`)?.focus({ preventScroll: true });
    });
    return makeDogItem(other, button);
  }

  // send saves a vote and shows the new numbers. If something is wrong, it
  // says so in the part where the button is, and returns false.
  async function send(other, vote, part) {
    if ((await user) === null) return logIn();
    if (sending) return false;
    sending = true;
    const errorBox = part.querySelector(".form-error");
    errorBox.textContent = "";
    let done = false;
    try {
      const post = getPost();
      const response = await fetch(`/api/posts/${post.id}/same-dog`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ other: other.id, vote }),
      });
      const answer = await response.json();
      if (response.status === 401) logIn(); // logged out in the meantime
      else if (!response.ok) errorBox.textContent = answer.error;
      else if (answer.merged || answer.id !== post.id) {
        goToMerged(answer.id, answer.id === post.id ? other.id : post.id);
      } else {
        post.sameDog = answer.sameDog;
        showSuggestions();
        done = true;
      }
    } catch (error) {
      console.error(error);
      errorBox.textContent = "That didn't work. Check your internet and try again.";
    }
    sending = false;
    return done;
  }
}
