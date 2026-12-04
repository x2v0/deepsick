// --- DeepSick Ultimate Bridge (V15) ---
(function() {
  if (window.AndroidBridge) window.AndroidBridge.onLog('[V15] Script injected!');

  function sendChunk(text, done) {
    if (!text && !done) return;
    fetch('http://127.0.0.1:8333/api/chunk', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({ text: text, done: done })
    }).catch(() => {});
  }

  function parseDeepSeekSSE(rawText) {
    const parts = rawText.split(/data: /g);
    for (let i = 1; i < parts.length; i++) {
      let jsonStr = parts[i].trim();
      if (!jsonStr || jsonStr === '[DONE]') continue;
      try {
        const obj = JSON.parse(jsonStr);
        if (obj.v && typeof obj.v === 'string' && !obj.p) {
          sendChunk(obj.v, false);
        }
        if (obj.v && Array.isArray(obj.v)) {
           for (let frag of obj.v) {
             if (frag.type === 'RESPONSE' && frag.content) sendChunk(frag.content, false);
           }
        }
      } catch (e) {}
    }
  }

  const origFetch = window.fetch;
  const origOpen = XMLHttpRequest.prototype.open;
  const origSend = XMLHttpRequest.prototype.send;

  XMLHttpRequest.prototype.open = function(m, url) { 
    this._u = url; 
    return origOpen.apply(this, arguments); 
  };

  XMLHttpRequest.prototype.send = function(b) { 
    if (this._u && this._u.includes('/chat/completion')) {
      if (window.AndroidBridge) window.AndroidBridge.onLog('[V15] Hooked XHR completion stream');
      let lastLen = 0;
      this.addEventListener('progress', () => {
        const chunk = this.responseText.slice(lastLen);
        lastLen = this.responseText.length;
        parseDeepSeekSSE(chunk);
      });
      this.addEventListener('loadend', () => {
        sendChunk('', true);
        if (window.AndroidBridge) window.AndroidBridge.onLog('[V15] XHR Stream finished');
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
      if (window.AndroidBridge) window.AndroidBridge.onLog('[POLLER_V15] GOT PROMPT: ' + prompt);

      const textarea = document.querySelector('textarea');
      if (!textarea) return;

      const nativeInputValueSetter = Object.getOwnPropertyDescriptor(window.HTMLTextAreaElement.prototype, "value").set;
      nativeInputValueSetter.call(textarea, prompt);
      textarea.dispatchEvent(new Event('input', { bubbles: true }));
      textarea.focus();

      setTimeout(() => {
        // Ищем ВСЕ кнопки на странице и выводим их в лог
        const buttons = document.querySelectorAll('button');
        if (window.AndroidBridge) window.AndroidBridge.onLog('[DOM_DUMP] Total buttons: ' + buttons.length);
        
        // Ищем кнопку, которая находится рядом с textarea (в том же родителе)
        let container = textarea.parentElement;
        let sendBtn = null;
        for (let i=0; i<4; i++) {
            if (!container) break;
            const btn = container.querySelector('button');
            if (btn) {
                sendBtn = btn;
                break;
            }
            container = container.parentElement;
        }

        if (sendBtn) {
            sendBtn.click();
            if (window.AndroidBridge) window.AndroidBridge.onLog('[POLLER_V16] Clicked button (parent search)');
        } else {
            if (window.AndroidBridge) window.AndroidBridge.onLog('[POLLER_V16] Button not found in parents.');
        }
      }, 1000);

    } catch (e) {}
  }, 2000);
})();

// --- CSS for DeepSeek Split Screen ---
(function() {
    const style = document.createElement('style');
    style.innerHTML = `
        /* Прячем все, кроме нижней панели ввода */
        .ds-chat-container { display: none !important; }
        .chat-history { display: none !important; }
        /* Прижимаем инпут к низу */
        body { overflow: hidden !important; }
    `;
    document.head.appendChild(style);
})();
