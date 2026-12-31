// Shared DOM, copy, icon and local API helpers.
const $ = (id) => document.getElementById(id),
  all = (query) => [...document.querySelectorAll(query)];
const key = location.hash.slice(1) || history.state?.key;
history.replaceState({ key }, "", "/");
// The embedded server sends an empty dictionary for English.
function tr(message) {
  return Object.hasOwn(translations, message) ? translations[message] : message;
}
if (translations.Language) {
  document.documentElement.lang = "vi";
  const nodes = document.createTreeWalker(document.querySelector("main"), NodeFilter.SHOW_TEXT);
  for (let node = nodes.nextNode(); node; node = nodes.nextNode()) {
    const label = node.nodeValue.trim();
    if (Object.hasOwn(translations, label)) node.nodeValue = tr(label);
  }
  for (const el of all("[aria-label]"))
    el.setAttribute("aria-label", tr(el.getAttribute("aria-label")));
}
const pets = {
  storm: ["Storm", tr("Cobalt"), tr("Amber"), tr("Jade"), "roar", "breath"],
  golden: [
    "Golden Retriever",
    tr("Honey"),
    tr("Vanilla"),
    tr("Chestnut"),
    "bark",
    "breath",
  ],
  shorthair: [tr("Domestic Shorthair"), tr("Black"), tr("Ash"), tr("Ginger"), "mew", "purr"],
  bobtail: [
    "Japanese Bobtail",
    tr("Calico"),
    tr("Apricot"),
    tr("Lilac"),
    "meow",
    "purr",
  ],
  shiba: ["Shiba Inu", tr("Red"), tr("Black and tan"), tr("Cream"), "woof", "breath"],
  rabbit: [
    tr("Long-eared Rabbit"),
    tr("Snow"),
    tr("Hazel"),
    tr("Smoke"),
    "chirp",
    "breath",
  ],
};
const paths = {
  gear: "M10 2h4l.6 3 2 .9 2.6-1.6 2.3 3.1-2 2.1.5 2.2 2 1-.7 3.6-3 .1-1.5 1.8.5 2.7-3.6 1.3-1.6-2.5H10L8.2 22 5 20.1l.7-2.8-1.4-1.7-2.8-.5-.1-3.7 2.8-.9.8-2.2-1.4-2.4 3-2.4L9 5z M15.5 12a3.5 3.5 0 1 0-7 0 3.5 3.5 0 1 0 7 0",
  close: "M5 5l14 14M19 5 5 19",
  grid: "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z",
  motion: "M2 13h4l4-9 4 16 4-10 2 3h2",
  pointer: "M4 3l6 18 3-8 8-3z M14 14l6 6",
  volume: "M3 9h4l5-5v16l-5-5H3z M16 8q4 4 0 8 M19 5q7 7 0 14",
  settings:
    "M3 6h5m5 0h8 M3 17h10m5 0h3 M13 6a2.5 2.5 0 1 0-5 0 2.5 2.5 0 1 0 5 0 M18 17a2.5 2.5 0 1 0-5 0 2.5 2.5 0 1 0 5 0",
  exit: "M10 4H4v16h6 M9 12h12m-5-5 5 5-5 5",
  rig: "M4 16l6-9 9 8 M2 18a2 2 0 1 0 4 0a2 2 0 1 0-4 0 M8 6a2 2 0 1 0 4 0a2 2 0 1 0-4 0 M17 17a2 2 0 1 0 4 0a2 2 0 1 0-4 0",
  prev: "M15 5l-7 7 7 7",
  next: "M9 5l7 7-7 7",
  pause: "M8 5v14 M16 5v14",
  play: "M7 4l12 8-12 8z",
  expand: "M3 9V3h6 M15 3h6v6 M21 15v6h-6 M9 21H3v-6",
  mute: "M3 9h4l5-5v16l-5-5H3z M16 9l6 6m0-6-6 6",
  reset: "M4 10a8 8 0 1 1 1 7 M4 4v6h6",
};
function icon(el, id, title = "") {
  el.innerHTML =
    '<svg aria-hidden="true" class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="' +
    (id === "pause" ? 3 : 1.8) +
    '" stroke-linecap="round" stroke-linejoin="round"><path d="' +
    paths[id] +
    '"/></svg>';
  el.append(title);
}
all("[data-icon]").forEach((el) => icon(el, el.dataset.icon, el.textContent));
const motion = matchMedia("(prefers-reduced-motion: reduce)");
let state,
  ended = false,
  dirty = false,
  queue = Promise.resolve(),
  pending = 0;
let previewController = new AbortController();
const thumbnailRequests = new Map();
let closing = false;
async function api(path, body, signal) {
  const response = await fetch("/" + path, {
    method: "POST",
    signal,
    headers: { "X-Miu": key },
    body,
  });
  if (!response.ok) throw Error(response.status);
  return (path.startsWith("preview") || path.startsWith("sample/")) ? response.blob() : response.json();
}
