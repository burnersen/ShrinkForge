// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Reiter "Umwandeln": Videos und Ordner auswählen, prüfen, starten, und der
// Lauf live (für jeden Lauf, auch den der Automatik).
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
    $("starten").addEventListener("click", () => this.starten({ pfade: [...this.gewaehlt] }));
    $("laufStop").addEventListener("click", async () => {
      try { await Api.senden("/api/lauf/stop"); } catch (e) { melden(e.message, true); }
    });
    $("laufSchliessen").addEventListener("click", () => { $("lauf").hidden = true; Lauf.ausgeblendet = true; });
    Lauf.folgen();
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
    $("pruefen").disabled = $("starten").disabled = this.gewaehlt.size === 0;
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
    try {
      await Api.senden("/api/lauf/start", wunsch);
      Lauf.ausgeblendet = false;
      Reiter.zeigen("umwandeln");
      window.scrollTo(0, 0);
    } catch (e) { melden(e.message, true); }
  },
};

// Der Lauf: liest die Ereignisse mit langem Abfragen und zeichnet den Stand.
const Lauf = {
  ab: 0, ausgeblendet: false, zeilen: [], messungen: [], laeuft: false,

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
      this.ab = s.naechste;
      this.laeuft = s.laeuft;
      this.kopf(s);
    }
  },

  kopf(s) {
    if (!s.seit) return;
    $("lauf").hidden = this.ausgeblendet && !s.laeuft;
    $("laufStop").hidden = !s.laeuft;
    $("laufSchliessen").hidden = s.laeuft;
    $("starten").disabled = s.laeuft || Umwandeln.gewaehlt.size === 0;
    $("autoJetzt").disabled = s.laeuft;
  },

  ereignis(e) {
    const d = e.daten || {};
    switch (e.art) {
      case "beginn":
        this.zeilen = []; this.messungen = [];
        $("laufFertig").replaceChildren();
        $("laufTitel").textContent = T("Läuft") + ": " + (d.art === "automatik" ? T("Automatik-Lauf") : T("Videos und Ordner"));
        $("laufDatei").textContent = ""; $("laufSchritt").textContent = ""; $("laufZahlen").replaceChildren();
        $("laufMessungen").replaceChildren(); $("laufBalken").style.width = "0";
        break;
      case "datei":
        $("laufDatei").textContent = T("Datei {n} von {g}", { n: d.nummer, g: d.gesamt }) + ": " + d.name;
        this.messungen = []; $("laufMessungen").replaceChildren();
        break;
      case "schritt":
        $("laufSchritt").textContent = `${d.nummer}/${d.gesamt} ${T(d.name)}`;
        $("laufBalken").style.width = "0"; $("laufZahlen").replaceChildren();
        break;
      case "stand": {
        $("laufBalken").style.width = Math.round((d.anteil || 0) * 100) + "%";
        const z = [el("span", {}, el("b", {}, Math.round((d.anteil || 0) * 100) + " %"))];
        if (d.tempo) z.push(el("span", {}, T("Tempo") + " ", el("b", {}, d.tempo.toFixed(2) + "x")));
        if (d.fps) z.push(el("span", {}, el("b", {}, Math.round(d.fps)), " " + T("Bilder/s")));
        if (d.rest) z.push(el("span", {}, T("noch") + " ", el("b", {}, dauer(d.rest))));
        if (d.text) z.push(el("span", {}, d.text));
        $("laufZahlen").replaceChildren(...z);
        break;
      }
      case "messung":
        if (d.vmaf >= 0) {
          this.messungen.push(`CRF ${d.crf} → VMAF ${d.vmaf.toFixed(2)}`);
          $("laufMessungen").replaceChildren(...this.messungen.map((m) => el("span", {}, m)));
        }
        break;
      case "abgeschlossen": {
        const marke = { erledigt: ["marke-gut", T("OK")], umgepackt: ["marke-umpacken", T("umgepackt")],
          uebersprungen: ["marke-bleibt", T("übersprungen")] }[d.status] || ["fehler", T("Fehler")];
        $("laufFertig").append(el("li", {}, el("span", { class: marke[0] }, marke[1]), " " + (d.name || "") + "  ", el("span", { class: "leise" }, d.kurz || "")));
        break;
      }
      case "anhalten":
        $("laufTitel").textContent = T("Wird angehalten ...");
        break;
      case "ende":
        $("laufTitel").textContent = d.code === 0 ? T("Fertig") : (d.code === 130 || d.code === -1 ? T("Angehalten") : T("Mit Fehler beendet"));
        $("laufBalken").style.width = d.code === 0 ? "100%" : $("laufBalken").style.width;
        break;
      case "text": // die Zeilen des Laufs; "zeile" und "fertig" stehen auch darin
        this.zeile(e.text);
        break;
    }
  },

  zeile(t) {
    this.zeilen.push(t);
    if (this.zeilen.length > 3000) this.zeilen.splice(0, 1000);
    const pre = $("laufZeilen");
    const unten = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 20;
    pre.textContent = this.zeilen.join("\n");
    if (unten) pre.scrollTop = pre.scrollHeight;
  },
};
