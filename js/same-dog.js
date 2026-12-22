// "Is it one of these?" in the "New post" form: after placing the pin, it shows
// the dogs that are there already, so that the same dog doesn't get two posts.
//
// People wrote what's shown here, so only use textContent, never innerHTML.
// See js/post.js.

// setUpSameDog makes that part of the form work. onChoose is called with a
// dog when someone says it's that one, and with null when it's another dog
// after all.
//
// It returns a function to call with the place of the pin, every time it moves.
export function setUpSameDog(section, onChoose) {
  const list = section.querySelector("ul");
  const question = section.querySelector(".same-question");
  let chosen = null;
  let newest = 0; // the number of the last request

  return async ({ lat, lng }) => {
    const request = ++newest;
    let dogs = [];
    try {
      const response = await fetch(`/api/posts/near?lat=${lat}&lng=${lng}`);
      if (!response.ok) throw new Error(`dogs nearby: ${response.status}`);
      dogs = (await response.json()).posts;
    } catch (error) {
      console.error(error); // the form works without this question too
    }
    if (request !== newest) return; // the pin moved again in the meantime

    // After moving the pin far away, it can't be the dog from before.
    if (chosen && !dogs.some(({ id }) => id === chosen.id)) choose(null);
    list.replaceChildren(...dogs.map(makeItem));
    section.hidden = dogs.length === 0;
    show();
  };

  function choose(dog) {
    chosen = dog;
    onChoose(dog);
    show();
  }

  // With a dog chosen, only that one shows.
  function show() {
    question.textContent = chosen
      ? `You're adding to ${chosen.nickname}. Everything you fill in here goes on that page.`
      : "Is it one of these dogs?";
    for (const item of list.children) {
      const mine = Number(item.dataset.id) === chosen?.id;
      item.hidden = chosen !== null && !mine;
      item.querySelector("button").textContent = mine ? "No, it's another dog" : "Yes, that's the dog";
    }
  }

  function makeItem(dog) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "small-button";
    button.addEventListener("click", () => choose(dog.id === chosen?.id ? null : dog));
    return makeDogItem(dog, button);
  }
}

// makeDogItem returns a list item with a dog's photo, a link to its page, and
// some buttons.
export function makeDogItem(dog, ...buttons) {
  const photo = document.createElement("div");
  photo.className = "same-photo";
  if (dog.photo) {
    const image = document.createElement("img");
    image.src = dog.photo;
    image.alt = "";
    image.loading = "lazy";
    photo.append(image);
  }

  const link = document.createElement("a");
  link.href = `/post/?id=${dog.id}`;
  link.target = "_blank"; // to compare them, and to not lose what's in a form
  link.textContent = dog.title;

  const text = document.createElement("div");
  text.className = "same-text";
  text.append(link, ...buttons);
  const item = document.createElement("li");
  item.dataset.id = dog.id;
  item.append(photo, text);
  return item;
}
