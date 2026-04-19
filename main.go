package main

import (
	"lamp-api/db"
	"lamp-api/router"
	"lamp-api/util"
)

func main() {
	//初始化数据库
	db.InitDB()

	r := router.SetupRouter()

	port := util.GetEnv("APP_PORT", "8080")
	r.Run(":" + port)
}
