// 游戏页面逻辑
document.addEventListener('DOMContentLoaded', function() {
    // 获取URL参数
    const urlParams = new URLSearchParams(window.location.search);
    const roomId = urlParams.get('room') || localStorage.getItem('roomId');
    const playerId = localStorage.getItem('playerId');
    const playerName = localStorage.getItem('playerName');

    if (!roomId || !playerId) {
        alert('房间信息不完整，请重新加入');
        window.location.href = '/';
        return;
    }

    // WebSocket连接
    let ws = null;
    connectWebSocket();

    // 获取元素
    const startGameBtn = document.getElementById('startGameBtn');
    const spinBtn = document.getElementById('spinBtn');
    const shootBtn = document.getElementById('shootBtn');
    const useItemBtn = document.getElementById('useItemBtn');
    const skipBtn = document.getElementById('skipBtn');
    const itemModal = document.getElementById('itemModal');
    const closeBtn = document.querySelector('.close');

    let currentGameState = null;
    let myItems = [];
    let isGameCreator = false; // 是否为房间创建者

    // 初始化页面
    initializeGame();

    // 旋转轮盘
    spinBtn.addEventListener('click', function() {
        if (ws && ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({
                type: 'spin_wheel',
                player_id: playerId
            }));
        }
    });

    // 开枪
    shootBtn.addEventListener('click', function() {
        sendGameAction('shoot');
    });

    // 使用道具
    useItemBtn.addEventListener('click', function() {
        if (myItems.length > 0) {
            showItemModal();
        } else {
            alert('你没有可用的道具');
        }
    });

    // 跳过回合
    skipBtn.addEventListener('click', function() {
        sendGameAction('skip');
    });

    // 关闭道具模态框
    closeBtn.addEventListener('click', function() {
        itemModal.style.display = 'none';
    });

    // 开始游戏
    startGameBtn.addEventListener('click', async function() {
        try {
            const response = await fetch(`/api/room/${roomId}/start`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                }
            });

            const result = await response.json();
            if (result.code === 200) {
                addLogEntry('游戏开始！');
                startGameBtn.style.display = 'none';
                enableGameControls();
            } else {
                alert('开始游戏失败: ' + result.error);
            }
        } catch (error) {
            console.error('开始游戏失败:', error);
            alert('网络错误，请重试');
        }
    });

    // 点击模态框外部关闭
    window.addEventListener('click', function(event) {
        if (event.target === itemModal) {
            itemModal.style.display = 'none';
        }
    });

    // WebSocket连接
    function connectWebSocket() {
        ws = new WebSocket(`ws://localhost:8080/ws/${roomId}`);

        ws.onopen = function(event) {
            console.log('WebSocket连接成功');
            addLogEntry('已连接到游戏服务器');
        };

        ws.onmessage = function(event) {
            const message = JSON.parse(event.data);
            handleWebSocketMessage(message);
        };

        ws.onclose = function(event) {
            console.log('WebSocket连接关闭');
            addLogEntry('与服务器断开连接');
        };

        ws.onerror = function(error) {
            console.error('WebSocket错误:', error);
            addLogEntry('连接服务器失败');
        };
    }

    // 处理WebSocket消息
    function handleWebSocketMessage(message) {
        console.log('收到WebSocket消息:', message);

        switch (message.type) {
            case 'game_update':
                handleGameUpdate(message.data);
                break;
            case 'player_joined':
                addLogEntry(`${message.data.name} 加入了游戏`);
                updatePlayerList();
                break;
            case 'wheel_spun':
                animateWheel(message.data.result);
                break;
            case 'game_action':
                handleGameAction(message.data);
                break;
            case 'item_used':
                handleItemUsed(message.data);
                break;
            case 'turn_changed':
                handleTurnChanged(message.data);
                break;
            default:
                console.log('未知消息类型:', message.type);
        }
    }

    // 处理游戏状态更新
    function handleGameUpdate(data) {
        if (data.action === 'shoot') {
            const playerName = data.player_id === playerId ? '你' : '对手';
            const resultText = data.is_real ? '实弹' : '虚弹';
            addLogEntry(`${playerName} 开枪射击，结果是${resultText}！`);

            if (data.is_real && data.damage > 0) {
                addLogEntry(`${playerName} 受到了 ${data.damage} 点伤害！`);
            }

            // 更新玩家状态
            updatePlayerList();
        }
    }

    // 处理道具使用
    function handleItemUsed(data) {
        const playerName = data.player_id === playerId ? '你' : '对手';
        const itemName = getItemName(data.item_type);
        addLogEntry(`${playerName} 使用了 ${itemName}`);

        // 更新道具列表
        updateItems();
    }

    // 处理回合切换
    function handleTurnChanged(data) {
        addLogEntry(`轮到玩家 ${data.current_player + 1} 行动`);
        updatePlayerList();
    }

    // 发送游戏动作
    function sendGameAction(action, itemType = '', targetId = '') {
        if (ws && ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({
                type: 'game_action',
                player_id: playerId,
                action: action,
                item_type: itemType,
                target_id: targetId
            }));
        }
    }

    // 初始化游戏
    async function initializeGame() {
        try {
            const response = await fetch(`/api/game/${roomId}/status`);
            const result = await response.json();

            if (result.code === 200) {
                updateGameState(result.data);

                // 检查游戏是否已经开始
                if (result.data.game && result.data.game.status === 'playing') {
                    addLogEntry('游戏已开始！');
                    enableGameControls();
                } else {
                    addLogEntry('等待其他玩家准备...');
                    disableGameControls();
                }
            } else {
                addLogEntry('等待游戏开始...');
                disableGameControls();
            }
        } catch (error) {
            console.error('初始化游戏失败:', error);
            addLogEntry('连接服务器失败，请刷新页面重试');
        }
    }

    // 启用游戏控制
    function enableGameControls() {
        document.getElementById('spinBtn').disabled = false;
        document.getElementById('shootBtn').disabled = false;
        document.getElementById('useItemBtn').disabled = false;
        document.getElementById('skipBtn').disabled = false;
    }

    // 禁用游戏控制
    function disableGameControls() {
        document.getElementById('spinBtn').disabled = true;
        document.getElementById('shootBtn').disabled = true;
        document.getElementById('useItemBtn').disabled = true;
        document.getElementById('skipBtn').disabled = true;
    }

    // 更新游戏状态
    function updateGameState(data) {
        currentGameState = data;

        // 更新房间信息
        document.getElementById('roomInfo').textContent = `房间: ${data.room.name}`;
        document.getElementById('roundInfo').textContent = `回合: ${data.game.round}`;

        // 更新玩家列表
        updatePlayerList();

        // 更新道具
        updateItems();

        // 更新子弹信息
        updateBulletInfo(data.game);
    }

    // 更新子弹信息显示
    function updateBulletInfo(game) {
        let bulletInfo = '';
        if (game.bullets && Array.isArray(game.bullets)) {
            const remaining = game.bullets.length;
            bulletInfo = `剩余子弹: ${remaining}`;
        }
        document.getElementById('bulletInfo').textContent = bulletInfo;
    }

    // 更新玩家列表
    function updatePlayerList() {
        const container = document.getElementById('playersContainer');
        if (!currentGameState || !currentGameState.room.players) return;

        container.innerHTML = '';

        currentGameState.room.players.forEach(player => {
            const playerCard = document.createElement('div');
            playerCard.className = `player-card ${player.is_alive ? 'alive' : 'dead'}`;

            if (currentGameState.game && currentGameState.game.current_player === player.position) {
                playerCard.classList.add('current');
            }

            playerCard.innerHTML = `
                <div>
                    <strong>${player.name}</strong>
                    <span>生命: ${player.health}/100</span>
                </div>
                <div>
                    ${player.is_alive ? '🟢 存活' : '🔴 死亡'}
                </div>
            `;

            container.appendChild(playerCard);
        });

        // 检查是否显示开始游戏按钮
        checkStartGameButton();
    }

    // 检查是否显示开始游戏按钮
    function checkStartGameButton() {
        if (!currentGameState || !currentGameState.room) return;

        const players = currentGameState.room.players;
        const gameStarted = currentGameState.game && currentGameState.game.status === 'playing';

        if (!gameStarted && players.length >= 2 && players.length <= 4) {
            // 检查是否是第一个玩家（创建者）
            const isFirstPlayer = players.length > 0 && players[0].id === playerId;
            if (isFirstPlayer) {
                startGameBtn.style.display = 'block';
                disableGameControls();
            } else {
                startGameBtn.style.display = 'none';
                addLogEntry('等待房主开始游戏...');
                disableGameControls();
            }
        } else if (gameStarted) {
            startGameBtn.style.display = 'none';
            enableGameControls();
        } else {
            startGameBtn.style.display = 'none';
            addLogEntry('需要至少2名玩家才能开始游戏');
            disableGameControls();
        }
    }

    // 更新道具
    function updateItems() {
        const container = document.getElementById('itemsContainer');
        if (!currentGameState || !currentGameState.room.players) return;

        const currentPlayer = currentGameState.room.players.find(p => p.id === playerId);
        if (!currentPlayer) return;

        myItems = currentPlayer.items || [];
        container.innerHTML = '';

        if (myItems.length === 0) {
            container.innerHTML = '<p>暂无道具</p>';
            return;
        }

        myItems.forEach(item => {
            const itemCard = document.createElement('div');
            itemCard.className = 'item-card';
            itemCard.innerHTML = `
                <span>${getItemName(item.item_type)}</span>
                <span>x${item.quantity}</span>
            `;
            container.appendChild(itemCard);
        });
    }

    // 显示道具模态框
    function showItemModal() {
        const itemList = document.getElementById('itemList');
        itemList.innerHTML = '';

        myItems.forEach(item => {
            const itemDiv = document.createElement('div');
            itemDiv.className = 'item-option';
            itemDiv.innerHTML = `
                <button class="btn-secondary" onclick="useItem('${item.item_type}')">
                    ${getItemName(item.item_type)} (x${item.quantity})
                </button>
            `;
            itemList.appendChild(itemDiv);
        });

        itemModal.style.display = 'block';
    }

    // 使用道具
    window.useItem = function(itemType) {
        sendGameAction('use_item', itemType);
        itemModal.style.display = 'none';
    };

    // 轮盘动画
    function animateWheel(result) {
        const wheel = document.getElementById('wheel');
        const pointer = document.querySelector('.wheel-pointer');

        // 禁用转盘按钮
        const spinBtn = document.getElementById('spinBtn');
        spinBtn.disabled = true;
        spinBtn.textContent = '转动中...';

        // 计算旋转角度：5-8圈 + 根据结果定位
        const baseRotation = 360 * (5 + Math.random() * 3); // 5-8圈
        const resultAngle = result === 'real' ? 0 : 180; // 实弹指向0度，虚弹指向180度
        const totalRotation = baseRotation + resultAngle;

        // 添加动画类
        wheel.classList.add('spinning');

        // 设置最终旋转角度
        wheel.style.transform = `rotate(${totalRotation}deg)`;

        // 动画结束后
        setTimeout(() => {
            wheel.classList.remove('spinning');
            spinBtn.disabled = false;
            spinBtn.textContent = '旋转轮盘';

            // 显示结果
            const resultText = result === 'real' ? '实弹！' : '虚弹！';
            addLogEntry(`轮盘结果: ${resultText}`);

            // 显示结果提示
            showResultModal(result, resultText);

        }, 3000);
    }

    // 显示结果模态框
    function showResultModal(result, text) {
        const modal = document.createElement('div');
        modal.className = 'result-modal';
        modal.innerHTML = `
            <div class="result-content ${result === 'real' ? 'danger' : 'safe'}">
                <h2>${text}</h2>
                <p>${result === 'real' ? '你受到了伤害！' : '安全！'}</p>
                <button onclick="this.parentElement.parentElement.remove()">确定</button>
            </div>
        `;
        document.body.appendChild(modal);

        // 3秒后自动移除
        setTimeout(() => {
            if (modal.parentElement) {
                modal.remove();
            }
        }, 3000);
    }

    // 处理游戏动作
    function handleGameAction(data) {
        addLogEntry(`${data.player_name}: ${getActionDescription(data.action)}`);
    }

    // 获取道具名称
    function getItemName(itemType) {
        const itemNames = {
            'converter': '实弹虚弹转换器',
            'knife': '伤害翻倍刀',
            'beer': '退子弹的啤酒',
            'clip': '偷别人道具的夹子',
            'cigarette': '恢复伤害的烟',
            'handcuffs': '锁住对方一回合的手铐'
        };
        return itemNames[itemType] || itemType;
    }

    // 获取动作描述
    function getActionDescription(action) {
        const descriptions = {
            'shoot': '开枪射击',
            'use_item': '使用道具',
            'skip': '跳过回合',
            'spin': '旋转轮盘'
        };
        return descriptions[action] || action;
    }

    // 添加日志条目
    function addLogEntry(message) {
        const logContainer = document.getElementById('gameLog');
        const logEntry = document.createElement('div');
        logEntry.className = 'log-entry';
        logEntry.textContent = `[${new Date().toLocaleTimeString()}] ${message}`;

        logContainer.appendChild(logEntry);
        logContainer.scrollTop = logContainer.scrollHeight;
    }
});