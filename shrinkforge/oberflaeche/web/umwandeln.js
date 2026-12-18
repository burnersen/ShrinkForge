// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Reiter "Umwandeln": Videos und Ordner auswählen, prüfen, starten, die
// Optionen für den Lauf mit Profilen, und der Lauf live als Warteschlange mit
// dem Ergebnis je Datei (für jeden Lauf, auch Automatik und DaVinci).
"use strict";

const Umwandeln = {
  gewaehlt: new Set(JSON.parse(localStorage.getItem("sf.auswahl") || "[]")),

  start() {
    this.browser = new Browser($("browser"), "auswahl", {
      gewaehlt: (p) => this.gewaehlt.has(p),
      wechsel: (p, an) => { an ? this.gewaehlt.add(p) : this.gewaehlt.delete(p); this.auswahlZeigen(); },
    });
    this.browser.oeffnen(this.browser.pfad);
    this.auswahlZeigen();
    Ziehen.ziel($("auswahlKarte"), (p) => this.hinzu([p]));
    // Eine zweite offene Seite hat etwas aufgenommen (vorgemerkt, gezogen).
    window.addEventListener("storage", (ev) => {
      if (ev.key !== "sf.auswahl") return;
      this.gewaehlt = new Set(JSON.parse(ev.newValue || "[]"));
      this.auswahlZeigen(); this.browser.oeffnen(this.browser.pfad);
    });
    $("auswahlLeeren").addEventListener("click", () => {
      this.gewaehlt.clear(); this.auswahlZeigen(); this.browser.oeffnen(this.browser.pfad);
    });
    $("pruefen").addEventListener("click", () => this.pruefen());
    $("starten").addEventListener("click", () => Lauf.nachschiebbar() ? this.nachschieben() : this.starten({ pfade: [...this.gewaehlt] }));
    $("laufStop").addEventListener("click", async () => {
      try { await Api.senden("/api/lauf/stop"); } catch (e) { melden(e.message, true); }
    });
    $("laufSchliessen").addEventListener("click", () => { $("lauf").hidden = true; Lauf.ausgeblendet = true; });
    $("herunterfahren").addEventListener("change", () => this.herunterfahren($("herunterfahren").checked));
    $("profilLaden").addEventListener("click", () => this.profil("anwenden", $("profil").value));
    $("profilSpeichern").addEventListener("click", () => {
      const name = prompt(T("Name für das Profil (die jetzigen Einstellungen):"), $("profil").value || "");
      if (name && name.trim()) this.profil("speichern", name.trim());
    });
    $("profilLoeschen").addEventListener("click", () => {
      const name = $("profil").value;
      if (name && confirm(T("Profil „{n}“ löschen?", { n: name }))) this.profil("loeschen", name);
    });
    this.optionenLaden();
    this.profileLaden();
    Lauf.folgen();
  },

  // ---- Optionen für diesen Lauf (seit 1.2.0): dieselben Werte wie die INI.
  optionFelder: ["codec", "hevcEncoder", "container", "tonArt", "maxAufloesung", "bittiefe", "parallelDateien", "originalBehandlung"],

  async optionenLaden() {
    let e;
    try { e = await Api.holen("/api/einstellungen"); } catch (err) { melden(err.message, true); return; }
    this.optionenZeigen(e.felder);
  },

  optionenZeigen(felder) {
    const nach = Object.fromEntries(felder.map((f) => [f.schluessel, f]));
    const teile = [];
    for (const s of this.optionFelder) {
      const f = nach[s];
      if (!f) continue;
      const h = Hauptfelder.find((x) => x.s === s) || {};
      const wahl = s === "parallelDateien" ? [["1", "1"], ["2", "2"], ["3", "3"]] : h.wahl || [];
      const auswahl = el("select", { "data-schluessel": s }, wahl.map(([w, n]) => el("option", { value: w }, T(n))));
      if (!wahl.some(([w]) => w === f.wert)) auswahl.append(el("option", { value: f.wert }, f.wert));
      auswahl.value = f.wert;
      auswahl.addEventListener("change", () => this.optionSetzen(s, auswahl.value));
      teile.push(el("label", {}, T(h.name || (s === "parallelDateien" ? "Dateien gleichzeitig" : s)), auswahl));
    }
    $("optionFelder").replaceChildren(...teile);
  },

  async optionSetzen(schluessel, wert) {
    try {
      const e = await Api.senden("/api/einstellungen", { [schluessel]: wert });
      this.optionenZeigen(e.felder);
      melden(Lauf.laeuft ? T("Gespeichert. Gilt ab dem nächsten Lauf.") : T("Gespeichert."));
    } catch (err) { melden(err.message, true); this.optionenLaden(); }
  },

  // ---- Profile (seit 1.2.0): die ganze INI unter einem Namen.
  async profileLaden(p) {
    try { p = p || await Api.holen("/api/profile"); } catch (e) { return; }
    const alt = $("profil").value;
    $("profil").replaceChildren(...(p.namen.length ? p.namen.map((n) => el("option", { value: n }, n))
      : [el("option", { value: "" }, T("noch keins gespeichert"))]));
    if (p.namen.includes(alt)) $("profil").value = alt;
    $("profilLaden").disabled = $("profilLoeschen").disabled = !p.namen.length;
    Automatik.profileZeigen(p);
  },

  async profil(aktion, name) {
    try {
      const p = await Api.senden("/api/profile", { aktion, name });
      this.profileLaden(p);
      if (aktion === "speichern") $("profil").value = name;
      if (aktion === "anwenden") { this.optionenLaden(); melden(T("Profil „{n}“ geladen.", { n: name })); }
      else melden(T("Gespeichert."));
    } catch (e) { melden(e.message, true); }
  },

  // ---- Herunterfahren, wenn alles fertig ist (seit 1.2.0).
  async herunterfahren(an) {
    try {
      const a = await Api.senden("/api/herunterfahren", { an });
      Stand.abschalten(a);
      if (an) melden(T("Wenn der Lauf fertig ist, fährt der Rechner nach einer Minute herunter. Abbrechen geht bis dahin."));
    } catch (e) { melden(e.message, true); }
  },

  hinzu(pfade) {
    for (const p of pfade) this.gewaehlt.add(p);
    this.auswahlZeigen();
    if (this.browser.liste) this.browser.zeichnen(this.browser.liste);
  },

  // vormerkungen: auf exe oder Symbol gezogen (Stand.laden holt sie ab).
  vormerkungen(pfade) {
    this.hinzu(pfade);
    Reiter.zeigen("umwandeln");
    melden(T("{n} hinzugefügt.", { n: pfade.length }));
  },

  auswahlZeigen() {
    localStorage.setItem("sf.auswahl", JSON.stringify([...this.gewaehlt]));
    const ul = $("auswahl");
    ul.replaceChildren(...[...this.gewaehlt].sort().map((p) => el("li", {},
      el("span", {}, umbrechbar(p)),
      el("button", { class: "klein", onclick: () => { this.gewaehlt.delete(p); this.auswahlZeigen(); this.browser.oeffnen(this.browser.pfad); } }, T("Entfernen")))));
    $("auswahlLeer").hidden = this.gewaehlt.size > 0;
    this.knopf();
  },

  // knopf: "Umwandeln starten", während eines Laufs "Zur Warteschlange
  // hinzufügen" (seit 1.2.0).
  knopf() {
    const leer = this.gewaehlt.size === 0;
    const nach = Lauf.nachschiebbar();
    $("pruefen").disabled = leer;
    $("starten").textContent = nach ? T("Zur Warteschlange hinzufügen") : T("Umwandeln starten");
    $("starten").disabled = leer || (Lauf.laeuft && !nach);
  },

  async nachschieben() {
    try {
      await Api.senden("/api/lauf/dazu", { pfade: [...this.gewaehlt] });
      window.scrollTo(0, 0);
    } catch (e) { melden(e.message, true); }
  },

  async pruefen() {
    const ziel = $("bericht");
    ziel.replaceChildren(el("p", { class: "leise" }, T("Prüfe ...")));
    $("pruefen").disabled = true;
    try {
      const b = await Api.senden("/api/pruefen", { pfade: [...this.gewaehlt] });
      this.berichtZeigen(b.videos);
    } catch (e) {
      ziel.replaceChildren(el("p", { class: "fehler" }, e.message));
    } finally {
      $("pruefen").disabled = this.gewaehlt.size === 0;
    }
  },

  berichtZeigen(videos) {
    const ziel = $("bericht");
    if (!videos.length) { ziel.replaceChildren(el("p", { class: "leise" }, T("Keine Videos gefunden."))); return; }
    videos.sort((a, b) => (b.umwandeln - a.umwandeln) || (b.umpacken - a.umpacken) || (b.sparMB - a.sparMB));
    let n = 0, u = 0, bl = 0;
    const zeilen = videos.map((v) => {
      let was;
      if (v.umwandeln) { n++; was = el("span", { class: "marke-gut" }, T("wird umgewandelt")); }
      else if (v.umpacken) { u++; was = el("span", { class: "marke-umpacken" }, T("wird nur umgepackt") + (v.grund ? ": " + T(v.grund) : "")); }
      else { bl++; was = el("span", { class: "marke-bleibt" }, T("bleibt") + (v.grund ? ": " + T(v.grund) : "")); }
      return el("tr", {},
        el("td", { title: v.pfad }, v.name),
        el("td", { class: "zahl" }, groesse(v.bytes)),
        el("td", {}, [v.codec, v.hoehe ? v.hoehe + "p" : ""].filter(Boolean).join(" ")),
        el("td", {}, was),
        el("td", { class: "zahl" }, v.sparMB > 0 ? "~" + groesse(v.sparMB * 1e6) : ""));
    });
    ziel.replaceChildren(
      el("p", {}, T("{n} werden umgewandelt, {u} umgepackt, {b} bleiben, wie sie sind.", { n, u, b: bl })),
      el("table", {},
        el("thead", {}, el("tr", {}, el("th", {}, T("Video")), el("th", { class: "zahl" }, T("Größe")),
          el("th", {}, T("Bild")), el("th", {}, T("Was geschieht")), el("th", { class: "zahl" }, T("spart ca.")))),
        el("tbody", {}, zeilen)));
  },

  async starten(wunsch) {
    // Die Fertig-Meldung des Browsers braucht einmal ein Ja, und fragen darf
    // die Seite nur nach einem Klick (seit 1.2.0).
    if ("Notification" in window && Notification.permission === "default") Notification.requestPermission().catch(() => {});
    try {
      await Api.senden("/api/lauf/start", wunsch);
      Lauf.ausgeblendet = false;
      Reiter.zeigen("umwandeln");
      window.scrollTo(0, 0);
    } catch (e) { melden(e.message, true); }
  },
};

// Der Lauf: liest die Ereignisse mit langem Abfragen und zeichnet die
// Warteschlange. Jede Datei ist eine Zeile; die laufenden zeigen ihren
// Stand, die fertigen ihr Ergebnis, wartende lassen sich mit ✕ auslassen.
const Lauf = {
  ab: 0, ausgeblendet: false, zeilen: [], laeuft: false, art: "",
  dateien: new Map(), // pfad -> Zeile
  plaetze: new Map(), // platz -> pfad

  async folgen() {
    for (;;) {
      let s;
      try {
        s = await Api.holen("/api/lauf?ab=" + this.ab);
      } catch (e) {
        await new Promise((r) => setTimeout(r, 3000));
        continue;
      }
      if (s.naechste < this.ab) this.ab = 0; // ShrinkForge wurde neu gestartet
      for (const e of s.ereignisse) this.ereignis(e);
      this.live = true; // was jetzt kommt, ist neu (nicht aus der Geschichte)
      this.ab = s.naechste;
      const vorher = this.laeuft;
      this.laeuft = s.laeuft;
      this.kopf(s);
      this.zeichnen();
      if (vorher && !s.laeuft) { System.bilanz(); Stand.laden(); this.fertigZeichen(); }
    }
  },

  kopf(s) {
    if (!s || !s.seit) return;
    this.letzter = s;
    // Der Lauf steht über Umwandeln und DaVinci, nicht über den anderen Reitern.
    $("lauf").hidden = (this.ausgeblendet && !s.laeuft) || !["umwandeln", "davinci"].includes(Reiter.aktiv);
    $("laufStop").hidden = !s.laeuft;
    $("laufSchliessen").hidden = s.laeuft;
    Umwandeln.knopf();
    $("autoJetzt").disabled = s.laeuft || Automatik.ordner.length === 0;
    Davinci.knoepfe();
  },

  zeile(pfad, bytes) {
    let z = this.dateien.get(pfad);
    if (!z) {
      z = { pfad, name: pfad.split(/[\\/]/).pop(), bytes: bytes || 0, status: "wartet", messungen: [] };
      this.dateien.set(pfad, z);
    }
    return z;
  },

  amPlatz(d) { return this.dateien.get(this.plaetze.get(d.platz || 0)); },

  ereignis(e) {
    const d = e.daten || {};
    switch (e.art) {
      case "beginn":
        this.zeilen = []; this.dateien = new Map(); this.plaetze = new Map(); this.art = d.art || ""; this.fertigTitel = ""; this.angehalten = false;
        $("laufZeilen").textContent = "";
        $("laufTitel").textContent = T("Läuft") + ": " + this.artName(this.art);
        break;
      case "liste":
        for (const f of d.dateien || []) this.zeile(f.pfad, f.bytes);
        break;
      case "datei": {
        const z = this.zeile(d.pfad || d.name);
        Object.assign(z, { status: "laeuft", anteil: 0, schritt: "", stand: null, messungen: [] });
        this.plaetze.set(d.platz || 0, z.pfad);
        break;
      }
      case "schritt": {
        const z = this.amPlatz(d);
        if (z) { z.schritt = `${d.nummer}/${d.gesamt} ${T(d.name)}`; z.anteil = 0; z.stand = null; }
        break;
      }
      case "stand": {
        const z = this.amPlatz(d);
        if (z) { z.anteil = d.anteil || 0; z.stand = d; }
        break;
      }
      case "messung": {
        const z = this.amPlatz(d);
        if (z && d.vmaf >= 0) z.messungen.push(`CRF ${zahl(d.crf, 1)} → VMAF ${zahl(d.vmaf, 2)}`);
        break;
      }
      case "abgeschlossen": {
        const z = this.zeile(d.pfad || d.name);
        z.status = d.status; z.ergebnis = d; z.anteil = 1;
        for (const [p, pfad] of this.plaetze) if (pfad === z.pfad) this.plaetze.delete(p);
        break;
      }
      case "ausgelassen": {
        const z = this.dateien.get(d.pfad);
        if (!z) break;
        if (z.status === "laeuft") { // allein abgebrochen (das ✕ an der laufenden Zeile)
          z.status = "einzeln"; z.ergebnis = { status: "einzeln", grund: "abgebrochen, das Original bleibt" };
          for (const [p, pfad] of this.plaetze) if (pfad === z.pfad) this.plaetze.delete(p);
        } else z.status = "ausgelassen";
        break;
      }
      case "anhalten":
        this.angehalten = true;
        $("laufTitel").textContent = T("Wird angehalten ...");
        break;
      case "dazu": // die Antwort auf "Zur Warteschlange hinzufügen"
        if (!this.live) break;
        if (d.neu < 0) melden(T("Der Lauf war schon am Ende. Bitte neu starten."), true);
        else melden(d.neu ? T("{n} zur Warteschlange hinzugefügt.", { n: d.neu }) : T("Nichts Neues zum Hinzufügen gefunden."));
        break;
      case "ende":
        this.endeCode = this.angehalten && d.code === 0 ? 130 : d.code; // angehalten endet der Lauf trotzdem mit 0
        $("laufTitel").textContent = (this.endeCode === 0 ? T("Fertig") : (this.endeCode === 130 || this.endeCode === -1 ? T("Angehalten") : T("Mit Fehler beendet"))) + ": " + this.artName(this.art);
        for (const z of this.dateien.values()) if (z.status === "laeuft") z.status = "abgebrochen";
        break;
      case "text": // die Zeilen des Laufs; "zeile" und "fertig" stehen auch darin
        this.textZeile(e.text);
        break;
    }
  },

  // nachschiebbar: In einen laufenden Umwandel-Lauf lassen sich weitere
  // Videos hinten anhängen, in DaVinci-Läufe nicht.
  nachschiebbar() { return this.laeuft && !this.art.startsWith("davinci"); },

  // fertigZeichen: Tab-Titel und, wenn erlaubt, eine Meldung des Browsers,
  // wie das Blinken der Taskleiste in der alten GUI (seit 1.2.0).
  fertigZeichen() {
    const gut = this.endeCode === 0;
    this.fertigTitel = (gut ? "✓ " + T("Fertig") : T("Angehalten")) + " · ShrinkForge";
    this.zeichnen();
    if (!gut || !("Notification" in window) || Notification.permission !== "granted" || document.hasFocus()) return;
    const alle = [...this.dateien.values()];
    const n = alle.filter((z) => z.status === "erledigt").length;
    try { new Notification("ShrinkForge", { body: T("Fertig: {n} von {g} Videos umgewandelt.", { n, g: alle.length }), icon: "icon.svg" }); } catch { /* manche Browser erlauben es nur über einen Service Worker */ }
  },

  artName(art) {
    return T({ automatik: "Automatik-Lauf", "davinci-zerlegen": "DaVinci: zerlegen", "davinci-zusammen": "DaVinci: zusammenfügen",
      "davinci-split": "Split 1:1", "davinci-join": "Join 1:1" }[art] || "Videos und Ordner");
  },

  ergebnisText(z) {
    const d = z.ergebnis || {};
    if (d.status === "erledigt" && d.vorher > 0 && d.nachher > 0) {
      const teile = [groesse(d.vorher) + " → " + groesse(d.nachher)];
      const weniger = Math.round((1 - d.nachher / d.vorher) * 100);
      teile.push(weniger >= 0 ? T("{p} % kleiner", { p: weniger }) : T("{p} % größer", { p: -weniger }));
      if (d.crf > 0) teile.push("CRF " + zahl(d.crf, 1));
      if (d.vmaf > 0) teile.push("VMAF " + zahl(d.vmaf, 1));
      return teile.join(" · ");
    }
    if (d.status === "umgepackt") return T("nur umgepackt") + (d.grund ? ": " + T(d.grund) : "");
    return T(d.grund || d.kurz || "");
  },

  statusMarke(z) {
    const [klasse, text] = {
      wartet: ["", "wartet"], laeuft: ["laeuft", "läuft"], erledigt: ["gut", "fertig"], umgepackt: ["umpacken", "umgepackt"],
      uebersprungen: ["", "bleibt"], ausgelassen: ["", "ausgelassen"], einzeln: ["", "abgebrochen"], abgebrochen: ["fehler", "abgebrochen"],
    }[z.status] || ["fehler", "Fehler"];
    return el("span", { class: "st " + klasse }, T(text));
  },

  zeichnen() {
    if (this.malen) return;
    this.malen = requestAnimationFrame(() => { this.malen = 0; this.jetztZeichnen(); });
  },

  jetztZeichnen() {
    const alle = [...this.dateien.values()];
    const zaehlen = alle.filter((z) => z.status !== "ausgelassen");
    const fertig = zaehlen.filter((z) => !["wartet", "laeuft"].includes(z.status)).length;
    const anteil = zaehlen.length ? zaehlen.reduce((n, z) => n + (z.status === "laeuft" ? (z.anteil || 0) : (z.status === "wartet" ? 0 : 1)), 0) / zaehlen.length : 0;
    const prozent = Math.floor(anteil * 100);
    $("laufBalken").style.width = (this.laeuft ? prozent : (zaehlen.length && fertig === zaehlen.length ? 100 : prozent)) + "%";
    const bytes = zaehlen.reduce((n, z) => n + (z.bytes || 0), 0);
    $("laufGesamt").textContent = zaehlen.length ? T("{f} von {g} fertig", { f: fertig, g: zaehlen.length }) + (bytes ? " · " + groesse(bytes) : "") : "";
    document.title = this.laeuft ? `${prozent} % · ShrinkForge` : (this.fertigTitel || "ShrinkForge");
    $("reiterProzent").textContent = this.laeuft ? prozent + " %" : "";

    const zeilen = alle.map((z, i) => {
      const ordner = z.pfad.slice(0, Math.max(z.pfad.length - z.name.length - 1, 0));
      const name = el("td", { class: "name", title: z.pfad }, el("div", {}, umbrechbar(z.name)),
        ordner ? el("div", { class: "ordner" }, umbrechbar(ordner)) : "");
      if (z.status === "laeuft") {
        const st = z.stand || {};
        const teile = [el("span", {}, el("b", {}, Math.round((z.anteil || 0) * 100) + " %"))];
        if (z.schritt) teile.push(el("span", {}, z.schritt));
        if (st.tempo) teile.push(el("span", {}, T("Tempo") + " ", el("b", {}, zahl(st.tempo, 2) + "x")));
        if (st.fps) teile.push(el("span", {}, el("b", {}, Math.round(st.fps)), " " + T("Bilder/s")));
        if (st.rest) teile.push(el("span", {}, T("noch") + " ", el("b", {}, dauer(st.rest))));
        if (st.text) teile.push(el("span", {}, st.text));
        // Die erwartete Endgröße, sobald ffmpeg schreibt (wie die alte GUI).
        if (st.kbps > 0 && st.bytes > 0 && z.anteil >= 0.03) teile.push(el("span", {}, T("Ergebnis ca.") + " ", el("b", {}, groesse(st.bytes / z.anteil))));
        const fuellung = el("div");
        fuellung.style.width = Math.round((z.anteil || 0) * 100) + "%"; // per Skript: die CSP verbietet style=""
        name.append(el("div", { class: "balken duenn" }, fuellung),
          el("div", { class: "stand" }, teile));
        if (z.messungen.length) name.append(el("div", { class: "messungen" }, z.messungen.map((m) => el("span", {}, m))));
      }
      let weg = "";
      if (this.laeuft && z.status === "wartet") {
        weg = el("button", { class: "x", title: T("Diese Datei auslassen"), onclick: () => this.auslassen(z.pfad) }, "✕");
      } else if (this.nachschiebbar() && z.status === "laeuft") {
        weg = el("button", { class: "x", title: T("Nur diese Datei abbrechen: das Original bleibt, das bis dahin Umgewandelte wird als Vorschau behalten."),
          onclick: () => { if (confirm(T("Nur diese Datei abbrechen? Das Original bleibt, das bis dahin Umgewandelte wird als Vorschau behalten."))) this.auslassen(z.pfad); } }, "✕");
      }
      return el("tr", { class: z.status }, el("td", { class: "nummer leise" }, String(i + 1)), el("td", { class: "status" }, this.statusMarke(z)), name,
        el("td", { class: "zahl leise" }, groesse(z.bytes)),
        el("td", { class: "ergebnis" }, z.ergebnis ? this.ergebnisText(z) : ""), el("td", {}, weg));
    });
    $("schlange").replaceChildren(...zeilen);
  },

  async auslassen(pfad) {
    try { await Api.senden("/api/lauf/ohne", { pfad }); } catch (e) { melden(e.message, true); }
  },

  textZeile(t) {
    this.zeilen.push(t);
    if (this.zeilen.length > 3000) this.zeilen.splice(0, 1000);
    const pre = $("laufZeilen");
    const unten = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 20;
    pre.textContent = this.zeilen.join("\n");
    if (unten) pre.scrollTop = pre.scrollHeight;
  },
};

// zahl mit deutschem Komma (oder englischem Punkt), fest auf stellen.
function zahl(wert, stellen) {
  return Number(wert).toLocaleString(I18n.sprache === "de" ? "de-DE" : "en-GB", { minimumFractionDigits: 0, maximumFractionDigits: stellen });
}
