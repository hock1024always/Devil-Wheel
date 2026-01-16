// 恶魔轮盘游戏前端逻辑
class DevilWheelApp {
    constructor() {
        this.apiBase = 'http://localhost:8080/api';
        this.currentRoom = null;
        this.currentGame = null;
        this.playerId = null;

        this.init();
    }

    init() {
        this.bindEvents();
        this.generatePlayerId();
    }

    bindEvents() {
        // 创建房间表单
        document.getElementById('create-room-form').addEventListener('submit', (e) => {
            e.preventDefault();
            this.createRoom();
        });

        // 加入房间表单
        document.getElementById('join-room-form').addEventListener('submit', (e) => {
            e.preventDefault();
            this.joinRoom();
        });

        // 模态框关闭
        document.querySelector('.modal-close').addEventListener('click', () => {
            this.closeModal();
        });

        // 点击模态框外部关闭
        document.getElementById('room-modal').addEventListener('click', (e) => {
            if (e.target === document.getElementById('room-modal')) {
                this.closeModal();
            }
        });

        // 开始游戏按钮
        document.getElementById('start-game-btn').addEventListener('click', () => {
            this.startGame();
        });

        // 离开房间按钮
        document.getElementById('leave-room-btn').addEventListener('click', () => {
            this.leaveRoom();
        });

        // 刷新房间列表
        document.getElementById('refresh-rooms').addEventListener('click', () => {
            this.refreshRoomList();
        });
    }

    generatePlayerId() {
        this.playerId = 'player_' + Date.now() + '_' + Math.random().toString(36).substr(2, 9);
    }

    // 显示通知
    showNotification(message, type = 'info') {
        const notification = document.getElementById('notification');
        const messageElement = document.getElementById('notification-message');

        messageElement.textContent = message;
        notification.className = `notification ${type}`;
        notification.style.display = 'block';

        setTimeout(() => {
            notification.style.display = 'none';
        }, 3000);
    }

    // 创建房间
    async createRoom() {
        const roomName = document.getElementById('room-name').value.trim();
        const playerName = document.getElementById('player-name').value.trim();
        const maxPlayers = parseInt(document.getElementById('max-players').value);

        if (!roomName || !playerName) {
            this.showNotification('请填写完整信息', 'error');
            return;
        }

        try {
            const response = await fetch(`${this.apiBase}/room/create`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    name: roomName,
                    max_players: maxPlayers,
                    creator_name: playerName
                })
            });

            const data = await response.json();

            if (response.ok) {
                this.currentRoom = data;
                this.showNotification('房间创建成功！', 'success');
                this.showRoomModal(data);
                this.refreshRoomList();
            } else {
                this.showNotification(data.error || '创建房间失败', 'error');
            }
        } catch (error) {
            console.error('创建房间失败:', error);
            this.showNotification('网络错误，请重试', 'error');
        }
    }

    // 加入房间
    async joinRoom() {
        const roomId = document.getElementById('join-room-id').value.trim();
        const playerName = document.getElementById('join-player-name').value.trim();

        if (!roomId || !playerName) {
            this.showNotification('请填写完整信息', 'error');
            return;
        }

        try {
            const response = await fetch(`${this.apiBase}/room/join`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    room_id: roomId,
                    name: playerName
                })
            });

            const data = await response.json();

            if (response.ok) {
                this.currentRoom = data;
                this.showNotification('加入房间成功！', 'success');
                this.showRoomModal(data);
            } else {
                this.showNotification(data.error || '加入房间失败', 'error');
            }
        } catch (error) {
            console.error('加入房间失败:', error);
            this.showNotification('网络错误，请重试', 'error');
        }
    }

    // 显示房间模态框
    showRoomModal(roomData) {
        const modal = document.getElementById('room-modal');
        const title = document.getElementById('room-modal-title');
        const body = document.getElementById('room-modal-body');

        title.textContent = `房间: ${roomData.name} (${roomData.room_id})`;
        body.innerHTML = this.renderRoomDetails(roomData);

        modal.style.display = 'block';
    }

    // 渲染房间详情
    renderRoomDetails(roomData) {
        let html = `
            <div class="room-details">
                <p><strong>状态:</strong> ${this.getStatusText(roomData.status)}</p>
                <p><strong>玩家数量:</strong> ${roomData.players.length}/${roomData.max_players}</p>
            </div>
            <div class="player-list">
                <h4>玩家列表</h4>
        `;

        roomData.players.forEach(player => {
            const avatarLetter = player.name.charAt(0).toUpperCase();
            const statusClass = player.is_alive ? 'status-alive' : 'status-dead';
            const statusText = player.is_alive ? '存活' : '死亡';

            html += `
                <div class="player-item">
                    <div class="player-info">
                        <div class="player-avatar">${avatarLetter}</div>
                        <div class="player-details">
                            <h4>${player.name}</h4>
                            <p>生命值: ${player.health}</p>
                        </div>
                    </div>
                    <span class="player-status ${statusClass}">${statusText}</span>
                </div>
            `;
        });

        html += '</div>';
        return html;
    }

    // 获取状态文本
    getStatusText(status) {
        const statusMap = {
            'waiting': '等待中',
            'playing': '游戏中',
            'finished': '已结束'
        };
        return statusMap[status] || status;
    }

    // 关闭模态框
    closeModal() {
        document.getElementById('room-modal').style.display = 'none';
        this.currentRoom = null;
    }

    // 开始游戏
    async startGame() {
        if (!this.currentRoom) {
            this.showNotification('未选择房间', 'error');
            return;
        }

        try {
            const response = await fetch(`${this.apiBase}/game/start`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    room_id: this.currentRoom.room_id
                })
            });

            const data = await response.json();

            if (response.ok) {
                this.currentGame = data;
                this.showNotification('游戏开始！', 'success');
                // TODO: 跳转到游戏页面
                console.log('游戏数据:', data);
            } else {
                this.showNotification(data.error || '开始游戏失败', 'error');
            }
        } catch (error) {
            console.error('开始游戏失败:', error);
            this.showNotification('网络错误，请重试', 'error');
        }
    }

    // 离开房间
    leaveRoom() {
        this.closeModal();
        this.showNotification('已离开房间', 'info');
    }

    // 刷新房间列表
    async refreshRoomList() {
        // TODO: 实现获取房间列表的API
        this.showNotification('房间列表刷新功能开发中', 'info');
    }
}

// 页面加载完成后初始化应用
document.addEventListener('DOMContentLoaded', () => {
    new DevilWheelApp();
});