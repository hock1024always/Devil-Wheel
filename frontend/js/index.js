// 首页逻辑
document.addEventListener('DOMContentLoaded', function() {
    // 获取元素
    const createButtons = document.querySelectorAll('.mode-card button');
    const joinBtn = document.getElementById('joinBtn');
    const roomIdInput = document.getElementById('roomId');
    const playerNameInput = document.getElementById('playerName');
    const modal = document.getElementById('createRoomModal');
    const closeBtn = document.querySelector('.close');
    const createRoomBtn = document.getElementById('createRoomBtn');
    const roomNameInput = document.getElementById('roomName');
    const maxPlayersSelect = document.getElementById('maxPlayers');

    let selectedMaxPlayers = 2;

    // 创建房间按钮点击事件
    createButtons.forEach(button => {
        button.addEventListener('click', function() {
            const card = this.parentElement;
            selectedMaxPlayers = parseInt(card.dataset.players);
            maxPlayersSelect.value = selectedMaxPlayers;
            modal.style.display = 'block';
        });
    });

    // 关闭模态框
    closeBtn.addEventListener('click', function() {
        modal.style.display = 'none';
    });

    // 点击模态框外部关闭
    window.addEventListener('click', function(event) {
        if (event.target === modal) {
            modal.style.display = 'none';
        }
    });

    // 创建房间
    createRoomBtn.addEventListener('click', async function() {
        const roomName = roomNameInput.value.trim();
        if (!roomName) {
            alert('请输入房间名称');
            return;
        }

        try {
            const response = await fetch('/api/room/create', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    name: roomName,
                    max_players: parseInt(maxPlayersSelect.value)
                })
            });

            const result = await response.json();
            if (result.code === 200) {
                // 创建成功，跳转到等待其他玩家加入的页面
                localStorage.setItem('roomId', result.data.id);
                localStorage.setItem('playerId', 'creator'); // 创建者暂时没有playerId
                window.location.href = `/game?room=${result.data.id}`;
            } else {
                alert('创建房间失败: ' + result.error);
            }
        } catch (error) {
            console.error('创建房间失败:', error);
            alert('网络错误，请重试');
        }

        modal.style.display = 'none';
    });

    // 加入房间
    joinBtn.addEventListener('click', async function() {
        const roomId = roomIdInput.value.trim();
        const playerName = playerNameInput.value.trim();

        if (!roomId || !playerName) {
            alert('请输入房间ID和玩家名称');
            return;
        }

        try {
            const response = await fetch('/api/room/join', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    room_id: roomId,
                    name: playerName
                })
            });

            const result = await response.json();
            if (result.code === 200) {
                // 加入成功，跳转到游戏页面
                localStorage.setItem('roomId', result.data.room.id);
                localStorage.setItem('playerId', result.data.player.id);
                localStorage.setItem('playerName', result.data.player.name);
                window.location.href = `/game?room=${result.data.room.id}`;
            } else {
                alert('加入房间失败: ' + result.error);
            }
        } catch (error) {
            console.error('加入房间失败:', error);
            alert('网络错误，请重试');
        }
    });

    // 加载房间列表
    loadRoomList();

    // 定期刷新房间列表
    setInterval(loadRoomList, 5000);
});

// 加载房间列表
async function loadRoomList() {
    try {
        // 这里可以添加获取房间列表的API调用
        // 暂时显示空状态
        const container = document.getElementById('roomsContainer');
        container.innerHTML = '<p>暂无可用房间</p>';
    } catch (error) {
        console.error('加载房间列表失败:', error);
    }
}