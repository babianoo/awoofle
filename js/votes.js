// The like and dislike buttons.
//
//   section.append(makeVoteButtons("/api/posts/12", post, "this dog"));
//
// A tap shows right away and is sent after that. If sending fails, the buttons
// go back to what the backend has, and a message says so.

import { user } from "/js/header.js";
import { logIn } from "/js/log-in.js";

const LIKE = 1;
const DISLIKE = -1;
const NONE = 0;

// makeVoteButtons returns the buttons for one thing. address is where the
// thing is in the API. counts has its likes, dislikes and myVote, and mine if
// you added it yourself. name is for screen readers.
//
// After a vote, counts has the new numbers, and onSaved is called.
export function makeVoteButtons(address, counts, name, onSaved = () => {}) {
  const saved = counts; // what the backend has
  let wanted = counts.myVote; // what you tapped last
  let sending = false;

  const message = document.createElement("span");
  message.className = "vote-message";
  message.setAttribute("role", "status");
  const like = makeButton(LIKE);
  const dislike = makeButton(DISLIKE);

  const group = document.createElement("div");
  group.className = "votes";
  group.append(like.button, dislike.button, message);
  show();
  return group;

  function makeButton(vote) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = vote === LIKE ? "vote like" : "vote dislike";
    const thumb = document.createElement("span");
    thumb.className = "thumb";
    const count = document.createElement("span");
    button.append(thumb, count);

    if (counts.mine) {
      button.disabled = true;
      button.title = "You can't vote on something you added yourself";
    }
    // Tapping your vote again takes it back.
    button.addEventListener("click", () => change(wanted === vote ? NONE : vote));
    return { button, count };
  }

  function show() {
    // The counts without the vote that the backend has from you, and with the
    // one you want.
    const count = (vote, all) => all - (saved.myVote === vote ? 1 : 0) + (wanted === vote ? 1 : 0);
    const likes = count(LIKE, saved.likes);
    const dislikes = count(DISLIKE, saved.dislikes);
    like.count.textContent = likes;
    dislike.count.textContent = -dislikes; // -0 is written as "0"
    like.button.setAttribute("aria-label", `Like ${name}, likes: ${likes}`);
    dislike.button.setAttribute("aria-label", `Dislike ${name}, dislikes: ${dislikes}`);
    like.button.setAttribute("aria-pressed", wanted === LIKE);
    dislike.button.setAttribute("aria-pressed", wanted === DISLIKE);
  }

  async function change(vote) {
    if ((await user) === null) return logIn();
    message.textContent = "";
    wanted = vote;
    show();
    if (sending) return; // the loop below sends it next

    // One at a time. Two requests at once could arrive the wrong way around,
    // and then the first tap would win.
    sending = true;
    try {
      while (saved.myVote !== wanted) {
        Object.assign(saved, await send(wanted));
        onSaved();
      }
    } catch (error) {
      console.error(error);
      wanted = saved.myVote;
      message.textContent = error instanceof VoteError ? error.message : "That didn't work. Check your internet and try again.";
    }
    sending = false;
    show();
  }

  async function send(vote) {
    const response = await fetch(`${address}/vote`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ vote }),
    });
    if (response.status === 401) logIn(); // logged out in the meantime
    const answer = await response.json();
    if (!response.ok) throw new VoteError(answer.error);
    return answer;
  }
}

// makeLikes returns a small thumb with the number of likes, for lists of dogs.
export function makeLikes(count) {
  const thumb = document.createElement("span");
  thumb.className = "thumb";
  const likes = document.createElement("span");
  likes.className = "likes";
  likes.title = count === 1 ? "1 like" : `${count} likes`;
  likes.append(thumb, String(count));
  return likes;
}

// VoteError has a message from the backend that can be shown as it is.
class VoteError extends Error {}
