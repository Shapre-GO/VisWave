document.addEventListener('DOMContentLoaded', () => {
    const feedContainer = document.getElementById('feed-container');
    const feedButtons = document.querySelectorAll('[data-feed]');
    const profileButton = document.querySelector('.sidebar__button--profile');
    const btnGlobalCreateContent = document.getElementById('btn-global-create-content');
    const btnLogout = document.getElementById('btn-auth-logout');
    const logoHome = document.getElementById('sidebar-logo-home');

    let currentFeedCSS = null;
    let currentProfileCSS = null;
    let profileScriptLoaded = false;

    // Глобальная функция для предотвращения коллизий CSS в SPA
    window.removeCurrentCSS = function() {
        if (currentFeedCSS) { currentFeedCSS.remove(); currentFeedCSS = null; }
        if (currentProfileCSS) { currentProfileCSS.remove(); currentProfileCSS = null; }
        const bizStyles = document.getElementById('biz-page-styles');
        if (bizStyles) { bizStyles.remove(); }
    };

    // Токен авторизации (в продакшене храним в localStorage, проверяя валидность)
    window.getAuthToken = function() {
        return localStorage.getItem('access_token') || "";
    };

    // Универсальный метод отправки запросов с авторизацией
    window.apiFetch = async function(url, options = {}) {
        const token = window.getAuthToken();
        options.headers = options.headers || {};
        if (token) {
            options.headers['Authorization'] = `Bearer ${token}`;
        }
        
        let response = await fetch(url, options);
        
        // Если токен просрочен, пробуем сделать /refresh
        if (response.status === 401 && url !== '/refresh') {
            const refreshRes = await fetch('/refresh', { method: 'POST' });
            if (refreshRes.ok) {
                const refreshData = await refreshRes.json();
                localStorage.setItem('access_token', refreshData.access_token);
                options.headers['Authorization'] = `Bearer ${refreshData.access_token}`;
                response = await fetch(url, options);
            } else {
                // Если рефреш не удался - перенаправляем на логин
                showAuthModal();
                throw new Error("Session expired");
            }
        }
        return response;
    };

    // --- ЗАГРУЗКА ЛЕНТ КОНТЕНТА ---
    function loadFeed(feedName) {
        window.removeCurrentCSS();
        
        // Получаем статический шаблон
        fetch(`feeds/feed-${feedName}.html`)
            .then(res => res.text())
            .then(html => {
                feedContainer.innerHTML = html;
                
                const link = document.createElement('link');
                link.rel = 'stylesheet';
                link.href = `css/feed-${feedName}.css`;
                document.head.appendChild(link);
                currentFeedCSS = link;

                if (feedName === 'posts') {
                    // Обработчик сворачивания/разворачивания текста постов
                    document.querySelectorAll('.post-card__text').forEach(t => {
                        t.addEventListener('click', () => t.classList.toggle('post-card__text--expanded'));
                    });
                }
                if (feedName === 'places') initPlacesTabs();

                // Инициализируем перехватчик лайков/комментариев в ленте
                initReactionListeners();
                feedContainer.scrollTop = 0;
            })
            .catch(err => console.error(err));
    }

    // --- ПРОФИЛЬ ПОЛЬЗОВАТЕЛЯ (GET /profile/me) ---
    function loadProfile() {
        window.removeCurrentCSS();
        
        window.apiFetch('/profile/me')
            .then(res => {
                if (res.status === 401) {
                    showAuthModal();
                    return null;
                }
                return res.json();
            })
            .then(profileData => {
                if (!profileData) return;
                
                // Рендерим шаблон профиля с реальными данными бэкенда
                feedContainer.innerHTML = `
                    <div class="profile-card" data-user-id="${profileData.user_id}">
                        <div class="profile-card__avatar" style="background-image: url('${profileData.avatar_url || './assets/svg/profile.svg'}'); background-size: cover;"></div>
                        <h2 class="profile-card__login">@${profileData.user_login}</h2>
                        <p class="profile-card__name" id="editable-username">${profileData.username || 'Имя не указано'}</p>
                        <p class="profile-card__bio" id="editable-bio">${profileData.bio || 'Описание профиля отсутствует.'}</p>
                        <button class="biz-btn" id="btn-edit-profile-fields" style="margin-top:12px; padding: 4px 10px;">✏️ Редактировать</button>
                        <input type="file" id="avatar-file-input" style="display:none;" accept="image/webp">
                        <button class="biz-btn" id="btn-upload-avatar" style="margin-top:12px; padding: 4px 10px;">📷 Обновить WebP аватар</button>
                    </div>
                    <div class="profile-stats">
                        <button class="stat-btn" data-stat="subscriptions"><span class="stat-btn__value">${profileData.count_following}</span><span class="stat-btn__label">Following</span></button>
                        <button class="stat-btn" data-stat="subscribers"><span class="stat-btn__value">${profileData.count_follower}</span><span class="stat-btn__label">Followers</span></button>
                        <button class="stat-btn" data-stat="blogs"><span class="stat-btn__value">${profileData.count_blogs}</span><span class="stat-btn__label">Blogs</span></button>
                        <button class="stat-btn" data-stat="posts"><span class="stat-btn__value">${profileData.count_posts}</span><span class="stat-btn__label">Posts</span></button>
                        <button class="stat-btn" data-stat="topics"><span class="stat-btn__value">${profileData.count_topics}</span><span class="stat-btn__label">Topics</span></button>
                        <button class="stat-btn stat-btn--active" data-stat="pins"><span class="stat-btn__value">${profileData.count_photo_posts}</span><span class="stat-btn__label">Pins</span></button>
                    </div>
                    <div id="profile-content" class="profile-content"></div>
                `;

                const link = document.createElement('link');
                link.rel = 'stylesheet'; 
                link.href = 'css/profile.css';
                document.head.appendChild(link);
                currentProfileCSS = link;

                // Загрузка вспомогательного скрипта профиля
                if (!profileScriptLoaded) {
                    const script = document.createElement('script');
                    script.src = 'js/profile.js';
                    document.body.appendChild(script);
                    profileScriptLoaded = true;
                } else if (window.initProfile) {
                    window.initProfile();
                }

                initProfileMutationListeners(profileData.user_id);
                feedContainer.scrollTop = 0;
            })
            .catch(err => console.error(err));
    }

    // --- ОБНОВЛЕНИЕ ДАННЫХ ПРОФИЛЯ ПОЛЬЗОВАТЕЛЯ ---
    function initProfileMutationListeners(userId) {
        // Изменение текстовых полей: POST /profile/field
        document.getElementById('btn-edit-profile-fields')?.addEventListener('click', async () => {
            const field = prompt("Что вы хотите изменить? (username / bio):");
            if (field !== 'username' && field !== 'bio') return;
            const value = prompt(`Введите новое значение для ${field}:`);
            if (!value) return;

            const res = await window.apiFetch('/profile/field', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ field: field, value: value })
            });
            if (res.ok) {
                alert('Данные обновлены!');
                loadProfile();
            }
        });

        // Загрузка аватара: POST /profile/avatar
        const fileInput = document.getElementById('avatar-file-input');
        document.getElementById('btn-upload-avatar')?.addEventListener('click', () => fileInput.click());
        
        fileInput?.addEventListener('change', async () => {
            if (!fileInput.files.length) return;
            const formData = new FormData();
            formData.append('avatar', fileInput.files[0]);

            const token = window.getAuthToken();
            const res = await fetch('/profile/avatar', {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${token}` },
                body: formData
            });
            if (res.ok) {
                alert('Аватар обновлен!');
                loadProfile();
            } else {
                alert('Ошибка валидации изображения на бэкенде. Требуется WebP 1:1, до 720p.');
            }
        });
    }

    // --- РЕАКЦИИ И ПОДПИСКИ (ЛАЙКИ, КОММЕНТАРИИ, ФОЛЛОВИНГ) ---
    function initReactionListeners() {
        // Перехватываем клики по элементам реакций во всех типах лент
        feedContainer.addEventListener('click', async (e) => {
            const target = e.target;
            
            // POST /like/create
            if (target.matches('.action-like-btn')) {
                const objId = target.dataset.id;
                const objType = target.dataset.type;
                const res = await window.apiFetch('/like/create', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ object_id: parseInt(objId), object_type: objType })
                });
                if (res.ok) target.classList.add('liked');
            }

            // POST /follow/create
            if (target.matches('.action-follow-btn')) {
                const authorId = target.dataset.authorId;
                const res = await window.apiFetch('/follow/create', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ following_id: parseInt(authorId) })
                });
                if (res.ok) target.innerText = 'Subscribed';
            }

            // POST /comment/create
            if (target.matches('.action-comment-submit')) {
                const input = target.previousElementSibling;
                const objId = target.dataset.id;
                const objType = target.dataset.type;
                if (!input.value.trim()) return;

                const res = await window.apiFetch('/comment/create', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ object_id: parseInt(objId), object_type: objType, content: input.value.trim() })
                });
                if (res.ok) {
                    alert('Комментарий добавлен');
                    input.value = '';
                }
            }
        });
    }

    // --- СОЗДАНИЕ КОНТЕНТА (POST /content/*) ---
    btnGlobalCreateContent?.addEventListener('click', () => {
        const type = prompt("Что вы хотите создать? (blog / post / topic / photo_post):").trim();
        if (!['blog', 'post', 'topic', 'photo_post'].includes(type)) return;

        if (type === 'topic') {
            const title = prompt("Заголовок топика:");
            const content = prompt("Содержимое топика:");
            window.apiFetch('/content/topic', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title, content, category: ["AI", "Tech"] })
            }).then(res => { if (res.ok) alert('Топик опубликован!'); });
        } else {
            // Для blog, post, photo_post требуется multipart/form-data
            const title = prompt("Заголовок:");
            const content = prompt("Содержимое/Описание:");
            alert("Выберите картинку формата WebP на следующем этапе.");
            
            const fileChooser = document.createElement('input');
            fileChooser.type = 'file';
            fileChooser.accept = 'image/webp';
            fileChooser.onchange = async () => {
                if (!fileChooser.files.length) return;
                const formData = new FormData();
                formData.append('title', title);
                formData.append('content', content);
                formData.append('short_desc', content);
                formData.append('category', JSON.stringify(["General"]));
                formData.append('file', fileChooser.files[0]);

                const token = window.getAuthToken();
                const res = await fetch(`/content/${type}`, {
                    method: 'POST',
                    headers: { 'Authorization': `Bearer ${token}` },
                    body: formData
                });
                if (res.ok) alert('Контент успешно создан!');
                else alert('Ошибка валидации параметров контента бэкендом.');
            };
            fileChooser.click();
        }
    });

    // --- ОКНО АВТОРИЗАЦИИ (POST /login, POST /register) ---
    function showAuthModal() {
        window.removeCurrentCSS();
        feedContainer.innerHTML = `
            <div class="glass-panel" style="max-width:400px; margin: 40px auto; padding:30px; text-align:center;">
                <h2 style="margin-bottom:20px; color:#fff;">Вход в систему</h2>
                <form id="form-login-gate" style="display:flex; flex-direction:column; gap:12px;">
                    <input type="email" id="auth-email" placeholder="Email" required style="padding:10px; border-radius:8px; border:1px solid #333; background:#000; color:#fff;">
                    <input type="password" id="auth-pwd" placeholder="Пароль" required style="padding:10px; border-radius:8px; border:1px solid #333; background:#000; color:#fff;">
                    <button type="submit" class="biz-btn" style="padding:10px;">Войти</button>
                    <button type="button" id="btn-switch-to-register" style="background:transparent; border:none; color:var(--color-accent-primary); cursor:pointer; font-size:12px;">Создать аккаунт</button>
                </form>
            </div>
        `;

        document.getElementById('form-login-gate').addEventListener('submit', async (e) => {
            e.preventDefault();
            const email = document.getElementById('auth-email').value;
            const password = document.getElementById('auth-pwd').value;

            const res = await fetch('/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email, password })
            });
            if (res.ok) {
                const data = await res.json();
                localStorage.setItem('access_token', data.access_token);
                alert(`Приветствуем, ${data.username}!`);
                loadFeed('posts');
            } else {
                alert('Неверные учетные данные');
            }
        });

        document.getElementById('btn-switch-to-register').addEventListener('click', () => {
            showRegisterModal();
        });
    }

    function showRegisterModal() {
        feedContainer.innerHTML = `
            <div class="glass-panel" style="max-width:400px; margin: 40px auto; padding:30px; text-align:center;">
                <h2 style="margin-bottom:20px; color:#fff;">Регистрация</h2>
                <form id="form-register-gate" style="display:flex; flex-direction:column; gap:12px;">
                    <input type="text" id="reg-login" placeholder="Логин (Unique)" required style="padding:10px; border-radius:8px; border:1px solid #333; background:#000; color:#fff;">
                    <input type="email" id="reg-email" placeholder="Email" required style="padding:10px; border-radius:8px; border:1px solid #333; background:#000; color:#fff;">
                    <input type="password" id="reg-pwd" placeholder="Пароль" required style="padding:10px; border-radius:8px; border:1px solid #333; background:#000; color:#fff;">
                    <button type="submit" class="biz-btn" style="padding:10px;">Зарегистрироваться</button>
                </form>
            </div>
        `;
        document.getElementById('form-register-gate').addEventListener('submit', async (e) => {
            e.preventDefault();
            const login = document.getElementById('reg-login').value;
            const email = document.getElementById('reg-email').value;
            const password = document.getElementById('reg-pwd').value;

            const res = await fetch('/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ login, email, password })
            });
            if (res.ok) {
                alert('Успешная регистрация! Войдите в профиль.');
                showAuthModal();
            }
        });
    }

    // --- LOGOUT (POST /logout) ---
    btnLogout?.addEventListener('click', () => {
        fetch('/logout', { method: 'POST' }).then(() => {
            localStorage.removeItem('access_token');
            showAuthModal();
        });
    });

    function initPlacesTabs() {
        const tabs = document.querySelectorAll('.places__tab');
        const containers = document.querySelectorAll('.places__cards');
        function switchTab(tab) {
            tabs.forEach(t => t.classList.remove('places__tab--active'));
            tab.classList.add('places__tab--active');
            const target = tab.dataset.tab;
            containers.forEach(c => c.classList.toggle('places__cards--active', c.dataset.tab === target));
        }
        tabs.forEach(tab => tab.addEventListener('click', () => switchTab(tab)));
        if (tabs.length && !document.querySelector('.places__tab--active')) switchTab(tabs[0]);
    }

    feedButtons.forEach(btn => btn.addEventListener('click', () => loadFeed(btn.dataset.feed)));
    if (profileButton) profileButton.addEventListener('click', loadProfile);
    logoHome?.addEventListener('click', () => loadFeed('posts'));

    // Инициализация стартовой страницы
    if (window.getAuthToken()) {
        loadFeed('posts');
    } else {
        showAuthModal();
    }
});