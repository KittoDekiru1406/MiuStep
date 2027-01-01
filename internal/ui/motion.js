"use strict";
// Motion sheets, frame inspection and playback.
const canvas = document.querySelector("canvas"),
  ctx = canvas.getContext("2d");
let atlas,
  singleFrame = false,
  atlasKey = "",
  frame = 0,
  playing = !motion.matches,
  scale = false,
  start = 0,
  requestID = 0;
const extraViews = ["pace"];
const longViews = ["roll", "turn", "idle", "hold", "sleep", "shake", "wake", "tilt", "doze", "lie", "stretch"];
function portrait() {
  return $("player").hidden && $("action").value === "idle";
}
function frameCount() {
  if (portrait()) return 1;
  const action = $("action").value;
  return action === "pace" ? 240 : longViews.includes(action) ? 120 : 60;
}
let detailTimer, detailRequest;
function cancelDetail() {
  clearTimeout(detailTimer);
  detailRequest?.abort();
}
function fitCanvas(n) {
  if (canvas.width !== n) canvas.width = canvas.height = n;
  ctx.clearRect(0, 0, n, n);
}
// The animation is a bounded sheet. When paused, redraw only the inspected
// frame at high resolution. Never fetch a sequence of frames while scrubbing.
function detail() {
  cancelDetail();
  if (!atlasKey || playing || closing || document.hidden || dragging) return;
  const path = atlasKey;
  const index = frame;
  detailTimer = setTimeout(async () => {
    const request = (detailRequest = new AbortController());
    let url;
    try {
      const blob = await api(path + "&frame=" + (index + 1) + "&angle=" + orbitAngle, undefined, request.signal);
      const still = new Image();
      still.src = url = URL.createObjectURL(blob);
      await still.decode();
      if (request.signal.aborted || playing || frame !== index || path !== atlasKey) return;
      fitCanvas(still.naturalWidth);
      ctx.drawImage(still, 0, 0);
    } catch {
      // The original sheet remains available if the detail request fails.
    } finally {
      if (url) URL.revokeObjectURL(url);
    }
  }, 32);
}
function stepFrame(delta) {
  playback(false);
  draw((frame + delta + frameCount()) % frameCount());
}
$("prevFrame").onclick = () => stepFrame(-1);
$("nextFrame").onclick = () => stepFrame(1);
$("bones").onclick = () => {
  const on = $("bones").getAttribute("aria-pressed") !== "true";
  $("bones").setAttribute("aria-pressed", on);
  icon($("bones"), "rig", on ? tr("Hide bones") : tr("Show bones"));
  loadSheet();
};
const bearings = [8, 1, 2, 7, 0, 3, 6, 5, 4].map((n) => {
  const button = document.createElement("button");
  const option = $("direction").options[n];
  button.textContent = n ? option.textContent.split(" ")[0] : "•";
  button.title = option.textContent;
  button.setAttribute("aria-label", option.textContent);
  button.value = n;
  button.onclick = () => {
    if ($("direction").value === String(n)) return resetView();
    $("direction").value = n;
    $("direction").onchange();
  };
  $("compass").append(button);
  return button;
});
$("direction").onchange = () => loadSheet();
document.addEventListener("keydown", (e) => {
  if ($("player").hidden || e.target.matches("input,select") || e.altKey || e.metaKey || e.ctrlKey) return;
  if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
    e.preventDefault();
    stepFrame(e.key === "ArrowLeft" ? -1 : 1);
  }
});
function draw(i) {
  const count = frameCount();
  i = Math.min(i, count - 1);
  $("timeline").max = count - 1;
  frame = i;
  $("timeline").value = i;
  progress($("timeline"));
  $("frame").textContent = String(i + 1).padStart(2, "0") + " / " + count;
  if (!atlas || singleFrame || portrait() || orbitAngle) {
    if (!playing && atlasKey) detail();
    return;
  }
  const columns = count === 240 ? 16 : count === 120 ? 12 : 10;
  const cell = atlas.naturalWidth / columns;
  fitCanvas(cell);
  ctx.drawImage(atlas, i % columns * cell, Math.floor(i / columns) * cell,
    cell, cell, 0, 0, cell, cell);
  if (!playing) detail();
}
function tick(t) {
  if (portrait() || !playing || !atlas || closing || ended || document.hidden) return;
  const fps = $("action").value === "roll" ? 120 : 60;
  const rate = fps * ($("player").hidden ? 1 : +$("speed").value);
  if (!start) start = t - (frame * 1000) / rate;
  const i = Math.round(((t - start) * rate) / 1000) % frameCount();
  if (i !== frame) draw(i);
  requestID = requestAnimationFrame(tick);
}
function playback(on) {
  cancelAnimationFrame(requestID);
  playing = on && !portrait();
  start = 0;
  icon($("play"), on ? "pause" : "play");
  $("play").setAttribute("aria-label", on ? tr("Pause preview") : tr("Play preview"));
  if (on && !portrait()) {
    if (orbitAngle) clearOrbit();
    cancelDetail();
    if (singleFrame && atlasKey && atlasKey.includes("action=" + $("action").value + "&") && !atlasKey.includes("portrait=1")) {
      atlasKey = "";
      loadSheet(frame);
      return;
    }
    requestID = requestAnimationFrame(tick);
  } else if (!on) detail();
}
let discardSheet;
function releaseAtlas() {
  if (atlas && !singleFrame) atlas.removeAttribute("src");
  atlas = null;
}
document.addEventListener("visibilitychange", () => {
  clearTimeout(discardSheet);
  if (document.hidden) {
    cancelDetail();
    cancelAnimationFrame(requestID);
    previewController.abort();
    if (!atlas) atlasKey = "";
    // Keep the visible canvas and the small turntable pose across tab changes.
    discardSheet = setTimeout(() => {
      if (document.hidden && !singleFrame) {
        releaseAtlas();
        atlasKey = "";
      }
    }, 15000);
  } else if (state && !ended) {
    if (!atlasKey) loadSheet(frame);
    else playback(playing);
  }
});
$("play").onclick = () => playback(!playing);
$("timeline").oninput = () => {
  playback(false);
  draw(+$("timeline").value);
};
$("speed").onchange = () => playback(playing);
$("action").onchange = () => {
  if ($("action").value === "voice" && state.prefs.Sound && state.prefs.Volume) audition($("voice"));
  playback(!state.prefs.QuietMotion && !motion.matches);
  loadSheet();
};
$("scale").onclick = () => {
  scale = !scale;
  paint();
};
const backgrounds = all(".swatches button");
backgrounds.forEach(
  (b, i) =>
    (b.onclick = () => {
      $("stage").dataset.bg = i;
      backgrounds.forEach((el) => el.setAttribute("aria-pressed", el === b));
    }),
);
function imageURL(pet, coat, action, still = false) {
  const prefs = state?.prefs;
  const hideImpact = prefs?.NoImpact || prefs?.NoTap || prefs?.QuietMotion;
  const strike = ["tap", "right", "middle", "double", "pace"].includes(action);
  return (
    "preview?pet=" +
    pet +
    "&coat=" +
    coat +
    "&action=" +
    action +
    "&still=" +
    Number(still) +
    (strike ? "&impact=" + Number(!hideImpact) : "")
  );
}
async function loadSheet(resumeFrame) {
  if (closing || ended || document.hidden) return;
  updateStrip();
  const s = state.prefs;
  const action = $("action").value;
  const inspect = !$("player").hidden;
  for (const b of bearings) b.setAttribute("aria-pressed", b.value === $("direction").value);
  const direction = inspect && !$("direction").disabled ? $("direction").value : "0";
  const bones = inspect && $("bones").getAttribute("aria-pressed") === "true";
  const path = imageURL(s.Pet, s.Coat, action) + "&facing=" + s.Position +
    "&direction=" + direction + "&bones=" + Number(bones) + (portrait() ? "&portrait=1" : "");
  if (path === atlasKey) return;
  if (!$("front").hidden && !inspect) playing = !motion.matches && !s.QuietMotion && !zoomed;
  clearOrbit();
  cancelDetail();
  const index = Math.min(resumeFrame ?? (playing ? 0 : frame), frameCount() - 1);
  frame = index;
  previewController.abort();
  previewController = new AbortController();
  const signal = previewController.signal;
  atlasKey = path;
  releaseAtlas();
  singleFrame = false;
  if (!portrait()) {
    $("frame").textContent = String(index + 1).padStart(2, "0") + " / " + frameCount();
    $("timeline").max = frameCount() - 1;
    $("timeline").value = index;
    progress($("timeline"));
  }
  // Never enlarge a pet picker thumbnail. Paint the real first pose before
  // generating the sheet, and cancel both requests on a selection change.
  try {
    const still = await previewImage(path + "&frame=" + (index + 1), signal);
    if (signal.aborted) return;
    if (frame === index && !dragging && !orbitAngle) paintStill(still);
    if (portrait() || !playing) {
      singleFrame = true;
      // The turntable is a full resolution pose, never a scaled sprite sheet.
      atlas = still;
      cancelAnimationFrame(requestID);
      playing = false;
      return;
    }
  } catch {
    if (signal.aborted) return;
    if (portrait()) {
      atlasKey = "";
      $("message").textContent = tr("Could not load the preview.");
      return;
    }
  }
  try {
    const img = await previewImage(path, signal);
    if (signal.aborted || path !== atlasKey) return;
    atlas = img;
    if (!dragging && !orbitAngle) draw(playing ? index : frame);
    playback(playing);
  } catch {
    if (!signal.aborted && path === atlasKey) {
      atlasKey = "";
      $("message").textContent = tr("Could not load the preview.");
    }
  }
}
const poseButtons = [...$("action").options]
  .filter((o) => !extraViews.includes(o.value))
  .map((o, i) => {
    const b = document.createElement("button");
    const image = new Image();
    image.alt = "";
    b.append(
      image,
      [
        tr("Sit"),
        tr("Move"),
        tr("Run"),
        tr("Left click"),
        tr("Drag"),
        tr("Scroll"),
        tr("Spin and fall"),
        tr("Sleep"),
        tr("Wake"),
        tr("Right click"),
        tr("Middle click"),
        tr("Shake"),
        tr("Double click"),
        tr("Head tilt"),
        tr("Drowsy"),
        tr("Lie down"),
        tr("Stretch"),
        tr("Call"),
      ][i],
    );
    b.dataset.action = o.value;
    b.title = o.textContent;
    b.onclick = () => {
      if (!state) return;
      $("action").value = o.selected && $("player").hidden ? "idle" : o.value;
      $("action").onchange();
      if (!playing)
        draw(
          [0, 19, 11, 8, 30, 37, 46, 0, 24, 8, 8, 25, 22, 48, 82, 100, 60, 24][
            $("action").selectedIndex
          ],
        );
    };
    $("poses").append(b);
    return b;
  });
for (const id of extraViews) {
  $(id).onclick = () => {
    if (!state) return;
    $("action").value = $("action").value === id ? "walk" : id;
    $("action").onchange();
  };
}
function updateStrip() {
  for (const id of extraViews)
    $(id).setAttribute("aria-pressed", $("action").value === id);
  if (!state) return;
  const s = state.prefs;
  const hero = s.Pet === "storm";
  const shortcuts = hero
    ? ["walk", "tap", "right", "middle", "hold", "roll"]
    : ["walk", "tap", "hold", "roll", "shake", "sleep"];
  const strikes = hero
    ? {tap: tr("Left axe"), right: tr("Right hammer"), middle: tr("Both weapons")}
    : {tap: tr("Left click"), right: tr("Right click"), middle: tr("Middle click")};
  for (const [i, b] of poseButtons.entries()) {
    const o = $("action").options[i];
    b.hidden = $("player").hidden && !shortcuts.includes(o.value);
    b.style.order = $("player").hidden ? shortcuts.indexOf(o.value) : "";
    b.setAttribute("aria-pressed", o.selected);
    if (strikes[o.value] && o.textContent !== strikes[o.value]) {
      b.lastChild.textContent = b.title = o.textContent = strikes[o.value];
    }
    if (b.hidden) continue;
    const src = imageURL(s.Pet, s.Coat, o.value, true);
    thumbnail(b.querySelector("img"), src);
  }
}

async function previewImage(path, signal) {
  const blob = await api(path, undefined, signal);
  const img = new Image();
  img.src = URL.createObjectURL(blob);
  try {
    await img.decode();
    return img;
  } finally {
    URL.revokeObjectURL(img.src);
  }
}
function paintStill(img) {
  fitCanvas(img.naturalWidth);
  ctx.drawImage(img, 0, 0);
}

// Orbit the camera around a single pose. Coalesce pointer input while the
// renderer is busy and replace the draft with a full resolution still on release.
const figure = $("figure");
let orbitAngle = 0, dragging, draftBusy = false, zoomed = false;
let ignoreClickUntil = 0;
function suppressTap() {
  return performance.now() < ignoreClickUntil;
}
function clearOrbit() {
  orbitAngle = 0;
  dragging = null;
  $("front").hidden = true;
  $("dragHint").hidden = false;
}
function resetView() {
  clearOrbit();
  if (portrait()) {
    playback(false);
    return;
  }
  draw(frame);
  playback(!motion.matches && !state.prefs.QuietMotion);
}
function showAngle(angle) {
  orbitAngle = (Math.round(angle) % 360 + 360) % 360;
  $("front").hidden = false;
  $("dragHint").hidden = true;
  $("front").textContent = orbitAngle + "° · " + tr("Reset view");
}
async function draft() {
  if (draftBusy || !dragging?.moved) return;
  draftBusy = true;
  const target = orbitAngle;
  const drag = dragging;
  const signal = previewController.signal;
  try {
    const img = await previewImage(atlasKey + "&frame=" + (frame + 1) +
      "&angle=" + target + "&draft=1", signal);
    if (drag === dragging && !signal.aborted) paintStill(img);
  } catch {
    // The final still can retry after the pointer is released.
  } finally {
    draftBusy = false;
    if (target !== orbitAngle || drag !== dragging) draft();
  }
}
figure.onpointerdown = (e) => {
  if (!atlasKey || !e.isPrimary || e.button !== 0) return;
  dragging = {id:e.pointerId, start:e.clientX, angle:orbitAngle, moved:false};
  figure.setPointerCapture(e.pointerId);
};
figure.onpointermove = (e) => {
  if (dragging?.id !== e.pointerId) return;
  const dx = e.clientX - dragging.start;
  if (!dragging.moved && Math.abs(dx) < 4) return;
  if (!dragging.moved) {
    dragging.moved = true;
    playback(false);
    cancelDetail();
  }
  showAngle(dragging.angle + dx * 360 / Math.min(360, figure.clientWidth));
  draft();
};
figure.onlostpointercapture = (e) => {
  if (dragging?.id !== e.pointerId) return;
  const moved = dragging.moved;
  dragging = null;
  if (moved) {
    ignoreClickUntil = performance.now() + 180;
    detail();
  }
};
figure.onkeydown = (e) => {
  if (!atlasKey || !$("player").hidden || !["ArrowLeft", "ArrowRight", "Home"].includes(e.key)) return;
  e.preventDefault();
  if (e.key === "Home") return resetView();
  showAngle(orbitAngle + (e.key === "ArrowLeft" ? -15 : 15));
  playback(false);
};
$("front").onclick = resetView;
function setZoom(on) {
  zoomed = on;
  $("stage").classList.toggle("zoomed", on);
  $("zoom").setAttribute("aria-pressed", on);
  $("zoom").setAttribute("aria-label", on ? tr("Close enlarged preview") : tr("Enlarge preview"));
  icon($("zoom"), on ? "close" : "expand");
  for (const el of [document.querySelector("header"), $("intro"), $("poses"), $("quickSize"), $("drawer")])
    el.inert = on;
}
$("zoom").onclick = () => {
  setZoom(!zoomed);
  if (zoomed) {
    playback(false);
    detail();
  } else if ($("front").hidden) playback(!motion.matches && !state.prefs.QuietMotion);
};
