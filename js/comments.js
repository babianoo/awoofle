// The comments on a dog's page: a box to write one, and all of them under it,
// with their votes. Everything else has its votes in the side panel.
//
// People wrote them, so only use textContent, never innerHTML. See js/post.js.

import { makeDeleteButton } from "/js/delete-button.js";
import { user } from "/js/header.js";
import { timeAgo } from "/js/time.js";
import { makeVoteButtons } from "/js/votes.js";

// setUpComments makes the box work, and returns a function that shows a list
// of comments. The ones that too many people dislike are behind a button.
//
// onAdded gets each new comment. It returns false if it's there already.
// onDelete gets a comment that was just deleted. Both then show the list
// again. onVote is called after every vote.
export function setUpComments(section, postId, { onAdded, onDelete, onVote }) {
  const form = section.querySelector("form");
  const field = form.querySelector("textarea");
  const button = form.querySelector("button");
  const errorBox = form.querySelector(".form-error");
  const hiddenButton = section.querySelector(".show-hidden");
  let showHidden = false;
  let all = []; // the comments, also the hidden ones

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

  hiddenButton.addEventListener("click", () => {
    showHidden = true;
    show();
  });

  return (comments) => {
    all = comments;
    show();
  };

  function show() {
    const good = all.filter((comment) => !comment.hidden);
    const hidden = all.filter((comment) => comment.hidden);
    section.querySelector("ul").replaceChildren(...[...good, ...(showHidden ? hidden : [])].map(makeItem));
    section.querySelector(".comment-count").textContent = good.length || "";
    section.querySelector(".no-comments").hidden = all.length > 0;
    hiddenButton.hidden = showHidden || hidden.length === 0;
    hiddenButton.textContent = hidden.length === 1 ? "Show 1 hidden comment" : `Show ${hidden.length} hidden comments`;
  }

  function makeItem(comment) {
    const writer = document.createElement("strong");
    writer.textContent = comment.username;
    const byline = document.createElement("p");
    byline.className = "comment-byline";
    byline.append(writer, ", ", timeAgo(comment.createdAt));

    const text = document.createElement("p");
    text.className = "comment-text";
    text.textContent = comment.body;

    const actions = document.createElement("div");
    actions.className = "comment-actions";
    const name = `the comment by ${comment.username}`;
    actions.append(makeVoteButtons(`/api/contributions/${comment.id}`, comment, name, onVote));
    if (comment.mine) actions.append(makeDeleteButton(comment, "your comment", () => onDelete(comment)));

    const item = document.createElement("li");
    item.append(byline, text);
    if (comment.hidden) {
      const why = document.createElement("p");
      why.className = "why-hidden";
      why.textContent = "Hidden, because more people dislike it than like it.";
      item.append(why);
    }
    item.append(actions);
    return item;
  }
}
