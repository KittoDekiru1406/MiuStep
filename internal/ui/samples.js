"use strict";

// A manual audition starts in the user's click gesture. It does not share
// the desktop player's cooldown (the click itself may have just played).
let sampleContext, sampleSource, sampleRequest, sampling = false;
function stopSample() {
  if (!sampling && !sampleSource) return;
  sampleRequest?.abort();
  sampleRequest = undefined;
  if (sampleSource) {
    sampleSource.onended = null;
    sampleSource.stop();
    sampleSource.disconnect();
    sampleSource = undefined;
  }
  sampling = false;
  sampleContext?.suspend().catch(() => {});
  for (const b of all("#sound [aria-pressed]")) b.setAttribute("aria-pressed", false);
}
async function audition(button) {
  if (!state) return;
  stopSample();
  const status = $("audio");
  if (!state.prefs.Volume) {
    status.textContent = tr("App volume is zero. Raise it to hear a sample.");
    $("Volume").focus();
    return;
  }
  const group = ["voice", "rest"].includes(button.id) ? "VoiceVolume" :
    ["tap", "axe", "hammer", "thunder"].includes(button.id) ? "TapVolume" : "MotionVolume";
  if (!state.prefs[group]) {
    status.textContent = tr("This sound group is muted. Raise its level to preview.");
    $("mix").open = true;
    $(group).focus();
    return;
  }
  const pet = pets[state.prefs.Pet];
  let name = button.id;
  if (name === "voice") name = pet[4];
  if (name === "rest") name = pet[5];

  const request = sampleRequest = new AbortController();
  sampling = true;
  button.setAttribute("aria-pressed", true);
  status.textContent = tr("Playing sample…");
  try {
    sampleContext ??= new AudioContext();
    await sampleContext.resume();
    const pcm = await api("sample/" + name, undefined, request.signal);
    const buffer = await sampleContext.decodeAudioData(await pcm.arrayBuffer());
    if (request.signal.aborted) return;
    const source = sampleSource = sampleContext.createBufferSource();
    source.buffer = buffer;
    source.connect(sampleContext.destination);
    source.onended = () => {
      if (source !== sampleSource) return;
      source.disconnect();
      sampleSource = undefined;
      button.setAttribute("aria-pressed", false);
      sampling = false;
      status.textContent = tr("Sample finished. Check your output device if you heard nothing.");
      sampleContext.suspend().catch(() => {});
    };
    source.start();
  } catch {
    if (request.signal.aborted) return;
    stopSample();
    status.textContent = tr("Could not play sound. Check your output device.");
  }
}
for (const id of ["voice", "rest", "tap", "roll", "drag", "drop", "stride", "dash", "rattle", "axe", "hammer", "thunder"]) {
  $(id).setAttribute("aria-pressed", false);
  $(id).onclick = () => audition($(id));
}
window.addEventListener("pagehide", stopSample);
// The heading auditions the selected character without enabling desktop audio.
$("listen").onclick = () => audition($("voice"));

const calls = {
  meow: tr("Meow meow"), mew: tr("Kitten mew"), woof: tr("Yip"),
  bark: tr("Bark"), chirp: tr("Chirp"), roar: tr("Battle cry"),
};
function soundLabels(pet) {
  const voice = calls[pets[pet][4]];
  if ($("voice").textContent !== voice) {
    stopSample();
    icon($("voice"), "play", voice);
  }
  const hero = pet === "storm";
  for (const id of ["axe", "hammer", "thunder"]) $(id).hidden = !hero;
  $("tap").hidden = hero;
  $("callHint").textContent = hero
    ? tr("Left for axe, right for hammer, middle for thunder. Wake your hero for a battle cry.")
    : tr("Double-click or press the middle button to hear your pet. It also calls when it wakes up.");
}
