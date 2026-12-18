// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Update auf Klick (seit 1.1.0): oben ein Hinweis, wenn es eine neuere
// Fassung gibt; ein Klick holt, prüft und tauscht sie, danach lädt die
// Seite sich neu, sobald die neue Fassung antwortet.
"use strict";

const Update = {
  async laden(neu) {
    let u;
    try { u = await Api.holen("/api/update" + (neu ? "?neu=1" : "")); } catch (e) { return; }
    const n = u.neuigkeit || {};
    $("updateAktuell").textContent = n.aktuell || "";
    $("updateZurueck").hidden = !n.zurueck;
    let text = "";
    if (u.fehler) text = T("Nachsehen ging nicht:") + " " + u.fehler;
    else if (n.neu) text = T("Neu: {v}", { v: n.neueste });
    else if (n.neueste) text = T("Das ist die neueste Fassung.");
    if (n.hinweis) text += " " + n.hinweis;
    $("updateText").textContent = text;
    this.hinweis(n, u);
  },

  hinweis(n, u) {
    const h = $("updateHinweis");
    if (u.laedt) {
      h.hidden = false;
      h.replaceChildren(T("Lade ShrinkForge {v} ...", { v: n.neueste }) + " " + Math.round((u.anteil || 0) * 100) + " %");
      setTimeout(() => this.laden(), 1000);
      return;
    }
    if (u.ladeFehler) {
      h.hidden = false;
      h.replaceChildren(el("span", { class: "fehler" }, T("Update gescheitert:") + " " + u.ladeFehler));
      return;
    }
    if (!n.neu) { h.hidden = true; return; }
    h.hidden = false;
    h.replaceChildren(
      el("span", {}, T("ShrinkForge {v} ist da.", { v: n.neueste }) + " "),
      el("a", { href: "https://github.com/burnersen/ShrinkForge/releases/tag/v" + n.neueste, target: "_blank", rel: "noopener" }, T("Was ist neu?")),
      " ",
      el("button", { class: "haupt klein", onclick: () => this.starten("/api/update/start") }, T("Jetzt aktualisieren")));
  },

  async starten(ziel) {
    if (ziel.endsWith("zurueck") && !confirm(T("Die vorige Fassung zurückholen? ShrinkForge startet dafür neu."))) return;
    const alt = Stand.wert && Stand.wert.version;
    try { await Api.senden(ziel); } catch (e) { melden(e.message, true); return; }
    if (ziel.endsWith("start")) this.laden();
    this.warten(alt);
  },

  // warten: bis eine andere Fassung antwortet, dann neu laden.
  warten(alt) {
    const frist = Date.now() + 10 * 60 * 1000;
    const nochmal = async () => {
      if (Date.now() > frist) return;
      try {
        const s = await Api.holen("/api/stand");
        if (s.version && s.version !== alt) { location.reload(); return; }
      } catch (e) { /* gerade im Neustart */ }
      setTimeout(nochmal, 1500);
    };
    setTimeout(nochmal, 1500);
  },

  start() {
    $("updateSehen").addEventListener("click", () => this.laden(true));
    $("updateZurueck").addEventListener("click", () => this.starten("/api/update/zurueck"));
    this.laden();
  },
};

document.addEventListener("DOMContentLoaded", () => Update.start());
