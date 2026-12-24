/*
 * Matrix-style digital rain background.
 *
 * Drives every <canvas class="matrix-rain"> on the page, reading its config
 * from data-* attributes (data-font, data-opacity, data-fade). Respects
 * prefers-reduced-motion, pauses when the tab is hidden, and re-inits on resize.
 */
(function () {
  'use strict';

  var HEAD = '#d7ffe4';
  // Brand-tinted glyph colors: mostly green, with occasional purple / pink / cyan.
  var TINTS = ['#4ade80', '#4ade80', '#4ade80', '#3ad46f', '#a78bfa', '#ec4899', '#8be9fd'];
  var GLYPHS =
    'アイウエオカキクケコサシスセソタチツテトナニヌネノﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓ0123456789<>[]{}=/\\$#@%*ABCDEF'.split('');

  function pick(arr) {
    return arr[(Math.random() * arr.length) | 0];
  }

  function startRain(canvas) {
    var ctx = canvas.getContext('2d');
    if (!ctx) return;

    var baseFont = Number(canvas.dataset.font) || 16;
    var glyphOpacity = Number(canvas.dataset.opacity) || 0.5;
    var fade = Number(canvas.dataset.fade) || 0.06;
    var reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    var dpr = Math.min(window.devicePixelRatio || 1, 2);
    var fontSize = baseFont;
    var cols = [];
    var cssW = 0;
    var cssH = 0;

    function setup() {
      var rect = canvas.getBoundingClientRect();
      cssW = rect.width || canvas.clientWidth || window.innerWidth;
      cssH = rect.height || canvas.clientHeight || window.innerHeight;
      dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.floor(cssW * dpr);
      canvas.height = Math.floor(cssH * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, cssW, cssH);

      var count = Math.max(1, Math.floor(cssW / fontSize));
      cols = [];
      for (var i = 0; i < count; i++) {
        cols.push({
          y: Math.random() * (cssH / fontSize),
          speed: 0.4 + Math.random() * 0.8,
          tint: pick(TINTS),
        });
      }
    }

    function drawFrame(animate) {
      ctx.globalAlpha = 1;
      // translucent wash fades the previous frame into a trailing tail
      ctx.fillStyle = 'rgba(1, 2, 8, ' + (animate ? fade : 1) + ')';
      ctx.fillRect(0, 0, cssW, cssH);

      ctx.font = fontSize + "px 'Fira Code', ui-monospace, monospace";
      ctx.textBaseline = 'top';

      for (var i = 0; i < cols.length; i++) {
        var col = cols[i];
        var x = i * fontSize;
        var y = col.y * fontSize;

        // bright leading glyph
        ctx.globalAlpha = Math.min(1, glyphOpacity + 0.35);
        ctx.fillStyle = HEAD;
        ctx.fillText(pick(GLYPHS), x, y);

        // the glyph just behind the head, in the column tint
        ctx.globalAlpha = glyphOpacity;
        ctx.fillStyle = col.tint;
        ctx.fillText(pick(GLYPHS), x, y - fontSize);

        if (!animate) continue;

        col.y += col.speed;
        if (col.y * fontSize > cssH && Math.random() > 0.975) {
          col.y = 0;
          col.speed = 0.4 + Math.random() * 0.8;
          col.tint = pick(TINTS);
        }
      }
      ctx.globalAlpha = 1;
    }

    setup();

    if (reduced) {
      drawFrame(false);
      window.addEventListener('resize', function () {
        setup();
        drawFrame(false);
      });
      return;
    }

    var raf = 0;
    var last = 0;
    var step = 55; // ms per frame — slower, more legible than 60fps
    var running = true;

    function loop(t) {
      if (!running) return;
      raf = requestAnimationFrame(loop);
      if (t - last < step) return;
      last = t;
      drawFrame(true);
    }
    raf = requestAnimationFrame(loop);

    document.addEventListener('visibilitychange', function () {
      if (document.hidden) {
        running = false;
        cancelAnimationFrame(raf);
      } else if (!running) {
        running = true;
        last = 0;
        raf = requestAnimationFrame(loop);
      }
    });

    var resizeTimer = 0;
    window.addEventListener('resize', function () {
      window.clearTimeout(resizeTimer);
      resizeTimer = window.setTimeout(setup, 150);
    });
  }

  function init() {
    var nodes = document.querySelectorAll('canvas.matrix-rain');
    for (var i = 0; i < nodes.length; i++) startRain(nodes[i]);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
