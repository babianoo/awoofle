// Sends visitors to log in, and then back to the page they came from.

// logIn is for a button that needs an account. The Back button returns to the
// page.
export function logIn() {
  location.href = logInAddress();
}

// logInFirst is for a page that needs an account. It takes the page out of the
// history. Otherwise the Back button would open it, and it would send the
// visitor to log in again.
export function logInFirst() {
  location.replace(logInAddress());
}

// The part of the address after # is left out: on the big map it can be the
// place where the visitor is, and Vercel's visitor counter gets the address of
// the log in page.
function logInAddress() {
  return "/login/?next=" + encodeURIComponent(location.pathname + location.search);
}
