// Модуль постов и комментариев

import * as api from '../api.js';
import { 
    setPosts, 
    getPosts, 
    setCategories, 
    getCategories,
    getCurrentUser,
} from '../state.js';
import { showNotification } from './notifications.js';

let currentView = 'feed'; // 'feed', 'my-posts', 'liked'
let selectedPostId = null;

// Рендер страницы постов
export async function renderPosts(view = 'feed') {
    currentView = view;
    selectedPostId = null;

    const app = document.getElementById('app');
    app.innerHTML = '<div class="loading">Loading...</div>';

    try {
        // Загружаем категории
        const categoriesResult = await api.getCategories();
        if (categoriesResult.ok) {
            setCategories(categoriesResult.data);
        }

        // Загружаем посты в зависимости от вида
        let postsResult;
        switch (view) {
            case 'my-posts':
                postsResult = await api.getMyPosts();
                break;
            case 'liked':
                postsResult = await api.getLikedPosts();
                break;
            case 'feed':
            default:
                postsResult = await api.getAllPosts();
                break;
        }

        if (!postsResult.ok) {
            app.innerHTML = `
                <div class="error-state">
                    <h2>Error loading posts</h2>
                    <p>${postsResult.error}</p>
                </div>
            `;
            return;
        }

        setPosts(postsResult.data || []);

        renderPostsPage();
    } catch (error) {
        console.error('Error loading posts:', error);
        app.innerHTML = `
            <div class="error-state">
                <h2>Loading error</h2>
                <p>${error.message}</p>
            </div>
        `;
    }
}

// Рендер страницы постов
function renderPostsPage() {
    const app = document.getElementById('app');
    const posts = getPosts();

    app.innerHTML = `
        <div class="posts-container">
            <div class="posts-header">
                <div class="posts-tabs">
                    <button class="tab-btn ${currentView === 'feed' ? 'active' : ''}" data-view="feed">
                        Posts
                    </button>
                    <button class="tab-btn ${currentView === 'my-posts' ? 'active' : ''}" data-view="my-posts">
                        My posts
                    </button>
                    <button class="tab-btn ${currentView === 'liked' ? 'active' : ''}" data-view="liked">
                        Liked
                    </button>
                </div>
                <button class="btn btn-primary" id="create-post-btn">+ Create a post</button>
            </div>

            <div class="posts-content">
                <div id="posts-list" class="posts-list">
                    ${posts.length > 0 
                        ? posts.map(post => createPostElement(post)).join('') 
                        : '<div class="empty-state"><p>No posts</p></div>'
                    }
                </div>
            </div>
        </div>
    `;

    // Обработчики вкладок
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const view = btn.getAttribute('data-view');
            renderPosts(view);
        });
    });

    // Обработчик кнопки создания поста
    const createBtn = document.getElementById('create-post-btn');
    if (createBtn) {
        createBtn.addEventListener('click', showCreatePostModal);
    }

    // Обработчики кликов по постам
    document.querySelectorAll('.post-card').forEach(card => {
        card.addEventListener('click', (e) => {
            if (!e.target.closest('.post-actions')) {
                const postId = parseInt(card.dataset.postId);
                showPostDetails(postId);
            }
        });
    });

    // Переключение "Читать далее" / "Свернуть"
    document.querySelectorAll('.read-more-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation(); // Чтобы не сработал клик по посту (открытие деталей)

            const postCard = btn.closest('.post-card');
            const preview = postCard.querySelector('.post-preview');
            const full = postCard.querySelector('.post-full');

            if (full.style.display === 'none' || full.style.display === '') {
                preview.style.display = 'none';
                full.style.display = 'block';
                // btn.textContent = 'Свернуть ↑';
            } else {
                preview.style.display = 'block';
                full.style.display = 'none';
                btn.textContent = 'Read more';
            }
        });
    });
}

// Создания поста
function createPostElement(post) {
    // Обрезаем текст до, например, 300 символов
    const maxLength = 200;
    const truncatedContent = post.content.length > maxLength 
        ? post.content.substring(0, maxLength) + '...' 
        : post.content;

    return `
        <div class="post-card" data-post-id="${post.id}">
            <div class="post-header">
                <div class="post-author">
                    <strong>${escapeHtml(post.user.nickname)}</strong>
                    <span class="post-date">${formatDate(post.created_at_str)}</span>
                </div>
            </div>
            <h3 class="post-title">${escapeHtml(post.title)}</h3>
            
            <!-- Обрезанный текст + "Читать далее" -->
            <div class="post-content preview">
                ${escapeHtml(truncatedContent)}
                ${post.content.length > maxLength ? '<span class="read-more">Read more →</span>' : ''}
            </div>

            <!-- Остальное: категории, лайки и т.д. -->
            <div class="post-footer">
                <!-- ... -->
            </div>
        </div>
    `;
}

// Показать детали поста
async function showPostDetails(postId) {
    selectedPostId = postId;
    const app = document.getElementById('app');

    app.innerHTML = '<div class="loading">Loading post...</div>';

    try {
        const result = await api.getPost(postId);

        if (!result.ok) {
            showNotification('Error loading post', 'error');
            renderPostsPage();
            return;
        }

        const post = result.data;
        renderPostDetails(post);
    } catch (error) {
        console.error('Error loading post:', error);
        showNotification('Loading error', 'error');
        renderPostsPage();
    }
}

// Рендер деталей поста
function renderPostDetails(post) {
    const app = document.getElementById('app');
    const currentUser = getCurrentUser();
    const categoriesStr = post.category && post.category.length > 0
        ? post.category.map(c => `<span class="category-tag">${escapeHtml(c.name)}</span>`).join('')
        : '';

    app.innerHTML = `
        <div class="post-details-container">
            <button class="btn btn-secondary" id="back-btn">← Back</button>
            
            <div class="post-details">
                <div class="post-header">
                    <div class="post-author">
                        <strong>${escapeHtml(post.user.nickname)}</strong>
                        <span class="post-date">${formatDate(post.created_at_str)}</span>
                    </div>
                </div>
                <h2 class="post-title">${escapeHtml(post.title)}</h2>
                <div class="post-content">${escapeHtml(post.content)}</div>
                ${categoriesStr ? `<div class="post-categories">${categoriesStr}</div>` : ''}
                <div class="post-actions">
                    <button class="reaction-btn ${post.reactions.like_status === 1 ? 'active' : ''}" 
                            data-post-id="${post.id}" 
                            data-reaction="like">
                        👍 ${post.reactions.likes_count || 0}
                    </button>
                    <button class="reaction-btn ${post.reactions.like_status === -1 ? 'active' : ''}" 
                            data-post-id="${post.id}" 
                            data-reaction="dislike">
                        👎 ${post.reactions.dislikes_count || 0}
                    </button>
                </div>
            </div>

            <div class="comments-section">
                <h3>Comments</h3>
                <div id="comments-list" class="comments-list">
                    ${post.comment && post.comment.length > 0
                        ? post.comment.map(comment => createCommentElement(comment)).join('')
                        : '<p class="text-muted">No comments</p>'
                    }
                </div>
                <div class="comment-form">
                    <textarea 
                        id="comment-input" 
                        class="form-input" 
                        placeholder="Write a comment..."
                        rows="3"
                    ></textarea>
                    <button class="btn btn-primary" id="submit-comment-btn">Send</button>
                </div>
            </div>
        </div>
    `;

    // Обработчик кнопки "Назад"
    const backBtn = document.getElementById('back-btn');
    if (backBtn) {
        backBtn.addEventListener('click', () => {
            renderPostsPage();
        });
    }

    // Обработчики реакций
    document.querySelectorAll('.reaction-btn').forEach(btn => {
        btn.addEventListener('click', async (e) => {
            e.stopPropagation();
            const postId = parseInt(btn.dataset.postId);
            const reaction = btn.dataset.reaction;
            await handleReaction(postId, reaction, 'post');
        });
    });

    // Обработчик отправки комментария
    const submitBtn = document.getElementById('submit-comment-btn');
    const commentInput = document.getElementById('comment-input');
    
    if (submitBtn && commentInput) {
        submitBtn.addEventListener('click', () => handleSubmitComment(post.id));
        commentInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter' && e.ctrlKey) {
                handleSubmitComment(post.id);
            }
        });
    }

    // Обработчики реакций на комментарии
    document.querySelectorAll('.comment-reaction-btn').forEach(btn => {
        btn.addEventListener('click', async (e) => {
            e.stopPropagation();
            const commentId = parseInt(btn.dataset.commentId);
            const reaction = btn.dataset.reaction;
            await handleReaction(commentId, reaction, 'comment');
        });
    });
}

// Создание элемента комментария
function createCommentElement(comment) {
    return `
        <div class="comment-item">
            <div class="comment-header">
                <strong>${escapeHtml(comment.user.nickname)}</strong>
                <span class="comment-date">${formatDate(comment.created_at_str)}</span>
            </div>
            <div class="comment-content">${escapeHtml(comment.content)}</div>
            <div class="comment-actions">
                <button class="comment-reaction-btn ${comment.reactions.like_status === 1 ? 'active' : ''}" 
                        data-comment-id="${comment.id}" 
                        data-reaction="like">
                    👍 ${comment.reactions.likes_count || 0}
                </button>
                <button class="comment-reaction-btn ${comment.reactions.like_status === -1 ? 'active' : ''}" 
                        data-comment-id="${comment.id}" 
                        data-reaction="dislike">
                    👎 ${comment.reactions.dislikes_count || 0}
                </button>
            </div>
        </div>
    `;
}

// Обработка реакции
async function handleReaction(targetId, reaction, type) {
    try {
        let result;
        if (type === 'post') {
            result = await api.setPostReaction(targetId, reaction);
        } else {
            result = await api.setCommentReaction(targetId, reaction);
        }

        if (result.ok) {
            // Перезагружаем пост для обновления реакций
            if (selectedPostId) {
                await showPostDetails(selectedPostId);
            } else {
                await renderPosts(currentView);
            }
        } else {
            showNotification(result.error || 'Error', 'error');
        }
    } catch (error) {
        console.error('Reaction error:', error);
        showNotification('Connection error', 'error');
    }
}

// Обработка отправки комментария
async function handleSubmitComment(postId) {
    const input = document.getElementById('comment-input');
    if (!input) return;

    const content = input.value.trim();
    if (!content) {
        showNotification('Enter your comment text', 'error');
        return;
    }

    try {
        const result = await api.createComment(postId, { content });

        if (result.ok) {
            input.value = '';
            showNotification('Comment added', 'success');
            // Перезагружаем пост
            await showPostDetails(postId);
        } else {
            showNotification(result.error || 'Error', 'error');
        }
    } catch (error) {
        console.error('Comment error:', error);
        showNotification('Connection error', 'error');
    }
}

// Показать модальное окно создания поста
function showCreatePostModal() {
    const categories = getCategories();
    
    const modal = document.createElement('div');
    modal.className = 'modal-overlay';
    modal.innerHTML = `
        <div class="modal-content">
            <div class="modal-header">
                <h2>Create a post</h2>
                <button class="modal-close" onclick="this.closest('.modal-overlay').remove()">×</button>
            </div>
            <form id="create-post-form" class="modal-body">
                <div class="form-group">
                    <label for="post-title">Title *</label>
                    <input 
                        type="text" 
                        id="post-title" 
                        class="form-input" 
                        placeholder="Post title"
                        required
                    >
                </div>
                <div class="form-group">
                    <label for="post-content">Content *</label>
                    <textarea 
                        id="post-content" 
                        class="form-input post-textarea" 
                        placeholder="Post text"
                        rows="6"
                        required
                    ></textarea>
                </div>
                <div class="form-group">
                    <label for="post-categories">Categories</label>
                    <div class="categories-checkboxes">
                        ${categories.map(cat => `
                            <label class="checkbox-label">
                                <input 
                                    type="checkbox" 
                                    name="categories" 
                                    value="${cat.id}"
                                >
                                ${escapeHtml(cat.name)}
                            </label>
                        `).join('')}
                    </div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" onclick="this.closest('.modal-overlay').remove()">
                        Cancel
                    </button>
                    <button type="submit" class="btn btn-primary">Create</button>
                </div>
            </form>
        </div>
    `;

    document.body.appendChild(modal);

    // Обработчик формы
    const form = document.getElementById('create-post-form');
    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const title = document.getElementById('post-title').value.trim();
        const content = document.getElementById('post-content').value.trim();
        const selectedCategories = Array.from(form.querySelectorAll('input[name="categories"]:checked'))
            .map(cb => ({ id: parseInt(cb.value) }));

        if (!title || !content) {
            showNotification('Please fill in all required fields', 'error');
            return;
        }

        const submitBtn = form.querySelector('button[type="submit"]');
        submitBtn.disabled = true;
        submitBtn.textContent = 'Creation...';

        try {
            const result = await api.createPost({
                title,
                content,
                category: selectedCategories,
            });

            if (result.ok) {
                showNotification('Post created!', 'success');
                modal.remove();
                await renderPosts(currentView);
            } else {
                showNotification(result.error || 'Error creating post', 'error');
            }
        } catch (error) {
            console.error('Create post error:', error);
            showNotification('Connection error', 'error');
        } finally {
            submitBtn.disabled = false;
            submitBtn.textContent = 'Create';
        }
    });
}

// Форматирование даты
function formatDate(dateStr) {
    if (!dateStr) return '';
    const date = new Date(dateStr);
    return date.toLocaleString('ru-RU', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

// Экранирование HTML
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

export default {
    renderPosts,
};

