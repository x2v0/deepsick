// --- DeepSick Ultimate Bridge (V22) ---
(function() {
  if (window.AndroidBridge) window.AndroidBridge.onLog('[V22] Script injected!');

  function sendChunk(text, done) {
    if (!text && !done) return;
    fetch('http://127.0.0.1:8333/api/chunk', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({ text: text, done: done })
    }).catch(() => {});
  }

        body: JSON.stringify({ html: document.documentElement.outerHTML, url: location.href })
      }).catch(() => {});
    } catch (e) {}
  }

  function parseDeepSeekSSE(rawText) {
    let fullText = '';
    let isThinking = false;
    const parts = rawText.split(/data: /g);
    
    for (let i = 1; i < parts.length; i++) {
      let jsonStr = parts[i].trim();
      if (!jsonStr || jsonStr === '[DONE]') continue;
      try {
        const obj = JSON.parse(jsonStr);
        // Отслеживаем, закончились ли мысли
        if (obj.p === 'response/thinking' || obj.p === 'response/reasoning') {
            isThinking = true;
        } else if (obj.p === 'response/content' || obj.p === 'response/fragments') {
            isThinking = false;
        }

        // Если это чанк с текстом, и мы уже не в мыслях — сохраняем
        if (obj.v && !isThinking) {
            if (typeof obj.v === 'string' && !obj.p) {
                fullText += obj.v;
            } else if (Array.isArray(obj.v)) {
                for (let frag of obj.v) {
                    if (frag.type === 'RESPONSE' && frag.content) {
                        fullText += frag.content;
                    }
                }
            }
        }
      } catch (e) {}
    }
    if (fullText) sendChunk(fullText, false);
  }

  const origFetch = window.fetch;
  const origOpen = XMLHttpRequest.prototype.open;
  const origSend = XMLHttpRequest.prototype.send;

  window.fetch = function() {
    var url = arguments[0] && arguments[0].toString ? arguments[0].toString() : '';
    if (url.indexOf('127.0.0.1') === -1 && window.AndroidBridge) window.AndroidBridge.onLog('[FETCH] ' + url);
    var p = origFetch.apply(this, arguments);
    if (url.includes('/chat/') || url.includes('completion')) {
      p.then(function(r) {
        if (window.AndroidBridge) window.AndroidBridge.onLog('[FETCH] status=' + r.status + ' url=' + url);
        if (r.body && url.includes('completion')) {
          var reader = r.body.getReader();
          var dec = new TextDecoder();
          var acc = '';
          reader.read().then(function loop(res) {
            if (res.done) { sendChunk('', true); if (window.AndroidBridge) window.AndroidBridge.onLog('[FETCH] done'); return; }
            var t = dec.decode(res.value, {stream: true});
            parseDeepSeekSSE(t);
            reader.read().then(loop);
          });
        }
      });
    }
    return p;
  };

  XMLHttpRequest.prototype.open = function(m, url) {
    this._u = url;
    this._buf = '';
    return origOpen.apply(this, arguments);
  };

  XMLHttpRequest.prototype.send = function(b) {
    if (this._u && this._u.includes('/chat/completion')) {
      if (window.AndroidBridge) window.AndroidBridge.onLog('[V22] Hooked XHR');
      this.addEventListener('progress', () => {
        const chunk = this.responseText.slice(this._buf.length);
        this._buf = this.responseText;
        parseDeepSeekSSE(chunk);
      });
      this.addEventListener('loadend', () => {
        sendChunk('', true);
        if (window.AndroidBridge) window.AndroidBridge.onLog('[V22] XHR Stream finished');
      });
    }
    return origSend.apply(this, arguments);
  };

  setInterval(async () => {
    try {
      const res = await origFetch('http://127.0.0.1:8333/api/pending');
      const data = await res.json();
      if (!data || !data.prompt) return;

      const prompt = data.prompt;
      if (window.AndroidBridge) window.AndroidBridge.onLog('[POLLER_V22] GOT PROMPT: ' + prompt);
      if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG2] after GOT PROMPT');

      const textarea = document.querySelector('textarea');
      if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG2] textarea? ' + (textarea ? 'yes' : 'no'));
      try {
        var ce = document.querySelectorAll('[contenteditable]').length;
        var all = document.querySelectorAll('*').length;
        if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG3] title=' + document.title + ' url=' + location.href + ' all=' + all + ' ce=' + ce);
          method: 'POST',
          headers: {'Content-Type': 'application/json'},
          body: JSON.stringify({ html: document.documentElement.outerHTML, url: location.href })
        }).catch(() => {});
        var btns = [];
        document.querySelectorAll('button, [role="button"], svg').forEach(function(el){
          var r = el.getBoundingClientRect();
          var aria = el.getAttribute ? (el.getAttribute('aria-label') || '') : '';
          var dt = el.getAttribute ? (el.getAttribute('data-testid') || '') : '';
          var title = el.getAttribute ? (el.getAttribute('title') || '') : '';
          btns.push({tag: el.tagName, aria: aria, dt: dt, title: title, x: Math.round(r.left), y: Math.round(r.top), w: Math.round(r.width), h: Math.round(r.height)});
        });
      if (!textarea) return;

      const nativeInputValueSetter = Object.getOwnPropertyDescriptor(window.HTMLTextAreaElement.prototype, "value").set;
      nativeInputValueSetter.call(textarea, prompt);
      textarea.dispatchEvent(new Event('input', { bubbles: true }));
      textarea.focus();

        setTimeout(() => {
          const textarea = document.querySelector('textarea');
          if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG2] textarea? ' + (textarea ? 'yes' : 'no'));
          try {
            var ce = document.querySelectorAll('[contenteditable]').length;
            var all = document.querySelectorAll('*').length;
            if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG3] title=' + document.title + ' url=' + location.href + ' all=' + all + ' ce=' + ce);
              method: 'POST',
              headers: {'Content-Type': 'application/json'},
              body: JSON.stringify({ html: document.documentElement.outerHTML, url: location.href })
            }).catch(() => {});
            var btns = [];
            document.querySelectorAll('button, [role="button"], svg').forEach(function(el){
              var r = el.getBoundingClientRect();
              var aria = el.getAttribute ? (el.getAttribute('aria-label') || '') : '';
              var dt = el.getAttribute ? (el.getAttribute('data-testid') || '') : '';
              var title = el.getAttribute ? (el.getAttribute('title') || '') : '';
              btns.push({tag: el.tagName, aria: aria, dt: dt, title: title, x: Math.round(r.left), y: Math.round(r.top), w: Math.round(r.width), h: Math.round(r.height)});
            });
          if (!textarea) return;
          const textareaRect = textarea.getBoundingClientRect();
          let sendBtn = null;
          let bestArea = Infinity;
          document.querySelectorAll('svg, button, div').forEach(el => {
            const r = el.getBoundingClientRect();
            if (r.width > 0 && r.height > 0 && r.width < 60 && r.height < 60 && r.left > textareaRect.right - 10 && Math.abs((r.top + r.height/2) - (textareaRect.top + textareaRect.height/2)) < 60) {
              var area = r.width * r.height;
              if (area < bestArea) { bestArea = area; sendBtn = el; }
            }
          });
          if (sendBtn) {
            window.AndroidBridge.onLog('[TAP] Found button (v0.4.0 logic), clicking...');
            var _t = sendBtn;
            var _cls = _t.className && _t.className.baseVal !== undefined ? _t.className.baseVal : (_t.className || '');
            if (window.AndroidBridge) window.AndroidBridge.onLog('[TAP2] tag=' + _t.tagName + ' cls=' + _cls + ' html=' + _t.outerHTML.slice(0,150));
            sendBtn.click();
          } else {
            window.AndroidBridge.onLog('[TAP] Button NOT found');
            if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG] textarea rect=' + JSON.stringify(textareaRect));
            try {
              var btns = [];
              document.querySelectorAll('button, svg, [role=button]').forEach(function(el){
                var r = el.getBoundingClientRect();
                var aria = el.getAttribute ? (el.getAttribute('aria-label') || el.getAttribute('data-testid') || '') : '';
                btns.push({tag: el.tagName, aria: aria, x: Math.round(r.left), y: Math.round(r.top), w: Math.round(r.width), h: Math.round(r.height)});
              });
              if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG] buttons=' + JSON.stringify(btns));
              var sh = [];
              document.querySelectorAll('*').forEach(function(e){ if (e.shadowRoot) sh.push(e.tagName); });
              if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG] shadowRoots=' + JSON.stringify(sh));
              if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG] iframes=' + document.querySelectorAll('iframe').length);
            } catch (de) { if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG] err=' + de); }
          }
        }, 2000);

    } catch (e) { if (window.AndroidBridge) window.AndroidBridge.onLog('[DIAG2] interval err: ' + e); }
  }, 2000);
})();
