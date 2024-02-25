package services

import (
	"decision-module/services/database"
	"decision-module/services/redis"
	"fmt"
)

func Register() {
	fmt.Println("Registering services")
	database.Init()
	redis.Init()
}
