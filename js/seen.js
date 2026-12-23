// "I saw this dog today" on a dog's page. It only saves the day. Where a dog was
// just now is exactly what someone who wants to hurt it would like to know.

import { logIn } from "/js/log-in.js";
import { daysAgo } from "/js/time.js";

// setUpSeen makes the button work. getPost returns the post as it is now. It
// returns a function that shows again when the dog was last seen.
export function setUpSeen(section, getPost) {
  const text = section.querySelector(".last-seen");
  const button = section.querySelector(".saw-today");
  const note = section.querySelector(".not-seen");
  const errorBox = section.querySelector(".form-error");

  button.addEventListener("click", async () => {
    const post = getPost();
    button.disabled = true;
    errorBox.textContent = "";
    try {
      const response = await fetch(`/api/posts/${post.id}/seen`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        // Tapping it again takes it back, for people who tapped it by accident.
        body: JSON.stringify({ seen: !post.seenByMe }),
      });
      if (response.status === 401) return logIn(); // logged out in the meantime
      const answer = await response.json();
      if (response.ok) Object.assign(getPost(), answer, { seenByMe: !post.seenByMe });
      else errorBox.textContent = answer.error;
    } catch (error) {
      console.error(error);
      errorBox.textContent = "That didn't work. Check your internet and try again.";
    } finally {
      button.disabled = false;
    }
    show();
    button.focus({ preventScroll: true }); // it's lost while the button is off
  });

  return show;

  function show() {
    const post = getPost();
    text.replaceChildren(...lastSeen(post));
    button.setAttribute("aria-pressed", post.seenByMe);
    button.textContent = post.seenByMe ? "You saw this dog today ✓" : "I saw this dog today";
    note.hidden = !post.notSeenLately;
  }
}

// lastSeen returns "Last seen 3 days ago" for a dog.
export function lastSeen({ daysUnseen, lastSeen }) {
  return ["Last seen ", daysAgo(daysUnseen, lastSeen)];
}
