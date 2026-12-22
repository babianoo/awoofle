// Sends the sign up and log in forms. Both work the same way: send the fields
// as JSON to the form's address, then show the error or go on to the next
// page. The backend checks the rules and writes the error messages.

const form = document.querySelector(".account-form");
const errorBox = form.querySelector(".form-error");
const button = form.querySelector(".submit-button");
const password = form.querySelector("[name=password]");
const showPassword = form.querySelector(".show-password input");

// A page that needs an account sends visitors here with its address, like
// /login/?next=/new/. Without one, go to the landing page.
//
// Only accept addresses on our own site. Otherwise someone could share a link
// to our real log in page that ends on a fake one.
function nextPage() {
  try {
    const next = new URL(new URLSearchParams(location.search).get("next") ?? "/", location.origin);
    if (next.origin === location.origin && next.protocol === location.protocol) return next.href;
  } catch {
    // Not an address at all.
  }
  return "/";
}

// Someone who came to log in may have to sign up first, or the other way
// around. Remember the next page then too.
form.querySelector(".other-page a").search = location.search;

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  errorBox.textContent = "";
  button.disabled = true; // so tapping twice doesn't send it twice

  try {
    const response = await fetch(form.action, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(Object.fromEntries(new FormData(form))),
    });
    const answer = await response.json();
    if (response.ok) {
      localStorage.setItem("username", answer.user.username); // for js/header.js
      location.href = nextPage();
      return; // leave the button off while the next page loads
    }
    errorBox.textContent = answer.error;
  } catch (error) {
    console.error(error);
    errorBox.textContent = "Couldn't reach Awoofle. Check your internet and try again.";
  }
  button.disabled = false;
});

showPassword.addEventListener("change", () => {
  password.type = showPassword.checked ? "text" : "password";
});

// Coming back with the browser's Back button can show the page exactly as it
// was left, with the button still off.
window.addEventListener("pageshow", () => {
  button.disabled = false;
});
