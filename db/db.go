package db

import (
	"fmt"
	"lamp-api/model"
	"lamp-api/util"
	"log"

	"strconv"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	if err := godotenv.Load(); err != nil {
		log.Println("未找到.env文件")
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		util.GetEnv("DB_USER", "root"),
		util.GetEnv("DB_PASSWORD", ""),
		util.GetEnv("DB_HOST", "localhost"),
		util.GetEnv("DB_PORT", "3306"),
		util.GetEnv("DB_NAME", "lamp_db"),
		util.GetEnv("DB_CHARSET", "utf8mb4"),
	)
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	//配置连接池
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("获取 sql.DB 失败: %v", err)
	}

	maxIdle, _ := strconv.Atoi(util.GetEnv("DB_MAX_IDLE_CONNS", "10"))
	maxOpen, _ := strconv.Atoi(util.GetEnv("DB_MAX_OPEN_CONNS", "100"))
	lifetime, _ := strconv.Atoi(util.GetEnv("DB_CONN_MAX_LIFETIME", "3600"))

	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetConnMaxLifetime(time.Duration(lifetime) * time.Second)
	//自动迁移表结构
	err = DB.AutoMigrate(&model.Lamp{})
	if err != nil {
		log.Fatalf("自动迁移失败: %v", err)
	}
}
