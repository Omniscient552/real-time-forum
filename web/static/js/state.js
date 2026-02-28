// Управление состоянием приложения

let currentUser = null;
let users = [];
let selectedChatUser = null;
let messages = {}; // { userId: [messages] }
let posts = [];
let categories = [];
let webSocket = null;

// === НЕПРОЧИТАННЫЕ СООБЩЕНИЯ ===
let unreadCounts = {}; // { userId: count } — количество непрочитанных от конкретного пользователя

export function incrementUnread(userId) {
    unreadCounts[userId] = (unreadCounts[userId] || 0) + 1;
}

export function clearUnread(userId) {
    delete unreadCounts[userId];
}

export function getUnreadCount(userId) {
    return unreadCounts[userId] || 0;
}

export function hasAnyUnread() {
    return Object.keys(unreadCounts).length > 0;
}

// ==================== USER ====================

export function setCurrentUser(user) {
    currentUser = user;
}

export function getCurrentUser() {
    return currentUser;
}

// ==================== USERS ====================

export function setUsers(newUsers) {
    users = newUsers;
}

export function getUsers() {
    return users;
}

// ==================== CHAT ====================

export function setSelectedChatUser(user) {
    selectedChatUser = user;
}

export function getSelectedChatUser() {
    return selectedChatUser;
}

// ==================== MESSAGES ====================

export function setMessages(userId, messageList) {
    messages[userId] = messageList;
}

export function getMessages(userId) {
    return messages[userId] || [];
}

export function addMessage(userId, message) {
    if (!messages[userId]) {
        messages[userId] = [];
    }
    
    // Проверяем, нет ли уже такого сообщения (по ID)
    const exists = messages[userId].some(m => m.id === message.id);
    if (!exists) {
        messages[userId].push(message);
        // Сортируем по времени
        messages[userId].sort((a, b) => {
            const timeA = new Date(a.created_at || a.created_at_str || 0);
            const timeB = new Date(b.created_at || b.created_at_str || 0);
            return timeA - timeB;
        });
    }
}

// ==================== POSTS ====================

export function setPosts(newPosts) {
    posts = newPosts;
}

export function getPosts() {
    return posts;
}

// ==================== CATEGORIES ====================

export function setCategories(newCategories) {
    categories = newCategories;
}

export function getCategories() {
    return categories;
}

// ==================== WEBSOCKET ====================

export function setWebSocket(ws) {
    webSocket = ws;
}

export function getWebSocket() {
    return webSocket;
}

// ==================== CLEAR ALL ====================

export function clearAll() {
    currentUser = null;
    users = [];
    selectedChatUser = null;
    messages = {};
    posts = [];
    categories = [];
    webSocket = null;
}

