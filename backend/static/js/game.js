// 恶魔轮盘 - 游戏页面逻辑
document.addEventListener('DOMContentLoaded', function() {
    // 获取URL参数和本地存储
    const urlParams = new URLSearchParams(window.location.search);
    const roomId = urlParams.get('room') || localStorage.getItem('roomId');
    const playerId = localStorage.getItem('playerId');
    const playerName = localStorage.getItem('playerName');

    if (!roomId || !playerId) {
        showToast('房间信息不完整，请重新加入', 'error');
        setTimeout(() => {
            window.location.href = '/';
        }, 2000);
        return;
    }

    // WebSocket连接
    let ws = null;
    let gameState = null;
    let myTurn = false;
    let pendingAction = null; // 待执行的动作（需要选择目标）

    // 元素引用
    const elements = {
        roomInfo: document.getElementById('roomInfo'),
        roundInfo: document.getElementById('roundInfo'),
        bulletInfo: document.getElementById('bulletInfo'),
        bulletCount: document.getElementById('bulletCount'),
        realCount: document.getElementById('realCount'),
        fakeCount: document.getElementById('fakeCount'),
        playersContainer: document.getElementById('playersContainer'),
        itemsContainer: document.getElementById('itemsContainer'),
        waitingMsg: document.getElementById('waitingMsg'),
        startGameBtn: document.getElementById('startGameBtn'),
        gameActions: document.getElementById('gameActions'),
        turnIndicator: document.getElementById('turnIndicator'),
        turnText: document.getElementById('turnText'),
        displayRoomId: document.getElementById('displayRoomId'),
        shootSelfBtn: document.getElementById('shootSelfBtn'),
        shootEnemyBtn: document.getElementById('shootEnemyBtn'),
        useItemBtn: document.getElementById('useItemBtn'),
        skipBtn: document.getElementById('skipBtn'),
        gameLog: document.getElementById('gameLog'),
        chatMessages: document.getElementById('chatMessages'),
        chatInput: document.getElementById('chatInput'),
        sendChatBtn: document.getElementById('sendChatBtn'),
        muzzleFlash: document.getElementById('muzzleFlash'),
        itemModal: document.getElementById('itemModal'),
        itemSelectList: document.getElementById('itemSelectList'),
        targetModal: document.getElementById('targetModal'),
        targetSelectList: document.getElementById('targetSelectList'),
        resultModal: document.getElementById('resultModal'),
        resultIcon: document.getElementById('resultIcon'),
        resultTitle: document.getElementById('resultTitle'),
        resultMessage: document.getElementById('resultMessage'),
        resultCloseBtn: document.getElementById('resultCloseBtn'),
        toast: document.getElementById('toast')
    };

    // 道具信息
    const itemInfo = {
        magnifying_glass: { name: '放大镜', emoji: '🔍', desc: '查看当前子弹' },
        cigarette: { name: '香烟', emoji: '🚬', desc: '恢复1点生命' },
        handcuffs: { name: '手铐', emoji: '⛓️', desc: '跳过对手回合' },
        knife: { name: '锯子', emoji: '🪚', desc: '下次伤害翻倍' },
        beer: { name: '饮料', emoji: '🥤', desc: '退掉当前子弹' },
        remote: { name: '遥控器', emoji: '📱', desc: '改变回合顺序' }
    };

    // 显示提示
    function showToast(message, type = 'info') {
        elements.toast.textContent = message;
        elements.toast.className = 'toast show ' + type;
        setTimeout(() => {
            elements.toast.className = 'toast';
        }, 3000);
    }

    // 连接WebSocket
    function connectWebSocket() {
        const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        ws = new WebSocket(`${wsProtocol}//${window.location.host}/ws/${roomId}?player_id=${playerId}`);

        ws.onopen = function() {
            addLog('已连接到游戏服务器', 'system');
        };

        ws.onmessage = function(event) {
            const message = JSON.parse(event.data);
            handleWebSocketMessage(message);
        };

        ws.onclose = function() {
            addLog('与服务器断开连接', 'system');
            showToast('连接断开，正在重连...', 'warning');
            setTimeout(connectWebSocket, 3000);
        };

        ws.onerror = function(error) {
            console.error('WebSocket错误:', error);
            showToast('连接错误', 'error');
        };
    }

    // 处理WebSocket消息
    function handleWebSocketMessage(message) {
        console.log('收到消息:', message);

        switch (message.type) {
            case 'player_joined':
                addLog(`${message.data.player_name} 加入了游戏`, 'system');
                addChatMessage(null, `${message.data.player_name} 加入了游戏`, true);
                fetchGameState();
                break;

            case 'player_left':
                addLog(`有玩家离开了游戏`, 'system');
                fetchGameState();
                break;

            case 'game_started':
                addLog('游戏开始！', 'system');
                elements.waitingMsg.style.display = 'none';
                elements.startGameBtn.style.display = 'none';
                fetchGameState();
                break;

            case 'shoot_result':
                handleShootResult(message.data);
                break;

            case 'item_used':
                handleItemUsed(message.data);
                break;

            case 'turn_changed':
            case 'turn_skipped':
                fetchGameState();
                break;

            case 'round_end':
                handleRoundEnd(message.data);
                break;

            case 'round_start':
                addLog(`第 ${message.data.round} 局开始！`, 'system');
                fetchGameState();
                break;

            case 'game_end':
                handleGameEnd(message.data);
                break;

            case 'bullets_reload':
                addLog('子弹已重新装填', 'system');
                fetchGameState();
                break;

            case 'chat':
                addChatMessage(message.data.player_name, message.data.message);
                break;

            default:
                console.log('未处理的消息类型:', message.type);
        }
    }

    // 获取游戏状态
    async function fetchGameState() {
        try {
            const response = await fetch(`/api/game/${roomId}/status`);
            const result = await response.json();

            if (result.code === 200) {
                gameState = result.data;
                updateUI();
            }
        } catch (error) {
            console.error('获取游戏状态失败:', error);
        }
    }

    // 更新UI
    function updateUI() {
        if (!gameState) return;

        const { game, room, players } = gameState;

        // 更新房间信息
        elements.roomInfo.textContent = `房间: ${room.name}`;
        elements.displayRoomId.textContent = room.id;

        // 更新局数
        if (game) {
            elements.roundInfo.textContent = `第 ${game.current_round} 局`;
            elements.bulletCount.textContent = game.total_bullets;
            elements.realCount.textContent = game.real_bullets;
            elements.fakeCount.textContent = game.fake_bullets;
            elements.bulletInfo.textContent = `子弹: ${game.real_bullets}实/${game.fake_bullets}空`;

            // 更新玩家列表
            updatePlayersList(players, game.current_player);

            // 更新道具
            updateItemsList(players);

            // 检查是否轮到自己
            const currentPlayerId = room.players[game.current_player];
            myTurn = currentPlayerId === playerId;

            if (game.status === 'playing') {
                elements.waitingMsg.style.display = 'none';
                elements.startGameBtn.style.display = 'none';
                elements.gameActions.style.display = 'block';
                elements.turnIndicator.style.display = 'block';

                if (myTurn) {
                    elements.turnText.textContent = '轮到你了！';
                    elements.turnIndicator.style.background = 'linear-gradient(135deg, #27ae60, #1e8449)';
                    enableActions(true);
                } else {
                    const currentPlayer = players.find(p => p.id === currentPlayerId);
                    elements.turnText.textContent = `等待 ${currentPlayer ? currentPlayer.name : '对手'} 行动...`;
                    elements.turnIndicator.style.background = 'linear-gradient(135deg, #95a5a6, #7f8c8d)';
                    enableActions(false);
                }
            }
        } else {
            // 游戏未开始
            elements.roundInfo.textContent = '等待开始';
            elements.bulletCount.textContent = '-';
            elements.realCount.textContent = '-';
            elements.fakeCount.textContent = '-';

            updatePlayersList(players, -1);
            updateItemsList(players);

            // 检查是否显示开始按钮
            const isCreator = room.players[0] === playerId;
            if (isCreator && players.length >= 2) {
                elements.startGameBtn.style.display = 'block';
                elements.waitingMsg.style.display = 'none';
            } else {
                elements.startGameBtn.style.display = 'none';
                elements.waitingMsg.style.display = 'block';
            }
        }
    }

    // 更新玩家列表
    function updatePlayersList(players, currentPlayerIndex) {
        elements.playersContainer.innerHTML = players.map((player, index) => {
            const isCurrent = index === currentPlayerIndex;
            const isMe = player.id === playerId;

            let healthHtml = '';
            for (let i = 0; i < player.max_health; i++) {
                healthHtml += `<div class="health-point ${i < player.health ? 'full' : ''}"></div>`;
            }

            return `
                <div class="player-card ${isCurrent ? 'current' : ''} ${!player.is_alive ? 'dead' : ''}">
                    <div class="player-header">
                        <span class="player-name">${escapeHtml(player.name)}${isMe ? ' (你)' : ''}</span>
                        <span class="player-status ${player.is_alive ? 'alive' : 'dead'}">
                            ${player.is_alive ? '存活' : '死亡'}
                        </span>
                    </div>
                    <div class="health-bar">${healthHtml}</div>
                    ${player.damage_boost ? '<small style="color:#f39c12">伤害翻倍中</small>' : ''}
                </div>
            `;
        }).join('');
    }

    // 更新道具列表
    function updateItemsList(players) {
        const me = players.find(p => p.id === playerId);
        if (!me || !me.items) {
            elements.itemsContainer.innerHTML = '<p style="color:#666">暂无道具</p>';
            return;
        }

        const items = Object.entries(me.items);
        if (items.length === 0) {
            elements.itemsContainer.innerHTML = '<p style="color:#666">暂无道具</p>';
            return;
        }

        elements.itemsContainer.innerHTML = items.map(([type, count]) => {
            const info = itemInfo[type] || { name: type, emoji: '❓', desc: '' };
            return `
                <div class="item-card" data-item="${type}">
                    <div class="item-icon">${info.emoji}</div>
                    <div class="item-name">${info.name}</div>
                    <span class="item-count">${count}</span>
                </div>
            `;
        }).join('');
    }

    // 启用/禁用操作按钮
    function enableActions(enabled) {
        elements.shootSelfBtn.disabled = !enabled;
        elements.shootEnemyBtn.disabled = !enabled;
        elements.useItemBtn.disabled = !enabled;
        elements.skipBtn.disabled = !enabled;
    }

    // 开始游戏
    elements.startGameBtn.addEventListener('click', async function() {
        try {
            const response = await fetch(`/api/room/${roomId}/start`, {
                method: 'POST'
            });
            const result = await response.json();

            if (result.code !== 200) {
                showToast(result.error || '开始游戏失败', 'error');
            }
        } catch (error) {
            showToast('网络错误', 'error');
        }
    });

    // 对自己开枪
    elements.shootSelfBtn.addEventListener('click', function() {
        if (!myTurn) return;
        sendGameAction('shoot_self');
    });

    // 对敌人开枪
    elements.shootEnemyBtn.addEventListener('click', function() {
        if (!myTurn) return;
        showTargetSelect('shoot_enemy');
    });

    // 使用道具
    elements.useItemBtn.addEventListener('click', function() {
        if (!myTurn) return;
        showItemSelect();
    });

    // 跳过回合
    elements.skipBtn.addEventListener('click', function() {
        if (!myTurn) return;
        sendGameAction('skip');
    });

    // 发送游戏动作
    async function sendGameAction(action, itemType = '', targetId = '') {
        try {
            const response = await fetch(`/api/game/${roomId}/action`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    player_id: playerId,
                    action: action,
                    item_type: itemType,
                    target_id: targetId
                })
            });

            const result = await response.json();

            if (result.code !== 200) {
                showToast(result.error || '操作失败', 'error');
            }
        } catch (error) {
            showToast('网络错误', 'error');
        }
    }

    // 显示目标选择
    function showTargetSelect(action) {
        pendingAction = action;
        const players = gameState.players.filter(p => p.id !== playerId && p.is_alive);

        elements.targetSelectList.innerHTML = players.map(player => `
            <div class="target-option" data-target="${player.id}">
                <div class="target-option-icon">👤</div>
                <div class="target-option-info">
                    <h4>${escapeHtml(player.name)}</h4>
                    <p>生命: ${player.health}/${player.max_health}</p>
                </div>
            </div>
        `).join('');

        elements.targetModal.classList.add('active');

        elements.targetSelectList.querySelectorAll('.target-option').forEach(option => {
            option.addEventListener('click', function() {
                const targetId = this.dataset.target;
                elements.targetModal.classList.remove('active');

                if (pendingAction === 'shoot_enemy') {
                    sendGameAction('shoot_enemy', '', targetId);
                } else if (pendingAction.startsWith('item_')) {
                    const itemType = pendingAction.replace('item_', '');
                    sendGameAction('use_item', itemType, targetId);
                }
                pendingAction = null;
            });
        });
    }

    // 显示道具选择
    function showItemSelect() {
        const me = gameState.players.find(p => p.id === playerId);
        if (!me || !me.items) return;

        const items = Object.entries(me.items);
        if (items.length === 0) {
            showToast('你没有道具', 'warning');
            return;
        }

        elements.itemSelectList.innerHTML = items.map(([type, count]) => {
            const info = itemInfo[type] || { name: type, emoji: '❓', desc: '' };
            return `
                <div class="item-option" data-item="${type}">
                    <div class="item-option-icon">${info.emoji}</div>
                    <div class="item-option-info">
                        <h4>${info.name} x${count}</h4>
                        <p>${info.desc}</p>
                    </div>
                </div>
            `;
        }).join('');

        elements.itemModal.classList.add('active');

        elements.itemSelectList.querySelectorAll('.item-option').forEach(option => {
            option.addEventListener('click', function() {
                const itemType = this.dataset.item;
                elements.itemModal.classList.remove('active');

                // 手铐需要选择目标
                if (itemType === 'handcuffs') {
                    pendingAction = 'item_' + itemType;
                    showTargetSelect(itemType);
                } else {
                    sendGameAction('use_item', itemType);
                }
            });
        });
    }

    // 处理射击结果
    function handleShootResult(data) {
        // 播放开枪动画
        elements.muzzleFlash.classList.add('active');
        setTimeout(() => {
            elements.muzzleFlash.classList.remove('active');
        }, 300);

        const playerName = data.player_name || '玩家';
        const isMe = data.player_id === playerId;

        if (data.is_real) {
            if (data.action === 'shoot_self') {
                addLog(`${playerName} 对自己开枪 - 实弹！受到 ${data.damage} 点伤害`, 'damage');
                showResultModal(
                    isMe ? '💥' : '😅',
                    isMe ? '实弹！' : '对手中弹！',
                    isMe ? `你受到了 ${data.damage} 点伤害` : `${playerName} 受到了 ${data.damage} 点伤害`
                );
            } else {
                addLog(`${playerName} 向 ${data.target_name} 开枪 - 实弹！`, 'damage');
                if (data.target_id === playerId) {
                    showResultModal('💥', '你中弹了！', `受到了 ${data.damage} 点伤害`);
                }
            }
        } else {
            if (data.action === 'shoot_self') {
                addLog(`${playerName} 对自己开枪 - 空弹！继续行动`, 'item');
                if (isMe) {
                    showResultModal('😌', '空弹！', '你可以继续行动');
                }
            } else {
                addLog(`${playerName} 向 ${data.target_name} 开枪 - 空弹！`, 'item');
                if (data.target_id === playerId) {
                    showResultModal('😌', '安全！', '对方射出的是空弹');
                }
            }
        }

        fetchGameState();
    }

    // 处理道具使用
    function handleItemUsed(data) {
        const info = itemInfo[data.item_type] || { name: data.item_type };
        addLog(`${data.player_name} 使用了 ${info.name}`, 'item');

        // 显示道具效果
        if (data.result && data.result.message) {
            showToast(data.result.message, 'info');
        }

        // 放大镜特殊处理 - 只显示给自己
        if (data.item_type === 'magnifying_glass' && data.player_id === playerId && data.result) {
            const bulletType = data.result.bullet_type;
            showResultModal(
                bulletType === 'real' ? '🔴' : '⚫',
                bulletType === 'real' ? '实弹！' : '空弹',
                '当前子弹是' + (bulletType === 'real' ? '实弹' : '空弹')
            );
        }

        fetchGameState();
    }

    // 处理局结束
    function handleRoundEnd(data) {
        addLog(`第 ${data.round} 局结束！${data.winner_name} 获胜！`, 'system');
        showResultModal(
            '🏆',
            `${data.winner_name} 赢得本局！`,
            `当前比分: ${Object.entries(data.round_wins).map(([id, wins]) => {
                const p = gameState.players.find(pl => pl.id === id);
                return `${p ? p.name : '玩家'}: ${wins}胜`;
            }).join(' | ')}`
        );
    }

    // 处理游戏结束
    function handleGameEnd(data) {
        addLog(`游戏结束！${data.winner_name} 获得最终胜利！`, 'system');
        showResultModal(
            '👑',
            `${data.winner_name} 获胜！`,
            '游戏结束，恭喜获胜者！'
        );

        // 3秒后返回大厅
        setTimeout(() => {
            localStorage.clear();
            window.location.href = '/';
        }, 5000);
    }

    // 显示结果模态框
    function showResultModal(icon, title, message) {
        elements.resultIcon.textContent = icon;
        elements.resultTitle.textContent = title;
        elements.resultMessage.textContent = message;
        elements.resultModal.classList.add('active');
    }

    // 关闭结果模态框
    elements.resultCloseBtn.addEventListener('click', function() {
        elements.resultModal.classList.remove('active');
    });

    // 关闭模态框
    document.querySelectorAll('.close-btn').forEach(btn => {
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

    // 添加日志
    function addLog(message, type = '') {
        const entry = document.createElement('div');
        entry.className = 'log-entry ' + type;
        entry.textContent = `[${new Date().toLocaleTimeString()}] ${message}`;
        elements.gameLog.appendChild(entry);
        elements.gameLog.scrollTop = elements.gameLog.scrollHeight;
    }

    // 添加聊天消息
    function addChatMessage(sender, text, isSystem = false) {
        const msg = document.createElement('div');
        msg.className = 'chat-message' + (isSystem ? ' system' : '');

        if (isSystem) {
            msg.textContent = text;
        } else {
            msg.innerHTML = `<div class="sender">${escapeHtml(sender)}</div><div class="text">${escapeHtml(text)}</div>`;
        }

        elements.chatMessages.appendChild(msg);
        elements.chatMessages.scrollTop = elements.chatMessages.scrollHeight;
    }

    // 发送聊天消息
    function sendChatMessage() {
        const message = elements.chatInput.value.trim();
        if (!message) return;

        if (ws && ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({
                type: 'chat',
                data: { message: message }
            }));
            elements.chatInput.value = '';
        }
    }

    elements.sendChatBtn.addEventListener('click', sendChatMessage);
    elements.chatInput.addEventListener('keypress', function(e) {
        if (e.key === 'Enter') {
            sendChatMessage();
        }
    });

    // HTML转义
    function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    // 初始化
    connectWebSocket();
    fetchGameState();
});
