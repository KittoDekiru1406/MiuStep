const { chromium } = require("playwright-core");
const { spawn } = require("child_process"),
  fs = require("fs"),
  assert = require("assert");
(async () => {
  assert.equal(process.platform, "darwin");
  fs.mkdirSync("dist", { recursive: true });
  const home = fs.mkdtempSync(process.cwd() + "/dist/miu-test-");
  const app = spawn(
    process.argv[2] || "dist/MiuStep.app/Contents/MacOS/MiuStep",
    ["-no-open", "-duration", "125s"],
    { env: { ...process.env, HOME: home } },
  );
  app.stderr.pipe(process.stderr);
  const url = await new Promise((resolve, reject) => {
    app.on("error", reject);
    app.once("exit", () => reject(Error("app closed before returning URL")));
    app.stdout.once("data", (x) => resolve(x.toString().trim()));
  });
  let browser;
  try {
    browser = await chromium.launch({
      channel: "chrome",
      headless: true,
      args: ["--renderer-process-limit=1", "--disable-background-networking"],
    });
    const page = await browser.newPage({
      viewport: { width: 994, height: 698 },
    });
    page.setDefaultTimeout(8500);
    const errors = [];
    page.on("requestfailed", (request) => {
      const failure = request.failure().errorText;
      if (failure !== "net::ERR_ABORTED")
        errors.push(new URL(request.url()).pathname + " " + failure);
    });
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (m) => {
      if (m.type() === "error") console.log(m.text().slice(0, 160));
    });
    const el = (id) => page.locator("#" + id);
    const shot = (name) =>
      page.screenshot({ path: "dist/" + name + ".png", fullPage: true });
    await page.addInitScript(() => {
      window.samples = [];
      const start = AudioBufferSourceNode.prototype.start;
      AudioBufferSourceNode.prototype.start = function (...args) {
        window.samples.push(this.context.state === "running" &&
          this.buffer.getChannelData(0).some(x => Math.abs(x) > .004));
        return start.apply(this, args);
      };
    });
    await page.goto(url);
    await page.waitForFunction(() => typeof atlas != "undefined" && atlas);
    assert.equal(await page.locator("html").getAttribute("lang"), "en");
    assert.equal((await el("states").innerText()).trim(), "All motions");
    await shot("studio");

    const wait = () => page.waitForFunction(() => atlas && pending === 0);
    const open = async (id) => {
      await el(id).click();
      await wait();
    };
    const tab = async (id) => page.locator('[data-view="' + id + '"]').click();
    const pet = async (name) => {
      await page.locator('[data-pet="' + name + '"]').click();
      await wait();
    };
    // Never hide the developer's system pointer. Route both actions and
    // the state refresh in this fixture. Real recovery is tested in Xvfb.
    async function checkRecovery() {
      const initial = await page.evaluate(() => state);
      const trial = { ...initial, key: true, replace: false, paused: false };
      const actions = [];
      let releaseEnable;
      const hold = new Promise((resolve) => { releaseEnable = resolve; });
      const fixture = async (route) => {
        const path = new URL(route.request().url()).pathname;
        if (path !== "/state") actions.push(path);
        if (path === "/replace") {
          trial.replace = true;
          await hold;
        }
        if (path === "/restore") trial.replace = false;
        await route.fulfill({ json: trial });
      };
      const paths = /\/(state|restore|replace)$/;
      await page.route(paths, fixture);
      try {
        await page.emulateMedia({colorScheme:"dark", reducedMotion:"reduce", contrast:"more"});
        await page.reload();
        await wait();
        await page.waitForFunction(() => state?.key && !playing);
        await el("home").focus();
        const press = (key) => page.keyboard.press(key);
        const focused = async (id) => assert(await el(id).evaluate((e) =>
          e === document.activeElement && e.matches(":focus-visible")), id);
        for (let i = 0; i < 3; ++i) await press("Tab");
        await focused("settings");
        await press("Enter");
        await focused("close");
        for (let i = 0; i < 6; ++i) await press("Tab");
        await focused("replace");
        const enabling = page.waitForRequest("**/replace");
        await press("Enter");
        await enabling;
        await press("Escape");
        releaseEnable();
        await wait();
        assert.deepStrictEqual(actions, ["/replace", "/restore"]);
        assert(await el("restore").isHidden());
        assert(await el("drawer").isVisible());
        await press("Escape");
        await focused("settings");
        await press("Enter");
        await open("replace");
        assert(await el("restore").isVisible());
        await shot("recovery-dark");
        await page.setViewportSize({ width: 360, height: 420 });
        assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
        await shot("recovery-narrow");
        const media = await page.context().newCDPSession(page);
        try {
          await media.send("Emulation.setEmulatedMedia", {features:[
            {name:"prefers-reduced-transparency", value:"reduce"},
            {name:"prefers-color-scheme", value:"dark"}
          ]});
          assert(await page.evaluate(() =>
            matchMedia("(prefers-reduced-transparency: reduce)").matches &&
            getComputedStyle($("drawer")).backdropFilter === "none" &&
            getComputedStyle($("drawer")).backgroundColor.startsWith("rgb(")));
        } finally {
          await media.send("Emulation.setEmulatedMedia", {features:[]});
          await media.detach();
        }
        await page.emulateMedia({forcedColors:"active", reducedMotion:"reduce"});
        await el("restore").focus();
        await press("Enter");
        await wait();
        await focused("settings");
        assert(await el("restore").isHidden());
        // Another window restored before the local label refreshed.
        await open("replace");
        trial.replace = false;
        await open("replace");
        assert.deepStrictEqual(actions.slice(-2), ["/replace", "/restore"]);
        assert(!trial.replace);
        await open("replace");
        await open("states");
        await press("Escape");
        await wait();
        assert(await el("restore").isHidden());
        assert(await el("player").isVisible());
        assert.equal(await el("frame").getAttribute("aria-live"), "off");
        await press("Escape");
        assert(await el("player").isHidden());
        await page.emulateMedia({forcedColors:"none", colorScheme:"light",
          reducedMotion:"no-preference", contrast:"no-preference"});
        await page.setViewportSize({ width: 994, height: 698 });
      } finally {
        releaseEnable();
        await page.unroute(paths, fixture);
      }
      await page.reload();
      await wait();
      console.log("Recovery controls and keyboard navigation OK (simulated replacement)");
    }
    await checkRecovery();
    assert.equal(await page.evaluate(() => canvas.width),960);
    await open("larger");
    assert.equal(await el("Size").inputValue(), "104");
    assert.equal(await page.locator("canvas").evaluate(e=>e.offsetWidth),104);
    await open("smaller");
    await open("fit");
    const frontPixels = await page.evaluate(() => canvas.toDataURL());
    const rect = await el("figure").boundingBox();
    await page.mouse.move(rect.x+90, rect.y+120);
    await page.mouse.down();
    await page.mouse.move(rect.x+270, rect.y+120, {steps:9});
    await page.mouse.up();
    await page.waitForFunction(front=>canvas.width===960 && orbitAngle===180 &&
      !playing && canvas.toDataURL()!==front, frontPixels);
    assert.equal(await el("action").inputValue(), "idle");
    await shot("rear");
    await el("figure").press("ArrowRight");
    assert.equal(await page.evaluate(()=>orbitAngle),195);
    await open("front");
    await page.waitForFunction(front=>canvas.toDataURL()===front,frontPixels);
    await open("zoom");
    await page.waitForFunction(()=>canvas.width===960 && zoomed);
    await shot("zoom");
    await page.keyboard.press("Escape");
    assert(await page.evaluate(()=>!zoomed));
    await open("browse");
    await pet("storm");
    assert(await page.evaluate(()=>canvas.width===960 && !playing && atlasKey.includes("pet=storm")));
    await shot("hero");
    await open("settings");
    await tab("sound");
    assert.equal(await el("voice").innerText(), "Battle cry");
    assert(await el("tap").isHidden());
    for (const name of ["voice", "axe", "hammer", "thunder"]) {
      const before = await page.evaluate(() => window.samples.length);
      await el(name).click();
      await page.waitForFunction(n => window.samples.length > n, before);
    }
    await shot("weapon-sounds");
    await open("browse");
    assert.equal(await page.locator("#poses button:visible").count(), 6);
    assert.equal(await page.locator('[data-action="tap"]').innerText(), "Left axe");
    assert.equal(await page.locator('[data-action="right"]').innerText(), "Right hammer");
    for (const [button,action] of [["right","right"],["middle","middle"],["left","tap"]]) {
      await el("figure").click({button});
      await page.waitForFunction(id => $("action").value === id && atlasKey.includes("action="+id+"&"), action);
    }
    await page.locator('[data-action="tap"]').click();
    await wait();
    assert.equal(await el("action").inputValue(), "idle");
    await page.locator('[data-pet="golden"]').click();
    await page.locator('[data-pet="rabbit"]').click();
    await page.locator('[data-pet="storm"]').click();
    await wait();
    assert(await page.evaluate(()=>canvas.width===960 && atlasKey.includes("pet=storm") && singleFrame));
    await shot("library");
    await page.locator("#species button").nth(1).click();
    assert.equal(await page.locator("#pets button:visible").count(), 2);
    await pet("shorthair");
    await page.locator("#species button").first().click();
    await shot("shorthair");
    await page.keyboard.press("Escape");
    assert(await el("drawer").isHidden());
    await shot("black");
    await open("avatar");
    await page.locator("#species button").nth(2).click();
    assert.equal(await page.locator("#pets button:visible").count(), 2);
    await pet("golden");
    await page.waitForTimeout(1810);
    await shot("golden-library");
    await open("close");
    await page.waitForFunction(() => frame < 30);
    await shot("golden");
    await open("browse");
    await page.locator("#species button").first().click();
    await pet("shiba");
    await page.locator("#colors button").nth(1).click();
    await wait();
    await page.emulateMedia({ colorScheme: "dark" });
    await page.waitForFunction(() => document.querySelector('[data-pet="shiba"] img').dataset.src.includes("coat=1"));
    await page.waitForFunction(() => frame < 15);
    await shot("studio-dark");
    await pet("rabbit");
    await page.setViewportSize({ width: 375, height: 690 });
    await shot("studio-narrow");
    assert(
      await page.evaluate(() => document.documentElement.scrollWidth <= 375),
    );
    await page.setViewportSize({ width: 994, height: 698 });
    await page.emulateMedia({ colorScheme: "light" });
    await pet("shiba");
    assert.equal(await el("Coat").inputValue(), "1");
    await pet("bobtail");
    await el("Size").fill("143");
    await el("Opacity").fill("78");
    await wait();
    await open("states");
    await page.waitForFunction(
      () =>
        Array.from(document.querySelectorAll("#poses img")).filter(
          (i) => i.naturalWidth > 0,
        ).length === 18,
    );
    for (const button of await page.locator("#poses button").all()) {
      await button.click();
      await page.waitForFunction(
        () =>
          atlas &&
          atlasKey.includes(
            "action=" + document.getElementById("action").value + "&",
          ),
      );
    }
    await el("action").selectOption("roll");
    await wait();
    assert.equal(await el("timeline").getAttribute("max"), "119");
    await el("timeline").fill("37");
    await open("bones");
    await el("direction").selectOption("3");
    await wait();
    await el("nextFrame").click();
    assert.equal(await el("timeline").inputValue(), "38");
    await el("prevFrame").click();
    assert.equal(await el("timeline").inputValue(), "37");
    await page.waitForFunction(() => document.querySelector("canvas").width === 768);
    assert(await page.evaluate(() => atlasKey.includes("direction=3&bones=1")));
    await shot("bones");
    await open("play");
    await page.waitForFunction(()=>playing && !singleFrame && frame!==37);
    await open("play");
    // Exercise the long-hidden eviction path without a 15 s wait per turn.
    assert(await page.evaluate(async () => {
      const held = frame, nativeTimeout = window.setTimeout;
      try {
        for (let i = 0; i < 20; i++) {
          Object.defineProperty(document, "hidden", { value: true, configurable: true });
          window.setTimeout = (fn, ms, ...args) => nativeTimeout(fn, ms === 15000 ? 0 : ms, ...args);
          document.dispatchEvent(new Event("visibilitychange"));
          window.setTimeout = nativeTimeout;
          await new Promise((r) => setTimeout(r, 10));
          if (i === 0 && (atlas || atlasKey)) return false;
          delete document.hidden;
          document.dispatchEvent(new Event("visibilitychange"));
          for (let n = 0; !atlas && n < 300; n++)
            await new Promise((r) => setTimeout(r, 10));
          if (!atlas) return false;
          if (frame !== held || playing || !atlasKey.includes("bones=1")) return false;
        }
        return true;
      } finally {
        window.setTimeout = nativeTimeout;
        delete document.hidden;
      }
    }));
    await page.setViewportSize({width:375, height:812});
    await shot("bones-mobile");
    await page.setViewportSize({width:994, height:698});
    await el("direction").selectOption("0");
    await wait();
    await open("bones");
    await open("pace");
    assert.equal(await el("action").inputValue(), "pace");
    assert.equal(await el("timeline").getAttribute("max"), "239");
    assert(await el("direction").isEnabled());
    await el("timeline").fill("56");
    await shot("pace");
    for (const direction of [1,2,3,4,5,6,7,8,0]) {
      await page.locator('#compass button[value="'+direction+'"]').click();
      assert.equal(await el("direction").inputValue(), String(direction));
      assert(await page.evaluate(n=>atlasKey.includes("direction="+n),direction));
    }
    await wait();
    await page.keyboard.press("ArrowRight");
    assert.equal(await el("timeline").inputValue(), "57");
    await page.keyboard.press("ArrowLeft");
    assert.equal(await el("timeline").inputValue(), "56");
    await el("action").selectOption("tap");
    await wait();
    assert.equal(await el("timeline").getAttribute("max"), "59");
    await el("speed").selectOption(".25");
    await el("timeline").fill("8");
    await page.waitForTimeout(240);
    assert.equal(await el("timeline").inputValue(), "8");
    await shot("motion");
    await el("figure").dblclick();
    await wait();
    assert.equal(await el("action").inputValue(), "double");
    await el("scale").click();
    assert.equal(
      await page.locator("canvas").evaluate((e) => e.offsetWidth),
      143,
    );
    await open("settings");
    await page.waitForTimeout(320);
    await shot("pointer");
    await el("Position").selectOption("right");
    await page.locator('[data-mark="ring"]').click();
    await wait();
    await page.locator('[data-mark="paw"]').click();
    await wait();
    assert.equal(await page.evaluate(() => state.prefs.Marker), "paw");
    await el("LargeMarker").click();
    await wait();
    assert(await page.evaluate(() => state.prefs.LargeMarker && $("spot").style.transform === "scale(1.5)"));
    await tab("behavior");
    for (const mode of ["smooth", "saver", "auto", "balanced"]) {
      await el("Performance").selectOption(mode);
      await wait();
      assert.equal(await page.evaluate(() => state.prefs.Performance), mode);
    }
    assert(await el("NoImpact").isChecked());
    await el("NoTap").click();
    await wait();
    assert(await el("NoImpact").isDisabled());
    await el("NoTap").click();
    await wait();
    await el("NoImpact").click();
    await wait();
    await open("figure");
    assert(await page.evaluate(() => atlasKey.includes("impact=0")));
    await shot("behavior");
    await el("NoRoll").click();
    await el("QuietMotion").click();
    await wait();
    assert(await el("NoRoll").isDisabled());
    assert(await el("Performance").isDisabled());
    assert(await el("NoImpact").isDisabled());
    await el("QuietMotion").click();
    await tab("sound");
    assert(await el("MotionSound").isDisabled());
    assert.equal(await el("voice").innerText(), "Meow meow");
    assert(await el("thunder").isHidden());
    for (const name of ["listen","voice","rest","tap","roll","drag","drop","stride","dash","rattle"]) {
      const before = await page.evaluate(() => window.samples.length);
      await el(name).click();
      await page.waitForFunction(n => window.samples.length > n, before);
    }
    assert(await page.evaluate(() => window.samples.every(Boolean)));
    await page.waitForFunction(()=>!sampling);
    await page.locator("#mix summary").click();
    await el("TapVolume").fill("0");
    await wait();
    await el("tap").click();
    assert.match(await el("audio").innerText(), /muted/);
    await el("TapVolume").fill("65");
    await wait();
    await el("Volume").fill("0");
    await wait();
    await el("tap").click();
    assert.match(await el("audio").innerText(), /zero/);
    await el("Sound").click();
    await el("MotionSound").click();
    await wait();
    assert(await page.evaluate(() => state.prefs.MotionSound));
    await shot("sounds");
    await el("Sound").click();
    await el("Volume").fill("15");
    await tab("system");
    await page.locator('[data-minutes="15"]').click();
    await wait();
    assert(await page.evaluate(() => state.paused && state.focusMinutes === 15 && !state.replace));
    await el("resume").click();
    await wait();
    assert(await page.evaluate(() => !state.paused && !state.replace));
    await el("Exclusions").fill("Demo, Keynote");
    await el("Exclusions").blur();
    await wait();
    await el("HideFullscreen").click();
    await wait();
    await page.locator("#diagnostics summary").click();
    await page.waitForFunction(() => $("cpu").textContent.endsWith("%") && $("rss").textContent.endsWith("MiB"));
    assert.equal(await page.locator("#poses button").count(), 18);
    assert.match(await el("poseRate").innerText(), /[0-9]/);
    for (const id of ["gap95", "gap99"]) {
      assert.match(await el(id).innerText(), /^(—|[0-9]+\.[0-9]{2} ms)$/);
    }
    await shot("focus");
    await page.locator("#diagnostics summary").click();
    await el("Shortcut").selectOption("J");
    await wait();
    const prefs = JSON.parse(
      fs.readFileSync(
        home + "/Library/Application Support/MiuStep/settings.json",
      ),
    );

    assert(
      prefs.Position === "right" &&
        prefs.Opacity === 78 &&
        prefs.Size === 143 &&
        prefs.NoRoll &&
        prefs.NoImpact && !prefs.NoTap &&
        prefs.Performance === "balanced" && prefs.Exclusions === "Demo, Keynote" &&
        prefs.TapVolume === 65 && prefs.HideFullscreen &&
        prefs.Shortcut === "J" &&
        prefs.Volume === 15 && prefs.MotionSound && !prefs.Sound,
    );
    await page.reload();
    await page.waitForFunction(() => state?.prefs.Shortcut === "J");
    assert(await page.evaluate(() => state.prefs.NoImpact));
    await open("settings");
    await tab("system");
    assert.equal(await el("Language").inputValue(), "en");
    await page.locator("#upgrade summary").click();
    assert((await el("installHelp").innerText()).includes("Applications"));
    await shot("general");
    assert.equal(await el("AutoUpdates").isChecked(), false);
    await el("upgrade").locator("summary").click();
    const updateFixture = await page.evaluate(() => state);
    const update = updateFixture.update;
    const fixture = async (route) => {
      const path = new URL(route.request().url()).pathname;
      if (path === "/updates/check") Object.assign(update, {
        Phase: "available", Version: "1.0.0", File: "MiuStep-mac-universal.dmg",
        Notes: "<b>Signed</b> release notes.\nPointer improvements.",
      });
      if (path === "/updates/download") Object.assign(update, {Phase:"downloading", Percent:44});
      if (path === "/updates/cancel") update.Phase = "available";
      await route.fulfill({json:updateFixture});
    };
    const routes = /\/(state|updates\/[^?]+)$/;
    await page.route(routes, fixture);
    await open("checkNow");
    assert(await el("getUpdate").isVisible());
    await el("notes").locator("summary").click();
    assert((await el("releaseNotes").innerText()).includes("<b>Signed</b>"));
    assert.equal(await el("releaseNotes").locator("b").count(), 0);
    update.Notes = "Smoother turns and a new sleep pose.\nImproved touchpad support.";
    await page.evaluate(() => send("state"));
    await wait();
    await el("updateCard").scrollIntoViewIfNeeded();
    await shot("update-available");
    await open("getUpdate");
    assert.equal(await el("updateProgress").getAttribute("value"), "44");
    await open("cancelUpdate");
    assert(await el("getUpdate").isVisible());
    Object.assign(update, {Phase:"ready", Manual:true});
    await page.evaluate(() => send("state"));
    await wait();
    assert(await el("showUpdate").isVisible());
    assert(await el("installUpdate").isHidden());
    await el("close").click();
    await el("updateNotice").click();
    await shot("update-manual");
    await page.setViewportSize({width:360,height:420});
    await el("showUpdate").scrollIntoViewIfNeeded();
    assert(await page.evaluate(() => $("drawer").scrollWidth <= $("drawer").clientWidth + 1));
    await shot("update-small");
    await page.setViewportSize({width:994,height:698});
    update.Manual = false;
    await page.evaluate(() => send("state"));
    await wait();
    assert(await el("installUpdate").isVisible());
    page.once("dialog", (d) => d.dismiss());
    await el("installUpdate").click();
    assert(await el("installUpdate").isVisible());
    await page.unroute(routes, fixture);
    await page.evaluate(() => send("state"));
    await wait();
    console.log("Update states and installation consent OK");
    await el("Language").selectOption("vi");
    await page.waitForFunction(() => document.documentElement.lang === "vi" && typeof atlas !== "undefined" && atlas);
    await page.getByText("Tất cả động tác").waitFor();
    await shot("vietnamese");
    await open("settings");
    await tab("system");
    assert.equal(await el("Language").inputValue(), "vi");
    await el("Language").selectOption("en");
    await page.waitForFunction(() => document.documentElement.lang === "en" && typeof atlas !== "undefined" && atlas);
    await el("pause").click();
    await page.waitForFunction(() => $("status").textContent === "Hidden" && state.paused);
    await open("settings");
    await tab("system");
    page.on("dialog", (d) => d.accept());
    await el("reset").click();
    await page.waitForFunction(() => state.prefs.Size === 96 && !state.paused);
    assert(!(await page.evaluate(() => state.prefs.NoImpact)));
    assert(await page.evaluate(() => !state.prefs.LargeMarker && !state.prefs.Exclusions &&
      !state.prefs.HideFullscreen && state.prefs.Performance === "auto" && state.prefs.TapVolume === 100));
    await el("close").click();
    await el("quit").click();
    await page.getByText("MiuStep has quit.").waitFor();
    await page.waitForTimeout(300);
    assert.deepEqual(errors, []);
    console.log("UI OK");
  } finally {
    if (browser) await browser.close();
    if (app.exitCode === null) app.kill();
    fs.rmSync(home, { recursive: true, force: true });
  }
})();
