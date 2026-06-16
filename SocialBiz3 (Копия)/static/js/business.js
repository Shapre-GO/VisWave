(function() {
    console.log("[SocialBiz-BizScript] Инициализация.");

    const trigger = document.getElementById('org-switcher-trigger');
    const dropdown = document.getElementById('org-dropdown');
    const orgList = document.getElementById('org-list');
    const btnCreateOrg = document.getElementById('btn-create-org');
    const feedContainer = document.getElementById('feed-container');

    let currentActiveOrgID = null;
    let currentActiveRoomID = null;
    let messagePollingInterval = null;
    let orgChatId = null;
    let orgInfo = null;

    let modalState = {
        targetStructId: null,
        targetMemberType: null,
        targetMemberId: null
    };

    const expandedStructuresCache = new Map();

    // --- СЕЛЕКТОР ОРГАНИЗАЦИЙ ---
    trigger?.addEventListener('click', async (e) => {
        e.stopPropagation();
        if (dropdown.hasAttribute('hidden')) {
            await loadOrgList();
            dropdown.removeAttribute('hidden');
        } else {
            dropdown.setAttribute('hidden', '');
        }
    });

    document.addEventListener('click', (e) => {
        if (!dropdown.contains(e.target) && e.target !== trigger) {
            dropdown.setAttribute('hidden', '');
        }
    });

    async function loadOrgList() {
        try {
            orgList.innerHTML = `<p style="padding:10px;font-size:12px;color:gray;">Загрузка...</p>`;
            const res = await window.apiFetch('/organization/memberships');
            if (!res.ok) throw new Error(`Ошибка ${res.status}`);
            const data = await res.json();
            const memberships = data.org_memberships || [];
            if (memberships.length === 0) {
                orgList.innerHTML = `<p style="padding:10px;font-size:12px;color:var(--color-text-secondary);text-align:center;">Нет организаций</p>`;
                return;
            }
            orgList.innerHTML = memberships.map(org => `
                <div class="org-dropdown__item" data-org-id="${org.org_id}">
                    <img src="${org.logo_url || './assets/svg/default-org.svg'}" class="org-dropdown__avatar" alt="logo">
                    <span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${org.org_name}</span>
                </div>
            `).join('');
            orgList.querySelectorAll('.org-dropdown__item').forEach(item => {
                item.addEventListener('click', () => {
                    dropdown.setAttribute('hidden', '');
                    switchToBusinessAccount(Number(item.dataset.orgId));
                });
            });
        } catch (err) {
            console.error(err);
            orgList.innerHTML = `<p style="padding:10px;font-size:12px;color:red;">Ошибка</p>`;
        }
    }

    btnCreateOrg?.addEventListener('click', async () => {
        const name = prompt('Название организации:');
        if (!name) return;
        try {
            const res = await window.apiFetch('/organization/create', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({org_name: name})
            });
            if (res.status === 201) {
                alert('Организация создана');
                await loadOrgList();
            }
        } catch (err) { console.error(err); }
    });

    // --- SPA ПЕРЕКЛЮЧЕНИЕ ---
    async function switchToBusinessAccount(orgId) {
        currentActiveOrgID = orgId;
        clearInterval(messagePollingInterval);
        currentActiveRoomID = null;
        orgChatId = null;
        orgInfo = null;

        try {
            const viewRes = await fetch('feeds/business-panel.html');
            const templateHtml = await viewRes.text();
            if (window.removeCurrentCSS) window.removeCurrentCSS();
            feedContainer.innerHTML = templateHtml;

            const styleLink = document.createElement('link');
            styleLink.id = 'biz-page-styles';
            styleLink.rel = 'stylesheet';
            styleLink.href = 'css/business.css';
            document.head.appendChild(styleLink);

            const panelRes = await window.apiFetch(`/organization/${orgId}/panel`);
            if (!panelRes.ok) throw new Error(`Ошибка загрузки панели (${panelRes.status})`);
            const panelData = await panelRes.json();

            renderPanelContent(panelData, orgId);
            await loadChatPanel(orgId);
            bindBusinessEvents();
            initModals();
            restoreExpandedStructures();
        } catch (err) {
            console.error(err);
            feedContainer.innerHTML = `<div class="glass-panel" style="margin:20px;padding:20px;color:#ef4444;text-align:center;">
                <h3>⚠️ Ошибка</h3><p>${err.message}</p></div>`;
        }
    }

    function renderPanelContent(data, orgId) {
        orgInfo = data.org_info;
        orgChatId = orgInfo.chat_id ?? null;

        document.getElementById('biz-logo').src = orgInfo.logo_url || './assets/svg/default-org.svg';
        document.getElementById('biz-name').textContent = orgInfo.name;
        document.getElementById('biz-status').textContent =
            `Статус: ${orgInfo.status} • ${orgInfo.is_admin ? 'Администратор' : 'Сотрудник'}`;

        const actionsContainer = document.getElementById('biz-main-actions');
        if (actionsContainer) {
            actionsContainer.innerHTML = `
                <button class="biz-btn" id="btn-add-employee">👥 Добавить сотрудника</button>
                <button class="biz-btn" id="btn-employee-list">📋 Список сотрудников</button>
            `;
        }

        const isAdmin = orgInfo.is_admin;
        document.getElementById('btn-add-public-structure').style.display = isAdmin ? 'flex' : 'none';
        document.getElementById('btn-add-private-structure').style.display = isAdmin ? 'flex' : 'none';

        const renderStructList = (list, containerId) => {
            const container = document.getElementById(containerId);
            if (!list || list.length === 0) {
                container.innerHTML = `<p style="color:var(--color-text-secondary);font-size:12px;padding:6px;">Нет структур</p>`;
                return;
            }
            container.innerHTML = list.map(st => {
                const adminControls = (st.is_admin || isAdmin);
                const chatId = st.chat_id ?? null;
                const hasChat = chatId !== null;
                const chatBtnClass = hasChat ? 'struct-chat-btn' : 'struct-chat-btn struct-chat-btn--missing';
                return `
                    <div class="biz-structure-card" data-structure-id="${st.id}" data-chat-id="${chatId || ''}">
                        <button class="${chatBtnClass}" title="${hasChat ? 'Чат структуры' : 'Чат не создан'}">💬</button>
                        <div class="struct-right">
                            <div class="struct-top">
                                <span class="struct-name">${escHtml(st.name)}</span>
                                <span class="struct-toggle-icon" data-struct-id="${st.id}">▼</span>
                            </div>
                            <div class="struct-bottom">
                                ${adminControls ? `<button class="struct-add-member-btn" data-struct-id="${st.id}" title="Добавить участника">+</button>` : ''}
                                ${adminControls ? `<button class="struct-action-btn" data-struct-id="${st.id}" title="Создать секцию">+</button>` : `<div class="struct-action-gradient"></div>`}
                                ${adminControls ? `<button class="struct-members-btn" title="Список участников">👥</button>` : ''}
                            </div>
                        </div>
                    </div>
                    <div class="struct-sections-wrapper" id="sections-${st.id}">
                        <div class="struct-sections-inner"></div>
                    </div>
                `;
            }).join('');
        };

        renderStructList(data.structures.public_structures, 'biz-public-structures');
        renderStructList(data.structures.private_structures, 'biz-private-structures');
    }

    function escHtml(str) {
        if (!str) return '';
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    function restoreExpandedStructures() {
        const orgCache = expandedStructuresCache.get(currentActiveOrgID);
        if (!orgCache || orgCache.size === 0) return;
        for (const structId of orgCache) {
            const wrapper = document.getElementById(`sections-${structId}`);
            const icon = document.querySelector(`.struct-toggle-icon[data-struct-id="${structId}"]`);
            if (wrapper && icon) {
                loadSectionsIntoWrapper(structId, wrapper);
                wrapper.classList.add('open');
                icon.classList.add('open');
                icon.textContent = '▲';
            }
        }
    }

    // --- ОСНОВНЫЕ ОБРАБОТЧИКИ ---
    function bindBusinessEvents() {
        const orgChatBtn = document.getElementById('btn-org-chat');
        if (orgChatBtn) {
            const hasChat = orgChatId !== null;
            if (!hasChat) orgChatBtn.classList.add('struct-chat-btn--missing');
            orgChatBtn.onclick = () => {
                handleChatClick('organization', currentActiveOrgID, orgChatId, orgInfo?.name || 'Организация');
            };
        }

        document.getElementById('btn-add-employee')?.addEventListener('click', () => {
            openAddMemberModal('organization', currentActiveOrgID);
        });
        document.getElementById('btn-employee-list')?.addEventListener('click', () => {
            alert('Список сотрудников (заглушка)');
        });

        document.getElementById('btn-add-public-structure')?.addEventListener('click', () => openStructureModal('public'));
        document.getElementById('btn-add-private-structure')?.addEventListener('click', () => openStructureModal('private'));

        document.getElementById('chat-send-form')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            const input = document.getElementById('chat-message-input');
            const text = input.value.trim();
            if (!text || !currentActiveRoomID) return;
            await window.apiFetch('/organization/create/message', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({ room_id: currentActiveRoomID, text_content: text })
            });
            input.value = '';
        });

        document.getElementById('btn-chat-back')?.addEventListener('click', closeMobileChat);
        document.getElementById('biz-public-structures')?.addEventListener('click', handleStructureClick);
        document.getElementById('biz-private-structures')?.addEventListener('click', handleStructureClick);
    }

    async function handleStructureClick(e) {
        const target = e.target;
        const chatBtn = target.closest('.struct-chat-btn');
        if (chatBtn) {
            const card = chatBtn.closest('.biz-structure-card');
            const structId = card?.dataset.structureId;
            const sectionId = card?.dataset.sectionId;
            const chatId = card?.dataset.chatId ? Number(card.dataset.chatId) : null;
            const nameEl = card?.querySelector('.struct-name');
            const name = nameEl ? nameEl.textContent.replace(/\s*\(.*\)\s*/, '').trim() : '';
            const id = structId || sectionId;
            const targetType = structId ? 'structure' : 'section';
            if (id) handleChatClick(targetType, Number(id), chatId, name);
            return;
        }
        if (target.classList.contains('struct-toggle-icon')) {
            const structId = target.dataset.structId;
            if (structId) await handleToggleSections(structId, target);
            return;
        }
        if (target.classList.contains('struct-action-btn')) {
            const structId = target.dataset.structId;
            if (structId) openSectionModal(Number(structId));
            return;
        }
        if (target.classList.contains('struct-add-member-btn')) {
            const structId = target.dataset.structId;
            if (structId) openAddMemberModal('structure', Number(structId));
            return;
        }
        if (target.classList.contains('struct-members-btn')) {
            alert('Список участников (заглушка)');
            return;
        }
    }

    // --- РАСКРЫТИЕ СЕКЦИЙ ---
    async function handleToggleSections(structId, iconElement) {
        const wrapper = document.getElementById(`sections-${structId}`);
        if (!wrapper) return;
        const isOpen = wrapper.classList.contains('open');
        if (isOpen) {
            wrapper.classList.remove('open');
            iconElement.classList.remove('open');
            iconElement.textContent = '▼';
            removeExpandedStructure(structId);
        } else {
            wrapper.classList.add('open');
            iconElement.classList.add('open');
            iconElement.textContent = '▲';
            addExpandedStructure(structId);
            await loadSectionsIntoWrapper(structId, wrapper);
        }
    }

    function addExpandedStructure(structId) {
        if (!expandedStructuresCache.has(currentActiveOrgID)) {
            expandedStructuresCache.set(currentActiveOrgID, new Set());
        }
        expandedStructuresCache.get(currentActiveOrgID).add(String(structId));
    }

    function removeExpandedStructure(structId) {
        const orgCache = expandedStructuresCache.get(currentActiveOrgID);
        if (orgCache) orgCache.delete(String(structId));
    }

    async function loadSectionsIntoWrapper(structId, wrapper) {
        try {
            const inner = wrapper.querySelector('.struct-sections-inner');
            if (!inner) return;
            inner.innerHTML = `<p style="font-size:11px;color:gray;padding:8px;">Загрузка...</p>`;
            const res = await window.apiFetch(`/organization/${currentActiveOrgID}/panel/structure/${structId}`);
            const data = await res.json();
            const sections = [...(data.public_sections || []), ...(data.private_sections || []), ...(data.limited_sections || [])];
            if (sections.length === 0) {
                inner.innerHTML = `<p style="font-size:11px;color:gray;padding:8px;">Нет секций</p>`;
                return;
            }
            const isAdmin = orgInfo?.is_admin;
            inner.innerHTML = sections.map(sec => {
                const adminControls = sec.is_admin || isAdmin;
                const chatId = sec.chat_id ?? null;
                const hasChat = chatId !== null;
                const chatBtnClass = hasChat ? 'struct-chat-btn' : 'struct-chat-btn struct-chat-btn--missing';
                return `
                    <div class="biz-structure-card" data-section-id="${sec.id}" data-chat-id="${chatId || ''}">
                        <button class="${chatBtnClass}" title="${hasChat ? 'Чат секции' : 'Чат не создан'}">💬</button>
                        <div class="struct-right">
                            <div class="struct-top">
                                <span class="struct-name">${escHtml(sec.name)} <small style="color:var(--color-text-secondary);">(${escHtml(sec.type)})</small></span>
                            </div>
                            <div class="struct-bottom">
                                ${adminControls ? `<button class="struct-add-member-btn">+</button>` : ''}
                                <div class="struct-action-gradient"></div>
                                ${adminControls ? `<button class="struct-members-btn">👥</button>` : ''}
                            </div>
                        </div>
                    </div>
                `;
            }).join('');
        } catch (err) {
            console.error(err);
            inner.innerHTML = `<p style="color:red;padding:8px;">Ошибка загрузки</p>`;
        }
    }

    // --- МОДАЛЬНЫЕ ОКНА ---
    function initModals() {
        document.getElementById('btn-cancel-structure')?.addEventListener('click', closeStructureModal);
        document.getElementById('btn-submit-structure')?.addEventListener('click', submitStructure);
        document.getElementById('btn-cancel-section')?.addEventListener('click', closeSectionModal);
        document.getElementById('btn-submit-section')?.addEventListener('click', submitSection);
        document.getElementById('btn-cancel-member')?.addEventListener('click', closeMemberModal);
        document.getElementById('btn-submit-member')?.addEventListener('click', submitMember);

        document.querySelectorAll('.modal-overlay').forEach(overlay => {
            overlay.addEventListener('click', (e) => {
                if (e.target === overlay) {
                    overlay.style.display = 'none';
                    resetModalState();
                }
            });
        });
    }

    function resetModalState() {
        modalState.targetStructId = null;
        modalState.targetMemberType = null;
        modalState.targetMemberId = null;
    }

    function openStructureModal(type) {
        document.getElementById('modal-create-structure').style.display = 'flex';
        document.getElementById('input-struct-name').value = '';
        document.getElementById('select-struct-type').value = type;
        document.getElementById('input-struct-name').focus();
    }
    function closeStructureModal() { document.getElementById('modal-create-structure').style.display = 'none'; }
    async function submitStructure() {
        const name = document.getElementById('input-struct-name').value.trim();
        const type = document.getElementById('select-struct-type').value;
        if (!name) return alert('Введите название структуры');
        const res = await window.apiFetch('/organization/create/structure', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({ org_id: currentActiveOrgID, name, type })
        });
        if (res.ok) { closeStructureModal(); await switchToBusinessAccount(currentActiveOrgID); }
        else alert('Ошибка при создании структуры');
    }

    function openSectionModal(structId) {
        modalState.targetStructId = structId;
        document.getElementById('modal-create-section').style.display = 'flex';
        document.getElementById('input-section-name').value = '';
        document.getElementById('select-section-type').value = 'public';
        document.getElementById('input-section-name').focus();
    }
    function closeSectionModal() { document.getElementById('modal-create-section').style.display = 'none'; modalState.targetStructId = null; }
    async function submitSection() {
        const name = document.getElementById('input-section-name').value.trim();
        const type = document.getElementById('select-section-type').value;
        if (!name) return alert('Введите название секции');
        if (!modalState.targetStructId) return;
        const res = await window.apiFetch('/organization/create/section', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({ org_id: currentActiveOrgID, stucture_id: modalState.targetStructId, name, type })
        });
        if (res.ok) {
            closeSectionModal();
            const wrapper = document.getElementById(`sections-${modalState.targetStructId}`);
            const icon = document.querySelector(`.struct-toggle-icon[data-struct-id="${modalState.targetStructId}"]`);
            if (wrapper && !wrapper.classList.contains('open')) {
                wrapper.classList.add('open');
                if (icon) { icon.classList.add('open'); icon.textContent = '▲'; }
                addExpandedStructure(modalState.targetStructId);
            }
            if (wrapper) await loadSectionsIntoWrapper(modalState.targetStructId, wrapper);
        } else alert('Ошибка при создании секции');
    }

    function openAddMemberModal(targetType, targetId) {
        modalState.targetMemberType = targetType;
        modalState.targetMemberId = targetId;
        document.getElementById('modal-add-member').style.display = 'flex';
        document.getElementById('input-member-userid').value = '';
        document.getElementById('input-member-name').value = '';
        document.getElementById('input-member-userid').focus();
    }
    function closeMemberModal() { document.getElementById('modal-add-member').style.display = 'none'; modalState.targetMemberType = null; modalState.targetMemberId = null; }
    async function submitMember() {
        const userId = document.getElementById('input-member-userid').value.trim();
        const name = document.getElementById('input-member-name').value.trim();
        if (!userId || !name) return alert('Заполните все поля');
        const res = await window.apiFetch('/organization/add/member', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({ target_id: modalState.targetMemberId, target_type: modalState.targetMemberType, org_id: currentActiveOrgID, user_id: Number(userId), name, role: 'member' })
        });
        if (res.ok) { closeMemberModal(); alert('Сотрудник добавлен!'); }
        else alert('Ошибка при добавлении сотрудника');
    }

    // --- ЧАТ ---
    async function loadChatPanel(orgId) {
        try {
            const res = await window.apiFetch(`/organization/${orgId}/chat`);
            const data = await res.json();
            const listContainer = document.getElementById('biz-chat-channels-list');
            if (!listContainer) return;
            const channels = data.panel || [];
            if (channels.length === 0) {
                listContainer.innerHTML = `<p style="font-size:11px;color:gray;padding:8px;">Нет каналов</p>`;
                return;
            }
            listContainer.innerHTML = channels.map(ch => {
                // main всегда первая, остальные как есть
                const sortedRooms = [...(ch.rooms || [])].sort((a, b) => {
                    if (a.is_main) return -1;
                    if (b.is_main) return 1;
                    return 0;
                });
                return `
                    <div class="chat-channel-block" data-channel-id="${ch.channel.id}">
                        <div class="chat-channel-header">
                            <span class="chat-channel-arrow">▶</span>
                            <span class="chat-channel-icon">📢</span>
                            <span class="chat-channel-name">${escHtml(ch.channel.name)}</span>
                            <button class="chat-channel-add-room-btn" data-channel-id="${ch.channel.id}" title="Создать комнату">+</button>
                        </div>
                        <div class="chat-channel-rooms" id="channel-rooms-${ch.channel.id}" style="display:none;">
                            ${sortedRooms.map(room => `
                                <div class="chat-room-card" data-room-id="${room.id}" data-room-name="${escHtml(room.name)}" data-channel-id="${ch.channel.id}">
                                    <span class="chat-room-icon">${room.is_main ? '⭐' : '🚪'}</span>
                                    <span class="chat-room-name-text">${escHtml(room.name)}</span>
                                </div>
                            `).join('')}
                        </div>
                    </div>
                `;
            }).join('');

            // Раскрытие/скрытие каналов
            listContainer.querySelectorAll('.chat-channel-header').forEach(header => {
                header.addEventListener('click', (e) => {
                    if (e.target.classList.contains('chat-channel-add-room-btn')) return;
                    const block = header.closest('.chat-channel-block');
                    const channelId = block.dataset.channelId;
                    const roomsContainer = document.getElementById(`channel-rooms-${channelId}`);
                    const arrow = header.querySelector('.chat-channel-arrow');
                    if (roomsContainer) {
                        const isHidden = roomsContainer.style.display === 'none';
                        roomsContainer.style.display = isHidden ? 'block' : 'none';
                        if (arrow) arrow.textContent = isHidden ? '▼' : '▶';
                    }
                });
            });

            // Создание комнаты
            listContainer.querySelectorAll('.chat-channel-add-room-btn').forEach(btn => {
                btn.addEventListener('click', async (e) => {
                    e.stopPropagation();
                    const channelId = btn.dataset.channelId;
                    const name = prompt('Название комнаты:');
                    const type = prompt('Тип (public/private):', 'public');
                    if (!name) return;
                    await window.apiFetch('/organization/create/room', {
                        method: 'POST',
                        headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify({ org_id: currentActiveOrgID, parent_id: Number(channelId), name, type })
                    });
                    await loadChatPanel(currentActiveOrgID);
                });
            });

            // Выбор комнаты
            listContainer.querySelectorAll('.chat-room-card').forEach(el => {
                el.addEventListener('click', () => {
                    listContainer.querySelectorAll('.chat-room-card').forEach(x => x.classList.remove('active'));
                    el.classList.add('active');
                    openRoomMessages(Number(el.dataset.roomId), el.dataset.roomName);
                });
            });
        } catch (err) { console.error(err); }
    }

    async function openRoomMessages(roomId, roomName) {
        currentActiveRoomID = roomId;
        clearInterval(messagePollingInterval);

        document.querySelectorAll('.chat-room-card').forEach(x => x.classList.remove('active'));
        const targetRoom = document.querySelector(`.chat-room-card[data-room-id="${roomId}"]`);
        if (targetRoom) {
            targetRoom.classList.add('active');
            const channelId = targetRoom.dataset.channelId;
            if (channelId) {
                const roomsContainer = document.getElementById(`channel-rooms-${channelId}`);
                const arrow = document.querySelector(`.chat-channel-block[data-channel-id="${channelId}"] .chat-channel-arrow`);
                if (roomsContainer && roomsContainer.style.display === 'none') {
                    roomsContainer.style.display = 'block';
                    if (arrow) arrow.textContent = '▼';
                }
            }
        }

        const placeholder = document.getElementById('biz-chat-placeholder');
        if (placeholder) placeholder.style.display = 'none';
        const win = document.getElementById('biz-chat-window');
        if (win) win.style.display = 'flex';
        const titleEl = document.getElementById('active-chat-name');
        if (titleEl) titleEl.textContent = roomName;
        const msgContainer = document.getElementById('chat-messages-container');
        if (!msgContainer) return;
        msgContainer.innerHTML = '';

        async function fetchMsgs() {
            try {
                const url = `/organization/${currentActiveOrgID}/chat/${roomId}/0`;
                const res = await window.apiFetch(url);
                if (!res.ok) return;
                const data = await res.json();
                const messages = data.messages || [];
                msgContainer.innerHTML = messages.map(msg => `
                    <div class="msg-item">
                        <img src="${escHtml(msg.user_avatar || './assets/svg/profile.svg')}" class="msg-avatar" alt="avatar">
                        <div class="msg-bubble">
                            <div class="msg-meta">
                                <span class="msg-author">@${escHtml(msg.username)}</span>
                                <span class="msg-time">${new Date(msg.created_at).toLocaleTimeString()}</span>
                            </div>
                            <div class="msg-text">${escHtml(msg.text_content)}</div>
                        </div>
                    </div>
                `).join('');
                msgContainer.scrollTop = msgContainer.scrollHeight;
            } catch (err) {}
        }

        await fetchMsgs();
        messagePollingInterval = setInterval(fetchMsgs, 3000);

        if (window.innerWidth <= 900) {
            document.getElementById('mainGrid')?.classList.add('show-chat-mobile');
            const backBtn = document.getElementById('btn-chat-back');
            if (backBtn) backBtn.style.display = 'inline-flex';
        }
    }

    function closeMobileChat() {
        document.getElementById('mainGrid')?.classList.remove('show-chat-mobile');
        const backBtn = document.getElementById('btn-chat-back');
        if (backBtn) backBtn.style.display = 'none';
        clearInterval(messagePollingInterval);
        currentActiveRoomID = null;
        const win = document.getElementById('biz-chat-window');
        if (win) win.style.display = 'none';
        const placeholder = document.getElementById('biz-chat-placeholder');
        if (placeholder) placeholder.style.display = 'flex';
    }

    /**
     * Открывает чат для таргета.
     * Если chatId есть — ищет канал с этим ID, затем main-комнату (is_main=true),
     * если нет main — первую комнату.
     */
    async function handleChatClick(targetType, targetId, chatId, displayName) {
        if (chatId) {
            try {
                const res = await window.apiFetch(`/organization/${currentActiveOrgID}/chat`);
                const data = await res.json();
                const channels = data.panel || [];
                for (const ch of channels) {
                    if (ch.channel.id === chatId && ch.rooms && ch.rooms.length > 0) {
                        // Ищем main-комнату
                        const mainRoom = ch.rooms.find(r => r.is_main) || ch.rooms[0];
                        openRoomMessages(mainRoom.id, mainRoom.name);
                        return;
                    }
                }
                openRoomMessages(chatId, displayName);
            } catch (err) {
                console.error(err);
                openRoomMessages(chatId, displayName);
            }
            return;
        }

        // Создаём канал
        const name = displayName || `Чат ${targetType}`;
        try {
            const res = await window.apiFetch('/organization/create/channel', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({ org_id: currentActiveOrgID, name, target_type: targetType, target_id: targetId })
            });
            if (res.ok) {
                alert('Чат создан!');
                await switchToBusinessAccount(currentActiveOrgID);
                if (targetType === 'organization' && orgChatId) {
                    handleChatClick('organization', currentActiveOrgID, orgChatId, displayName);
                }
            } else {
                alert('Ошибка при создании чата');
            }
        } catch (err) {
            console.error(err);
            alert('Ошибка при создании чата');
        }
    }
})();