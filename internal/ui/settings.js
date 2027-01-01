"use strict";
// Settings, pet selection and persistence.
const cards = all("[data-pet]");
for (const card of cards) {
  card.onclick = () => {
    if (!state || state.prefs.Pet === card.dataset.pet) return;
    $("action").value = "idle";
    const s = state.prefs;
    s.SavedCoats[cards.findIndex((el) => el.dataset.pet === s.Pet)] = s.Coat;
    s.Pet = card.dataset.pet;
    s.Coat = s.SavedCoats[cards.indexOf(card)];
    save();
  };
}
for (const b of all("[data-mark]"))
  b.onclick = () => {
    if (state) {
      state.prefs.Marker = b.dataset.mark;
      save();
    }
  };
const main = document.querySelector("main");
let arming = false;
let view = "",
  opener;
function show(next, source) {
  const drawer = next != "" && next != "states";
  const studio = next === "states";
  if (source) opener = source;
  view = next;
  scale = false;
  $("drawer").hidden = !drawer;
  $("intro").hidden = drawer || studio;
  if (next !== "sound") stopSample();
  $("inspector").hidden = $("compass").hidden = !studio;
  $("viewTools").hidden = $("quickSize").hidden = studio;
  setZoom(false);
  $("player").hidden = !studio;
  $("rotateHelp").textContent = studio
    ? tr("Use the left and right arrows to step through frames.")
    : tr("Use the left and right arrows to rotate. Press Home to face forward.");
  for (const id of extraViews) $(id).hidden = !studio;
  main.classList.toggle("open", drawer);
  main.classList.toggle("expanded", studio);
  $("tabs").hidden = next === "library";
  $("heading").textContent = next === "library" ? tr("Choose a pet") : tr("Settings");
  for (const id of ["avatar", "browse"])
    $(id).setAttribute("aria-expanded", next === "library");
  $("settings").setAttribute("aria-expanded", drawer && next !== "library");
  $("states").setAttribute("aria-pressed", studio);
  for (const section of all("section")) section.hidden = section.id !== next;
  for (const b of all("[data-view]"))
    b.setAttribute("aria-pressed", b.dataset.view === next);
  $("drawer").scrollTop = 0;
  if (drawer && source) $("close").focus({ preventScroll: true });
  if (!next && opener) {
    opener.focus({ preventScroll: true });
    opener = null;
  }
  if (!studio) {
    delete $("stage").dataset.bg;
    $("action").value = "idle";
  } else
    backgrounds.find((b) => b.getAttribute("aria-pressed") === "true")?.click();
  if (state) {
    playback(!state.prefs.QuietMotion && !motion.matches);
    paint();
  }
  window.scrollTo(0, 0);
}
for (const id of ["avatar", "browse"])
  $(id).onclick = () => show(view === "library" ? "" : "library", $(id));
$("settings").onclick = () =>
  show(
    !$("drawer").hidden && view != "library" ? "" : "pointer",
    $("settings"),
  );
$("cursorLink").onclick = () => show("pointer", $("cursorLink"));
$("states").onclick = () =>
  show(view === "states" ? "" : "states", $("states"));
for (const b of all("[data-view]")) b.onclick = () => show(b.dataset.view);
for (const id of ["home", "close", "return"]) $(id).onclick = () => show("");
document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape" || e.repeat || ended) return;
  // Restoring the real pointer takes priority over leaving a preview.
  // Also handle Escape while an enable request is still in flight.
  if (arming || state?.replace) {
    e.preventDefault();
    send("restore");
    return;
  }
  if (zoomed) setZoom(false);
  else if (!$("front").hidden) resetView();
  else if (view) show("");
});
const filters = all("#species button");
filters.forEach(
  (b, i) =>
    (b.onclick = () => {
      filters.forEach((el) => el.setAttribute("aria-pressed", el === b));
      for (const card of cards)
        card.hidden =
          i > 0 &&
          ![[], ["bobtail", "shorthair"], ["shiba", "golden"], ["rabbit"], ["storm"]][
            i
          ].includes(card.dataset.pet);
    }),
);
function thumbnail(image, path) {
  if (closing || ended || image.dataset.src === path) return;
  thumbnailRequests.get(image)?.abort();
  const request = new AbortController();
  thumbnailRequests.set(image, request);
  image.dataset.src = path;
  api(path, undefined, request.signal)
    .then((blob) => {
      if (request.signal.aborted || image.dataset.src !== path) return;
      const url = URL.createObjectURL(blob);
      image.onload = image.onerror = () => URL.revokeObjectURL(url);
      image.src = url;
    })
    .catch(() => {
      if (thumbnailRequests.get(image) === request) delete image.dataset.src;
    })
    .finally(() => {
      if (thumbnailRequests.get(image) === request) thumbnailRequests.delete(image);
    });
}
const colors = [0, 1, 2].map((i) => {
  const b = document.createElement("button");
  const img = new Image();
  img.alt = "";
  b.append(img, document.createElement("span"));
  b.onclick = () => {
    state.prefs.Coat = i;
    save();
  };
  $("colors").append(b);
  return b;
});
// Pointer buttons on the stage use the same action IDs as the desktop.
function tryStrike(action) {
  if (!state || suppressTap()) return;
  $("action").value = $("action").value === action ? "idle" : action;
  $("action").onchange();
}
$("figure").onclick = () => tryStrike("tap");
$("figure").onmousedown = (e) => {
  if (e.button === 1) {
    e.preventDefault();
    tryStrike("middle");
  }
};
$("figure").ondblclick = () => {
  if (!state || suppressTap()) return;
  $("action").value = "double";
  $("action").onchange();
};
$("figure").oncontextmenu = (e) => {
  e.preventDefault();
  tryStrike("right");
};
$("figure").onwheel = () => {
  if (state && $("action").value !== "roll") {
    $("action").value = "roll";
    $("action").onchange();
  }
};
show("");
function progress(el) {
  el.style.setProperty(
    "--v",
    (100 * (el.value - el.min)) / (el.max - el.min) + "%",
  );
}
const invert = (id) => id.startsWith("No");
const updateLabels = {
  checking: tr("Checking GitHub…"),
  current: tr("You’re up to date."),
  available: tr("Update available"),
  downloading: tr("Downloading and verifying…"),
  backup: tr("Preparing the recovery installer…"),
  ready: tr("Download verified."),
  installing: tr("Restarting MiuStep…"),
  installed: tr("Update installed."),
  restored: tr("Update failed. Your previous version was restored."),
  invalid: tr("Could not verify this release. Nothing was installed."),
  failed: tr("Update failed. Check your installation and free space."),
  offline: tr("GitHub is unavailable. Check your connection and try again."),
};
function paintUpdate(u) {
  if (!u) return;
  const phase = u.Phase;
  const transfer = phase === "downloading" || phase === "backup";
  const ready = phase === "ready";
  const busy = transfer || phase === "checking" || phase === "installing";
  const showNotice = ready || phase === "available" || phase === "restored" || phase === "failed";
  const notice = $("updateNotice");
  notice.hidden = !showNotice;
  notice.textContent = u.Version ? tr("Update available") + " · " + u.Version : tr("Review update");
  $("settings").classList.toggle("hasUpdate", showNotice);
  $("updateTitle").textContent = "MiuStep " + (u.Version || "0.14.0");
  const label = ready && u.Manual
    ? state.os === "darwin"
      ? tr("Verified download. Install manually. macOS may block previews without Apple notarization.")
      : tr("Verified download. Automatic recovery is unavailable. Use the manual installer.")
    : updateLabels[phase] || tr("Check now or enable daily checks.");
  if ($("updateStatus").textContent !== label) $("updateStatus").textContent = label;
  $("notes").hidden = !u.Notes;
  if ($("releaseNotes").textContent !== u.Notes) $("releaseNotes").textContent = u.Notes;
  $("packageName").textContent = u.File;
  $("updateProgress").hidden = !transfer;
  $("updateProgress").value = u.Percent;
  $("getUpdate").hidden = phase !== "available";
  $("checkNow").hidden = busy || phase === "available" || ready;
  $("cancelUpdate").hidden = !transfer && phase !== "checking";
  $("showUpdate").hidden = !ready;
  $("installUpdate").hidden = !ready || u.Manual;
}
$("updateNotice").onclick = () => {
  show("system", $("settings"));
  $("updateCard").scrollIntoView({block:"center"});
  $("updateCard").querySelector("button:not([hidden])")?.focus({preventScroll:true});
};
for (const [id, op] of Object.entries({
  checkNow:"check", getUpdate:"download", cancelUpdate:"cancel", showUpdate:"reveal",
})) $(id).onclick = () => { if (!dirty) send("updates/" + op); };
$("installUpdate").onclick = () => {
  if (pending || dirty || !state?.update?.Version) return;
  const question = state.os === "linux"
    ? tr("Quit and update MiuStep? Linux may request authorization to install or restore the package.")
    : tr("Quit MiuStep, install the verified update and restart?");
  if (confirm(question)) send("updates/install?version=" + encodeURIComponent(state.update.Version));
};

function paint() {
  paintUpdate(state.update);
  const s = state.prefs,
    pet = pets[s.Pet];
  $("breed").textContent = pet[0];
  $("figure").setAttribute("aria-label", s.Pet === "storm"
    ? tr("Left click for axe, right click for hammer, middle click for both.")
    : tr("Click to preview a paw tap. Click again to sit."));
  $("color").textContent = s.Pet === "storm" ? tr("Armor") : tr("Coat");
  thumbnail(
    $("avatar").querySelector("img"),
    imageURL(s.Pet, s.Coat, "idle", true),
  );
  colors.forEach((b, i) => {
    b.lastChild.textContent = pet[i + 1];
    b.setAttribute("aria-pressed", s.Coat === i);
    if (view === "library")
      thumbnail(b.firstChild, imageURL(s.Pet, i, "idle", true));
  });
  const asleep = state.paused || state.excluded;
  $("pause").setAttribute("aria-checked", !asleep);
  $("pause").disabled = state.excluded && !state.paused;
  $("resume").hidden = !state.paused;
  $("remaining").hidden = !asleep;
  $("remaining").textContent = state.focusMinutes
    ? tr("Time left") + " · " + state.focusMinutes + " " + tr("min")
    : state.excluded ? tr("Hidden by an app rule") : tr("Hidden");
  $("example").textContent = state.os === "windows"
    ? tr("Separate executable names with commas, e.g. Teams.exe, obs64.exe. Matched locally.")
    : state.os === "darwin"
      ? tr("Separate app names with commas, e.g. Safari, Keynote. Matched locally.")
      : tr("Separate X11 class names with commas, e.g. Firefox, Code. Matched locally.");
  $("Performance").disabled = s.QuietMotion;
  $("powerNote").textContent = s.QuietMotion ? tr("Reduced motion is on. Your reaction preferences are saved.") : {
    auto: tr("Smooth on external power. Balanced on battery."),
    balanced: tr("Up to 60 poses per second during steady movement."),
    saver: tr("Up to 30 poses per second during steady movement."),
    smooth: tr("Draw a fresh pose on every movement tick."),
  }[s.Performance];
  $("spot").className = s.Marker;
  $("spot").style.transform = s.LargeMarker ? "scale(1.5)" : "";
  $("markerSize").hidden = state.os === "windows";
  for (const b of all("[data-mark]"))
    b.setAttribute("aria-pressed", b.dataset.mark === s.Marker);
  $("closingHint").textContent =
    state.os === "linux"
      ? tr("Your pet stays on screen when you close this window. Reopen MiuStep to change settings.")
      : tr("Your pet stays when you close this window. Use the MiuStep menu to come back.");
  $("guide").textContent = state.replace
    ? tr("Click at the center of the marker. Use the shortcut below to restore your pointer.")
    : tr("Move your pointer to lead your pet. Try a motion below or open Pets to change its look.");
  if ($("Coat").dataset.pet !== s.Pet) {
    $("Coat").replaceChildren(
      ...pet.slice(1, 4).map((v, i) => new Option(v, i)),
    );
    $("Coat").dataset.pet = s.Pet;
  }
  for (const [k, v] of Object.entries(s)) {
    const el = $(k);
    if (!el) continue;
    if (el.type === "checkbox") el.checked = invert(k) ? !v : v;
    else if (el.value !== String(v)) el.value = v;
    if (el.type === "range") progress(el);
  }
  for (const [i, card] of cards.entries()) {
    const selected = card.dataset.pet === s.Pet;
    card.setAttribute("aria-pressed", selected);
    if (view === "library") {
      const coat = selected ? s.Coat : s.SavedCoats[i];
      thumbnail(card.querySelector("img"), imageURL(card.dataset.pet, coat, "idle", true));
    }
  }
  $("sizeText").value = $("desktopValue").value = s.Size + " px";
  $("desktopSize").value = s.Size;
  progress($("desktopSize"));
  $("smaller").disabled = s.Size <= 64;
  $("larger").disabled = s.Size >= 184;
  $("fit").textContent = scale ? tr("Enlarge") : tr("Actual size");
  $("installHelp").textContent = state.os === "darwin"
    ? tr("Quit MiuStep from the menu bar. Open the new DMG, drag MiuStep to Applications, choose Replace and reopen it there.")
    : state.os === "windows"
      ? tr("Quit MiuStep from the tray, run the new installer for your processor and reopen MiuStep from Start.")
      : tr("Quit MiuStep and install the newer DEB for your processor with your package manager. Reopen MiuStep from the launcher.");
  for (const group of ["Voice", "Tap", "Motion"])
    $(group + "Text").value = s[group + "Volume"] + "%";
  $("volumeText").value = s.Volume + "%";
  $("opacityText").value = s.Opacity + "%";
  $("figure").classList.toggle("actual", scale);
  canvas.style.setProperty("--size", s.Size + "px");

  canvas.style.opacity = scale ? s.Opacity / 100 : 1;
  icon($("scale"), "expand", scale ? tr("Enlarge") : tr("Actual size"));

  $("status").textContent = asleep
    ? $("remaining").textContent
    : state.replace
      ? tr("Replacing the pointer")
      : tr("Alongside your pointer");
  $("status").classList.toggle("off", asleep);
  const mod = state.os === "darwin" ? "⌃  ⌥  " : "Ctrl + Alt + ";
  $("hint").textContent = state.key ? mod + s.Shortcut : tr("Change shortcut");
  for (const o of $("Shortcut").options)
    if (o.textContent !== mod + o.value) o.textContent = mod + o.value;
  const moveFocus = document.activeElement === $("restore") && !state.replace;
  $("restore").hidden = !state.replace;
  if (moveFocus) $("settings").focus({ preventScroll: true });
  $("mode").textContent = state.replace ? tr("Replacement active") : tr("System pointer");
  $("replace").disabled = !state.replace && (!state.key || asleep || state.os === "windows");
  $("replace").textContent = state.replace ? tr("Restore pointer") : tr("Try replacement");
  const why =
    state.os === "windows"
      ? tr("Windows keeps the system pointer visible until crash recovery is verified.")
      : state.error ||
        (!state.key
          ? tr("Shortcut unavailable. Choose another in General.")
          : asleep
            ? tr("Show your pet before trying cursor replacement.")
            : tr("Experimental for this session. The marker also replaces text and resize cursors. Press ") +
              mod +
              s.Shortcut +
              tr(" to restore your pointer."));
  if ($("why").textContent !== why) $("why").textContent = why;
  soundLabels(s.Pet);
  $("MotionSound").disabled = !s.Sound || s.QuietMotion;
  const audioHint = !s.Volume ? tr("App volume is zero. Raise it to hear a sample.") : state.audio
    ? tr("Could not play sound. Check your output device.")
    : tr("Previews use the app volume even when interaction sounds are off.");
  if (!sampling && $("audio").textContent !== audioHint) $("audio").textContent = audioHint;
  for (const id of ["NoTap", "NoRoll", "NoShake"])
    $(id).disabled = s.QuietMotion;
  $("NoImpact").disabled = s.QuietMotion || s.NoTap;
  $("motionNote").textContent = s.QuietMotion
    ? tr("Reduced motion is on. Your reaction preferences are saved.")
    : tr("Preview controls only affect the pet in this window.");
  loadSheet();
}
let hideNotice;
function send(path, body) {
  if (path === "replace") arming = true;
  pending++;
  queue = queue.then(async () => {
    if (ended) return;
    try {
      if (path === "quit") {
        closing = true;
        cancelDetail();
        previewController.abort();
        for (const request of thumbnailRequests.values()) request.abort();
        playback(false);
      }
      const result = await api(path, body);
      if (path.startsWith("updates/install?")) {
        ended = true;
        playback(false);
        document.querySelector("main").textContent = tr("Restarting MiuStep…");
        return;
      }
      if (path === "quit") {
        ended = true;
        playback(false);
        document.querySelector("main").textContent = tr("MiuStep has quit.");
        return;
      }
      if (pending > 1 || dirty) {
        if (state && (path === "replace" || path === "restore")) {
          state.replace = result.replace;
          paint();
        }
        return;
      }
      const wasQuiet = state?.prefs.QuietMotion;
      if (result.prefs.Language !== document.documentElement.lang) {
        location.reload();
        return;
      }
      state = result;
      if (state.prefs.QuietMotion && !wasQuiet) playback(false);
      if (path !== "state") {
        clearTimeout(hideNotice);
        $("message").textContent = path === "save" ? tr("Saved on this device.") : "";
        hideNotice = setTimeout(() => ($("message").textContent = ""), 1300);
      }
      paint();
    } catch (e) {
      if (path === "quit") {
        closing = false;
        atlasKey = "";
      }
      $("message").textContent =
        path.startsWith("updates/") ? tr("Could not complete that update action. Try again.") : tr("Could not update settings. Reopen MiuStep settings.");
    } finally {
      if (path === "replace") arming = false;
      pending--;
    }
  });
}
function save() {
  dirty = false;
  paint();
  send("save", JSON.stringify(state.prefs));
}
for (const el of all("section input,section select")) {
  el.oninput = () => {
    if (!state) return;
    dirty = true;
    if (el.id === "Size") scale = true;
    if (el.id.endsWith("Volume") || el.id === "Sound") stopSample();
    if (el.id === "QuietMotion") playback(!el.checked && !motion.matches);
    const k = el.id,
      s = state.prefs;
    s[k] =
      el.type === "checkbox"
        ? invert(k)
          ? !el.checked
          : el.checked
        : typeof s[k] === "number"
          ? +el.value
          : el.value;
    paint();
  };
  el.onchange = save;
}
$("desktopSize").oninput = () => {
  if (!state) return;
  $("Size").value = $("desktopSize").value;
  $("Size").oninput();
};
$("desktopSize").onchange = save;
for (const [id, delta] of [["smaller", -8], ["larger", 8]]) {
  $(id).onclick = () => {
    if (!state) return;
    $("desktopSize").value = state.prefs.Size + delta;
    $("desktopSize").oninput();
    save();
  };
}
$("fit").onclick = $("scale").onclick;
for (const id of [
  "pause",
  "quit",
  "replace",
  "restore",
  "mute",
  "reset",
]) {
  $(id).onclick = () => {
    if (
      !state ||
      (id === "reset" &&
        !confirm(tr("Reset all settings, including open at login?")))
    )
      return;
    if (["mute", "quit", "reset"].includes(id)) stopSample();
    if (id === "replace" && (arming || state.replace)) send("restore");
    else send(id);
  };
}

for (const b of all("[data-minutes]"))
  b.onclick = () => send("focus?minutes=" + b.dataset.minutes);
$("resume").onclick = () => { if (state?.paused) send("resume"); };

let samplingHealth = false;
async function health() {
  if (samplingHealth || ended || document.hidden || view !== "system" || !$("diagnostics").open) return;
  samplingHealth = true;
  try {
    const h = await api("performance");
    $("rss").textContent = h.ResidentMiB ? h.ResidentMiB.toFixed(1) + " MiB" : "—";
    $("cpu").textContent = h.Ready ? h.CPU.toFixed(1) + "%" : "…";
    $("positions").textContent = h.Ready ? h.Positions.toFixed(1) : "…";
    $("poseRate").textContent = h.Ready ? h.Poses.toFixed(1) : "…";
    $("cost").textContent = h.Ready ? h.P95ms.toFixed(2) + " ms" : "…";
    $("gap95").textContent = h.GapSamples >= 20 ? h.Gap95ms.toFixed(2) + " ms" : "—";
    $("gap99").textContent = h.GapSamples >= 100 ? h.Gap99ms.toFixed(2) + " ms" : "—";
  } catch {
    for (const el of all("#diagnostics dd")) el.textContent = "—";
  } finally {
    samplingHealth = false;
  }
}
$("diagnostics").ontoggle = health;
playback(playing);
send("state");
setInterval(() => {
  health();
  if (!dirty && !pending && !ended && !document.hidden) send("state");
}, 2500);
