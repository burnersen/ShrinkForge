// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Gerüst der Seite: Schnittstelle, Reiter, Sprache, Meldungen, Werkzeuge,
// der Ordnerbrowser (für Umwandeln und Automatik) und das Protokoll.
"use strict";

const $ = (id) => document.getElementById(id);

function el(tag, attrs, ...kinder) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (k === "class") e.className = v;
    else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else if (v === true) e.setAttribute(k, "");
    else if (v !== false && v != null) e.setAttribute(k, v);
  }
  for (const k of kinder.flat()) if (k != null) e.append(k);
  return e;
}

const Beenden = { fertig: false };

const Api = {
  async rufen(pfad, daten, abbruch) {
    const opt = daten === undefined ? {} : {
      signal: abbruch,
      method: "POST", headers: { "Content-Type": "application/json", "X-ShrinkForge": "1" },
      body: JSON.stringify(daten),
    };
    let antwort;
    try { antwort = await fetch(pfad, opt); } catch (e) { throw new Error(T("Keine Verbindung zu ShrinkForge. Läuft es noch?")); }
    const text = await antwort.text();
    let wert = {};
    try { wert = text ? JSON.parse(text) : {}; } catch (e) { wert = { fehler: text }; }
    if (!antwort.ok) {
      const f = new Error(wert.fehler || antwort.statusText);
      f.status = antwort.status;
      throw f;
    }
    return wert;
  },
  holen(pfad) { return this.rufen(pfad); },
  senden(pfad, daten) { return this.rufen(pfad, daten || {}); },
};

function melden(text, fehler) {
  const m = $("meldung");
  m.textContent = text;
  m.classList.toggle("fehler", !!fehler);
  m.hidden = false;
  clearTimeout(melden.uhr);
  melden.uhr = setTimeout(() => { m.hidden = true; }, fehler ? 9000 : 3500);
}

function groesse(bytes) {
  if (!bytes) return "";
  if (bytes < 0) return "−" + groesse(-bytes); // seit 1.5.0: auch ein Minus in KB, MB, GB
  const e = ["B", "KB", "MB", "GB", "TB"];
  let i = 0, w = bytes;
  while (w >= 1000 && i < e.length - 1) { w /= 1000; i++; }
  return w.toLocaleString(I18n.sprache, { maximumFractionDigits: i >= 3 ? 1 : 0 }) + " " + e[i];
}

function dauer(sek) {
  if (!sek || sek < 0) return "";
  const h = Math.floor(sek / 3600), m = Math.floor(sek / 60) % 60, s = Math.floor(sek % 60);
  return h ? `${h}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}` : `${m}:${String(s).padStart(2, "0")}`;
}

// ---- Reiter ---------------------------------------------------------------

const Reiter = {
  aktiv: "umwandeln",
  zeigen(name) {
    this.aktiv = name;
    for (const b of document.querySelectorAll("#reiter button")) b.classList.toggle("an", b.dataset.reiter === name);
    for (const s of document.querySelectorAll(".seite")) s.hidden = s.id !== "s-" + name;
    Lauf.kopf(Lauf.letzter);
    if (name === "protokoll") Protokoll.laden();
    if (name === "einstellungen") Einstellungen.laden();
    if (name === "automatik") Automatik.laden();
    if (name === "davinci") Davinci.zeigen();
    if (name === "reparieren") Reparieren.zeigen();
    if (name === "ueber") { System.fakten(); Update.laden(); }
    location.hash = name;
  },
};

// ---- Stand: Version, Werkzeuge, Zeitplan, Adresse ---------------------------

const Stand = {
  wert: null,
  async laden() {
    try {
      this.wert = await Api.holen("/api/stand");
    } catch (e) { return; }
    const s = this.wert;
    $("version").textContent = s.version;
    $("adresse").textContent = s.adresse;
    $("adressPfad").textContent = s.adressPfad;
    if (document.activeElement !== $("fensterArt")) $("fensterArt").value = s.fenster || "";
    if (document.activeElement !== $("port")) $("port").value = s.port;
    $("zeitplan").checked = !!s.zeitplan;
    $("zeitplanFehler").hidden = !s.zeitplanFehler;
    $("zeitplanFehler").textContent = s.zeitplanFehler || "";
    this.werkzeuge(s.werkzeuge, s.laden);
    // Seit 1.6.1: ein altes, von ShrinkForge geladenes ffmpeg mit
    // Sicherheitslücke einmal von selbst ablösen, nie während eines Laufs.
    if (s.werkzeuge.veraltet && !s.laeuft && !s.laden.laedt && !this.abgeloest) {
      this.abgeloest = true;
      Api.senden("/api/werkzeuge/laden").then(() => this.laden()).catch(() => { this.abgeloest = false; });
    }
    this.abschalten(s.abschalten || {});
    System.pillen();
    if (s.vorgemerkt && s.vorgemerkt.length) Umwandeln.vormerkungen(s.vorgemerkt);
  },
  // abschalten: "Rechner herunterfahren, wenn fertig" und der Countdown.
  abschalten(a) {
    if (document.activeElement !== $("herunterfahren")) $("herunterfahren").checked = !!a.gewuenscht;
    const h = $("abschaltHinweis");
    clearTimeout(this.abschaltUhr);
    if (a.fehler) {
      h.hidden = false;
      h.replaceChildren(el("span", { class: "fehler" }, T("Herunterfahren ging nicht:") + " " + a.fehler));
      return;
    }
    if (!a.zaehlt) { h.hidden = true; return; }
    h.hidden = false;
    h.replaceChildren(el("b", {}, T("Alles fertig. Der Rechner fährt in {s} Sekunden herunter.", { s: a.rest })), " ",
      el("button", { class: "haupt klein", onclick: () => Umwandeln.herunterfahren(false) }, T("Abbrechen")));
    this.abschaltUhr = setTimeout(() => this.laden(), 1000);
  },
  werkzeuge(w, laden) {
    const h = $("werkzeugHinweis");
    if (w.bereit && !laden.laedt) { h.hidden = true; return; }
    h.hidden = false;
    h.replaceChildren();
    if (laden.laedt) {
      h.append(T("Lade ffmpeg ...") + " " + Math.round(laden.anteil * 100) + " %");
      setTimeout(() => this.laden(), 1000);
      return;
    }
    h.append(el("p", {}, T("ffmpeg fehlt noch. ShrinkForge braucht es zum Messen und Umwandeln.")));
    if (w.hinweis) h.append(el("p", { class: "leise" }, T(w.hinweis)));
    if (laden.fehler) h.append(el("p", { class: "fehler" }, T("Laden gescheitert:") + " " + laden.fehler));
    if (w.ladbar) {
      h.append(el("button", { class: "haupt", onclick: async () => {
        try { await Api.senden("/api/werkzeuge/laden"); } catch (e) { melden(e.message, true); }
        this.laden();
      } }, T("ffmpeg laden") + (w.geprueft ? " (" + w.geprueft + ")" : "")));
    }
  },
};

// ---- System: Pillen oben, Bilanz unten, Fakten unter "Über" (seit 1.2.0) -----

const System = {
  wert: null,
  async laden() {
    try { this.wert = await Api.holen("/api/system"); } catch (e) { /* bleibt beim alten */ }
    this.pillen();
  },
  pillen() {
    const p = [];
    const sy = this.wert, s = Stand.wert;
    if (sy) {
      p.push(sy.karte ? el("span", { class: "pille gut", title: T("Umwandeln mit der Grafikkarte (NVENC)") }, sy.karte)
        : el("span", { class: "pille", title: T("Keine NVIDIA-Karte gefunden: umgewandelt wird mit dem Prozessor.") }, T("Prozessor · {n} Kerne", { n: sy.kerne })));
    }
    if (s && s.werkzeuge) {
      const w = s.werkzeuge;
      p.push(w.bereit ? el("span", { class: "pille gut", title: w.abweichend ? T("Eigene Fassung im Ordner, geprüft ist {f}.", { f: w.geprueft }) : "" },
        "FFmpeg " + (w.fassung || "") + (w.abweichend ? " · " + T("eigene") : ""))
        : el("span", { class: "pille warn" }, T("FFmpeg fehlt")));
    }
    if (s && s.laeuft) p.push(el("span", { class: "pille akzent" }, T("Lauf aktiv")));
    $("pillen").replaceChildren(...p);
  },
  async bilanz() {
    let b;
    try { b = await Api.holen("/api/bilanz"); } catch (e) { return; }
    const f = $("fuss");
    if (!b.dateien) { f.replaceChildren(el("span", {}, T("Noch nichts umgewandelt."))); return; }
    f.replaceChildren(
      el("span", {}, T("Insgesamt gespart") + ": ", el("b", {}, groesse(b.gespartBytes))),
      el("span", {}, T("Umgewandelt") + ": ", el("b", {}, String(b.dateien)), " " + T("Dateien")),
      el("span", {}, T("Zeit beim Umwandeln") + ": ", el("b", {}, dauer(b.sekunden))));
  },
  fakten() {
    const sy = this.wert || {}, s = Stand.wert || {}, w = s.werkzeuge || {};
    const zeile = (k, v) => el("tr", {}, el("th", {}, T(k)), el("td", {}, v || "–"));
    $("fakten").replaceChildren(
      zeile("ShrinkForge", s.version),
      zeile("System", sy.system),
      zeile("Grafikkarte", sy.karte || T("keine NVIDIA-Karte, es rechnet der Prozessor")),
      zeile("Prozessorkerne", sy.kerne ? String(sy.kerne) : ""),
      zeile("FFmpeg", this.ffmpegZelle(w)),
      zeile("Adresse gespeichert in", s.adressPfad));
  },
  // ffmpegZelle (seit 1.4.0): Fassung und Ordner; liegt dort eine andere als
  // die geprüfte, sagt es das. Der Knopf holt die geprüfte Fassung wieder
  // (die im Ordner hat sonst immer Vorrang).
  ffmpegZelle(w) {
    const teile = [w.bereit ? (w.fassung || "") + (w.ordner ? " · " + w.ordner : "") : T("fehlt")];
    if (w.bereit && w.abweichend) {
      teile.push(el("div", { class: "leise" }, T("Eigene Fassung im Ordner, geprüft ist {f}.", { f: w.geprueft })));
    }
    if (w.ladbar) {
      teile.push(el("div", {}, el("button", { class: "klein", onclick: async () => {
        if (!confirm(T("ffmpeg und ffprobe im Ordner durch die geprüfte Fassung {f} ersetzen?", { f: w.geprueft }))) return;
        try { await Api.senden("/api/werkzeuge/laden"); } catch (e) { melden(e.message, true); }
        await Stand.laden();
        System.fakten();
      } }, T("Auf die geprüfte Fassung zurücksetzen"))));
    }
    return el("div", {}, ...teile);
  },
};

// ---- Ordnerbrowser ----------------------------------------------------------
// modus "auswahl": Kreuzchen an Ordnern und Videos (Umwandeln).
// modus "ordner": nur Ordner, mit "Diesen Ordner wählen" (Automatik).

class Browser {
  constructor(ziel, modus, optionen) {
    this.ziel = ziel; this.modus = modus; this.o = optionen || {};
    this.schluessel = "sf.browser." + (this.o.schluessel || modus);
    this.pfad = localStorage.getItem(this.schluessel) || "";
  }
  async oeffnen(pfad) {
    let liste;
    try {
      liste = await Api.holen("/api/ordner?pfad=" + encodeURIComponent(pfad));
    } catch (e) {
      melden(e.message, true);
      if (pfad) return this.oeffnen("");
      return;
    }
    this.pfad = liste.pfad;
    localStorage.setItem(this.schluessel, liste.pfad);
    this.zeichnen(liste);
  }
  zeichnen(liste) {
    this.liste = liste;
    const kopf = el("div", { class: "pfad" },
      el("button", { class: "klein", onclick: () => this.oeffnen("") }, T("Startpunkte")),
      liste.pfad ? el("button", { class: "klein", onclick: () => this.oeffnen(liste.oben) }, "↑ " + T("Nach oben")) : null,
      liste.pfad ? el("code", {}, liste.pfad) : null);
    const eintraege = liste.eintraege.filter((e) => this.modus !== "ordner" || e.ordner);
    const waehlbar = this.modus === "auswahl" && !!liste.pfad;
    if (liste.pfad) Sortierung.ordnen(eintraege);
    const zeilen = eintraege.map((e) => {
      const tr = el("tr", { class: e.ordner ? "ordner" : "video" });
      if (waehlbar) {
        const kreuz = el("input", { type: "checkbox", "aria-label": e.name });
        kreuz.checked = this.o.gewaehlt(e.pfad);
        kreuz.addEventListener("change", () => this.o.wechsel(e.pfad, kreuz.checked));
        tr.append(el("td", { class: "kreuz" }, kreuz));
        // Ziehen (seit 1.1.0): eine Zeile auf "Ausgewählt" ziehen nimmt sie auf.
        tr.draggable = true;
        tr.addEventListener("dragstart", (ev) => {
          ev.dataTransfer.setData(Ziehen.art, e.pfad);
          ev.dataTransfer.setData("text/plain", e.pfad);
          ev.dataTransfer.effectAllowed = "copy";
        });
      }
      // Eigene Symbole statt Emoji: einem Server fehlt oft die Emoji-Schrift.
      const name = el("span", { class: "name" },
        el("img", { class: "symbol", src: e.ordner ? "ordner.svg" : "video.svg", alt: "" }), umbrechbar(e.name));
      if (e.ordner) name.addEventListener("click", () => this.oeffnen(e.pfad));
      tr.append(el("td", {}, name));
      if (liste.pfad) {
        tr.append(el("td", { class: "leise" }, Sortierung.typ(e)),
          el("td", { class: "leise datum" }, e.zeit ? datumText(e.zeit) : ""),
          el("td", { class: "zahl leise" }, e.ordner ? "" : groesse(e.bytes)));
      }
      return tr;
    });
    let tabelle = null;
    if (zeilen.length) {
      const spalten = [];
      if (waehlbar) spalten.push(el("th", { class: "kreuz" }));
      const sk = (spalte, text, klasse) => {
        if (!liste.pfad) return el("th", {}, T(text));
        const pfeil = Sortierung.spalte === spalte ? (Sortierung.ab ? " ▼" : " ▲") : "";
        return el("th", { class: "sortierbar " + (klasse || ""), title: T("Klick sortiert"),
          onclick: () => { Sortierung.wechseln(spalte); this.zeichnen(this.liste); } }, T(text) + pfeil);
      };
      spalten.push(sk("name", "Name"));
      if (liste.pfad) spalten.push(sk("typ", "Typ"), sk("zeit", "Datum"), sk("groesse", "Größe", "zahl"));
      tabelle = el("div", { class: "liste" }, el("table", {}, el("thead", {}, el("tr", {}, spalten)), el("tbody", {}, zeilen)));
    }
    const teile = [kopf];
    if (tabelle) teile.push(tabelle);
    if (!zeilen.length && liste.pfad) teile.push(el("p", { class: "leise" }, T("Dieser Ordner ist leer (keine Unterordner, keine Videos).")));
    if (this.modus === "ordner") {
      teile.push(el("div", { class: "zeile knoepfe" },
        el("button", { class: "haupt", disabled: !liste.pfad, onclick: () => this.o.gewaehlt(liste.pfad) }, T("Diesen Ordner wählen")),
        el("button", { onclick: () => this.o.abbrechen() }, T("Abbrechen"))));
    }
    this.ziel.replaceChildren(...teile);
  }
}

// ---- Sortieren (seit 1.1.0) --------------------------------------------------
// Wie in CryptBridge-v2: ein Klick auf eine Spalte sortiert, ein zweiter dreht
// um. Ordner stehen immer oben. Gemerkt je Gerät.

const Sortierung = {
  spalte: "name", ab: false,
  laden() {
    try {
      const s = JSON.parse(localStorage.getItem("sf.sortierung") || "{}");
      if (["name", "typ", "zeit", "groesse"].includes(s.spalte)) { this.spalte = s.spalte; this.ab = !!s.ab; }
    } catch (e) { /* kaputt gemerkt: Standard */ }
  },
  wechseln(spalte) {
    if (this.spalte === spalte) this.ab = !this.ab;
    else { this.spalte = spalte; this.ab = spalte === "zeit" || spalte === "groesse"; } // Neuestes und Größtes zuerst
    localStorage.setItem("sf.sortierung", JSON.stringify({ spalte: this.spalte, ab: this.ab }));
  },
  typ(e) {
    if (e.ordner) return T("Ordner");
    const punkt = e.name.lastIndexOf(".");
    return punkt > 0 ? e.name.slice(punkt + 1).toUpperCase() : "";
  },
  ordnen(eintraege) {
    const namen = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" });
    const wert = {
      name: (a, b) => namen.compare(a.name, b.name),
      typ: (a, b) => namen.compare(this.typ(a), this.typ(b)),
      zeit: (a, b) => (a.zeit || 0) - (b.zeit || 0),
      groesse: (a, b) => (a.bytes || 0) - (b.bytes || 0),
    }[this.spalte];
    eintraege.sort((a, b) => {
      if (a.ordner !== b.ordner) return a.ordner ? -1 : 1;
      const v = wert(a, b) || namen.compare(a.name, b.name);
      return this.ab ? -v : v;
    });
  },
};
Sortierung.laden();

// umbrechbar: Namen wie Film.Name.2020.1080p.mp4 umbrechen an Punkten,
// Strichen und Schrägstrichen statt mitten im Wort.
// Alles steckt in EINEM span: in einer Flex-Zeile (Symbol + Name) würde
// sonst jedes Stück ein eigenes Element mit Abstand (Fehler bis 1.4.0).
function umbrechbar(text) {
  const teile = [];
  for (const stueck of text.split(/(?<=[._\-/\\])/)) teile.push(stueck, el("wbr"));
  teile.pop();
  return el("span", { class: "umbruch" }, teile);
}

function datumText(sek) {
  const d = new Date(sek * 1000);
  return d.toLocaleDateString(I18n.sprache === "de" ? "de-DE" : "en-GB") + " " +
    d.toLocaleTimeString(I18n.sprache === "de" ? "de-DE" : "en-GB", { hour: "2-digit", minute: "2-digit" });
}

// ---- Ziehen (seit 1.1.0, von außen seit 1.5.0) -------------------------------
// Zeilen der Ordnerliste lassen sich in die Warteschlange ziehen, und Dateien
// und Ordner aus dem Explorer. Der Browser verrät dabei keinen Pfad, nur
// Name, Größe und ob es ein Ordner ist; ShrinkForge sucht sie dort, wo sie
// im Explorer gerade markiert sind (gezogen.go). Auf shrinkforge.exe oder
// das Symbol ziehen geht weiterhin (vormerken.go).

const Ziehen = {
  art: "application/x-shrinkforge-pfad",
  ziel(element, nehmen) {
    const vonAussen = (ev) => ev.dataTransfer.types.includes("Files");
    element.addEventListener("dragover", (ev) => {
      const eigen = ev.dataTransfer.types.includes(this.art);
      if (!eigen && !vonAussen(ev)) return;
      ev.preventDefault();
      ev.dataTransfer.dropEffect = "copy";
      element.classList.add(eigen ? "ziehziel" : "ziehen-aussen");
    });
    element.addEventListener("dragleave", (ev) => {
      if (!element.contains(ev.relatedTarget)) element.classList.remove("ziehziel", "ziehen-aussen");
    });
    element.addEventListener("drop", (ev) => {
      ev.preventDefault();
      element.classList.remove("ziehziel", "ziehen-aussen");
      const pfad = ev.dataTransfer.getData(this.art);
      if (pfad) { nehmen([pfad]); return; }
      const gezogen = this.lesen(ev.dataTransfer); // jetzt: nach dem Ereignis ist dataTransfer leer
      if (gezogen.eintraege.length || gezogen.uris) this.finden(gezogen).then((pfade) => { if (pfade.length) nehmen(pfade); });
    });
  },

  lesen(dt) {
    const eintraege = [];
    for (const it of dt.items || []) {
      if (it.kind !== "file") continue;
      const eintrag = it.webkitGetAsEntry ? it.webkitGetAsEntry() : null;
      const datei = it.getAsFile();
      if (!eintrag && !datei) continue;
      const ordner = !!(eintrag && eintrag.isDirectory);
      eintraege.push({ name: eintrag ? eintrag.name : datei.name, ordner, bytes: ordner || !datei ? 0 : datei.size });
    }
    let uris = "";
    try { uris = dt.getData("text/uri-list") || ""; } catch (e) { /* nicht jeder Browser gibt sie */ }
    return { eintraege, uris: uris.split(/\r?\n/).filter((z) => z.startsWith("file:")).join("\n") };
  },

  async finden(gezogen) {
    melden(T("Suche die hineingezogenen Dateien ..."));
    try {
      const hier = (typeof Umwandeln !== "undefined" && Umwandeln.browser && Umwandeln.browser.pfad) || "";
      const a = await Api.senden("/api/gezogen", { ...gezogen, hier });
      if (a.keinVideo.length) melden(T("Keine Videos, nicht aufgenommen: {n}", { n: a.keinVideo.join(", ") }), true);
      if (a.fehlend.length) melden(T("Nicht gefunden: {n}. Am sichersten im Explorer markieren und dann ziehen, oder „+ Videos oder Ordner“ nehmen.", { n: a.fehlend.join(", ") }), true);
      return a.pfade;
    } catch (e) { melden(e.message, true); return []; }
  },
};

// Nirgends sonst auf der Seite darf ein hineingezogenes Video landen: der
// Browser würde es sonst im Fenster öffnen und die Seite verlassen.
window.addEventListener("dragover", (ev) => { if (ev.dataTransfer && ev.dataTransfer.types.includes("Files")) ev.preventDefault(); });
window.addEventListener("drop", (ev) => { if (ev.dataTransfer && ev.dataTransfer.types.includes("Files")) ev.preventDefault(); });

// ---- Protokoll --------------------------------------------------------------

const Protokoll = {
  text: "",
  // Anzeige leeren (seit 1.4.0): nur die Anzeige, die Datei bleibt. Gemerkt
  // wird, wie lang das Protokoll war und wie es anfing; ein neuer Tag fängt
  // anders an und wird wieder ganz gezeigt.
  ab() {
    try {
      const m = JSON.parse(localStorage.getItem("sf.protokollAb") || "null");
      if (m && this.text.length >= m.laenge && this.text.startsWith(m.anfang)) return m.laenge;
    } catch (e) { /* kaputter Vermerk: alles zeigen */ }
    return 0;
  },
  async laden() {
    try {
      const p = await Api.holen("/api/protokoll");
      this.text = p.text || "";
      this.zeigen();
    } catch (e) { melden(e.message, true); }
  },
  zeigen() {
    const pre = $("protokoll");
    const unten = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 20;
    pre.textContent = this.text.slice(this.ab());
    if (unten) pre.scrollTop = pre.scrollHeight;
  },
  leeren() {
    localStorage.setItem("sf.protokollAb", JSON.stringify({ laenge: this.text.length, anfang: this.text.slice(0, 200) }));
    this.zeigen();
  },
  async kopieren() {
    try { await navigator.clipboard.writeText($("protokoll").textContent); melden(T("Kopiert.")); } catch (e) { melden(e.message, true); }
  },
};

// ---- Start ------------------------------------------------------------------

document.addEventListener("DOMContentLoaded", () => {
  I18n.setzen(I18n.sprache);
  seiteUebersetzen();
  $("sprache").textContent = I18n.sprache === "de" ? "EN" : "DE";
  $("sprache").addEventListener("click", () => {
    I18n.setzen(I18n.sprache === "de" ? "en" : "de");
    location.reload();
  });
  for (const b of document.querySelectorAll("#reiter button")) b.addEventListener("click", () => Reiter.zeigen(b.dataset.reiter));
  // Beenden (seit 1.4.0): Läuft noch etwas, sagt das Programm selbst nein
  // (409), und erst eine klare Frage bricht den Lauf ab. Ohne Lauf ist
  // gleich Schluss.
  $("beenden").addEventListener("click", async () => {
    const beendet = () => {
      Beenden.fertig = true;
      document.body.replaceChildren(el("main", {}, el("div", { class: "karte" }, T("ShrinkForge ist beendet. Dieses Fenster kann zu."))));
    };
    try {
      await Api.senden("/api/beenden");
      beendet();
    } catch (e) {
      if (e.status !== 409) { beendet(); return; } // schon weg ist auch recht
      if (!confirm(T("Es wird noch umgewandelt. Lauf abbrechen und ShrinkForge beenden? Die Originale bleiben, die angefangene Datei wird verworfen."))) return;
      try { await Api.senden("/api/beenden", { abbrechen: true }); } catch (e2) { /* schon weg ist auch recht */ }
      beendet();
    }
  });
  // Fenster oder Tab schliessen, während umgewandelt wird: der Browser fragt
  // nach. Der Lauf ginge zwar weiter, aber wer das Fenster schliesst, meint
  // oft "Programm zu".
  window.addEventListener("beforeunload", (ev) => {
    if (Beenden.fertig || !(Stand.wert && Stand.wert.laeuft)) return;
    ev.preventDefault();
    ev.returnValue = "";
  });
  $("protokollNeu").addEventListener("click", () => Protokoll.laden());
  $("protokollKopieren").addEventListener("click", () => Protokoll.kopieren());
  $("protokollLeeren").addEventListener("click", () => Protokoll.leeren());
  $("bilanzZuruecksetzen").addEventListener("click", async () => {
    if (!confirm(T("Die Bilanz auf null setzen?"))) return;
    try { await Api.senden("/api/bilanz/zuruecksetzen"); melden(T("Bilanz zurückgesetzt.")); System.bilanz(); } catch (e) { melden(e.message, true); }
  });
  setInterval(() => { if (Reiter.aktiv === "protokoll" && !document.hidden) Protokoll.laden(); }, 5000);
  Stand.laden();
  System.laden();
  System.bilanz();
  setInterval(() => { if (!document.hidden) Stand.laden(); }, 15000);
  setInterval(() => { if (!document.hidden) System.bilanz(); }, 60000);
  Umwandeln.start();
  Davinci.start();
  Reparieren.start();
  Automatik.start();
  Einstellungen.start();
  const anfang = location.hash.slice(1);
  if (["umwandeln", "reparieren", "davinci", "automatik", "einstellungen", "protokoll", "ueber"].includes(anfang)) Reiter.zeigen(anfang);
});
