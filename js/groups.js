// Puts pins that are close together on the screen into groups, so that no pin
// hides another one.
//
// It uses a grid and a hash map, like pkg/grid does on the ground. The map is
// divided into squares, and a hash map remembers which groups are in which
// square. A new pin only has to look at its own square and the 8 around it to
// find every group that is close enough: anything further away than that is
// more than one square away.
//
// Two groups are never closer together than the size of a square, so only a
// few of them fit in one. That makes the work for each pin about the same
// however many pins there are: O(n) for all of them. Comparing every pin with
// every group would be O(n²).

// How close is too close, in pixels. It's also the size of the squares.
const SIZE = 50;

// groupPins returns a list of groups, each with the pins in it. The first pin
// of a group decides where the group is.
//
// toPixels says where a pin is on the whole map at the current zoom, and not
// on the screen. Otherwise the groups would change while you drag the map.
export function groupPins(pins, toPixels) {
  const groups = [];
  const squares = new Map(); // "column:row" → the groups in that square

  for (const pin of pins) {
    const place = toPixels(pin);
    const column = Math.floor(place.x / SIZE);
    const row = Math.floor(place.y / SIZE);

    const near = findNearest(squares, column, row, place);
    if (near) {
      near.pins.push(pin);
      continue;
    }
    const group = { place, pins: [pin] };
    groups.push(group);
    const key = `${column}:${row}`;
    if (squares.has(key)) squares.get(key).push(group);
    else squares.set(key, [group]);
  }
  return groups;
}

// findNearest returns the nearest group that is too close to a place, or
// undefined if there is none.
function findNearest(squares, column, row, place) {
  let nearest;
  let shortest = SIZE;
  for (let c = column - 1; c <= column + 1; c++) {
    for (let r = row - 1; r <= row + 1; r++) {
      for (const group of squares.get(`${c}:${r}`) ?? []) {
        const distance = Math.hypot(group.place.x - place.x, group.place.y - place.y);
        if (distance < shortest) {
          nearest = group;
          shortest = distance;
        }
      }
    }
  }
  return nearest;
}
