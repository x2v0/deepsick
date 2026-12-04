// DeepSick UI (vanilla JS)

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

  // Отправка в чат
  const sendBtn = document.getElementById('send-btn');
  const chatInput = document.getElementById('chat-input');
  const chatMessages = document.getElementById('chat-messages');

  sendBtn.addEventListener('click', () => {
    const text = chatInput.value.trim();
    if (!text) return;
    chatMessages.innerHTML += `<div class="msg user"><b>Вы:</b> ${text}</div>`;
    chatInput.value = '';
    // TODO: Отправка на Go-сервер (POST /v1/chat/completions)
  });

  // Проверка статуса
  setInterval(async () => {
    try {
      const res = await fetch('/healthz');
      const status = document.getElementById('status');
      if (res.ok) {
        status.textContent = 'Online';
        status.className = 'status-online';
      } else {
        throw new Error('offline');
      }
    } catch (e) {
      const status = document.getElementById('status');
      status.textContent = 'Offline';
      status.className = 'status-offline';
    }
  }, 3000);
});
