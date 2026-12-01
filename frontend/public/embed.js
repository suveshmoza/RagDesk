(function () {
  'use strict';

  var script = document.currentScript;
  if (!script || script.getAttribute('data-ragdesk-bootstrapped') === '1') return;
  script.setAttribute('data-ragdesk-bootstrapped', '1');

  var token = (script.getAttribute('data-token') || '').trim();
  var mode = (script.getAttribute('data-mode') || 'bubble').toLowerCase();
  var selector = script.getAttribute('data-target') || '';
  var heightAttr = script.getAttribute('data-height') || '';
  var position = (script.getAttribute('data-position') || 'bottom-right').toLowerCase();
  var zIndex = script.getAttribute('data-z-index') || '2147483000';
  var title = script.getAttribute('data-title') || 'Ask RagDesk';

  var src = script.src || '';
  var base = src.replace(/\/embed\.js(?:\?.*)?$/i, '');
  if (!base) base = window.location.origin;

  var parentOrigin = window.location.origin;
  var left = position === 'bottom-left';

  var STYLE_ID = 'ragdesk-embed-styles';
  if (!document.getElementById(STYLE_ID)) {
    var style = document.createElement('style');
    style.id = STYLE_ID;
    style.textContent = [
      '@keyframes ragdesk-launcher-in{from{opacity:0;transform:scale(.92)}to{opacity:1;transform:scale(1)}}',
      '.ragdesk-root{all:initial;font-family:ui-sans-serif,system-ui,-apple-system,Segoe UI,Roboto,Helvetica,Arial,sans-serif}',
      '.ragdesk-root *,.ragdesk-root *::before,.ragdesk-root *::after{box-sizing:border-box}',
      '.ragdesk-launcher{',
      'position:fixed;bottom:20px;width:60px;height:60px;border:0;border-radius:999px;cursor:pointer;',
      'display:inline-flex;align-items:center;justify-content:center;padding:0;',
      'color:#fff;background:linear-gradient(135deg,#3a5bff,#1b2f9e);',
      'box-shadow:0 10px 28px -10px rgb(27 47 158 / .55),0 2px 6px rgb(15 23 42 / .12);',
      'z-index:var(--ragdesk-z);outline:none;',
      'transition:transform 150ms cubic-bezier(.23,1,.32,1),box-shadow 150ms ease,background 150ms ease;',
      'animation:ragdesk-launcher-in 220ms cubic-bezier(.23,1,.32,1) both;',
      '}',
      '.ragdesk-launcher[data-side="right"]{right:20px;left:auto}',
      '.ragdesk-launcher[data-side="left"]{left:20px;right:auto}',
      '.ragdesk-launcher:focus-visible{box-shadow:0 0 0 3px #fff,0 0 0 6px #3a5bff,0 10px 28px -10px rgb(27 47 158 / .55)}',
      '@media (hover:hover) and (pointer:fine){',
      '.ragdesk-launcher:hover{transform:translateY(-1px) scale(1.03);box-shadow:0 14px 32px -10px rgb(27 47 158 / .6)}',
      '.ragdesk-launcher:active{transform:scale(.97)}',
      '}',
      '.ragdesk-launcher-icon{position:absolute;display:flex;transition:opacity 160ms cubic-bezier(.23,1,.32,1),transform 160ms cubic-bezier(.23,1,.32,1)}',
      '.ragdesk-launcher[aria-expanded="true"] .ragdesk-icon-chat{opacity:0;transform:scale(.7) rotate(-20deg)}',
      '.ragdesk-launcher[aria-expanded="false"] .ragdesk-icon-close{opacity:0;transform:scale(.7) rotate(40deg)}',
      '.ragdesk-launcher[aria-expanded="true"] .ragdesk-icon-close{opacity:1;transform:scale(1) rotate(0)}',
      '.ragdesk-launcher[aria-expanded="false"] .ragdesk-icon-chat{opacity:1;transform:scale(1) rotate(0)}',
      '.ragdesk-panel{',
      'position:fixed;bottom:92px;width:min(400px,calc(100vw - 24px));height:min(640px,calc(100vh - 120px));',
      'border:0;border-radius:22px;overflow:hidden;padding:0;margin:0;',
      'background:#eef1f7;z-index:var(--ragdesk-z);',
      'box-shadow:0 24px 60px -24px rgb(15 23 42 / .45),0 0 0 1px rgb(15 23 42 / .06);',
      'transform-origin:bottom right;opacity:0;transform:translateY(12px) scale(.96);',
      'pointer-events:none;visibility:hidden;',
      'transition:opacity 200ms cubic-bezier(.23,1,.32,1),transform 200ms cubic-bezier(.23,1,.32,1),visibility 0s linear 200ms;',
      '}',
      '.ragdesk-panel[data-side="left"]{transform-origin:bottom left}',
      '.ragdesk-panel[data-side="right"]{right:20px;left:auto}',
      '.ragdesk-panel[data-side="left"]{left:20px;right:auto}',
      '.ragdesk-panel[data-open="true"]{',
      'opacity:1;transform:translateY(0) scale(1);pointer-events:auto;visibility:visible;',
      'transition:opacity 200ms cubic-bezier(.23,1,.32,1),transform 200ms cubic-bezier(.23,1,.32,1),visibility 0s;',
      '}',
      '.ragdesk-panel iframe{display:block;width:100%;height:100%;border:0;background:transparent}',
      '.ragdesk-inline{width:100%;max-width:100%;height:var(--ragdesk-inline-h,560px);border-radius:16px;overflow:hidden;',
      'box-shadow:0 16px 40px -24px rgb(15 23 42 / .35),0 0 0 1px rgb(15 23 42 / .06)}',
      '.ragdesk-inline iframe{display:block;width:100%;height:100%;border:0}',
      '@media (max-width:520px){',
      '.ragdesk-panel{',
      'width:calc(100vw - 16px);height:calc(100vh - 96px);bottom:84px;border-radius:18px;',
      '}',
      '.ragdesk-panel[data-side="right"],.ragdesk-panel[data-side="left"]{left:8px;right:8px;width:auto}',
      '.ragdesk-launcher{bottom:14px}',
      '.ragdesk-launcher[data-side="right"]{right:14px}',
      '.ragdesk-launcher[data-side="left"]{left:14px}',
      '}',
      '@media (prefers-reduced-motion:reduce){',
      '.ragdesk-launcher,.ragdesk-launcher-icon,.ragdesk-panel{animation:none!important;transition:opacity 120ms ease!important}',
      '.ragdesk-panel{transform:none}',
      '.ragdesk-panel[data-open="true"]{transform:none}',
      '}',
    ].join('');
    document.head.appendChild(style);
  }

  function chatIcon() {
    return (
      '<svg class="ragdesk-launcher-icon ragdesk-icon-chat" width="28" height="28" viewBox="0 0 24 24" fill="none" aria-hidden="true">' +
      '<path d="M5 18.5V7.8A2.8 2.8 0 0 1 7.8 5h8.4A2.8 2.8 0 0 1 19 7.8v6.4A2.8 2.8 0 0 1 16.2 17H8.2L5 19.5V18.5Z" fill="currentColor" opacity=".95"/>' +
      '<circle cx="9" cy="11" r="1.1" fill="#1b2f9e"/><circle cx="12" cy="11" r="1.1" fill="#1b2f9e"/><circle cx="15" cy="11" r="1.1" fill="#1b2f9e"/>' +
      '</svg>'
    );
  }

  function closeIcon() {
    return (
      '<svg class="ragdesk-launcher-icon ragdesk-icon-close" width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">' +
      '<path d="M6.5 6.5l11 11M17.5 6.5l-11 11" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"/>' +
      '</svg>'
    );
  }

  function makeIframe(compact) {
    var iframe = document.createElement('iframe');
    var q = 'parent=' + encodeURIComponent(parentOrigin);
    if (compact) q += '&layout=bubble';
    iframe.src = base + '/embed?' + q;
    iframe.title = title;
    iframe.setAttribute('loading', 'lazy');
    iframe.setAttribute('allow', 'clipboard-write');
    iframe.setAttribute('referrerpolicy', 'strict-origin-when-cross-origin');
    return iframe;
  }

  function wireToken(iframe) {
    function onMessage(ev) {
      if (ev.source !== iframe.contentWindow) return;
      if (!ev.data || typeof ev.data !== 'object') return;
      if (ev.data.type !== 'ragdesk-embed-ready') return;
      iframe.contentWindow.postMessage(
        { type: 'ragdesk-embed-init', token: token, parentOrigin: parentOrigin },
        base,
      );
    }
    window.addEventListener('message', onMessage);
  }

  function mountInline() {
    var mount = selector ? document.querySelector(selector) : null;
    if (!mount) {
      mount = document.createElement('div');
      mount.setAttribute('data-ragdesk-embed', '');
      if (script.parentNode) script.parentNode.insertBefore(mount, script.nextSibling);
    }
    var wrap = document.createElement('div');
    wrap.className = 'ragdesk-root ragdesk-inline';
    wrap.style.setProperty('--ragdesk-inline-h', (heightAttr || '560') + 'px');
    var iframe = makeIframe(false);
    wrap.appendChild(iframe);
    mount.appendChild(wrap);
    wireToken(iframe);
  }

  function mountBubble() {
    var root = document.createElement('div');
    root.className = 'ragdesk-root';
    root.style.setProperty('--ragdesk-z', String(zIndex));

    var panel = document.createElement('div');
    panel.className = 'ragdesk-panel';
    panel.dataset.side = left ? 'left' : 'right';
    panel.dataset.open = 'false';
    panel.setAttribute('role', 'dialog');
    panel.setAttribute('aria-modal', 'false');
    panel.setAttribute('aria-label', title);
    panel.setAttribute('aria-hidden', 'true');

    var launcher = document.createElement('button');
    launcher.type = 'button';
    launcher.className = 'ragdesk-launcher';
    launcher.dataset.side = left ? 'left' : 'right';
    launcher.setAttribute('aria-expanded', 'false');
    launcher.setAttribute('aria-controls', 'ragdesk-embed-panel');
    launcher.setAttribute('aria-label', 'Open ' + title);
    launcher.innerHTML = chatIcon() + closeIcon();
    panel.id = 'ragdesk-embed-panel';

    var iframe = null;
    var open = false;

    function setOpen(next) {
      open = next;
      panel.dataset.open = next ? 'true' : 'false';
      panel.setAttribute('aria-hidden', next ? 'false' : 'true');
      launcher.setAttribute('aria-expanded', next ? 'true' : 'false');
      launcher.setAttribute('aria-label', next ? 'Close ' + title : 'Open ' + title);

      if (next && !iframe) {
        iframe = makeIframe(true);
        panel.appendChild(iframe);
        wireToken(iframe);
      }

      if (next) {
        window.setTimeout(function () {
          try {
            launcher.focus();
          } catch (_) {}
        }, 40);
      } else {
        launcher.focus();
      }
    }

    launcher.addEventListener('click', function () {
      setOpen(!open);
    });

    document.addEventListener('keydown', function (ev) {
      if (!open) return;
      if (ev.key === 'Escape') {
        ev.preventDefault();
        setOpen(false);
      }
    });

    // Close when clicking the host page outside the widget (not inside the iframe).
    document.addEventListener(
      'pointerdown',
      function (ev) {
        if (!open) return;
        var t = ev.target;
        if (t === launcher || launcher.contains(t) || t === panel || panel.contains(t)) return;
        setOpen(false);
      },
      true,
    );

    root.appendChild(panel);
    root.appendChild(launcher);
    document.body.appendChild(root);

    // Notify host pages that want to open programmatically.
    window.RagDeskEmbed = window.RagDeskEmbed || {};
    window.RagDeskEmbed.open = function () {
      setOpen(true);
    };
    window.RagDeskEmbed.close = function () {
      setOpen(false);
    };
    window.RagDeskEmbed.toggle = function () {
      setOpen(!open);
    };
  }

  if (!token) {
    if (typeof console !== 'undefined') console.warn('[RagDesk] embed.js missing data-token');
    return;
  }

  if (mode === 'inline') mountInline();
  else mountBubble();
})();
