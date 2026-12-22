// Makes the maps on our pages. Load lib/leaflet/leaflet.js before this: it
// puts everything it has in the global L.

// The map pictures come from OpenStreetMap, which volunteers pay for. If they
// ever ask us to stop, or we grow too big for them, change the address here.
// The rules: https://operations.osmfoundation.org/policies/tiles/
const PICTURES = "https://tile.openstreetmap.org/{z}/{x}/{y}.png";

export const TBILISI = [41.7151, 44.8271];

// createMap turns an element into a map. It shows nothing until you call
// setView on it.
export function createMap(element) {
  // Scrolling down the page shouldn't zoom the map that happens to pass under
  // the mouse, so the wheel only works after clicking the map.
  const map = L.map(element, { scrollWheelZoom: false });
  element.addEventListener("focusin", () => map.scrollWheelZoom.enable());
  element.addEventListener("focusout", () => map.scrollWheelZoom.disable());

  // These links open in a new tab, because leaving the page would throw away
  // a half-finished post.
  map.attributionControl.setPrefix('<a href="https://leafletjs.com" target="_blank" rel="noopener">Leaflet</a>');
  L.tileLayer(PICTURES, {
    maxZoom: 19,
    attribution:
      '© <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a> contributors',
  }).addTo(map);
  return map;
}
