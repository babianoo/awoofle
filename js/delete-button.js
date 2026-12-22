// A small "Delete" button for something you added yourself. It asks once more
// before deleting, because there's no way to get it back.

// makeDeleteButton returns the button for a contribution. onDeleted is called
// when it's gone, to take it off the page. name is for screen readers.
export function makeDeleteButton(contribution, name, onDeleted) {
  const deleteButton = makeButton("Delete", `Delete ${name}`);
  const yesButton = makeButton("Yes, delete", `Yes, delete ${name}`);
  const keepButton = makeButton("Keep", `Keep ${name}`);
  const message = document.createElement("span");
  message.setAttribute("role", "status");

  const element = document.createElement("span");
  element.className = "delete";
  element.append(deleteButton, yesButton, keepButton, message);
  ask(false);

  deleteButton.addEventListener("click", () => {
    message.textContent = "";
    ask(true);
    keepButton.focus(); // so that pressing Enter twice doesn't delete it
  });
  keepButton.addEventListener("click", () => {
    ask(false);
    deleteButton.focus();
  });
  yesButton.addEventListener("click", async () => {
    yesButton.disabled = keepButton.disabled = true;
    try {
      const response = await fetch(`/api/contributions/${contribution.id}`, { method: "DELETE" });
      // 404: it's gone already, for example deleted in another tab.
      if (response.ok || response.status === 404) return onDeleted();
      message.textContent = (await response.json()).error;
    } catch (error) {
      console.error(error);
      message.textContent = "That didn't work. Check your internet and try again.";
    }
    yesButton.disabled = keepButton.disabled = false;
    ask(false);
  });
  return element;

  function ask(asking) {
    deleteButton.hidden = asking;
    yesButton.hidden = keepButton.hidden = !asking;
  }
}

function makeButton(text, label) {
  const button = document.createElement("button");
  button.type = "button";
  button.textContent = text;
  button.setAttribute("aria-label", label);
  return button;
}
