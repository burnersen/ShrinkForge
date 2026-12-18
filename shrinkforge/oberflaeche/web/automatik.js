// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Reiter "Automatik": die Ordner der Automatik (INI quellOrdner, mit |
// getrennt), "Jetzt abarbeiten", das Profil der Automatik (seit 1.2.0) und
// der Zeitplan.
"use strict";

const Automatik = {
  ordner: [],

  start() {
    this.browser = new Browser($("autoBrowser"), "ordner", {
      gewaehlt: (p) => { $("autoBrowser").hidden = true; if (!this.ordner.includes(p)) this.speichern([...this.ordner, p]); },
      abbrechen: () => { $("autoBrowser").hidden = true; },
    });
    $("autoHinzu").addEventListener("click", () => { $("autoBrowser").hidden = false; this.browser.oeffnen(this.browser.pfad); });
    $("autoJetzt").addEventListener("click", () => Umwandeln.starten({ automatik: true }));
    $("autoProfil").addEventListener("change", async () => {
      try {
        const p = await Api.senden("/api/profile", { aktion: "automatik", name: $("autoProfil").value });
        Umwandeln.profileLaden(p);
        melden(T("Gespeichert."));
      } catch (e) { melden(e.message, true); }
    });
    $("zeitplan").addEventListener("change", async () => {
      try {
        await Api.senden("/api/zeitplan", { an: $("zeitplan").checked });
      } catch (e) { melden(e.message, true); }
      Stand.laden();
    });
  },

  // profileZeigen: die Auswahl "Profil der Automatik" (Umwandeln lädt die Liste).
  profileZeigen(p) {
    $("autoProfil").replaceChildren(el("option", { value: "" }, T("die Einstellungen, wie sie gerade sind")),
      ...p.namen.map((n) => el("option", { value: n }, n)));
    $("autoProfil").value = p.namen.includes(p.automatik) ? p.automatik : "";
  },

  async laden() {
    try {
      const e = await Api.holen("/api/einstellungen");
      const feld = e.felder.find((f) => f.schluessel === "quellOrdner");
      this.zeigen(feld && feld.wert ? feld.wert.split("|").filter(Boolean) : []);
    } catch (e) { melden(e.message, true); }
  },

  zeigen(ordner) {
    this.ordner = ordner;
    $("autoOrdner").replaceChildren(...ordner.map((p) => el("li", {}, el("span", {}, p),
      el("button", { class: "klein", onclick: () => this.speichern(this.ordner.filter((o) => o !== p)) }, T("Entfernen")))));
    $("autoLeer").hidden = ordner.length > 0;
    $("autoJetzt").disabled = ordner.length === 0 || Lauf.laeuft;
  },

  async speichern(ordner) {
    try {
      await Api.senden("/api/einstellungen", { quellOrdner: ordner.join("|") });
      this.zeigen(ordner);
      melden(T("Gespeichert."));
    } catch (e) { melden(e.message, true); }
  },
};
