// The header: opens the menu, and shows the right things in it. Visitors get
// a "Sign up" button, and "Log In" in the menu. People who are logged in get
// their username and a "Log Out" button in the menu instead.
//
// The page can't read the login cookie itself (see setSessionCookie in
// pkg/router), so it asks the backend. Waiting for that answer would make the
// header change in front of your eyes on every page, so we also remember the
// username in localStorage and show it right away. That copy is only for
// looks: the backend checks the cookie on every request.

const header = document.querySelector("header");
const menuButton = header.querySelector(".menu-button");
const menu = header.querySelector(".menu");

function setOpen(open) {
  menu.hidden = !open;
  menuButton.setAttribute("aria-expanded", open);
}

menuButton.addEventListener("click", () => setOpen(menu.hidden));

// Close it by clicking anywhere else, or on a link: the Back button can show
// the page exactly as it was left.
document.addEventListener("click", (event) => {
  if (event.target.closest(".menu a") || !event.target.closest(".menu, .menu-button")) setOpen(false);
});

document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || menu.hidden) return;
  setOpen(false);
  menuButton.focus();
});

const signUpButton = header.querySelector(".sign-up-button");
const account = menu.querySelector(".account");
const visitorLinks = [...account.children];
let shown = null; // the username in the menu, or null for a visitor

function show(username) {
  if (username === shown) return;
  shown = username;
  signUpButton.hidden = username !== null;
  account.classList.toggle("logged-in", username !== null);

  if (username === null) {
    localStorage.removeItem("username");
    account.replaceChildren(...visitorLinks);
    return;
  }
  localStorage.setItem("username", username);

  const name = document.createElement("span");
  name.className = "username";
  name.textContent = username;

  const button = document.createElement("button");
  button.type = "button";
  button.className = "cream-button";
  button.textContent = "Log Out";
  button.addEventListener("click", () => logOut(button));

  account.replaceChildren(name, button);
}

async function logOut(button) {
  button.disabled = true;
  try {
    const response = await fetch("/api/logout", { method: "POST" });
    if (!response.ok) throw new Error(`log out: ${response.status}`);
    show(null);
    location.href = "/";
  } catch (error) {
    console.error(error);
    button.textContent = "Try again";
    button.disabled = false;
  }
}

show(localStorage.getItem("username"));

// Who is logged in, for other scripts to import and wait for: the user, null
// for a visitor, or undefined if the backend can't be reached.
export const user = askWhoIAm();

async function askWhoIAm() {
  try {
    const response = await fetch("/api/me");
    if (!response.ok) throw new Error(`who am I: ${response.status}`);
    const { user } = await response.json();
    show(user ? user.username : null);
    return user;
  } catch (error) {
    // Leave the header as it is.
    console.error(error);
  }
}
