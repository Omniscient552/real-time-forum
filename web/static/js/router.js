// Роутер для SPA

import { getCurrentUser, setSelectedChatUser } from './state.js';
import { renderLogin } from './ui/auth.js';
import { renderPosts } from './ui/posts.js';
import { renderChat } from './ui/chat.js';

// Функция для обновления navbar (будет установлена из app.js)
let updateNavbarFn = null;
export function setUpdateNavbarFn(fn) {
    updateNavbarFn = fn;
}

let currentRoute = '';

// Инициализация роутера
export function initRouter() {
    // Обработка кликов по ссылкам
    document.addEventListener('click', (e) => {
        const link = e.target.closest('[data-route]');
        if (link) {
            e.preventDefault();
            const route = link.getAttribute('data-route');
            navigate(route);
        }
    });

    // Обработка кнопки "Назад" в браузере
    window.addEventListener('popstate', () => {
        const route = window.location.pathname || '/';
        navigate(route, false);
    });

    // Первоначальная загрузка
    const initialRoute = window.location.pathname || '/';
    navigate(initialRoute, false);
}

// Навигация
export async function navigate(route, pushState = true) {
    if (pushState) {
        history.pushState({}, '', route);
    }

    currentRoute = route.replace('/', '');

    // Сбрасываем состояние чата, если уходим со страницы чата
    if (currentRoute !== 'chat') {
        setSelectedChatUser(null);
        console.log('🔄 Left chat page → reset selected user');
    }

    // Убираем начальный слэш
    if (route.startsWith('/')) {
        route = route.slice(1);
    }

    // Если пустой маршрут, проверяем авторизацию
    if (route === '' || route === '/') {
        const user = getCurrentUser();
        if (user) {
            route = 'posts';
        } else {
            route = 'login';
        }
    }

    currentRoute = route;

    if (pushState) {
        window.history.pushState({}, '', `/${route}`);
    }

    // Проверяем авторизацию для защищенных маршрутов
    const user = getCurrentUser();
    const protectedRoutes = ['posts', 'chat'];
    
    if (protectedRoutes.includes(route) && !user) {
        route = 'login';
    }

    // Обновляем navbar если пользователь авторизован
    if (updateNavbarFn && user) {
        updateNavbarFn(user);
    }

    // Рендерим нужную страницу
    try {
        switch (route) {
            case 'login':
            case 'register':
                await renderLogin(route);
                break;
            case 'posts':
                await renderPosts();
                break;
            case 'chat':
                await renderChat();
                break;
            default:
                // 404 - редирект на главную
                navigate('posts', false);
                break;
        }
    } catch (error) {
        console.error('Router error:', error);
        const app = document.getElementById('app');
        app.innerHTML = `
            <div class="error-state">
                <h2>Page loading error</h2>
                <p>${error.message}</p>
                <button class="btn btn-primary" onclick="location.reload()">Reboot</button>
            </div>
        `;
    }
}

export function getCurrentRoute() {
    return currentRoute;
}

