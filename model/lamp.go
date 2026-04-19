package model

import (
	"time"

	"gorm.io/gorm"
)

// Lamp 灯具信息模型
type Lamp struct {
    ID        string `json:"id" gorm:"primaryKey;type:varchar(36)"` // UUID
    Brand     string `json:"brand" gorm:"not null;index" binding:"required"`     // 品牌
    Model     string `json:"model" gorm:"not null;index" binding:"required"`     // 型号（建议加唯一索引）
    Power     int    `json:"power" gorm:"not null" binding:"required,min=1"`     // 功率（W）
    ColorTemp int    `json:"color_temp" gorm:"not null" binding:"required,min=2700,max=6500"` // 色温（K）

    CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
    DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // 支持软删除
}
