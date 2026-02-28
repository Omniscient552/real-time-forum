// Главный файл приложения

import { initRouter, navigate, setUpdateNavbarFn } from './router.js';
import { getMe, logout } from './api.js';
import { setCurrentUser, clearAll } from './state.js';
import { connectWebSocket, disconnectWebSocket } from './ws.js';
import { showNotification } from './ui/notifications.js';

// Инициализация приложения
async function init() {
    console.log('🚀 Initializing app...');

    // Устанавливаем функцию обновления navbar для роутера
    setUpdateNavbarFn(updateNavbar);

    // Проверяем авторизацию
    await checkAuth();

    // Инициализируем роутер
    initRouter();

    // Обработчик кнопки выхода
    document.addEventListener('click', async (e) => {
        if (e.target.id === 'logout-btn') {
            await handleLogout();
        }
    });
}

// Проверка авторизации
async function checkAuth() {
    try {
        const result = await getMe();
        
        if (result.ok && result.data) {
            setCurrentUser(result.data);
            updateNavbar(result.data);
            
            // Подключаем WebSocket только если пользователь авторизован
            connectWebSocket();
        } else {
            // 401 - не авторизован, это нормально при первой загрузке
            if (result.status !== 401) {
                console.warn('Auth check failed:', result.error);
            }
            clearAll();
            hideNavbar();
        }
    } catch (error) {
        console.error('Auth check error:', error);
        clearAll();
        hideNavbar();
    }
}

// Обновление навбара
function updateNavbar(user) {
    const navbar = document.getElementById('navbar');
    const navUsername = document.getElementById('nav-username');
    
    if (navbar && navUsername) {
        navbar.style.display = 'block';
        navUsername.textContent = `👤 ${user.nickname}`;
    }
}

// Скрытие навбара
function hideNavbar() {
    const navbar = document.getElementById('navbar');
    if (navbar) {
        navbar.style.display = 'none';
    }
}

// Обработка выхода
async function handleLogout() {
    try {
        const result = await logout();
        
        if (result.ok) {
            clearAll();
            disconnectWebSocket();
            hideNavbar();
            showNotification('You have been logged out', 'success');
            navigate('login', false);
        } else {
            showNotification('Error exiting', 'error');
        }
    } catch (error) {
        console.error('Logout error:', error);
        showNotification('Error exiting', 'error');
    }
}

// Запуск приложения
init();

