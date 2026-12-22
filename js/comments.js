// The comments on a dog's page: a box to write one, and all of them under it,
// the newest first.
//
// People wrote them, so only use textContent, never innerHTML. See js/post.js.

import { makeDeleteButton } from "/js/delete-button.js";
import { user } from "/js/header.js";
import { timeAgo } from "/js/time.js";
import { makeVoteButtons } from "/js/votes.js";

// showComments fills in the comments part of the page. comments are the
// contributions of that kind, oldest first.
export function showComments(section, postId, comments) {
  const form = section.querySelector("form");
  const field = form.querySelector("textarea");
  const button = form.querySelector("button");
  const errorBox = form.querySelector(".form-error");
  const list = section.querySelector("ul");
  const shown = new Set(); // the ids of the comments on the page

  for (const comment of comments) show(comment);
  updateCount();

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
      if (!response.ok) {
        errorBox.textContent = answer.error;
      } else if (shown.has(answer.contribution.id)) {
        errorBox.textContent = "You already wrote exactly that.";
      } else {
        show(answer.contribution);
        updateCount();
        field.value = "";
      }
    } catch (error) {
      console.error(error);
      errorBox.textContent = "Couldn't reach Awoofle. Your comment is still here, so you can try again.";
    }
    button.disabled = false;
  });

  function show(comment) {
    shown.add(comment.id);

    const name = document.createElement("strong");
    name.textContent = comment.username;
    const byline = document.createElement("p");
    byline.className = "comment-byline";
    byline.append(name, ", ", timeAgo(comment.createdAt));

    const text = document.createElement("p");
    text.className = "comment-text";
    text.textContent = comment.body;

    const actions = document.createElement("div");
    actions.className = "comment-actions";
    actions.append(makeVoteButtons(`/api/contributions/${comment.id}`, comment, `the comment by ${comment.username}`));
    const item = document.createElement("li");
    item.append(byline, text, actions);
    if (comment.mine) {
      actions.append(
        makeDeleteButton(comment, "your comment", () => {
          item.remove();
          shown.delete(comment.id);
          updateCount();
        }),
      );
    }
    list.prepend(item);
  }

  function updateCount() {
    section.querySelector(".comment-count").textContent = shown.size || "";
    section.querySelector(".no-comments").hidden = shown.size > 0;
  }
}
