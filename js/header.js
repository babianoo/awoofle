// Shows the right things in the header: "Sign up" and "Log in" for visitors,
// or the username and a "Log out" button.
//
// The page can't read the login cookie itself (see setSessionCookie in
// pkg/router), so it asks the backend. Waiting for that answer would make the
// header change in front of your eyes on every page, so we also remember the
// username in localStorage and show it right away. That copy is only for
// looks: the backend checks the cookie on every request.

const account = document.querySelector(".account");
const visitorLinks = [...account.children];
let shown = null; // the username in the header, or null for a visitor

function show(username) {
  if (username === shown) return;
  shown = username;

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
  button.className = "log-in-button";
  button.textContent = "Log out";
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
