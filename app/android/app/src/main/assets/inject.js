
(async function() {
    if (window._dsInjected) return;
    window._dsInjected = true;

    // 1. Перехват токена
    let lastToken = '';
    setInterval(() => {
        const token = localStorage.getItem('userToken');
        if (token && token.length > 10 && token !== lastToken) {
            lastToken = token;
            if (window.AndroidBridge) {
                window.AndroidBridge.onTokenExtracted(token, document.cookie);
                window.AndroidBridge.onLoginSuccess();
            }
        }
    }, 2000);

    // 2. Цикл опроса задач от Go-сервера
    setInterval(async () => {
        if (!window.AndroidBridge) return;
        try {
            const res = await fetch('http://127.0.0.1:8333/api/pending');
            const data = await res.json();
            if (data && data.prompt) {
                window.AndroidBridge.onLog('Got prompt: ' + data.prompt.substring(0, 20) + '...');
                
                // Фейковый ответ для проверки трубы
                const fakeResponse = "Это тестовый ответ из WebView. Вы спросили: " + data.prompt;
                const words = fakeResponse.split(' ');
                for (let i = 0; i < words.length; i++) {
                    await fetch('http://127.0.0.1:8333/api/chunk', {
                        method: 'POST',
                        headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify({text: words[i] + ' ', done: false})
                    });
                    await new Promise(r => setTimeout(r, 50));
                }
                await fetch('http://127.0.0.1:8333/api/chunk', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({text: '', done: true})
                });
            }
        } catch(e) {}
    }, 2000);
})();
