// Shows how long ago something happened.

const UNITS = [
  ["year", 365 * 24 * 60 * 60],
  ["month", 30 * 24 * 60 * 60],
  ["week", 7 * 24 * 60 * 60],
  ["day", 24 * 60 * 60],
  ["hour", 60 * 60],
  ["minute", 60],
];
const words = new Intl.RelativeTimeFormat("en");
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
