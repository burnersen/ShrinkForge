// ShrinkForge (https://github.com/burnersen/ShrinkForge) - GPL-3.0-only
// Aussehen (seit 1.2.0): Tag, Nacht oder wie das System, und die
// Akzentfarbe, gemerkt je Gerät. Läuft vor dem ersten Zeichnen, damit die
// Seite nicht erst hell aufblitzt.
"use strict";

const Aussehen = {
  themen: ["hell", "dunkel", "system"],
  akzente: ["orange", "lila", "blau", "gruen", "rot"],
  thema: localStorage.getItem("sf.thema") || "dunkel",
  akzent: localStorage.getItem("sf.akzent") || "orange",

  anwenden() {
    if (!this.themen.includes(this.thema)) this.thema = "dunkel";
    if (!this.akzente.includes(this.akzent)) this.akzent = "orange";
    let t = this.thema;
    if (t === "system") t = matchMedia("(prefers-color-scheme: light)").matches ? "hell" : "dunkel";
    document.documentElement.dataset.thema = t;
    document.documentElement.dataset.akzent = this.akzent;
    for (const b of document.querySelectorAll(".thema-wahl button")) b.classList.toggle("an", b.dataset.thema === this.thema);
    for (const b of document.querySelectorAll(".akzent-wahl button")) b.classList.toggle("an", b.dataset.akzent === this.akzent);
  },

  setzen(thema, akzent) {
    if (thema) { this.thema = thema; localStorage.setItem("sf.thema", thema); }
    if (akzent) { this.akzent = akzent; localStorage.setItem("sf.akzent", akzent); }
    this.anwenden();
  },

  start() {
    // Seit 1.4.0: Tag/Nacht/System als Symbole in der Seitenleiste und mit
    // Text unter Einstellungen, die Akzentfarbe nur dort.
    for (const b of document.querySelectorAll(".thema-wahl button")) b.addEventListener("click", (ev) => { ev.preventDefault(); this.setzen(b.dataset.thema); });
    for (const b of document.querySelectorAll(".akzent-wahl button")) b.addEventListener("click", (ev) => { ev.preventDefault(); this.setzen(null, b.dataset.akzent); });
    matchMedia("(prefers-color-scheme: light)").addEventListener("change", () => this.anwenden());
    this.anwenden();
  },
};

Aussehen.anwenden();
document.addEventListener("DOMContentLoaded", () => Aussehen.start());
