package service

import (
	"net/http"

	"devil-wheel/config"
	"devil-wheel/models"

	"github.com/gin-gonic/gin"
)

// GetItemConfig 获取道具配置
func GetItemConfig(c *gin.Context) {
	var items []models.ItemConfig
	if err := config.DB.Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取道具配置失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": items,
	})
}

// 初始化道具配置（后续可以从JSON文件读取）
func InitItemConfig() {
	defaultItems := []models.ItemConfig{
		{Type: "converter", Name: "实弹虚弹转换器", Description: "将一颗实弹转换为虚弹", Probability: 0.2, MaxQuantity: 1},
		{Type: "knife", Name: "伤害翻倍刀", Description: "下次射击伤害翻倍", Probability: 0.15, MaxQuantity: 1},
		{Type: "beer", Name: "退子弹的啤酒", Description: "退出一颗子弹", Probability: 0.15, MaxQuantity: 2},
		{Type: "clip", Name: "偷别人道具的夹子", Description: "随机偷取其他玩家一个道具", Probability: 0.1, MaxQuantity: 1},
		{Type: "cigarette", Name: "恢复伤害的烟", Description: "恢复部分生命值", Probability: 0.15, MaxQuantity: 2},
		{Type: "handcuffs", Name: "锁住对方一回合的手铐", Description: "锁住目标玩家一回合", Probability: 0.1, MaxQuantity: 1},
	}

	for _, item := range defaultItems {
		var existing models.ItemConfig
		if err := config.DB.First(&existing, "type = ?", item.Type).Error; err != nil {
			config.DB.Create(&item)
		}
	}
}