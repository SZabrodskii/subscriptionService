// @title Subscription Service API
// @version 1.0
// @description REST-сервис для управления пользовательскими подписками.
// @host localhost:8040
// @BasePath /api/v1
package main

import (
	"go.uber.org/fx"
	"subService/config"
	"subService/db"
	"subService/handler"
	"subService/logger"
	"subService/middleware"
	"subService/migrations"
	"subService/repository"
	"subService/router"
	"subService/service"
	"subService/utils"
)

// @title Subscriptions API
// @version 1.0
// @BasePath /api/v1
func main() {
	app := fx.New(
		config.Provide(),
		logger.Provide(),
		migrations.Module(),
		db.Provide(),
		utils.Module(),
		repository.Provide(),
		service.Provide(),
		handler.Provide(),
		middleware.Module(),
		router.Module(),
	)

	app.Run()
}
