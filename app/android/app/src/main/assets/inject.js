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

      const textarea = document.querySelector('textarea');
      if (!textarea) return;

      const nativeInputValueSetter = Object.getOwnPropertyDescriptor(window.HTMLTextAreaElement.prototype, "value").set;
      nativeInputValueSetter.call(textarea, prompt);
      textarea.dispatchEvent(new Event('input', { bubbles: true }));
      textarea.focus();

        setTimeout(() => {
          const textarea = document.querySelector('textarea');
          if (!textarea) return;
          const textareaRect = textarea.getBoundingClientRect();
          let sendBtn = null;
          document.querySelectorAll('svg, button, div').forEach(el => {
            const r = el.getBoundingClientRect();
            if (r.left > textareaRect.right - 20 && Math.abs((r.top + r.height/2) - (textareaRect.top + textareaRect.height/2)) < 50) {
              sendBtn = el;
            }
          });
          if (sendBtn) {
            window.AndroidBridge.onLog('[TAP] Found button (v0.4.0 logic), clicking...');
            sendBtn.click();
          } else {
            window.AndroidBridge.onLog('[TAP] Button NOT found');
          }
        }, 2000);

    } catch (e) {}
  }, 2000);
})();
