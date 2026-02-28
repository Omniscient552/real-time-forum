// API модуль для работы с бэкендом

const API_BASE = '/api';

// Вспомогательная функция для выполнения запросов
async function request(url, options = {}) {
    const response = await fetch(`${API_BASE}${url}`, {
        ...options,
        headers: {
            'Content-Type': 'application/json',
            ...options.headers,
        },
        credentials: 'include', // Важно для cookies
    });

    const data = await response.json().catch(() => ({}));

    if (!response.ok) {
        return {
            ok: false,
            error: data.error || `HTTP ${response.status}`,
            status: response.status,
        };
    }

    return {
        ok: true,
        data,
        status: response.status,
    };
}

// ==================== AUTH ====================

// Регистрация
export async function register(userData) {
    return request('/register', {
        method: 'POST',
        body: JSON.stringify(userData),
    });
}

// Логин
export async function login(loginData) {
    return request('/login', {
        method: 'POST',
        body: JSON.stringify(loginData),
    });
}

// Логаут
export async function logout() {
    return request('/logout', {
        method: 'POST',
    });
}

// Получить текущего пользователя
export async function getMe() {
    return request('/me', {
        method: 'GET',
    });
}

// ==================== USERS ====================

// Получить всех пользователей
export async function getAllUsers() {
    return request('/users', {
        method: 'GET',
    });
}

// ==================== POSTS ====================

// Создать пост
export async function createPost(postData) {
    return request('/posts', {
        method: 'POST',
        body: JSON.stringify(postData),
    });
}

// Получить все посты (feed)
export async function getAllPosts() {
    return request('/posts', {
        method: 'GET',
    });
}

// Получить пост по ID
export async function getPost(postId) {
    return request(`/posts/${postId}`, {
        method: 'GET',
    });
}

// Получить мои посты
export async function getMyPosts() {
    return request('/me/posts', {
        method: 'GET',
    });
}

// Получить понравившиеся посты
export async function getLikedPosts() {
    return request('/me/liked', {
        method: 'GET',
    });
}

// ==================== CATEGORIES ====================

// Получить все категории
export async function getCategories() {
    return request('/categories', {
        method: 'GET',
    });
}

// ==================== COMMENTS ====================

// Создать комментарий
export async function createComment(postId, commentData) {
    return request(`/posts/${postId}/comments`, {
        method: 'POST',
        body: JSON.stringify(commentData),
    });
}

// ==================== REACTIONS ====================

// Установить реакцию на пост
export async function setPostReaction(postId, reaction) {
    return request(`/posts/${postId}/reaction`, {
        method: 'POST',
        body: JSON.stringify({
            target_type: 'post',
            reaction: reaction, // 'like' или 'dislike'
        }),
    });
}

// Установить реакцию на комментарий
export async function setCommentReaction(commentId, reaction) {
    return request(`/comments/${commentId}/reaction`, {
        method: 'POST',
        body: JSON.stringify({
            target_type: 'comment',
            reaction: reaction, // 'like' или 'dislike'
        }),
    });
}

// ==================== MESSAGES ====================

// Получить историю сообщений с пользователем
export async function getMessageHistory(userId, offset = 0) {
    return request(`/messages/${userId}?offset=${offset}`, {
        method: 'GET',
    });
}

export default {
    register,
    login,
    logout,
    getMe,
    getAllUsers,
    createPost,
    getAllPosts,
    getPost,
    getMyPosts,
    getLikedPosts,
    getCategories,
    createComment,
    setPostReaction,
    setCommentReaction,
    getMessageHistory,
};

