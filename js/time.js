// Shows how long ago something happened.

const UNITS = [
  ["year", 365 * 24 * 60 * 60],
  ["month", 30 * 24 * 60 * 60],
  ["week", 7 * 24 * 60 * 60],
  ["day", 24 * 60 * 60],
  ["hour", 60 * 60],
  ["minute", 60],
];
const DAY = 24 * 60 * 60;
const words = new Intl.RelativeTimeFormat("en");
const dayWords = new Intl.RelativeTimeFormat("en", { numeric: "auto" }); // "today", "yesterday"
const onlyDay = new Intl.DateTimeFormat("en", { dateStyle: "long", timeZone: "UTC" });
const fullDate = new Intl.DateTimeFormat("en", { dateStyle: "long", timeStyle: "short" });

// timeAgo makes a <time> element like "3 hours ago" from a date the backend
// sent. Pointing at it with the mouse shows the full date.
export function timeAgo(text) {
  const date = new Date(text);
  const element = document.createElement("time");
  element.dateTime = text;
  element.title = fullDate.format(date);

  const seconds = (Date.now() - date) / 1000;
  const unit = UNITS.find(([, length]) => seconds >= length);
  element.textContent = unit ? words.format(-Math.floor(seconds / unit[1]), unit[0]) : "just now";
  return element;
}

// daysAgo is timeAgo for things that only have a day, like "2026-12-23". days
// is how long ago that was. The backend counts them, because the day can be
// another one where the visitor is.
export function daysAgo(days, day) {
  const element = document.createElement("time");
  element.dateTime = day;
  element.title = onlyDay.format(new Date(day)); // a date without a time is in UTC
  const unit = UNITS.find(([, length]) => length > DAY && days * DAY >= length);
  element.textContent = unit ? words.format(-Math.floor((days * DAY) / unit[1]), unit[0]) : dayWords.format(-days, "day");
  return element;
}
