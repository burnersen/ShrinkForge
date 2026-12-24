// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Reiter "Einstellungen": jede Einstellung der INI, die wichtigsten oben mit
// eigenem Namen und Auswahl, der Rest unter "Für Fortgeschrittene" mit der
// Erklärung aus der INI. Dazu die Adresse dieser Seite.
"use strict";

// Die wichtigsten Einstellungen, in dieser Reihenfolge. wahl: feste Werte.
// festeWahl: 0 = Auto-CQ, dann die festen Werte von bis.
function festeWahl(von, bis, auto, art) {
  const wahl = [["0", auto]];
  for (let w = von; w <= bis; w++) wahl.push([String(w), art + " " + w]);
  return wahl;
}

const Hauptfelder = [
  { s: "codec", name: "Bildformat", wahl: [["hevc", "H.265 (HEVC)"], ["av1", "AV1"]] },
  { s: "container", name: "Behälter", wahl: [["mp4", "MP4"], ["mkv", "MKV"]] },
  { s: "hevcEncoder", name: "Grafikkarte", wahl: [["auto", "automatisch (NVIDIA, wenn vorhanden)"], ["x265", "nur Prozessor"], ["nvenc", "immer die NVIDIA-Karte"]] },
  { s: "maxAufloesung", name: "Höchste Auflösung (kurze Kante)", wahl: [["0", "wie die Quelle"], ["2160", "2160p"], ["1440", "1440p"], ["1080", "1080p"], ["720", "720p"]] },
  { s: "zielVMAF", name: "Qualitätsziel VMAF (Mittel)" },
  { s: "zielVMAFPerzentil", name: "Qualitätsziel VMAF (5-%-Perzentil)" },
  { s: "mindestErsparnisProzent", name: "Mindestens kleiner (%)" },
  { s: "originalBehandlung", name: "Original danach", wahl: [["verschieben", "in den Ordner originals verschieben"], ["loeschen", "löschen"], ["behalten", "liegen lassen"]] },
  { s: "tonArt", name: "Ton", wahl: [["beides", "AAC vorn + alle Originale 1:1 (Standard)"], ["kopieren", "nur 1:1 kopieren"], ["aac", "nur AAC, spielt überall"]] },
  { s: "tonSprache", name: "Sprache des Standardtons" },
  { s: "bittiefe", name: "Bittiefe", wahl: [["10", "10 Bit"], ["8", "8 Bit"]] },
  // Seit 1.4.0 (NVENCForges AutoCrop und "Fixed CQ"), beide ab Werk aus.
  { s: "raenderAbschneiden", name: "Schwarze Ränder", wahl: [["nein", "bleiben (Standard)"], ["ja", "abschneiden"]] },
  { s: "reparieren", name: "Fehlerhafte Videos", wahl: [["ja", "beim Umwandeln reparieren (Standard)"], ["nein", "lassen, wie sie sind"]] },
  { s: "festerCRF", name: "Qualität (Prozessor)", wahl: festeWahl(14, 40, "Auto-CQ misst (Standard)", "CRF") },
  { s: "festerCQ", name: "Qualität (Grafikkarte)", wahl: festeWahl(16, 40, "Auto-CQ misst (Standard)", "CQ") },
  { s: "parallelDateien", name: "Dateien gleichzeitig" },
  { s: "ausgabeOrdnerName", name: "Ergebnisordner" },
  { s: "originalOrdnerName", name: "Ordner der Originale" },
  { s: "arbeitsOrdner", name: "Arbeitsordner (lokal, schnell)" },
];
// Diese stehen auf dem Reiter Automatik.
const NichtHier = ["quellOrdner"];

const Einstellungen = {
  felder: [],

  start() {
    $("einstSpeichern").addEventListener("click", () => this.speichern());
    $("reinigerSpeichern").addEventListener("click", () => this.reinigerSpeichern($("reiniger").value));
    $("reinigerStandard").addEventListener("click", () => {
      if (confirm(T("Die eigene Liste verwerfen und die Standardliste nehmen?"))) this.reinigerSpeichern("");
    });
    $("adresseKopieren").addEventListener("click", async () => {
      try { await navigator.clipboard.writeText($("adresse").textContent); melden(T("Kopiert.")); } catch (e) { melden(e.message, true); }
    });
    $("fensterArt").addEventListener("change", async () => {
      try { await Api.senden("/api/fenster", { fenster: $("fensterArt").value }); melden(T("Gespeichert.")); } catch (e) { melden(e.message, true); }
    });
    $("portSetzen").addEventListener("click", () => this.adresse({ port: Number($("port").value) }));
    $("schluesselNeu").addEventListener("click", () => {
      if (confirm(T("Neuen Schlüssel machen? Alte Lesezeichen gelten dann nicht mehr."))) this.adresse({ neuerSchluessel: true });
    });
  },

  async laden() {
    try {
      const e = await Api.holen("/api/einstellungen");
      this.zeigen(e.felder);
      const r = await Api.holen("/api/reiniger");
      if (document.activeElement !== $("reiniger")) $("reiniger").value = r.text;
    } catch (e) { melden(e.message, true); }
  },

  // Untertitel-Reiniger (seit 1.2.0); leer heißt: zurück zur Standardliste.
  async reinigerSpeichern(text) {
    try {
      const r = await Api.senden("/api/reiniger", { text });
      $("reiniger").value = r.text;
      melden(T("Gespeichert."));
    } catch (e) { melden(e.message, true); }
  },

  zeigen(felder) {
    this.felder = felder;
    const nach = Object.fromEntries(felder.map((f) => [f.schluessel, f]));
    const haupt = Hauptfelder.filter((h) => nach[h.s]).map((h) => this.feld(nach[h.s], h));
    const rest = felder.filter((f) => !Hauptfelder.some((h) => h.s === f.schluessel) && !NichtHier.includes(f.schluessel))
      .map((f) => this.feld(f, null));
    $("einstHaupt").replaceChildren(...haupt);
    $("einstRest").replaceChildren(...rest);
  },

  feld(f, h) {
    const id = "feld-" + f.schluessel;
    let eingabe;
    if (h && h.wahl) {
      eingabe = el("select", { id }, h.wahl.map(([w, n]) => el("option", { value: w }, T(n))));
      if (!h.wahl.some(([w]) => w === f.wert)) eingabe.append(el("option", { value: f.wert }, f.wert));
    } else {
      eingabe = el("input", { id, class: f.wert.length > 20 || f.schluessel.endsWith("Pfad") || f.schluessel.endsWith("Ordner") ? "breit" : "" });
    }
    eingabe.value = f.wert;
    eingabe.dataset.schluessel = f.schluessel;
    eingabe.dataset.alt = f.wert;
    const box = el("div", { class: "feld" });
    eingabe.addEventListener("input", () => box.classList.toggle("geaendert", eingabe.value !== eingabe.dataset.alt));
    eingabe.addEventListener("change", () => box.classList.toggle("geaendert", eingabe.value !== eingabe.dataset.alt));
    const standard = el("button", { class: "klein", title: f.standard, onclick: () => {
      eingabe.value = f.standard; eingabe.dispatchEvent(new Event("change"));
    } }, T("Standard"));
    standard.disabled = f.wert === f.standard;
    box.append(el("div", { class: "kopfzeile" }, el("label", { for: id }, h ? T(h.name) : f.schluessel), eingabe, standard));
    const erklaerung = (f.erklaerung || "").replace(/\n# ?/g, "\n");
    if (erklaerung) {
      if (h) box.append(el("details", {}, el("summary", {}, f.schluessel), el("div", { class: "erklaerung" }, erklaerung)));
      else box.append(el("div", { class: "erklaerung" }, erklaerung));
    }
    return box;
  },

  async speichern() {
    const werte = {};
    for (const e of document.querySelectorAll("#s-einstellungen [data-schluessel]")) {
      if (e.value !== e.dataset.alt) werte[e.dataset.schluessel] = e.value;
    }
    if (!Object.keys(werte).length) { melden(T("Nichts geändert.")); return; }
    try {
      const e = await Api.senden("/api/einstellungen", werte);
      this.zeigen(e.felder);
      Umwandeln.optionenZeigen(e.felder);
      melden(T("Gespeichert."));
    } catch (e) { melden(e.message, true); }
  },

  async adresse(wunsch) {
    try {
      const a = await Api.senden("/api/adresse", wunsch);
      melden(T("Die Seite zieht auf die neue Adresse um ..."));
      setTimeout(() => { location.href = a.adresse; }, 1200);
    } catch (e) { melden(e.message, true); }
  },
};
