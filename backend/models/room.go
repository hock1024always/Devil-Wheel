package models

// 房间状态
const (
	RoomStatusWaiting  = "waiting"
	RoomStatusPlaying  = "playing"
	RoomStatusFinished = "finished"
)

// 游戏状态
const (
	GameStatusPlaying  = "playing"
	GameStatusFinished = "finished"
)

// 道具类型
const (
	ItemMagnifyingGlass = "magnifying_glass" // 放大镜 - 查看当前子弹
	ItemCigarette       = "cigarette"        // 香烟 - 回复1血
	ItemHandcuffs       = "handcuffs"        // 手铐 - 跳过对手回合
	ItemKnife           = "knife"            // 锯子 - 伤害翻倍
	ItemBeer            = "beer"             // 饮料 - 退掉当前子弹
	ItemRemote          = "remote"           // 遥控器 - 多人模式改变回合顺序
)

// 道具信息
var ItemInfo = map[string]struct {
	Name        string
	Description string
	Emoji       string
}{
	ItemMagnifyingGlass: {"放大镜", "查看当前子弹是实弹还是空弹", "🔍"},
	ItemCigarette:       {"香烟", "恢复1点生命值", "🚬"},
	ItemHandcuffs:       {"手铐", "使目标玩家跳过下一回合", "⛓️"},
	ItemKnife:           {"锯子", "下次射击伤害翻倍", "🪚"},
	ItemBeer:            {"饮料", "退掉当前子弹", "🥤"},
	ItemRemote:          {"遥控器", "改变回合顺序(多人模式)", "📱"},
}

// 游戏配置
const (
	MaxHealth       = 4 // 最大生命值
	RoundsPerGame   = 3 // 每场游戏局数
	MinBulletsRound1 = 2 // 第1局最少子弹
	MaxBulletsRound1 = 4 // 第1局最多子弹
	MinBulletsRound2 = 2 // 第2局最少子弹
	MaxBulletsRound2 = 6 // 第2局最多子弹
	MinBulletsRound3 = 2 // 第3局最少子弹
	MaxBulletsRound3 = 8 // 第3局最多子弹
)
