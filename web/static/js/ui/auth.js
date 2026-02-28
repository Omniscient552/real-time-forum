// Модуль авторизации и регистрации

import { register, login, getMe } from '../api.js';
import { setCurrentUser } from '../state.js';
import { navigate } from '../router.js';
import { connectWebSocket } from '../ws.js';
import { showNotification } from './notifications.js';

// Рендер страницы логина/регистрации
export async function renderLogin(mode = 'login') {
    const app = document.getElementById('app');
    const navbar = document.getElementById('navbar');
    
    if (navbar) {
        navbar.style.display = 'none';
    }

    app.innerHTML = `
        <div class="auth-container">
            <div class="auth-card">
                <div class="auth-header">
                    <h1>Real-Time Forum</h1>
                    <div class="auth-tabs">
                        <button class="auth-tab ${mode === 'login' ? 'active' : ''}" data-mode="login">
                            Sign in
                        </button>
                        <button class="auth-tab ${mode === 'register' ? 'active' : ''}" data-mode="register">
                            Sign up
                        </button>
                    </div>
                </div>

                <div class="auth-content">
                    ${mode === 'login' ? renderLoginForm() : renderRegisterForm()}
                </div>
            </div>
        </div>
    `;

    // Обработчики переключения вкладок
    document.querySelectorAll('.auth-tab').forEach(tab => {
        tab.addEventListener('click', () => {
            const newMode = tab.getAttribute('data-mode');
            renderLogin(newMode);
        });
    });

    // Обработчики форм
    if (mode === 'login') {
        setupLoginForm();
    } else {
        setupRegisterForm();
    }
}

// Форма логина
function renderLoginForm() {
    return `
        <form id="login-form" class="auth-form">
            <div class="form-group">
                <label for="login-input">Nickname or Email</label>
                <input 
                    type="text" 
                    id="login-input" 
                    class="form-input" 
                    placeholder="Enter your nickname or email"
                    required
                >
            </div>
            <div class="form-group">
                <label for="password-input">Password</label>
                <input 
                    type="password" 
                    id="password-input" 
                    class="form-input" 
                    placeholder="Enter your password"
                    required
                >
            </div>
            <button type="submit" class="btn btn-primary btn-block">Sign in</button>
        </form>
    `;
}

function renderRegisterForm() {
    return `
        <form id="register-form" class="auth-form">
            <div class="form-group">
                <label for="reg-nickname">Nickname *</label>
                <input 
                    type="text" 
                    id="reg-nickname" 
                    class="form-input" 
                    placeholder="4–20 characters"
                    required
                    minlength="4"
                    maxlength="20"
                    pattern="[a-zA-Z0-9]+"
                >
            </div>

            <div class="form-row">
                <div class="form-group">
                    <label for="reg-first-name">First name *</label>
                    <input 
                        type="text" 
                        id="reg-first-name" 
                        class="form-input" 
                        placeholder="4–20 characters"
                        required
                        minlength="4"
                        maxlength="20"
                    >
                </div>
                <div class="form-group">
                    <label for="reg-last-name">Last name *</label>
                    <input 
                        type="text" 
                        id="reg-last-name" 
                        class="form-input" 
                        placeholder="4–20 characters"
                        required
                        minlength="4"
                        maxlength="20"
                    >
                </div>
            </div>

            <div class="form-row">
                <div class="form-group">
                    <label for="reg-age">Age *</label>
                    <input 
                        type="number" 
                        id="reg-age" 
                        class="form-input" 
                        placeholder="13–90"
                        min="1"
                        max="100"
                        required
                    >
                </div>
                <div class="form-group">
                    <label for="reg-gender">Gender *</label>
                    <select id="reg-gender" class="form-input" required>
                        <option value="" disabled selected>Select gender</option>
                        <option value="male">Male</option>
                        <option value="female">Female</option>
                    </select>
                </div>
            </div>

            <div class="form-group">
                <label for="reg-email">Email *</label>
                <input 
                    type="email" 
                    id="reg-email" 
                    class="form-input" 
                    placeholder="email@example.com"
                    required
                >
            </div>

            <div class="form-group">
                <label for="reg-password">Password *</label>
                <input 
                    type="password" 
                    id="reg-password" 
                    class="form-input" 
                    placeholder="6-72 characters"
                    required
                    minlength="6"
                    maxlength="72"
                >
            </div>

            <div class="form-hint-block">
                <p>Note:</p>
                <ul>
                    <li>Use only English letters and numbers</li>
                    <li>The password must begin with a letter and may contain special characters (!@#$%^&*_)</li>
                    <li>Password requirement: 6-72 characters, 1 uppercase letter, 1 number, 1 special character</li>
                    <li>All fields are required</li>
                </ul>
            </div>

            <button type="submit" class="btn btn-primary btn-block">Sign up</button>
        </form>
    `;
}

// Настройка формы логина
function setupLoginForm() {
    const form = document.getElementById('login-form');
    if (!form) return;

    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const loginInput = document.getElementById('login-input').value.trim();
        const password = document.getElementById('password-input').value;

        if (!loginInput || !password) {
            showNotification('Please fill in all fields', 'error');
            return;
        }

        const submitBtn = form.querySelector('button[type="submit"]');
        submitBtn.disabled = true;
        submitBtn.textContent = 'Login...';

        try {
            const result = await login({
                login: loginInput,
                password: password,
            });

            if (result.ok && result.data) {
                // Получаем полную информацию о пользователе
                const meResult = await getMe();
                if (meResult.ok && meResult.data) {
                    setCurrentUser(meResult.data);
                    // Подключаем WebSocket после успешного логина
                    setTimeout(() => {
                        connectWebSocket();
                    }, 500); // Небольшая задержка для установки cookies
                    showNotification('Wellcome!', 'success');
                    // Обновляем URL и переходим на страницу постов
                    navigate('posts', true);
                } else {
                    showNotification('Error retrieving user data', 'error');
                }
            } else {
                showNotification(result.error || 'Sign in error', 'error');
            }
        } catch (error) {
            console.error('Sign in error:', error);
            showNotification('Connection error', 'error');
        } finally {
            submitBtn.disabled = false;
            submitBtn.textContent = 'Login';
        }
    });
}

// Настройка формы регистрации
function setupRegisterForm() {
    const form = document.getElementById('register-form');
    if (!form) return;

    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const nickname = document.getElementById('reg-nickname').value.trim();
        const firstName = document.getElementById('reg-first-name').value.trim();
        const lastName = document.getElementById('reg-last-name').value.trim();
        const age = parseInt(document.getElementById('reg-age').value);
        const gender = document.getElementById('reg-gender').value;
        const email = document.getElementById('reg-email').value.trim();
        const password = document.getElementById('reg-password').value;

        // Валидация
        if (!nickname || !firstName || !lastName || !age || !gender || !email || !password) {
            showNotification('Please fill in all fields', 'error');
            return;
        }

        if (age < 1 || age > 100) {
            showNotification('Incorrect age', 'error');
            return;
        }

        const submitBtn = form.querySelector('button[type="submit"]');
        submitBtn.disabled = true;
        submitBtn.textContent = 'Registration...';

        try {
            const result = await register({
                nickname,
                first_name: firstName,
                last_name: lastName,
                age,
                gender,
                email,
                password,
            });

            if (result.ok) {
                showNotification('Registration successful! Now log in', 'success');
                setTimeout(() => {
                    renderLogin('login');
                }, 1500);
            } else {
                showNotification(result.error || 'Registration error', 'error');
            }
        } catch (error) {
            console.error('Registration error:', error);
            showNotification('Connection error', 'error');
        } finally {
            submitBtn.disabled = false;
            submitBtn.textContent = 'Registration';
        }
    });
}

export default {
    renderLogin,
};

