// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Reiter "Reparieren" (seit 1.6.0): Videos und Ordner ankreuzen, prüfen, das
// Fehlerhafte reparieren. Geprüft werden zwei Dateien zugleich, eine je
// Anfrage; repariert wird in einem Lauf, sein Stand steht oben auf der Seite.
"use strict";

const Reparieren = {
  filme: new Map(), // pfad -> { pfad, name, bytes, stand, funde, text, zeile }
  ordner: new Set(), // angekreuzte Ordner; ihre Videos stehen in filme
  haken: new Map(), // pfad -> von Hand an- oder abgewählt
  prueft: null, // AbortController, solange geprüft wird

  start() {
    this.browser = new Browser($("repBrowser"), "auswahl", {
      schluessel: "reparieren",
      gewaehlt: (p) => this.ordner.has(p) || this.filme.has(p),
      wechsel: (p, an) => { an ? this.hinzu([p]) : this.weg(p); },
    });
    Ziehen.ziel($("s-reparieren"), (pfade) => this.hinzu(pfade).then(() => this.neuZeichnen()));
    $("repLeeren").addEventListener("click", () => { this.anhalten(); this.filme.clear(); this.ordner.clear(); this.haken.clear(); this.zeichnen(); this.neuZeichnen(); });
    $("repPruefen").addEventListener("click", () => (this.prueft ? this.anhalten() : this.pruefen()));
    $("repStarten").addEventListener("click", () => this.starten());
    $("repErsetzen").checked = localStorage.getItem("sf.rep.ersetzen") === "1";
    $("repErsetzen").addEventListener("change", () => localStorage.setItem("sf.rep.ersetzen", $("repErsetzen").checked ? "1" : ""));
    this.zeichnen();
  },

  // zeigen: beim ersten Öffnen des Reiters den Ordner laden.
  zeigen() {
    if (!this.geoeffnet) { this.geoeffnet = true; this.browser.oeffnen(this.browser.pfad); }
  },

  neuZeichnen() { if (this.browser.liste) this.browser.zeichnen(this.browser.liste); },

  // hinzu: ein Ordner zählt mit allen Videos darin, auch aus Unterordnern.
  async hinzu(pfade) {
    let a;
    try { a = await Api.senden("/api/aufloesen", { pfade }); } catch (e) { melden(e.message, true); this.neuZeichnen(); return; }
    const videos = new Set(a.videos.map((v) => v.pfad));
    for (const p of pfade) if (!videos.has(p) && !a.fehlend.includes(p)) this.ordner.add(p);
    for (const v of a.videos) {
      if (!this.filme.has(v.pfad)) this.filme.set(v.pfad, { pfad: v.pfad, name: v.pfad.split(/[\\/]/).pop(), bytes: v.bytes, stand: "neu", funde: [] });
    }
    if (a.fehlend.length) melden(T("Nicht gefunden: {n}", { n: a.fehlend.join(", ") }), true);
    else if (!a.videos.length) melden(T("Keine Videos gefunden."), true);
    if (a.zuViele) melden(T("Mehr als 5000 Videos: nur die ersten 5000 stehen in der Warteschlange."), true);
    this.zeichnen();
  },

  // weg: ein Video oder ein Ordner samt allem darin.
  weg(pfad) {
    this.ordner.delete(pfad);
    for (const p of [...this.filme.keys()]) {
      if (p === pfad || (p.startsWith(pfad) && /[\\/]/.test(p[pfad.length] || ""))) { this.filme.delete(p); this.haken.delete(p); }
    }
    this.zeichnen();
  },

  // ---- Prüfen: nur was noch keinen Befund hat.
  async pruefen() {
    const ende = new AbortController();
    this.prueft = ende;
    const offen = [...this.filme.values()].filter((f) => f.stand === "neu");
    for (const f of offen) { f.stand = "wartet"; this.zeileNeu(f); }
    this.knoepfe();
    const arbeiter = async () => {
      for (let f = offen.shift(); f && !ende.signal.aborted; f = offen.shift()) {
        if (this.filme.get(f.pfad) !== f) continue; // inzwischen entfernt
        f.stand = "prueft"; this.zeileNeu(f);
        try {
          const b = await Api.rufen("/api/reparieren/pruefen", { pfad: f.pfad }, ende.signal);
          f.funde = b.funde; f.schon = b.schon;
          f.stand = b.unlesbar ? "unlesbar" : b.unbekannt ? "unbekannt" : b.funde.length ? "fehler" : "heil";
        } catch (e) {
          if (ende.signal.aborted) break;
          f.stand = "gescheitert"; f.text = e.message;
        }
        this.zeileNeu(f);
        this.knoepfe();
      }
    };
    await Promise.all([arbeiter(), arbeiter()]);
    if (this.prueft !== ende) return;
    this.prueft = null;
    for (const f of this.filme.values()) if (["wartet", "prueft"].includes(f.stand)) { f.stand = "neu"; this.zeileNeu(f); }
    this.knoepfe();
  },

  anhalten() {
    if (!this.prueft) return;
    this.prueft.abort();
    this.prueft = null;
    for (const f of this.filme.values()) if (["wartet", "prueft"].includes(f.stand)) { f.stand = "neu"; this.zeileNeu(f); }
    this.knoepfe();
  },

  // ---- Was sich reparieren lässt und was angehakt ist.
  geht(f) { return ["fehler", "gescheitert"].includes(f.stand) && f.funde.some((x) => !x.hopeless); },

  // angehakt: von Hand, sonst nur, was bewiesen ist, wirklich stört und ohne
  // Umwandeln geht. Was schon repariert daneben liegt, bleibt aus.
  angehakt(f) {
    if (!this.geht(f)) return false;
    if (this.haken.has(f.pfad)) return this.haken.get(f.pfad);
    const funde = f.funde.filter((x) => !x.hopeless);
    return f.stand === "fehler" && !f.schon && funde.every((x) => x.sure && !x.convert) && funde.some((x) => !x.slight);
  },

  // urteil: was mit einem fehlerhaften Video geht, auf einen Blick.
  urteil(f) {
    const funde = f.funde.filter((x) => !x.hopeless);
    if (!funde.length) return ["fehler", T("nicht reparierbar")];
    if (funde.some((x) => x.convert)) return ["laeuft", T("nur mit Umwandeln")];
    if (funde.every((x) => x.slight)) return ["", T("Kleinigkeit, reparierbar")];
    return ["laeuft", T("reparierbar")];
  },

  fehlerText(x) {
    const z = (n) => zahl(n || 0, 3);
    const text = {
      order: () => T("Bilder in falscher Reihenfolge, ruckelt überall"),
      speed: () => T("Falsches Tempo: läuft mit {a} statt {b} Bildern pro Sekunde, der Ton läuft weg", { a: z(x.from), b: z(x.to) }),
      uneven: () => T("Bilder kommen ungleichmäßig, es ruckelt"),
      tag: () => T("Zeigt auf iPhone, iPad und Mac kein Bild"),
      sounds: () => T("Mehrere Tonspuren gleichzeitig an, auf Apple-Geräten stumm"),
      length: () => T("Sagt nicht, wie lang es ist, Player können nicht springen"),
      index: () => T("Startet übers Netz langsam (sonst in Ordnung)"),
      doubled: () => T("Jedes {n}. Bild ist doppelt, es ruckelt. Dafür wird neu umgewandelt, das dauert länger", { n: x.cycle || 0 }),
      missing: () => T("Es fehlen Bilder, es bleibt stehen und springt. Die sind weg, da hilft nur eine andere Kopie des Videos"),
    }[x.fault];
    const s = text ? text() : x.fault;
    return x.sure ? s : T("vermutlich") + ": " + s;
  },

  // kurz: ein Fehler in wenigen Worten, für die Warteschlange.
  kurz(fehler) {
    return { order: T("falsche Bildfolge"), speed: T("falsches Tempo"), uneven: T("ungleichmäßige Bilder"), doubled: T("doppelte Bilder") }[fehler] || fehler;
  },

  // ---- Die Liste. Fehlerhaftes steht oben; geändert wird nur die eine
  // Zeile, sonst ginge ein Klick auf eine andere verloren.
  zeile(f) {
    const kreuz = el("input", { type: "checkbox", "aria-label": f.name, disabled: !this.geht(f) });
    kreuz.checked = this.angehakt(f);
    kreuz.addEventListener("change", () => { this.haken.set(f.pfad, kreuz.checked); this.knoepfe(); });
    const ordner = f.pfad.slice(0, Math.max(f.pfad.length - f.name.length - 1, 0));
    const [klasse, text] = f.stand === "fehler" ? this.urteil(f) : {
      neu: ["", T("noch nicht geprüft")], wartet: ["", T("wartet")], prueft: ["laeuft", T("wird geprüft")], heil: ["gut", T("in Ordnung")],
      unlesbar: ["fehler", T("nicht lesbar, die Datei ist kaputt")], unbekannt: ["", T("diese Dateiart lässt sich nicht prüfen")],
      gescheitert: ["fehler", T("ging nicht")], repariert: ["gut", T("repariert")],
    }[f.stand];
    const funde = ["fehler", "gescheitert"].includes(f.stand) ? f.funde : [];
    return el("tr", { class: "rep-" + f.stand }, el("td", { class: "kreuz" }, kreuz),
      el("td", { class: "name", title: f.pfad }, el("div", {}, umbrechbar(f.name)), ordner ? el("div", { class: "ordner" }, umbrechbar(ordner)) : "",
        el("div", { class: "befund" }, el("span", { class: "st " + klasse }, text),
          funde.map((x) => el("div", { class: x.slight ? "leise" : "" }, this.fehlerText(x))),
          f.schon && f.stand === "fehler" ? el("div", { class: "leise" }, T("Eine reparierte Fassung liegt schon daneben.")) : "",
          f.text ? el("div", { class: "leise" }, umbrechbar(f.text)) : "")),
      el("td", { class: "zahl leise" }, groesse(f.bytes)),
      el("td", {}, el("button", { class: "x", title: T("Entfernen"), onclick: () => { this.weg(f.pfad); this.neuZeichnen(); } }, "✕")));
  },

  zeileNeu(f) {
    if (this.filme.get(f.pfad) !== f || !f.zeile) return;
    const alt = f.zeile;
    f.zeile = this.zeile(f);
    if (f.stand === "fehler" && !f.oben) {
      f.oben = true;
      alt.remove();
      const oben = new Set([...this.filme.values()].filter((x) => x.oben).map((x) => x.zeile));
      $("repListe").insertBefore(f.zeile, [...$("repListe").children].find((tr) => !oben.has(tr)) || null); // null: ans Ende
      return;
    }
    alt.replaceWith(f.zeile);
  },

  zeichnen() {
    const alle = [...this.filme.values()];
    for (const f of alle) { f.oben = f.stand === "fehler"; f.zeile = this.zeile(f); }
    $("repListe").replaceChildren(...alle.filter((f) => f.oben).concat(alle.filter((f) => !f.oben)).map((f) => f.zeile));
    $("repLeer").hidden = alle.length > 0;
    this.knoepfe();
  },

  knoepfe() {
    const alle = [...this.filme.values()];
    const neu = alle.filter((f) => f.stand === "neu").length;
    const offen = alle.filter((f) => ["wartet", "prueft"].includes(f.stand)).length;
    const n = alle.filter((f) => this.angehakt(f)).length;
    $("repPruefen").textContent = this.prueft ? T("Anhalten") : T("Prüfen");
    $("repPruefen").disabled = !this.prueft && !neu;
    $("repPruefen").classList.toggle("haupt", !!neu && !this.prueft);
    $("repStarten").textContent = n ? T("{n} reparieren", { n }) : T("Reparieren");
    $("repStarten").disabled = !n || Lauf.laeuft;
    $("repStarten").classList.toggle("haupt", !!n && !neu);
    $("repZahl").textContent = !alle.length ? "" : offen ? T("{n} Videos, {o} noch zu prüfen", { n: alle.length, o: offen })
      : T("{n} Videos, {f} mit Fehler", { n: alle.length, f: alle.filter((f) => f.funde.length && f.stand !== "repariert").length });
  },

  async starten() {
    const dateien = [...this.filme.values()].filter((f) => this.angehakt(f))
      .map((f) => ({ pfad: f.pfad, fehler: f.funde.filter((x) => !x.hopeless).map((x) => x.fault) }));
    try {
      await Api.senden("/api/reparieren/start", { dateien, ersetzen: $("repErsetzen").checked, wort: I18n.sprache === "en" ? "repaired" : "repariert" });
      Lauf.ausgeblendet = false;
      window.scrollTo(0, 0);
    } catch (e) { melden(e.message, true); }
  },

  // ende: der Lauf ist zu Ende, die neuen Dateien stehen dann im Ordner links.
  ende() { if (this.geoeffnet) this.browser.oeffnen(this.browser.pfad); },

  // fertig: der Lauf ist mit einer Datei durch (Lauf.ereignis).
  fertig(d) {
    const f = this.filme.get(d.pfad);
    if (!f) return;
    if (d.status === "erledigt") {
      f.stand = "repariert"; f.text = (d.ergebnis || "").split(/[\\/]/).pop();
    } else if (d.status === "fehler") {
      f.stand = "gescheitert"; f.text = T(d.grund || d.kurz || "");
      this.haken.set(f.pfad, false);
    }
    this.zeileNeu(f);
    this.knoepfe();
  },
};
