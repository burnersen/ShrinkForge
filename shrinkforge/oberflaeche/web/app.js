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

const Api = {
  async rufen(pfad, daten) {
    const opt = daten === undefined ? {} : {
      method: "POST", headers: { "Content-Type": "application/json", "X-ShrinkForge": "1" },
      body: JSON.stringify(daten),
    };
    let antwort;
    try { antwort = await fetch(pfad, opt); } catch (e) { throw new Error(T("Keine Verbindung zu ShrinkForge. Läuft es noch?")); }
    const text = await antwort.text();
    let wert = {};
    try { wert = text ? JSON.parse(text) : {}; } catch (e) { wert = { fehler: text }; }
    if (!antwort.ok) throw new Error(wert.fehler || antwort.statusText);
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
    if (name === "protokoll") Protokoll.laden();
    if (name === "einstellungen") Einstellungen.laden();
    if (name === "automatik") Automatik.laden();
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
    if (document.activeElement !== $("port")) $("port").value = s.port;
    $("zeitplan").checked = !!s.zeitplan;
    $("zeitplanFehler").hidden = !s.zeitplanFehler;
    $("zeitplanFehler").textContent = s.zeitplanFehler || "";
    this.werkzeuge(s.werkzeuge, s.laden);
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
    if (w.hinweis) h.append(el("p", { class: "leise" }, w.hinweis));
    if (laden.fehler) h.append(el("p", { class: "fehler" }, T("Laden gescheitert:") + " " + laden.fehler));
    if (w.ladbar) {
      h.append(el("button", { class: "haupt", onclick: async () => {
        try { await Api.senden("/api/werkzeuge/laden"); } catch (e) { melden(e.message, true); }
        this.laden();
      } }, T("ffmpeg laden (etwa 260 MB)")));
    }
  },
};

// ---- Ordnerbrowser ----------------------------------------------------------
// modus "auswahl": Kreuzchen an Ordnern und Videos (Umwandeln).
// modus "ordner": nur Ordner, mit "Diesen Ordner wählen" (Automatik).

class Browser {
  constructor(ziel, modus, optionen) {
    this.ziel = ziel; this.modus = modus; this.o = optionen || {};
    this.pfad = localStorage.getItem("sf.browser." + modus) || "";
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
    localStorage.setItem("sf.browser." + this.modus, liste.pfad);
    this.zeichnen(liste);
  }
  zeichnen(liste) {
    const kopf = el("div", { class: "pfad" },
      el("button", { class: "klein", onclick: () => this.oeffnen("") }, T("Startpunkte")),
      liste.pfad ? el("button", { class: "klein", onclick: () => this.oeffnen(liste.oben) }, "↑ " + T("Nach oben")) : null,
      liste.pfad ? el("code", {}, liste.pfad) : null);
    const ul = el("ul", { class: "liste" });
    for (const e of liste.eintraege) {
      if (this.modus === "ordner" && !e.ordner) continue;
      const li = el("li", { class: e.ordner ? "ordner" : "video" });
      if (this.modus === "auswahl" && liste.pfad) {
        const kreuz = el("input", { type: "checkbox" });
        kreuz.checked = this.o.gewaehlt(e.pfad);
        kreuz.addEventListener("change", () => this.o.wechsel(e.pfad, kreuz.checked));
        li.append(kreuz);
      }
      li.append(el("span", { class: "symbol" }, e.ordner ? "📁" : "🎬"));
      const name = el("span", { class: "name" }, e.name);
      if (e.ordner) name.addEventListener("click", () => this.oeffnen(e.pfad));
      li.append(name);
      if (!e.ordner) li.append(el("span", { class: "groesse" }, groesse(e.bytes)));
      ul.append(li);
    }
    const teile = [kopf, ul];
    if (!ul.children.length && liste.pfad) teile.push(el("p", { class: "leise" }, T("Dieser Ordner ist leer (keine Unterordner, keine Videos).")));
    if (this.modus === "ordner") {
      teile.push(el("div", { class: "zeile knoepfe" },
        el("button", { class: "haupt", disabled: !liste.pfad, onclick: () => this.o.gewaehlt(liste.pfad) }, T("Diesen Ordner wählen")),
        el("button", { onclick: () => this.o.abbrechen() }, T("Abbrechen"))));
    }
    this.ziel.replaceChildren(...teile);
  }
}

// ---- Protokoll --------------------------------------------------------------

const Protokoll = {
  async laden() {
    try {
      const p = await Api.holen("/api/protokoll");
      const pre = $("protokoll");
      const unten = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 20;
      pre.textContent = p.text;
      if (unten) pre.scrollTop = pre.scrollHeight;
    } catch (e) { melden(e.message, true); }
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
  $("beenden").addEventListener("click", async () => {
    if (!confirm(T("Wirklich beenden? Ein laufender Lauf wird angehalten, das Original bleibt."))) return;
    try { await Api.senden("/api/beenden"); } catch (e) { /* schon weg ist auch recht */ }
    document.body.replaceChildren(el("main", {}, el("div", { class: "karte" }, T("ShrinkForge ist beendet. Dieses Fenster kann zu."))));
  });
  $("protokollNeu").addEventListener("click", () => Protokoll.laden());
  setInterval(() => { if (Reiter.aktiv === "protokoll" && !document.hidden) Protokoll.laden(); }, 5000);
  Stand.laden();
  setInterval(() => { if (!document.hidden) Stand.laden(); }, 15000);
  Umwandeln.start();
  Automatik.start();
  Einstellungen.start();
  const anfang = location.hash.slice(1);
  if (["umwandeln", "automatik", "einstellungen", "protokoll"].includes(anfang)) Reiter.zeigen(anfang);
});
