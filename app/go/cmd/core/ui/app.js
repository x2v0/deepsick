document.addEventListener('DOMContentLoaded', () => {
  // Вкладки
  const tabs = document.querySelectorAll('nav button');
  const contents = document.querySelectorAll('.tab-content');

  tabs.forEach(tab => {
    tab.addEventListener('click', () => {
      tabs.forEach(t => t.classList.remove('active'));
      contents.forEach(c => c.classList.remove('active'));
      tab.classList.add('active');
      document.getElementById(tab.dataset.target).classList.add('active');
    });
  });

  const sendBtn = document.getElementById('send-btn');
  const chatInput = document.getElementById('chat-input');
  const chatMessages = document.getElementById('chat-messages');

  function logToGo(msg) {
    fetch('/api/logs', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({ line: '[UI] ' + msg })
    }).catch(e => console.log(e));
  }

  async function sendMessage() {
    const text = chatInput.value.trim();
    if (!text) return;
    
    chatMessages.innerHTML += `<div class="msg user"><b>Вы:</b> ${text}</div>`;
    chatInput.value = '';
    logToGo('Sending fetch for: ' + text);
    
    const botMsgId = 'bot-' + Date.now();
    chatMessages.innerHTML += `<div class="msg bot" id="${botMsgId}"><b>DeepSick:</b> <span></span></div>`;
    const botSpan = document.querySelector(`#${botMsgId} span`);
    chatMessages.scrollTop = chatMessages.scrollHeight;

    try {
      const response = await fetch('/v1/chat/completions', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({ messages: [{ role: 'user', content: text }] })
      });

      logToGo('Fetch status: ' + response.status);
      const reader = response.body.getReader();
      const decoder = new TextDecoder('utf-8');
      let buffer = '';

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        
        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop();

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.slice(6);
            if (data === '[DONE]') break;
            try {
              const parsed = JSON.parse(data);
              if (parsed.choices && parsed.choices[0].delta.content) {
                botSpan.textContent += parsed.choices[0].delta.content;
                chatMessages.scrollTop = chatMessages.scrollHeight;
              }
            } catch(e) {}
          }
        }
      }
    } catch (err) {
      botSpan.textContent = 'Ошибка: ' + err.message;
      logToGo('FETCH ERROR: ' + err.message);
    }
  }

  sendBtn.addEventListener('click', sendMessage);
  chatInput.addEventListener('keypress', (e) => {
    if (e.key === 'Enter') sendMessage();
  });

  // Пинг статуса
  setInterval(async () => {
    try {
      const res = await fetch('/healthz');
      const status = document.getElementById('status');
      if (res.ok) {
        status.textContent = 'Online';
        status.className = 'status-online';
      }
    } catch (e) {
      // Игнорируем сетевые ошибки при возврате из фона
    }
  }, 3000);

  // Поллинг логов сервера
  const logOutput = document.getElementById('log-output');
  setInterval(async () => {
    try {
      const res = await fetch('/api/logs');
      const data = await res.json();
      if (data && data.lines && logOutput) {
        logOutput.textContent = data.lines.join('');
        logOutput.scrollTop = logOutput.scrollHeight;
      }
    } catch (e) {}
  }, 1000);
});
