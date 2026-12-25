// Small screens (app.css, "Phones"). A list's rows become cards there, so
// each cell needs its column's head beside it: this copies the heads into
// data-label and marks the table with class "cards". Without this script a
// table scrolls sideways instead. The bar's links are one row that scrolls
// sideways too: the current page's is brought into view.
(function () {
  "use strict";

  const lists = "table:not(.facts):not(.matrix):not(.cards)";

  function cards() {
    for (const table of document.querySelectorAll(lists)) {
      const heads = Array.from(table.querySelectorAll("thead th"), (th) => th.textContent.trim());
      for (const row of table.querySelectorAll("tbody tr")) {
        if (row.cells.length !== heads.length) {
          continue; // "No nodes yet.", one cell across
        }
        for (const [i, head] of heads.entries()) {
          if (head) {
            row.cells[i].dataset.label = head;
          }
        }
      }
      table.classList.add("cards");
    }
  }

  function showCurrent() {
    for (const link of document.querySelectorAll("nav a.active")) {
      const nav = link.parentElement;
      nav.scrollLeft = link.offsetLeft - nav.offsetLeft - (nav.clientWidth - link.offsetWidth) / 2;
    }
  }

  document.addEventListener("DOMContentLoaded", () => {
    cards();
    showCurrent();
  });
  // Before the browser paints what htmx put in, so nothing flickers.
  document.addEventListener("htmx:afterSwap", cards);
})();
