package services

import (
	"decision-module/services/logger"
	"decision-module/services/redis"
	"fmt"
)

func Register() {
	fmt.Println("Registering services")
	redis.Init()
	logger.Init()
}
