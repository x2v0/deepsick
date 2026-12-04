// --- DeepSick Universal Network Hook V4 ---
(function() {
  if (window.AndroidBridge) window.AndroidBridge.onLog('[V4] Script injected!');

  function logReq(type, url, headers, body) {
    // Пропускаем всё, кроме нужных нам запросов
    if (!url.includes('/chat/completion') && !url.includes('/create_pow_challenge')) return;

    try {
      let bodyStr = '';
      if (typeof body === 'string') bodyStr = body;
      else if (body) bodyStr = JSON.stringify(body);
      
      const logData = { type: type, url: url, headers: headers || {}, body: bodyStr };
      const msg = '[NET_V4] ' + JSON.stringify(logData);
      if (window.AndroidBridge) window.AndroidBridge.onLog(msg);
    } catch(e) {
      if (window.AndroidBridge) window.AndroidBridge.onLog('[NET_V4_ERR] ' + e.message);
    }
  }

  if (!window._ds_v4) {
    window._ds_v4 = true;
    
    // 1. Fetch (на случай если переедет на него)
    const origFetch = window.fetch;
    window.fetch = async function(...args) {
      const url = (typeof args[0] === 'string') ? args[0] : (args[0] && args[0].url) || '';
      const req = args[1] || {};
      let h = {};
      if (req.headers) {
         if (req.headers instanceof Headers) { req.headers.forEach((v, k) => h[k] = v); }
         else { h = req.headers; }
      }
      logReq('fetch', url, h, req.body);
      return origFetch.apply(this, args);
    };

    // 2. XHR с перехватом заголовков
    const origOpen = XMLHttpRequest.prototype.open;
    const origSend = XMLHttpRequest.prototype.send;
    const origSetHeader = XMLHttpRequest.prototype.setRequestHeader;
    
    XMLHttpRequest.prototype.open = function(m, url) { 
      this._u = url; 
      this._h = {}; 
      return origOpen.apply(this, arguments); 
    };
    
    XMLHttpRequest.prototype.setRequestHeader = function(k, v) { 
      this._h[k] = v; 
      return origSetHeader.apply(this, arguments); 
    };
    
    XMLHttpRequest.prototype.send = function(b) { 
      if (this._u) logReq('xhr', this._u, this._h, b); 
      return origSend.apply(this, arguments); 
    };
  }
})();
