// The comments on a dog's page: a box to write one, and all of them under it.
// The votes on them are in the side panel (js/panel.js).
//
// People wrote them, so only use textContent, never innerHTML. See js/post.js.

import { makeDeleteButton } from "/js/delete-button.js";
import { user } from "/js/header.js";
import { timeAgo } from "/js/time.js";

// setUpComments makes the box work, and returns a function that shows a list
// of comments.
//
// onAdded gets each new comment. It returns false if it's there already.
// onDelete gets a comment that was just deleted. Both then show the list again.
export function setUpComments(section, postId, { onAdded, onDelete }) {
  const form = section.querySelector("form");
  const field = form.querySelector("textarea");
  const button = form.querySelector("button");
  const errorBox = form.querySelector(".form-error");

  user.then((user) => {
    if (user !== null) return;
    // A visitor gets a link to log in, and comes back here afterwards.
    const link = section.querySelector(".log-in-to-comment");
    link.querySelector("a").href = "/login/?next=" + encodeURIComponent(location.pathname + location.search);
    link.hidden = false;
    form.hidden = true;
  });

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    errorBox.textContent = "";
    button.disabled = true;
    try {
      const response = await fetch(`/api/posts/${postId}/contributions`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ kind: "comment", body: field.value }),
      });
      const answer = await response.json();
      if (!response.ok) errorBox.textContent = answer.error;
      else if (onAdded(answer.contribution)) field.value = "";
      else errorBox.textContent = "You already wrote exactly that.";
    } catch (error) {
      console.error(error);
      errorBox.textContent = "Couldn't reach Awoofle. Your comment is still here, so you can try again.";
    }
    button.disabled = false;
  });

  return (comments) => {
    section.querySelector("ul").replaceChildren(...comments.map(makeItem));
    section.querySelector(".comment-count").textContent = comments.length || "";
    section.querySelector(".no-comments").hidden = comments.length > 0;
  };

  function makeItem(comment) {
    const name = document.createElement("strong");
    name.textContent = comment.username;
    const byline = document.createElement("p");
    byline.className = "comment-byline";
    byline.append(name, ", ", timeAgo(comment.createdAt));

    const text = document.createElement("p");
    text.className = "comment-text";
    text.textContent = comment.body;

    const item = document.createElement("li");
    item.append(byline, text);
    if (comment.mine) item.append(makeDeleteButton(comment, "your comment", () => onDelete(comment)));
    return item;
  }
}
