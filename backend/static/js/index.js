// 恶魔轮盘 - 优化版大厅页面逻辑
(function() {
    'use strict';

    // 全局状态
    const state = {
        currentUser: null,
        friends: [],
        friendRequests: [],
        rooms: [],
        leaderboard: [],
        selectedPlayers: 2
    };

    // DOM元素缓存
    const elements = {};

    // 初始化
    document.addEventListener('DOMContentLoaded', function() {
        cacheElements();
        bindEvents();
        checkLoginStatus();
        loadLeaderboard();
        refreshRoomList();

        // 定期刷新
        setInterval(refreshRoomList, 5000);
        if (state.currentUser) {
            setInterval(loadFriends, 10000);
            setInterval(loadFriendRequests, 10000);
        }
    });

    // 缓存DOM元素
    function cacheElements() {
        const ids = [
            'navUserSection', 'loginBtn', 'registerBtn',
            'guestPanel', 'userPanel', 'userAvatar', 'userNickname', 'userStats',
            'friendsList', 'friendRequests', 'requestsList', 'requestCount',
            'addFriendBtn', 'logoutBtn',
            'roomListContainer', 'leaderboardTable',
            'loginModal', 'createModal', 'addFriendModal',
            'loginTab', 'registerTab', 'loginUsername', 'loginPassword',
            'regUsername', 'regNickname', 'regPassword',
            'roomNameInput', 'playerCountDisplay',
            'roomIdInput', 'playerNameInput',
            'searchUserInput', 'searchResults',
            'toast', 'onlinePlayers', 'activeRooms'
        ];

        ids.forEach(id => {
            elements[id] = document.getElementById(id);
        });

        // 类选择器
        elements.modeCards = document.querySelectorAll('.mode-card');
        elements.closeBtns = document.querySelectorAll('.close-btn');
        elements.tabBtns = document.querySelectorAll('.tab-btn');
    }

    // 绑定事件
    function bindEvents() {
        // 导航按钮
        if (elements.loginBtn) {
            elements.loginBtn.addEventListener('click', () => showModal('loginModal'));
        }
        if (elements.registerBtn) {
            elements.registerBtn.addEventListener('click', () => {
                showModal('loginModal');
                switchTab('register');
            });
        }

        // 模态框关闭
        elements.closeBtns.forEach(btn => {
            btn.addEventListener('click', function() {
                this.closest('.modal').classList.remove('active');
            });
        });

        document.querySelectorAll('.modal').forEach(modal => {
            modal.addEventListener('click', function(e) {
                if (e.target === this) {
                    this.classList.remove('active');
                }
            });
        });

        // 标签切换
        elements.tabBtns.forEach(btn => {
            btn.addEventListener('click', function() {
                const tab = this.dataset.tab;
                if (tab) {
                    switchTab(tab);
                }
            });
        });

        // 登录/注册
        document.getElementById('doLoginBtn')?.addEventListener('click', doLogin);
        document.getElementById('doRegisterBtn')?.addEventListener('click', doRegister);

        // 游戏模式选择
        elements.modeCards.forEach(card => {
            card.addEventListener('click', function(e) {
                if (e.target.classList.contains('btn-create')) {
                    state.selectedPlayers = parseInt(this.dataset.players);
                    showCreateModal();
                }
            });
        });

        // 创建房间
        document.getElementById('confirmCreateBtn')?.addEventListener('click', createRoom);

        // 加入房间
        document.getElementById('joinBtn')?.addEventListener('click', joinRoom);

        // 刷新房间列表
        document.getElementById('refreshBtn')?.addEventListener('click', refreshRoomList);

        // 好友功能
        elements.addFriendBtn?.addEventListener('click', () => showModal('addFriendModal'));
        document.getElementById('searchUserBtn')?.addEventListener('click', searchUser);
        elements.logoutBtn?.addEventListener('click', logout);

        // 好友标签切换
        document.querySelectorAll('.friends-tabs .tab-btn').forEach(btn => {
            btn.addEventListener('click', function() {
                document.querySelectorAll('.friends-tabs .tab-btn').forEach(b => b.classList.remove('active'));
                this.classList.add('active');
                const tab = this.dataset.tab;
                renderFriends(tab);
            });
        });
    }

    // 检查登录状态
    function checkLoginStatus() {
        const userId = localStorage.getItem('userId');
        const userData = localStorage.getItem('userData');

        if (userId && userData) {
            state.currentUser = JSON.parse(userData);
            updateUIForLoggedInUser();
            loadFriends();
            loadFriendRequests();
        }
    }

    // 更新UI为登录状态
    function updateUIForLoggedInUser() {
        if (!state.currentUser) return;

        // 隐藏登录按钮，显示用户信息
        elements.navUserSection.innerHTML = `
            <div class="nav-user-info">
                <span class="user-avatar-small">${state.currentUser.avatar}</span>
                <span>${state.currentUser.nickname}</span>
            </div>
        `;

        // 显示用户面板
        elements.guestPanel.style.display = 'none';
        elements.userPanel.style.display = 'block';

        // 更新用户信息
        elements.userAvatar.textContent = state.currentUser.avatar;
        elements.userNickname.textContent = state.currentUser.nickname;
        updateUserStats();
    }

    // 更新用户统计
    function updateUserStats() {
        if (!state.currentUser) return;
        const winRate = state.currentUser.total_games > 0
            ? ((state.currentUser.wins / state.currentUser.total_games) * 100).toFixed(1)
            : 0;
        elements.userStats.textContent = `胜场: ${state.currentUser.wins} | 胜率: ${winRate}%`;
    }

    // 登录
    async function doLogin() {
        const username = elements.loginUsername.value.trim();
        const password = elements.loginPassword.value;

        if (!username || !password) {
            showToast('请输入用户名和密码', 'error');
            return;
        }

        try {
            const response = await fetch('/api/user/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, password })
            });

            const result = await response.json();

            if (result.code === 200) {
                state.currentUser = result.data;
                localStorage.setItem('userId', result.data.user_id);
                localStorage.setItem('userData', JSON.stringify(result.data));

                showToast('登录成功！', 'success');
                hideModal('loginModal');
                updateUIForLoggedInUser();
                loadFriends();
                loadFriendRequests();
            } else {
                showToast(result.error || '登录失败', 'error');
            }
        } catch (error) {
            showToast('网络错误', 'error');
        }
    }

    // 注册
    async function doRegister() {
        const username = elements.regUsername.value.trim();
        const nickname = elements.regNickname.value.trim();
        const password = elements.regPassword.value;

        if (!username || !nickname || !password) {
            showToast('请填写完整信息', 'error');
            return;
        }

        if (password.length < 6) {
            showToast('密码至少6位', 'error');
            return;
        }

        try {
            const response = await fetch('/api/user/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, nickname, password })
            });

            const result = await response.json();

            if (result.code === 200) {
                showToast('注册成功！请登录', 'success');
                switchTab('login');
                elements.loginUsername.value = username;
            } else {
                showToast(result.error || '注册失败', 'error');
            }
        } catch (error) {
            showToast('网络错误', 'error');
        }
    }

    // 登出
    async function logout() {
        const userId = localStorage.getItem('userId');
        if (userId) {
            await fetch(`/api/user/${userId}/logout`, { method: 'POST' });
        }

        localStorage.clear();
        state.currentUser = null;
        location.reload();
    }

    // 加载好友列表
    async function loadFriends() {
        if (!state.currentUser) return;

        try {
            const response = await fetch(`/api/friend/${state.currentUser.user_id}/list`);
            const result = await response.json();

            if (result.code === 200) {
                state.friends = result.data;
                renderFriends('all');
            }
        } catch (error) {
            console.error('加载好友失败:', error);
        }
    }

    // 渲染好友列表
    function renderFriends(filter) {
        if (!elements.friendsList) return;

        let friends = state.friends;
        if (filter === 'online') {
            friends = friends.filter(f => f.online_status);
        }

        if (friends.length === 0) {
            elements.friendsList.innerHTML = '<p class="empty-text">暂无好友</p>';
            return;
        }

        elements.friendsList.innerHTML = friends.map(friend => `
            <div class="friend-item" data-id="${friend.user_id}">
                <div class="friend-avatar">${friend.avatar}</div>
                <div class="friend-info">
                    <div class="friend-name">${escapeHtml(friend.nickname)}</div>
                    <div class="friend-status ${friend.online_status ? 'online' : ''}">
                        ${friend.online_status ? '在线' : '离线'}
                    </div>
                </div>
                <div class="status-dot ${friend.online_status ? 'online' : ''}"></div>
            </div>
        `).join('');
    }

    // 加载好友请求
    async function loadFriendRequests() {
        if (!state.currentUser) return;

        try {
            const response = await fetch(`/api/friend/${state.currentUser.user_id}/requests`);
            const result = await response.json();

            if (result.code === 200) {
                state.friendRequests = result.data;
                renderFriendRequests();
            }
        } catch (error) {
            console.error('加载好友请求失败:', error);
        }
    }

    // 渲染好友请求
    function renderFriendRequests() {
        if (!elements.friendRequests || !elements.requestsList) return;

        if (state.friendRequests.length === 0) {
            elements.friendRequests.style.display = 'none';
            return;
        }

        elements.friendRequests.style.display = 'block';
        elements.requestCount.textContent = state.friendRequests.length;

        elements.requestsList.innerHTML = state.friendRequests.map(req => `
            <div class="request-item" data-id="${req.request_id}">
                <div class="friend-avatar">${req.from_avatar}</div>
                <div class="friend-info">
                    <div class="friend-name">${escapeHtml(req.from_nickname)}</div>
                </div>
                <div class="request-actions">
                    <button class="btn-tiny accept" onclick="respondRequest('${req.request_id}', true)">接受</button>
                    <button class="btn-tiny reject" onclick="respondRequest('${req.request_id}', false)">拒绝</button>
                </div>
            </div>
        `).join('');
    }

    // 搜索用户
    async function searchUser() {
        const keyword = elements.searchUserInput.value.trim();
        if (!keyword) {
            showToast('请输入搜索关键词', 'warning');
            return;
        }

        try {
            const response = await fetch(`/api/friend/search?keyword=${encodeURIComponent(keyword)}`);
            const result = await response.json();

            if (result.code === 200) {
                renderSearchResults(result.data);
            }
        } catch (error) {
            showToast('搜索失败', 'error');
        }
    }

    // 渲染搜索结果
    function renderSearchResults(users) {
        if (users.length === 0) {
            elements.searchResults.innerHTML = '<p class="empty-text">未找到用户</p>';
            return;
        }

        elements.searchResults.innerHTML = users.map(user => `
            <div class="search-result-item">
                <div class="player-cell">
                    <div class="player-avatar-small">${user.avatar}</div>
                    <span>${escapeHtml(user.nickname)}</span>
                </div>
                <button class="btn-small" onclick="addFriend('${user.user_id}')">添加</button>
            </div>
        `).join('');
    }

    // 添加好友
    window.addFriend = async function(friendId) {
        if (!state.currentUser) {
            showToast('请先登录', 'warning');
            return;
        }

        try {
            const response = await fetch('/api/friend/add', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    user_id: state.currentUser.user_id,
                    friend_id: friendId
                })
            });

            const result = await response.json();

            if (result.code === 200) {
                showToast('好友请求已发送', 'success');
                hideModal('addFriendModal');
            } else {
                showToast(result.error || '添加失败', 'error');
            }
        } catch (error) {
            showToast('网络错误', 'error');
        }
    };

    // 响应好友请求
    window.respondRequest = async function(requestId, accept) {
        try {
            const response = await fetch('/api/friend/respond', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ request_id: requestId, accept })
            });

            const result = await response.json();

            if (result.code === 200) {
                showToast(accept ? '已添加好友' : '已拒绝请求', 'success');
                loadFriends();
                loadFriendRequests();
            }
        } catch (error) {
            showToast('操作失败', 'error');
        }
    };

    // 加载排行榜
    async function loadLeaderboard() {
        try {
            const response = await fetch('/api/leaderboard');
            const result = await response.json();

            if (result.code === 200) {
                state.leaderboard = result.data;
                renderLeaderboard();
            }
        } catch (error) {
            console.error('加载排行榜失败:', error);
        }
    }

    // 渲染排行榜
    function renderLeaderboard() {
        if (!elements.leaderboardTable) return;

        if (state.leaderboard.length === 0) {
            elements.leaderboardTable.innerHTML = '<div class="leaderboard-empty">暂无数据</div>';
            return;
        }

        const header = `
            <div class="leaderboard-row header">
                <div class="rank">排名</div>
                <div class="player-cell">玩家</div>
                <div class="wins">胜场</div>
                <div class="win-rate">胜率</div>
            </div>
        `;

        const rows = state.leaderboard.map((player, index) => `
            <div class="leaderboard-row">
                <div class="rank ${index < 3 ? 'top3' : ''}">${index + 1}</div>
                <div class="player-cell">
                    <div class="player-avatar-small">${player.avatar}</div>
                    <span>${escapeHtml(player.nickname)}</span>
                </div>
                <div class="wins">${player.wins}</div>
                <div class="win-rate">${player.win_rate}</div>
            </div>
        `).join('');

        elements.leaderboardTable.innerHTML = header + rows;
    }

    // 刷新房间列表
    async function refreshRoomList() {
        try {
            const response = await fetch('/api/room/list');
            const result = await response.json();

            if (result.code === 200) {
                state.rooms = result.data;
                renderRoomList();
                updateStats();
            }
        } catch (error) {
            console.error('刷新房间列表失败:', error);
        }
    }

    // 渲染房间列表
    function renderRoomList() {
        if (!elements.roomListContainer) return;

        if (state.rooms.length === 0) {
            elements.roomListContainer.innerHTML = `
                <div class="empty-state">
                    <span class="empty-icon">📭</span>
                    <p>暂无等待中的房间</p>
                    <p class="empty-hint">创建一个房间开始游戏吧！</p>
                </div>
            `;
            return;
        }

        elements.roomListContainer.innerHTML = state.rooms.map(room => `
            <div class="room-item">
                <div class="room-info">
                    <h4>${escapeHtml(room.name)}</h4>
                    <p>房间ID: ${room.id}</p>
                </div>
                <div class="room-meta">
                    <span class="room-players-badge">${room.players.length}/${room.max_players}</span>
                    <button class="btn-secondary" onclick="fillRoomId('${room.id}')">加入</button>
                </div>
            </div>
        `).join('');
    }

    // 更新统计
    function updateStats() {
        if (elements.onlinePlayers) {
            elements.onlinePlayers.textContent = Math.floor(Math.random() * 50) + 10;
        }
        if (elements.activeRooms) {
            elements.activeRooms.textContent = state.rooms.length;
        }
    }

    // 填充房间ID
    window.fillRoomId = function(roomId) {
        elements.roomIdInput.value = roomId;
        elements.playerNameInput.focus();
    };

    // 显示创建房间模态框
    function showCreateModal() {
        elements.playerCountDisplay.textContent = state.selectedPlayers;

        // 更新预览
        for (let i = 2; i <= 4; i++) {
            const el = document.getElementById(`previewPlayer${i}`);
            if (el) {
                el.style.display = i <= state.selectedPlayers ? 'inline' : 'none';
            }
        }

        showModal('createModal');
    }

    // 创建房间
    async function createRoom() {
        const roomName = elements.roomNameInput.value.trim();
        const playerName = state.currentUser ? state.currentUser.nickname : '玩家';

        if (!roomName) {
            showToast('请输入房间名称', 'error');
            return;
        }

        try {
            const response = await fetch('/api/room/create', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    name: roomName,
                    max_players: state.selectedPlayers,
                    player_name: playerName
                })
            });

            const result = await response.json();

            if (result.code === 200) {
                localStorage.setItem('playerId', result.data.player.id);
                localStorage.setItem('playerName', result.data.player.name);
                localStorage.setItem('roomId', result.data.room.id);
                localStorage.setItem('isCreator', 'true');

                showToast('房间创建成功！', 'success');
                window.location.href = `/game?room=${result.data.room.id}`;
            } else {
                showToast(result.error || '创建失败', 'error');
            }
        } catch (error) {
            showToast('网络错误', 'error');
        }
    }

    // 加入房间
    async function joinRoom() {
        const roomId = elements.roomIdInput.value.trim();
        let playerName = elements.playerNameInput.value.trim();

        if (!roomId) {
            showToast('请输入房间ID', 'error');
            return;
        }

        if (!playerName && state.currentUser) {
            playerName = state.currentUser.nickname;
        }

        if (!playerName) {
            showToast('请输入昵称', 'error');
            return;
        }

        try {
            const response = await fetch('/api/room/join', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    room_id: roomId,
                    player_name: playerName
                })
            });

            const result = await response.json();

            if (result.code === 200) {
                localStorage.setItem('playerId', result.data.player.id);
                localStorage.setItem('playerName', result.data.player.name);
                localStorage.setItem('roomId', result.data.room.id);

                showToast('加入成功！', 'success');
                window.location.href = `/game?room=${result.data.room.id}`;
            } else {
                showToast(result.error || '加入失败', 'error');
            }
        } catch (error) {
            showToast('网络错误', 'error');
        }
    }

    // 工具函数
    function showModal(modalId) {
        const modal = document.getElementById(modalId);
        if (modal) {
            modal.classList.add('active');
        }
    }

    function hideModal(modalId) {
        const modal = document.getElementById(modalId);
        if (modal) {
            modal.classList.remove('active');
        }
    }

    function switchTab(tab) {
        // 更新按钮状态
        document.querySelectorAll('.modal-tabs .tab-btn').forEach(btn => {
            btn.classList.toggle('active', btn.dataset.tab === tab);
        });

        // 更新内容
        document.querySelectorAll('.tab-content').forEach(content => {
            content.classList.remove('active');
        });

        const targetContent = document.getElementById(tab + 'Tab');
        if (targetContent) {
            targetContent.classList.add('active');
        }
    }

    function showToast(message, type = 'info') {
        const toast = elements.toast;
        if (!toast) return;

        toast.textContent = message;
        toast.className = 'toast show ' + type;

        setTimeout(() => {
            toast.classList.remove('show');
        }, 3000);
    }

    function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    // 全局暴露
    window.showLoginModal = () => showModal('loginModal');
    window.showCreateModal = showCreateModal;
})();
