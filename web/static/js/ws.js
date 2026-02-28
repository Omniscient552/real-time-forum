// WebSocket модуль для реального времени
import { setWebSocket, getWebSocket, setUsers} from './state.js';
import { showNotification } from './ui/notifications.js';
import { getCurrentRoute } from './router.js';
import { renderUserList, handleIncomingMessage } from './ui/chat.js';

let reconnectTimeout = null;
let messageHandlers = [];

// Подключение к WebSocket
export function connectWebSocket() {
    // Используем getWebSocket() вместо локальной переменной
    let ws = getWebSocket();
    
    if (ws && ws.readyState === WebSocket.OPEN) {
        console.log('✅ WebSocket already connected');
        return;
    }

    // Закрываем предыдущее соединение если оно есть
    if (ws) {
        try {
            ws.close();
        } catch (e) {
            // Игнорируем ошибки закрытия
        }
        setWebSocket(null);
    }

    // Правильный протокол для WebSocket
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws/chat`;
    
    console.log('🔌 Connecting to WebSocket:', wsUrl);

    try {
        ws = new WebSocket(wsUrl);

        ws.onopen = () => {
            console.log('✅ WebSocket connected');
            setWebSocket(ws);
            if (reconnectTimeout) {
                clearTimeout(reconnectTimeout);
                reconnectTimeout = null;
            }
            showNotification('Connected to chat', 'success');
            
            messageUnsubscribe = onMessage(handleIncomingMessage);
            console.log('📡 Global message handler registered (works on all pages)');
        };

        ws.onclose = (event) => {
            console.log('❌ WebSocket closed:', event.reason);
            setWebSocket(null);
            showNotification('Chat connection lost. Reconnecting...', 'warning');
            
            // Реконнект с экспоненциальной задержкой
            const delay = Math.min(1000 * Math.pow(2, attempt || 0), 30000);
            reconnectTimeout = setTimeout(() => connectWebSocket(), delay);
        };

        ws.onerror = (error) => {
            console.error('❌ WebSocket error:', error);
            showNotification('Chat connection error', 'error');
        };

        ws.onmessage = (event) => {
            console.log('📨 Received WebSocket message:', event.data);
            
            try {
                const data = JSON.parse(event.data);

                // Если это массив — обновление списка пользователей
                if (Array.isArray(data)) {
                    console.log('User list update via WS');

                    // Извлекаем только поле user из каждого элемента
                    const plainUsers = data.map(item => item.user);

                    setUsers(plainUsers);
                    
                    // Если мы на странице чата — обновляем список
                    if (getCurrentRoute() === 'chat') {
                        renderUserList();
                    }
                    return;
                }

                if (data.type === 'typing') {
                    // Передаём событие typing в обработчики (chat.js)
                    messageHandlers.forEach(handler => handler(data));
                    return;
                }
                
                // Обработка сообщений
                if (data.id && data.content && (data.sender_id !== undefined || data.sender)) {
                    console.log('📩 New incoming message via WS:', data);
                    
                    // Передаём сообщение в handlers (chat.js)
                    messageHandlers.forEach(handler => handler(data));
                    return;
                }
                

            } catch (error) {
                console.error('❌ WebSocket parse error:', error);
            }
        };

    } catch (error) {
        console.error('❌ Failed to create WebSocket:', error);
        showNotification('Failed to connect to chat', 'error');
    }
}

// Отключение WebSocket
export function disconnectWebSocket() {
    const ws = getWebSocket();
    if (ws) {
        ws.close();
        setWebSocket(null);
    }
    
    if (reconnectTimeout) {
        clearTimeout(reconnectTimeout);
        reconnectTimeout = null;
    }
    
    messageHandlers = [];
}

// Отправка сообщения
export function sendMessage(recipientId, content) {
    const currentWs = getWebSocket(); // Берем из state
    
    console.log('📤 Attempting to send message:', { recipientId, content });
    console.log('WebSocket state:', currentWs ? currentWs.readyState : 'null');
    
    if (!currentWs) {
        console.error('❌ WebSocket not initialized');
        showNotification('WebSocket not connected. Please refresh the page.', 'error');
        return false;
    }
    
    if (currentWs.readyState !== WebSocket.OPEN) {
        console.error('❌ WebSocket not connected, state:', currentWs.readyState);
        
        // Более детальная информация о состоянии
        const stateNames = {
            [WebSocket.CONNECTING]: 'CONNECTING',
            [WebSocket.OPEN]: 'OPEN',
            [WebSocket.CLOSING]: 'CLOSING',
            [WebSocket.CLOSED]: 'CLOSED'
        };
        console.error('WebSocket state name:', stateNames[currentWs.readyState]);
        
        showNotification('Cannot send message. Connection lost. Reconnecting...', 'error');
        
        // Попытка переподключения
        connectWebSocket();
        return false;
    }

    // Валидация перед отправкой
    if (!recipientId || !content || content.trim().length === 0) {
        console.error('❌ Invalid message data');
        showNotification('Invalid message data', 'error');
        return false;
    }

    const message = {
        recipient_id: recipientId,
        content: content.trim(),
    };

    try {
        const messageStr = JSON.stringify(message);
        
        // Проверяем размер сообщения (максимум 2048 байт)
        const messageSize = new Blob([messageStr]).size;
        if (messageSize > 2048) {
            console.error('❌ Message too large:', messageSize);
            showNotification('Message is too large', 'error');
            return false;
        }
        
        currentWs.send(messageStr);
        console.log('✅ Message sent via WebSocket:', messageStr);
        return true;
    } catch (error) {
        console.error('❌ Failed to send message:', error);
        showNotification('Failed to send message', 'error');
        return false;
    }
}

// Регистрация обработчика новых сообщений
export function onMessage(handler) {
    messageHandlers.push(handler);
    
    // Возвращаем функцию для отписки
    return () => {
        messageHandlers = messageHandlers.filter(h => h !== handler);
    };
}

// Проверка подключения
export function isConnected() {
    const ws = getWebSocket();
    return ws && ws.readyState === WebSocket.OPEN;
}

export default {
    connectWebSocket,
    disconnectWebSocket,
    sendMessage,
    onMessage,
    isConnected,
};