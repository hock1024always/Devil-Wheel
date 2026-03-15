package service

import (
	"net/http"

	"devil-wheel/models"

	"github.com/gin-gonic/gin"
)

// GetItemConfig 获取道具配置
func GetItemConfig(c *gin.Context) {
	items := make([]gin.H, 0)
	for itemType, info := range models.ItemInfo {
		items = append(items, gin.H{
			"type":        itemType,
			"name":        info.Name,
			"description": info.Description,
			"emoji":       info.Emoji,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": items,
	})
}
