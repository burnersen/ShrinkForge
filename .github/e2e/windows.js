// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Ende-zu-Ende-Test auf einem echten Windows (GitHub windows-latest), seit
// 1.3.0: die exe wie per Doppelklick gestartet, FFmpeg über die Seite
// geholt, im Fenster "+ Videos oder Ordner" von C:\ aus mehrere Dateien und
// einen Ordner angehakt, eine Datei wie auf die exe gezogen, geprüft,
// umgewandelt. Screenshots landen in BILDER (Artefakt des Laufs).
//
// node windows.js EXE ARBEIT BILDER
"use strict";
const { chromium } = require("playwright");
const { execFileSync, spawn } = require("child_process");
const fs = require("fs");
const path = require("path");

const [exe, arbeit, bilder] = process.argv.slice(2);
// Windows: das echte Benutzerprofil des Testrechners (über WMI gestartet gilt
// dessen Umgebung); Linux: ein eigenes unter ARBEIT.
const heim = process.platform === "win32" ? require("os").homedir() : path.join(arbeit, "home");
const filme = path.join(arbeit, "filme");
const unterordner = path.join(filme, "Mein Ordner ü");
const fehler = [];
const win = process.platform === "win32";
const endung = win ? ".exe" : "";
const genau = (t) => new RegExp("^" + t.replace(/[.*+?^${}()|[\]\\]/g, "\\$&") + "$");
const schritt = (t) => console.log(`[${new Date().toISOString().slice(11, 19)}] ${t}`);
const pruefe = (ok, t) => { if (ok) schritt("ok: " + t); else { schritt("FEHLER: " + t); fehler.push(t); } };
const warte = (ms) => new Promise((r) => setTimeout(r, ms));

function starten(args) {
  if (win) {
    // Wie aus dem Explorer (Doppelklick, Draufziehen): Der Explorer hat keine
    // Konsole. Aus diesem Skript gestartet hinge sich die exe an dessen
    // Konsole (AttachConsole) und liefe als Befehlszeile. Über WMI ist der
    // Elternprozess WmiPrvSE, ohne Konsole, wie beim Explorer.
    // -EncodedCommand (UTF-16LE): Umlaute im Pfad kommen sicher an, egal
    // welche Codepage die Konsole hat.
    const zeile = [exe, ...args].map((a) => '"' + a + '"').join(" ");
    const ps = `$r = Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments @{CommandLine='${zeile.replace(/'/g, "''")}'}; ` +
      `Write-Output ("WMI: Rueckgabe " + $r.ReturnValue + ", Prozess " + $r.ProcessId); exit $r.ReturnValue`;
    const aus = execFileSync("powershell", ["-NoProfile", "-EncodedCommand", Buffer.from(ps, "utf16le").toString("base64")], { encoding: "utf8" });
    schritt(aus.trim() + " fuer " + zeile);
    return;
  }
  // Unter Linux (nur zum Ausprobieren des Skripts) braucht es -oberflaeche.
  spawn(exe, ["-oberflaeche", ...args], { detached: true, stdio: "ignore", env: { ...process.env, HOME: heim } }).unref();
}

async function adresse() {
  const datei = path.join(heim, "shrinkforge", "oberflaeche.json");
  for (let i = 0; i < 60; i++) {
    try {
      const a = JSON.parse(fs.readFileSync(datei, "utf8"));
      const url = `http://127.0.0.1:${a.port}/?t=${a.schluessel}`;
      await fetch(url);
      return url;
    } catch { await warte(1000); }
  }
  throw new Error("die Oberflaeche kam nicht hoch: " + datei);
}

function film(ffmpeg, ziel, sekunden, ton) {
  const args = ["-hide_banner", "-loglevel", "error", "-y",
    "-f", "lavfi", "-i", `testsrc2=size=1280x720:rate=25:duration=${sekunden}`,
    "-f", "lavfi", "-i", `sine=frequency=440:duration=${sekunden}`,
    "-c:v", "libx264", "-preset", "ultrafast", "-crf", "8", "-pix_fmt", "yuv420p"];
  if (ton === "ac3-51") args.push("-ac", "6", "-c:a", "ac3", "-b:a", "448k");
  else args.push("-c:a", "aac");
  args.push(ziel);
  execFileSync(ffmpeg, args);
  const alt = new Date("2020-05-17T12:00:00Z");
  fs.utimesSync(ziel, alt, alt);
}

function alleDateien(ordner) {
  const raus = [];
  for (const e of fs.readdirSync(ordner, { withFileTypes: true })) {
    const p = path.join(ordner, e.name);
    if (e.isDirectory()) raus.push(...alleDateien(p)); else raus.push(p);
  }
  return raus;
}

(async () => {
  fs.mkdirSync(unterordner, { recursive: true });
  fs.mkdirSync(heim, { recursive: true });
  fs.mkdirSync(bilder, { recursive: true });

  // Windows: das Edge des Testrechners mit seinem eigenen Profil, so wie die
  // exe es öffnet (msedge --app, seit 1.4.0). Jedes Fenster, das die exe
  // öffnet, landet dann in diesem Edge (eine Instanz je Profil) und ist hier
  // eine Seite. Sonst öffnete die exe ein fremdes Edge, das die gezogene
  // Datei abholt, ohne dass dieser Test sie je sieht.
  const ansicht = { viewport: { width: 1600, height: 1000 }, locale: "de-DE", deviceScaleFactor: 1 };
  const ctx = win
    ? await chromium.launchPersistentContext(path.join(process.env.LOCALAPPDATA, "Microsoft", "Edge", "User Data"), { channel: "msedge", headless: false, ...ansicht })
    : await chromium.launchPersistentContext(path.join(arbeit, "browser"), ansicht);
  const eigene = () => ctx.pages().find((s) => s.url().startsWith("http://127.0.0.1:"));

  schritt("Start wie per Doppelklick: " + exe);
  starten([]);
  const url = await adresse();
  schritt("Oberflaeche: " + url.replace(/t=.*/, "t=..."));
  for (let i = 0; i < 30 && !eigene(); i++) await warte(1000);
  if (win) pruefe(!!eigene(), "die exe oeffnet ihr eigenes Fenster");
  const p = eigene() || await ctx.newPage();
  await p.setViewportSize(ansicht.viewport);
  p.on("pageerror", (e) => fehler.push("Seite: " + e.message));
  p.on("console", (m) => { if (m.type() === "error") fehler.push("Konsole: " + m.text()); });
  p.on("dialog", (d) => d.accept());
  const bild = (name) => p.screenshot({ path: path.join(bilder, name + ".png") });
  if (!p.url().startsWith("http://127.0.0.1:")) await p.goto(url);
  await p.waitForLoadState();
  await p.waitForTimeout(1000);
  await bild("01-start");

  // FFmpeg über die Seite holen (wie der Knopf), dann die Testfilme damit bauen.
  schritt("FFmpeg holen");
  if ((await p.evaluate(() => Api.holen("/api/stand"))).werkzeuge.ladbar) await p.evaluate(() => Api.senden("/api/werkzeuge/laden"));
  let stand;
  for (let i = 0; i < 600; i++) {
    stand = await p.evaluate(() => Api.holen("/api/stand"));
    if (stand.werkzeuge.bereit && !stand.laden.laedt) break;
    if (stand.laden.fehler) break;
    await warte(1000);
  }
  pruefe(stand.werkzeuge.bereit, "FFmpeg bereit (" + (stand.laden.fehler || stand.werkzeuge.hinweis || stand.werkzeuge.fassung) + ")");
  if (!stand.werkzeuge.bereit) throw new Error("ohne FFmpeg geht es nicht weiter");
  const ffmpeg = path.join(stand.werkzeuge.ordner, "ffmpeg" + endung);

  schritt("Testfilme bauen");
  film(ffmpeg, path.join(filme, "Erster Film.2023.mkv"), 40, "ac3-51");
  film(ffmpeg, path.join(filme, "Zweiter Film.2022.mkv"), 40, "aac");
  film(ffmpeg, path.join(filme, "Nicht angehakt.2020.mkv"), 4, "aac");
  film(ffmpeg, path.join(unterordner, "Dritter Film (Test).2021.mkv"), 40, "aac");
  const gezogen = path.join(arbeit, "Nachzügler.2019.mkv");
  film(ffmpeg, gezogen, 40, "aac"); // ab 30 Sekunden wird gemessen
  await p.reload();
  await p.waitForTimeout(1000);

  // Im Fenster von den Startpunkten aus zu den Filmen klicken.
  schritt("Fenster + Videos oder Ordner");
  await p.click("#plus");
  await p.evaluate(() => Umwandeln.browser.oeffnen(""));
  await p.waitForTimeout(500);
  await bild("02-startpunkte");
  const laufwerk = path.parse(arbeit).root; // "C:\"
  const ordner = (name) => p.locator("#waehlen tr.ordner .name").filter({ hasText: genau(name) });
  pruefe(await ordner(laufwerk).count() > 0, "Laufwerk " + laufwerk + " unter den Startpunkten");
  await ordner(laufwerk).first().click();
  await p.waitForTimeout(500);
  for (const teil of path.relative(laufwerk, filme).split(path.sep)) {
    await ordner(teil).first().click();
    await p.waitForTimeout(500);
  }
  const ankreuzen = (name) => p.locator("#waehlen tr", { hasText: name }).locator("input[type=checkbox]").first().check();
  await ankreuzen("Erster Film.2023.mkv");
  await ankreuzen("Zweiter Film.2022.mkv");
  await ankreuzen("Mein Ordner ü");
  const zahl = await p.locator("#waehlenZahl").textContent();
  pruefe(zahl.includes("3"), "drei angehakt: " + zahl);
  await bild("03-fenster-mehrere");
  await p.click("#waehlenOk");
  await p.waitForTimeout(500);
  pruefe(!(await p.evaluate(() => $("waehlen").open)), "Fenster wieder zu");

  // Wie auf die exe gezogen: ein zweiter Start mit der Datei als Argument.
  schritt("Datei auf die exe ziehen");
  const seitenVorher = ctx.pages().length;
  starten([gezogen]);
  const vormerkDatei = path.join(heim, "shrinkforge", "oberflaeche-auswahl.txt");
  for (let i = 0; i < 40; i++) {
    if (await p.evaluate(() => Umwandeln.gewaehlt.size) >= 4) break;
    if (i % 5 === 0) {
      let inhalt = "(keine Datei)";
      try { inhalt = JSON.stringify(fs.readFileSync(vormerkDatei, "utf8")); } catch { /* noch nicht da oder schon abgeholt */ }
      schritt(`warte auf die gezogene Datei: ${await p.evaluate(() => Umwandeln.gewaehlt.size)} in der Auswahl, Vormerkung ${inhalt}`);
    }
    await warte(1000);
  }
  pruefe(await p.evaluate(() => Umwandeln.gewaehlt.size) === 4, "die gezogene Datei steht in der Warteschlange");
  schritt(`Fenster: vorher ${seitenVorher}, jetzt ${ctx.pages().length}`);
  for (const s of ctx.pages()) if (s !== p) await s.close().catch(() => {});

  schritt("Pruefen");
  await p.click("#pruefen");
  for (let i = 0; i < 60; i++) { await warte(1000); if ((await p.locator("#schlangeFuss").textContent()).includes("umgewandelt")) break; }
  const fuss = await p.locator("#schlangeFuss").textContent();
  pruefe(/4 werden umgewandelt/.test(fuss), "Pruefen: " + fuss);
  pruefe(await p.locator("#schlange tr").count() === 4, "vier Zeilen (der Ordner aufgeloest, das nicht Angehakte fehlt)");
  await bild("04-geprueft");

  schritt("Umwandeln");
  await p.click("#starten");
  for (let i = 0; i < 60; i++) { await warte(1000); if (await p.locator("#schlange tr.laeuft").count()) break; }
  await warte(5000);
  await bild("05-lauf");
  for (let i = 0; i < 1800; i++) {
    if (!(await p.evaluate(() => Lauf.laeuft))) break;
    await warte(1000);
  }
  await warte(1500);
  await bild("06-fertig");
  const marken = await p.$$eval("#schlange tr .st", (l) => l.map((x) => x.textContent));
  pruefe(marken.length === 4 && marken.every((m) => m === "fertig"), "alle fertig: " + marken.join(", "));
  pruefe((await p.title()).startsWith("✓"), "Titel: " + (await p.title()));
  const zeilen = await p.evaluate(() => Lauf.zeilen.join("\n"));
  fs.writeFileSync(path.join(bilder, "protokoll.txt"), zeilen);

  // Ergebnisse: Originale in "originals", Ergebnis mit dem Datum des Originals.
  const dateien = alleDateien(arbeit).filter((d) => !d.startsWith(path.join(arbeit, "home")));
  fs.writeFileSync(path.join(bilder, "dateien.txt"), dateien.join("\n"));
  for (const titel of ["Erster Film", "Zweiter Film", "Dritter Film (Test)", "Nachzügler"]) {
    // Das Ergebnis trägt den bereinigten Namen ("Dritter.Film.Test.2021...").
    const kern = (t) => t.normalize("NFC").toLowerCase().replace(/[^\p{L}\p{N}]+/gu, "");
    const erg = dateien.find((d) => kern(path.basename(d)).startsWith(kern(titel)) && d.endsWith(".mp4") && !d.includes("originals"));
    pruefe(!!erg, "Ergebnis da: " + titel + " -> " + (erg || "fehlt"));
    if (erg) {
      const t = fs.statSync(erg).mtime.getUTCFullYear();
      pruefe(t === 2020, "Datum des Originals am Ergebnis (" + titel + "): " + t);
      const probe = execFileSync(path.join(stand.werkzeuge.ordner, "ffprobe" + endung),
        ["-v", "error", "-show_entries", "stream=codec_name", "-of", "csv=p=0", erg]).toString().trim().split(/\s+/);
      pruefe(probe.includes("hevc") && probe.includes("aac"), "Inhalt " + titel + ": " + probe.join(" "));
    }
    pruefe(dateien.some((d) => d.includes("originals") && path.basename(d).startsWith(titel)), "Original weggelegt: " + titel);
  }
  pruefe(fs.existsSync(path.join(filme, "Nicht angehakt.2020.mkv")), "nicht Angehaktes bleibt unberuehrt");

  await p.evaluate(() => Api.senden("/api/beenden")).catch(() => {});
  await ctx.close();
  console.log(fehler.length ? "\nFEHLER:\n- " + fehler.join("\n- ") : "\nAlles gut.");
  process.exit(fehler.length ? 1 : 0);
})().catch((e) => { console.error(e); process.exit(1); });
