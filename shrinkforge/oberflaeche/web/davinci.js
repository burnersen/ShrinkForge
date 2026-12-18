// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Reiter "DaVinci · Split · Join" (seit 1.2.0): vier Arten auf einer Seite.
// Zerlegen und Zusammenfügen machen Videos für DaVinci Resolve passend
// (Ton, den Resolve liest, Untertitel gereinigt); Split und Join sind
// dasselbe verlustfrei 1:1 (wie NVENCForge -split/-join). Die Arbeit macht
// ein Lauf wie beim Umwandeln, sein Stand steht oben auf der Seite.
"use strict";

const Davinci = {
  arten: {
    zerlegen: { ansehen: "Spuren ansehen", starten: "Zerlegen starten", spuren: true,
      erklaerung: "Für DaVinci Resolve: das Bild unverändert als NAME.NoSound.mp4, jede Tonspur so, dass Resolve sie liest (sonst AAC), Untertitel gereinigt als .srt. Alles landet neben dem Original, das unberührt bleibt." },
    zusammen: { ansehen: "Aufträge ansehen", starten: "Zusammenfügen starten",
      erklaerung: "Nach dem Schnitt: das Bild (aus Resolve oder NAME.NoSound.mp4) mit Ton und Untertiteln wieder zu NAME.sub.mkv, alles 1:1 kopiert. Ordner oder einzelne Bilder wählen, Ton und Untertitel daneben findet ShrinkForge am Namen." },
    split: { ansehen: "Spuren ansehen", starten: "Split starten", spuren: true, einsZuEins: true,
      erklaerung: "Verlustfrei 1:1: das Bild als NAME.NoSound (MP4 bleibt MP4, sonst MKV), jede Tonspur in ihrem eigenen Format (.ac3, .dts, .m4a ...), jeder Untertitel unverändert (.srt, .ass, .sup ...). Nichts wird neu gemacht oder gereinigt." },
    join: { ansehen: "Aufträge ansehen", starten: "Join starten", einsZuEins: true,
      erklaerung: "Fügt die Teile eines Splits 1:1 zu NAME.joined.mkv zusammen, nichts neu gemacht, nichts gereinigt. Ordner oder das stumme Bild wählen, Ton und Untertitel daneben findet ShrinkForge am Namen. Gewählte Tondateien ersetzen den Ton des Bildes." },
  },
  art: localStorage.getItem("sf.dv.art") || "zerlegen",
  gewaehlt: new Set(JSON.parse(localStorage.getItem("sf.dv.auswahl") || "[]")),
  spuren: null, // die gelesenen Dateien mit ihren Spuren (zerlegen, split)
  wahl: new Map(), // pfad -> { ton: Set, stereo: Set, untertitel: Set }

  start() {
    if (!this.arten[this.art]) this.art = "zerlegen";
    this.browser = new Browser($("dvBrowser"), "auswahl", {
      schluessel: "davinci",
      gewaehlt: (p) => this.gewaehlt.has(p),
      wechsel: (p, an) => { an ? this.gewaehlt.add(p) : this.gewaehlt.delete(p); this.auswahlZeigen(); },
    });
    for (const b of document.querySelectorAll("#dvArt button")) b.addEventListener("click", () => this.artSetzen(b.dataset.art));
    $("dvLeeren").addEventListener("click", () => { this.gewaehlt.clear(); this.auswahlZeigen(); this.neuZeichnen(); });
    $("dvAnsehen").addEventListener("click", () => this.ansehen());
    $("dvStarten").addEventListener("click", () => this.starten());
    this.artSetzen(this.art);
    this.auswahlZeigen();
  },

  // zeigen: beim ersten Öffnen des Reiters den Ordner laden.
  zeigen() {
    if (!this.geoeffnet) { this.geoeffnet = true; this.browser.oeffnen(this.browser.pfad); }
  },

  neuZeichnen() { if (this.browser.liste) this.browser.zeichnen(this.browser.liste); },

  artSetzen(art) {
    if (!this.arten[art]) return;
    if (art !== this.art) this.berichtLeeren();
    this.art = art;
    localStorage.setItem("sf.dv.art", art);
    const a = this.arten[art];
    for (const b of document.querySelectorAll("#dvArt button")) b.classList.toggle("an", b.dataset.art === art);
    $("dvErklaerung").textContent = T(a.erklaerung);
    $("dvAnsehen").textContent = T(a.ansehen);
    $("dvStarten").textContent = T(a.starten);
    $("dvBrowserTitel").textContent = T(a.spuren ? "Videos auswählen" : "Ordner oder stumme Bilder auswählen");
    this.knoepfe();
  },

  auswahlZeigen() {
    localStorage.setItem("sf.dv.auswahl", JSON.stringify([...this.gewaehlt]));
    $("dvAuswahl").replaceChildren(...[...this.gewaehlt].sort().map((p) => el("li", {},
      el("span", {}, umbrechbar(p)),
      el("button", { class: "klein", onclick: () => { this.gewaehlt.delete(p); this.auswahlZeigen(); this.neuZeichnen(); } }, T("Entfernen")))));
    $("dvLeer").hidden = this.gewaehlt.size > 0;
    this.berichtLeeren();
    this.knoepfe();
  },

  knoepfe() {
    const leer = this.gewaehlt.size === 0;
    $("dvAnsehen").disabled = leer;
    $("dvStarten").disabled = leer || Lauf.laeuft;
  },

  berichtLeeren() { this.spuren = null; this.wahl = new Map(); $("dvBericht").replaceChildren(); },

  async ansehen() {
    const ziel = $("dvBericht");
    ziel.replaceChildren(el("p", { class: "leise" }, T("Lese ...")));
    try {
      if (this.arten[this.art].spuren) {
        const a = await Api.senden("/api/davinci/spuren", { pfade: [...this.gewaehlt] });
        this.spuren = a.dateien;
        this.wahl = new Map(a.dateien.map((d) => [d.pfad, this.vorwahl(d)]));
        this.spurenZeigen(a.fehler);
      } else {
        const a = await Api.senden("/api/davinci/gruppen", { pfade: [...this.gewaehlt] });
        this.gruppenZeigen(a.gruppen, a.uebrig);
      }
    } catch (e) { ziel.replaceChildren(el("p", { class: "fehler" }, e.message)); }
  },

  // vorwahl: wie NVENCForge mit Enter: alle Ton- und Untertitelspuren, die
  // gehen; keine Stereo-Mischung.
  vorwahl(d) {
    const w = { ton: new Set(), stereo: new Set(), untertitel: new Set() };
    for (const s of d.spuren) if (this.geht(s)) (s.art === "ton" ? w.ton : w.untertitel).add(s.nummer);
    return w;
  },

  geht(s) {
    if (s.art === "ton") return true;
    return this.arten[this.art].einsZuEins ? !!s.einszueins : !s.unbrauchbar;
  },

  ziel(s) {
    if (!this.geht(s)) return T("lässt sich nicht einzeln speichern");
    if (this.arten[this.art].einsZuEins) return T("1:1 kopiert") + " (." + s.einszueins + ")";
    if (s.art === "untertitel") return s.resolve === "srt" ? T("SRT, gereinigt") : "." + s.resolve;
    return T(s.resolve);
  },

  spurenZeigen(fehler) {
    const teile = [];
    if (!this.spuren.length && !fehler.length) teile.push(el("p", { class: "leise" }, T("Keine Videos gefunden.")));
    for (const f of fehler) teile.push(el("p", { class: "fehler" }, f));
    if (this.spuren.length > 1) teile.push(this.fuerAlle());
    const stereo = !this.arten[this.art].einsZuEins;
    for (const d of this.spuren) {
      const w = this.wahl.get(d.pfad);
      const zeilen = d.spuren.map((s) => {
        const menge = s.art === "ton" ? w.ton : w.untertitel;
        const kreuz = el("input", { type: "checkbox", disabled: !this.geht(s) });
        kreuz.checked = menge.has(s.nummer);
        const tr = el("tr", { class: kreuz.checked ? "" : "aus" });
        kreuz.addEventListener("change", () => { kreuz.checked ? menge.add(s.nummer) : menge.delete(s.nummer); tr.className = kreuz.checked ? "" : "aus"; this.fuerAlleNeu(); });
        const art = s.art === "ton" ? T("Ton") : T("Untertitel");
        const merkmale = [s.codec, s.layout || (s.kanaele ? s.kanaele + " ch" : ""), s.erzwungen ? T("erzwungen") : "", s.hoergeschaedigt ? T("für Hörgeschädigte") : "", s.standard ? T("Standard") : ""].filter(Boolean).join(" · ");
        let mischung = el("td", {});
        if (stereo && s.art === "ton" && s.kanaele > 2) {
          const st = el("input", { type: "checkbox", title: T("zusätzlich als Stereo-Mischung (AAC)") });
          st.checked = w.stereo.has(s.nummer);
          st.addEventListener("change", () => { st.checked ? w.stereo.add(s.nummer) : w.stereo.delete(s.nummer); });
          mischung = el("td", {}, el("label", { class: "schalter klein" }, st, T("+ Stereo")));
        }
        tr.append(el("td", { class: "kreuz" }, kreuz), el("td", {}, art + " " + (s.nummer + 1)), el("td", {}, s.sprache),
          el("td", {}, merkmale), el("td", { class: "leise" }, s.titel || ""), el("td", {}, this.ziel(s)), mischung);
        return tr;
      });
      teile.push(el("div", { class: "spuren" },
        el("h3", {}, umbrechbar(d.pfad.split(/[\\/]/).pop()), el("span", { class: "leise" }, "  " + T("Bild") + ": " + (d.bild || T("keins")))),
        zeilen.length ? el("table", {}, el("tbody", {}, zeilen)) : el("p", { class: "leise" }, T("Kein Ton und keine Untertitel: es kommt nur das Bild heraus."))));
    }
    $("dvBericht").replaceChildren(...teile);
  },

  // fuerAlle: je Art und Sprache ein Haken, der in allen Dateien gilt.
  fuerAlle() {
    const gruppen = new Map();
    for (const d of this.spuren) for (const s of d.spuren) {
      if (!this.geht(s)) continue;
      const k = s.art + ":" + s.sprache;
      if (!gruppen.has(k)) gruppen.set(k, { art: s.art, sprache: s.sprache });
    }
    const box = el("div", { class: "alle" }, el("b", {}, T("Für alle Dateien:")));
    for (const [k, g] of [...gruppen].sort()) {
      const kreuz = el("input", { type: "checkbox", "data-gruppe": k });
      kreuz.addEventListener("change", () => {
        for (const d of this.spuren) {
          const w = this.wahl.get(d.pfad);
          for (const s of d.spuren) {
            if (s.art !== g.art || s.sprache !== g.sprache || !this.geht(s)) continue;
            const menge = s.art === "ton" ? w.ton : w.untertitel;
            kreuz.checked ? menge.add(s.nummer) : menge.delete(s.nummer);
          }
        }
        this.spurenZeigen([]);
      });
      box.append(el("label", { class: "schalter" }, kreuz, (g.art === "ton" ? T("Ton") : T("Untertitel")) + " " + g.sprache));
    }
    setTimeout(() => this.fuerAlleNeu(), 0);
    return box;
  },

  // fuerAlleNeu: ein Haken "für alle" ist an, wenn alle passenden Spuren gewählt sind.
  fuerAlleNeu() {
    for (const kreuz of document.querySelectorAll("#dvBericht [data-gruppe]")) {
      const [art, sprache] = kreuz.dataset.gruppe.split(":");
      let alle = true, eine = false;
      for (const d of this.spuren) {
        const w = this.wahl.get(d.pfad);
        for (const s of d.spuren) {
          if (s.art !== art || s.sprache !== sprache || !this.geht(s)) continue;
          const an = (art === "ton" ? w.ton : w.untertitel).has(s.nummer);
          alle = alle && an; eine = eine || an;
        }
      }
      kreuz.checked = alle;
      kreuz.indeterminate = eine && !alle;
    }
  },

  gruppenZeigen(gruppen, uebrig) {
    const teile = [];
    const bereit = gruppen.filter((g) => g.bereit).length;
    teile.push(el("p", {}, T("{n} Film(e) bereit zum Zusammenfügen.", { n: bereit })));
    for (const g of gruppen) {
      const name = (p) => p.split(/[\\/]/).pop();
      teile.push(el("div", { class: "gruppe" + (g.bereit ? "" : " nicht") },
        el("b", {}, umbrechbar(name(g.bild))), g.hinweis ? el("span", { class: "leise" }, "  (" + T(g.hinweis) + ")") : "",
        el("ul", {}, [...g.ton.map((t) => el("li", {}, T("Ton") + ": " + name(t))), ...g.untertitel.map((u) => el("li", {}, T("Untertitel") + ": " + name(u)))])));
    }
    if (!gruppen.length) teile.push(el("p", { class: "leise" }, T("Kein Bild gefunden. Wähle den Ordner mit den Teilen oder das stumme Bild (NAME.NoSound).")));
    if (uebrig.length) {
      teile.push(el("details", {}, el("summary", {}, T("{n} Datei(en) passen zu keinem Bild", { n: uebrig.length })),
        el("ul", {}, uebrig.map((u) => el("li", {}, u)))));
    }
    $("dvBericht").replaceChildren(...teile);
  },

  async starten() {
    const wunsch = { art: this.art, pfade: [...this.gewaehlt] };
    if (this.spuren && this.arten[this.art].spuren) {
      wunsch.wahl = {};
      for (const [pfad, w] of this.wahl) wunsch.wahl[pfad] = { ton: [...w.ton], stereo: [...w.stereo], untertitel: [...w.untertitel] };
    }
    try {
      await Api.senden("/api/davinci/start", wunsch);
      Lauf.ausgeblendet = false;
      window.scrollTo(0, 0);
    } catch (e) { melden(e.message, true); }
  },
};
