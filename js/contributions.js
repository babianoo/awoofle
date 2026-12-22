// What people wrote about a dog, for the dog's page and its side panel. The
// backend calls each nickname, photo, comment and so on a contribution.
//
// Only use textContent for what people wrote, never innerHTML. See js/post.js.

import { earTagLabel } from "/js/ear-tags.js";

// Of these, the dog's page only shows the best one. The others are in the
// panel. Tendencies, photos and comments all show.
const ONLY_THE_BEST = new Set(["nickname", "breed", "ear_tag", "notes", "location"]);

// ofKind returns the contributions of one kind, the best first. The backend
// sorts them.
export function ofKind(post, kind) {
  return post.contributions.filter((contribution) => contribution.kind === kind);
}

// onPage returns the ones that the dog's page itself shows.
export function onPage(post, kind) {
  const good = ofKind(post, kind).filter((contribution) => !contribution.hidden);
  return ONLY_THE_BEST.has(kind) ? good.slice(0, 1) : good;
}

// isCurrent is true for the nickname, breed, ear tag, notes or location that the dog's
// page shows, out of all that people suggested.
export function isCurrent(post, contribution) {
  return ONLY_THE_BEST.has(contribution.kind) && onPage(post, contribution.kind)[0] === contribution;
}

// totalVotes adds up all the votes on a post: on the dog itself, and on
// everything people wrote about it.
export function totalVotes(post) {
  const all = [post, ...post.contributions];
  const sum = (field) => all.reduce((total, thing) => total + thing[field], 0);
  return { likes: sum("likes"), dislikes: sum("dislikes") };
}

// makeText returns an element with the text of a contribution, like "Leonard"
// with its "first" badge.
export function makeText(contribution) {
  const text = document.createElement("div");
  text.className = "entry-text";
  if (contribution.kind === "ear_tag") text.append(...earTagLabel(contribution.body));
  else text.textContent = contribution.body;
  if (contribution.isFirst) text.append(" ", makeBadge("first"));
  return text;
}

export function makeBadge(name) {
  const badge = document.createElement("span");
  badge.className = "badge";
  badge.textContent = name;
  return badge;
}

// addedBy returns "by Rexy" for what someone other than the poster added, or
// nothing.
export function addedBy(contribution, post) {
  if (contribution.username === post.username) return [];
  const by = document.createElement("span");
  by.className = "added-by";
  by.textContent = `by ${contribution.username}`;
  return [by];
}
