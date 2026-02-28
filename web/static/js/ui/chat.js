// Страница чата
import * as api from '../api.js';
import { sendMessage } from '../ws.js';
import { showNotification } from './notifications.js';
import { 
    getCurrentUser, 
    setUsers, 
    getUsers, 
    setSelectedChatUser, 
    getSelectedChatUser,
    getMessages,
    setMessages,
    addMessage,
    getUnreadCount,
    clearUnread,
    hasAnyUnread,
    incrementUnread, 
    getWebSocket
} from '../state.js';

let olderThan = 0;
let isLoadingMore = false;
let scrollThrottleTimer = null;

// Рендер чата
export async function renderChat() {
    const app = document.getElementById('app');
    
    app.innerHTML = '<div class="loading">Loading chat...</div>';

    const result = await api.getAllUsers();

    if (!result.ok) {
        app.innerHTML = `
            <div class="empty-state">
                <h2>Failed to load users</h2>
                <p>${result.error || 'Unknown error'}</p>
            </div>
        `;
        return;
    }

    const plainUsers = (result.data || []).map(item => item.user);
    
    setUsers(plainUsers)

    app.innerHTML = `
        <div class="chat-container">
            <!-- Боковая панель с пользователями -->
            <div class="users-sidebar">
                <h2 class="users-title">Users</h2>
                <div id="users-list"></div>
            </div>

            <!-- Главная область чата -->
            <div class="chat-main">
                <div id="chat-content">
                    <div class="empty-state">
                        <h2>Select a user to start chatting</h2>
                    </div>
                </div>
            </div>
        </div>
    `;

    // Первичный рендер списка пользователей
    renderUserList();
    updateChatNavBadge();

    // Настраиваем обработчик клика вне чата
    setupChatClickOutside();
}

// Закрытие чата при клике вне активной области
function setupChatClickOutside() {
    // Удаляем предыдущий обработчик, чтобы не навешивать несколько раз
    if (window.chatClickOutsideHandler) {
        document.removeEventListener('click', window.chatClickOutsideHandler);
    }

    window.chatClickOutsideHandler = (e) => {
        const chatContainer = document.querySelector('.chat-container');
        if (!chatContainer) return;

        const selectedUser = getSelectedChatUser();
        if (!selectedUser) return; // Чат уже закрыт — ничего не делаем

        const clickedOnUserItem = e.target.closest('.user-item');
        const clickedInsideChatMain = e.target.closest('.chat-main');

        // Если кликнули на конкретного пользователя — не закрываем (позволяем selectUser сработать)
        if (clickedOnUserItem) {
            return;
        }

        // Если кликнули внутри основной области чата (сообщения, инпут) — не закрываем
        if (clickedInsideChatMain) {
            return;
        }

        // Если клик внутри .chat-container, но не в .chat-main и не на .user-item
        // → это клик по sidebar (заголовок, пустое место)
        const clickedInsideContainer = chatContainer.contains(e.target);
        if (clickedInsideContainer) {
            closeChat();
            return;
        }

        // Если клик вообще вне .chat-container (на посты, навбар и т.д.)
        closeChat();
    };

    document.addEventListener('click', window.chatClickOutsideHandler);
}

// Вспомогательная функция закрытия чата
function closeChat() {
    setSelectedChatUser(null);

    document.querySelectorAll('.user-item').forEach(item => {
        item.classList.remove('active');
    });

    const chatContent = document.getElementById('chat-content');
    if (chatContent) {
        chatContent.innerHTML = `
            <div class="empty-state">
                <h2>Select a user to start chatting</h2>
            </div>
        `;
    }

    console.log('Chat closed by click outside');
}
// Рендер списка пользователей 
export function renderUserList() {
    const usersList = document.getElementById('users-list');

    if (!usersList) {
        setTimeout(renderUserList, 100);
        return;
    }

    const users = getUsers();

    if (!users || users.length === 0) {
        usersList.innerHTML = '<p class="text-center" style="color: var(--text-muted);">No users available</p>';
        return;
    }

    const selectedUser = getSelectedChatUser();
    const activeUserId = selectedUser ? selectedUser.id : null;

    usersList.innerHTML = users.map(user => createUserItem(user)).join('');

    // Активный чат
    if (activeUserId) {
        const activeItem = usersList.querySelector(`[data-user-id="${activeUserId}"]`);
        if (activeItem) {
            activeItem.classList.add('active');
        }
    }

    // Добавляем обработчики кликов
    const userItems = usersList.querySelectorAll('.user-item');
    userItems.forEach(item => {
        const isOnline = item.dataset.online === 'true';
        
        if (isOnline) {
            item.addEventListener('click', () => {
                const userId = parseInt(item.dataset.userId);
                selectUser(userId);
            });
        } else {
            item.addEventListener('click', () => {
                showNotification('This user is offline. You can only chat with online users.', 'error');
            });
        }
    });
}

// Создание элемента пользователя
function createUserItem(user) {
    const unreadCount = getUnreadCount(user.id);
    const badge = unreadCount > 0 
        ? `<span class="unread-badge-small">${unreadCount > 9 ? '9+' : unreadCount}</span>`
        : '';

    const statusClass = user.is_online ? 'online' : '';
    const userStatus = user.is_online ? 'Online' : `Offline`;
    const disabledClass = user.is_online ? '' : 'disabled';
    const cursorStyle = user.is_online ? 'cursor: pointer;' : 'cursor: not-allowed; opacity: 0.6;';

    return `
        <div class="user-item ${disabledClass}" data-user-id="${user.id}" data-online="${user.is_online}" style="${cursorStyle}">
            <div class="user-status ${statusClass}"></div>
            <div class="user-info">
                <div class="user-nickname">
                    ${escapeHtml(user.nickname)}
                    ${badge}
                </div>
                <div class="online-offline">${userStatus}</div>
            </div>
        </div>
    `;
}

// Выбор пользователя для чата
async function selectUser(userId) {
    const users = getUsers();
    const user = users.find(u => u.id === userId);
    
    if (!user) return;

    // Устанавливаем выбранного пользователя
    setSelectedChatUser(user);

    // Сбрасываем счётчик непрочитанных сообщений для этого пользователя
    clearUnread(userId);

    // Обновляем бейдж в навбаре (красная точка рядом с "Chat")
    updateChatNavBadge();

    // Перерендериваем список пользователей (уберётся красная точка рядом с ником)
    renderUserList();

    olderThan = 0;
    isLoadingMore = false;

    // Обновляем активный элемент в списке
    document.querySelectorAll('.user-item').forEach(item => {
        item.classList.remove('active');
        if (parseInt(item.dataset.userId) === userId) {
            item.classList.add('active');
        }
    });

    // Загружаем историю сообщений
    await loadMessages(userId, 0);

    // Рендерим интерфейс чата
    renderChatInterface(user);
}

// Загрузка сообщений
async function loadMessages(userId, offset = 0) {
    const result = await api.getMessageHistory(userId, offset);

    if (result.ok) {
        let messages = result.data || [];
        
        // Сообщения с бэкенда идут DESC (от новых к старым)
        // Разворачиваем их, чтобы старые были в начале массива
        messages = messages.reverse();
        
        console.log(`📥 Loaded ${messages.length} messages, offset: ${offset}`);
        
        if (offset === 0) {
            // Первая загрузка - заменяем все сообщения
            setMessages(userId, messages);
            console.log('✅ Initial messages set');
        } else {
            // Подгрузка старых - добавляем В НАЧАЛО массива
            const existingMessages = getMessages(userId);
            setMessages(userId, [...messages, ...existingMessages]);
            console.log('✅ Old messages prepended');
        }

        return messages.length;
    } else {
        return 0;
    }
}

// Рендер интерфейса чата
function renderChatInterface(user) {
    const chatContent = document.getElementById('chat-content');
    const currentUser = getCurrentUser();
    const messages = getMessages(user.id);

    chatContent.innerHTML = `
        <div class="chat-header">
            <div>
                <h2 class="chat-title">${escapeHtml(user.nickname)}</h2>
                <div id="typing-status" class="typing-status" style="display: none;">
                    ${user.nickname} typing<span class="typing-dots"></span>

                </div>
            </div>
        </div>

        <div class="chat-messages" id="chat-messages">
            ${messages.length ? messages.map(msg => createMessageElement(msg, currentUser.id)).join('') : ''}
        </div>

        <div class="chat-input-container">
            <input 
                type="text" 
                id="message-input" 
                class="chat-input" 
                placeholder="Type a message..."
                maxlength="200"
            >
            <button id="send-btn" class="btn btn-primary">Send</button>
        </div>
    `;

    // Прокручиваем вниз
    scrollToBottom();

    // Обработчик отправки сообщения
    const sendBtn = document.getElementById('send-btn');
    const messageInput = document.getElementById('message-input');

    sendBtn.addEventListener('click', () => handleSendMessage(user.id));
    messageInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            handleSendMessage(user.id);
        }
    });

    // Обработчик скролла для подгрузки старых сообщений
    const messagesContainer = document.getElementById('chat-messages');
    messagesContainer.addEventListener('scroll', throttle(() => handleScroll(user.id), 300));

    initTypingDetection();

    setTimeout(() => {
        messageInput.focus();
        console.log('Input focused after opening chat');
    }, 100); // небольшая задержка, чтобы DOM успел обновится
}

// В chat.js — новые переменные и функции для typing

let typingStopTimer = null;
let isTypingActive = false;
const TYPING_PAUSE = 1000; // 2 секунды паузы до остановки (можно уменьшить до 1000 для быстрого исчезновения)

// Отправка typing-статуса
function sendTyping(isTyping) {
    const selected = getSelectedChatUser();
    if (!selected) return;

    const ws = getWebSocket();
    if (!ws || ws.readyState !== WebSocket.OPEN) return;

    ws.send(JSON.stringify({
        type: 'typing',
        recipient_id: selected.id,
        is_typing: isTyping
    }));

    console.log('Typing status sent:', isTyping ? 'true' : 'false');
}

// Инициализация отслеживания ввода
function initTypingDetection() {
    const input = document.getElementById('message-input');
    if (!input) return;

    input.addEventListener('input', () => {
        if (input.value.trim() === '') {
            // Поле пустое — останавливаем индикатор
            if (isTypingActive) {
                isTypingActive = false;
                sendTyping(false);
                clearTimeout(typingStopTimer);
            }
            return;
        }

        // Если не печатает — отправляем true мгновенно
        if (!isTypingActive) {
            isTypingActive = true;
            sendTyping(true);
        }

        // Перезапускаем таймер остановки
        clearTimeout(typingStopTimer);
        typingStopTimer = setTimeout(() => {
            if (isTypingActive) {
                isTypingActive = false;
                sendTyping(false);
            }
        }, TYPING_PAUSE);
    });

    // Потеря фокуса — останавливаем
    input.addEventListener('blur', () => {
        if (isTypingActive) {
            isTypingActive = false;
            sendTyping(false);
            clearTimeout(typingStopTimer);
        }
    });
}

// Создание элемента сообщения
function createMessageElement(message, currentUserId) {
    const isSent = message.sender_id === currentUserId;
    const className = isSent ? 'sent' : 'received';
    
    return `
        <div class="message ${className}" data-message-id="${message.id}">
            <div class="message-user">${escapeHtml(message.sender)}</div>
            <div class="message-content">${escapeHtml(message.content)}</div>
            <div class="message-time">${message.created_at_str || ''}</div>
        </div>
    `;
}

// Обработчик отправки сообщения
function handleSendMessage(recipientId) {
    const input = document.getElementById('message-input');
    if (!input) return;
    
    const content = input.value.trim();

    if (!content) {
        showNotification('Please type a message', 'error');
        return;
    }

    const contentLength = Array.from(content).length;
    if (contentLength > 200) {
        showNotification('Message is too long (max 200 characters)', 'error');
        return;
    }

    console.log('📤 Sending message to user:', recipientId);
    
    const success = sendMessage(recipientId, content);

    if (success) {
        input.value = '';
        console.log('✅ Message sent, waiting for server echo...');

        // Фокус возвращается в поле ввода сразу после отправки
        setTimeout(() => {
            input.focus();
            console.log('🔍 Input focused after sending message');
        }, 50);
    } else {
        console.log('❌ Failed to send message');
        showNotification('Failed to send message. Please check your connection.', 'error');
    }
}

// Обработчик входящих сообщений
export function handleIncomingMessage(message) {
    console.log('📩 Handling incoming message:', message);
    
    // 1. Обновление списка пользователей
    if (Array.isArray(message)) {
        console.log('📋 Received updated user list via WebSocket');
        const plainUsers = message.map(item => item.user);
        setUsers(plainUsers);
        renderUserList();
        updateChatNavBadge(); // обновляем бейдж
        return;
    }

    const selectedUser = getSelectedChatUser();

    if (message.type === 'typing') {
        const isFromCurrent = selectedUser && selectedUser.id === message.sender_id;
        if (isFromCurrent) {
            const statusEl = document.getElementById('typing-status');
            if (statusEl) {
                statusEl.style.display = message.is_typing ? 'block' : 'none';
            }
        }
        return;
    }
    
    const currentUser = getCurrentUser();
    if (!currentUser) return;
    
    const senderId = message.sender_id === currentUser.id 
        ? message.recipient_id 
        : message.sender_id;
    const isMyMessage = senderId === currentUser.id;
    const isFromCurrentChat = selectedUser && selectedUser.id === senderId;

    // Добавляем сообщение в историю
    addMessage(senderId, message);

    // Если чат с отправителем открыт — считаем всё прочитанным
    if (isFromCurrentChat) {
        clearUnread(senderId);
        renderChatInterface(selectedUser);
        scrollToBottom();
        updateChatNavBadge();
        return;
    }

    // Если это МОЁ сообщение (эхо от сервера) — ничего не показываем
    if (isMyMessage) {
        return;
    }

    // Теперь точно: новое сообщение от другого пользователя, чат не открыт
    incrementUnread(senderId);

    // Спливающее уведомление
    const preview = message.content.substring(0, 50) + (message.content.length > 50 ? '...' : '');
    showNotification(`New message from ${escapeHtml(message.sender)}: ${preview}`, 'info');

    // Обновляем список и бейдж
    renderUserList();
    updateChatNavBadge();
}

// Обработчик скролла (для подгрузки старых сообщений)
function handleScroll(userId) {
    const messagesContainer = document.getElementById('chat-messages');
    
    // Проверяем, достигли ли верха
    if (messagesContainer.scrollTop === 0 && !isLoadingMore) {
        loadMoreMessages(userId);
    }
}

// Подгрузка старых сообщений
async function loadMoreMessages(userId) {
    isLoadingMore = true;
    
    const messagesContainer = document.getElementById('chat-messages');
    if (!messagesContainer) {
        isLoadingMore = false;
        return;
    }

    // Сохраняем текущую высоту и позицию скролла
    const oldScrollHeight = messagesContainer.scrollHeight;
    const oldScrollTop = messagesContainer.scrollTop;

    // Определяем ID самого старого сообщения
    const currentMessages = getMessages(userId);
    if (currentMessages.length === 0) {
        isLoadingMore = false;
        return;
    }
    olderThan = currentMessages[0].id;

    console.log('📜 Loading more messages older than:', olderThan);

    const loadedCount = await loadMessages(userId, olderThan);

    if (loadedCount > 0) {
        // Берём только новые подгруженные сообщения (они в начале массива)
        const allMessages = getMessages(userId);
        const newOldMessages = allMessages.slice(0, loadedCount);

        // Создаём фрагмент для добавления сверху
        const fragment = document.createDocumentFragment();
        newOldMessages.forEach(msg => {
            const msgEl = document.createElement('div');
            msgEl.className = 'message ' + (msg.sender_id === getCurrentUser().id ? 'sent' : 'received');
            msgEl.setAttribute('data-message-id', msg.id);
            msgEl.innerHTML = `
                <div class="message-user">${escapeHtml(msg.sender)}</div>
                <div class="message-content">${escapeHtml(msg.content)}</div>
                <div class="message-time">${msg.created_at_str || ''}</div>
            `;
            fragment.appendChild(msgEl);
        });

        // Добавляем сверху
        messagesContainer.prepend(fragment);

        // Восстанавливаем позицию скролла
        const newScrollHeight = messagesContainer.scrollHeight;
        messagesContainer.scrollTop = oldScrollTop + (newScrollHeight - oldScrollHeight);

        console.log('✅ Old messages loaded and prepended, scroll preserved');
    } else {
        console.log('ℹ️ No more messages to load');
    }

    isLoadingMore = false;
}
// Прокрутка вниз
function scrollToBottom() {
    setTimeout(() => {
        const messagesContainer = document.getElementById('chat-messages');
        if (messagesContainer) {
            messagesContainer.scrollTop = messagesContainer.scrollHeight;
        }
    }, 100);
}

// Throttle функция
function throttle(func, delay) {
    return function(...args) {
        if (scrollThrottleTimer) {
            return;
        }
        
        scrollThrottleTimer = setTimeout(() => {
            func.apply(this, args);
            scrollThrottleTimer = null;
        }, delay);
    };
}

// Экранирование HTML
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function updateChatNavBadge() {
    const badge = document.getElementById('chat-unread-badge');
    if (!badge) return;

    badge.style.display = hasAnyUnread() ? 'inline-block' : 'none';
}

export default {
    renderChat,
};