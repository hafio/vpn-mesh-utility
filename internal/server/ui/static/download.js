// Download buttons, for a phone's profile. An element with data-download
// gets a button that saves it under that name: a <pre> as its text, an <svg>
// (the QR code) as a PNG. Both are made here from what the page shows: the
// server has not kept the private key they hold. Without this script the
// text is there to save as always.
(function () {
  "use strict";

  const modulePixels = 10;

  // The blob goes with the page, not sooner: a phone's browser may ask first
  // and read it only then.
  function save(blob, name) {
    const link = document.createElement("a");
    link.href = URL.createObjectURL(blob);
    link.download = name;
    document.body.append(link);
    link.click();
    link.remove();
  }

  function saveText(pre, name) {
    // Not text/plain: some browsers would add .txt to the name.
    save(new Blob([pre.textContent], { type: "application/octet-stream" }), name);
  }

  // The path's unit is one module, so whole pixels keep every edge sharp.
  function savePicture(svg, name) {
    const box = svg.viewBox.baseVal;
    const canvas = document.createElement("canvas");
    canvas.width = box.width * modulePixels;
    canvas.height = box.height * modulePixels;
    const ctx = canvas.getContext("2d");
    ctx.fillStyle = "#fff";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.setTransform(modulePixels, 0, 0, modulePixels, -box.x * modulePixels, -box.y * modulePixels);
    ctx.fillStyle = "#000";
    ctx.fill(new Path2D(svg.querySelector("path").getAttribute("d")));
    canvas.toBlob((blob) => save(blob, name), "image/png");
  }

  document.addEventListener("DOMContentLoaded", () => {
    for (const el of document.querySelectorAll("[data-download]")) {
      const name = el.dataset.download;
      const text = el.tagName === "PRE";
      const button = document.createElement("button");
      button.type = "button";
      button.className = "download-button";
      button.textContent = "Download " + name;
      button.addEventListener("click", () => (text ? saveText : savePicture)(el, name));
      // copy.js may have wrapped the text already.
      const shown = el.closest(".copyable") || el;
      if (text) {
        shown.before(button);
      } else {
        shown.after(button);
      }
    }
  });
})();
