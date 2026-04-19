package main

import (
	"demoauthhexagonal/src/modules/user"
	"demoauthhexagonal/src/settings"

	"github.com/gofiber/fiber/v3"
)

func Hello(ctx fiber.Ctx) error {
	ctx.Status(fiber.StatusOK)
	return ctx.JSON(map[string]string{"ping": "pong"})
}

func main() {
	loader := settings.Loader()

	log := settings.Log(loader.Logging)
	connection := settings.Connection(loader.Database)

	entities := []any{&user.UserEntity{}}
	settings.Migration(log, connection, entities)

	application := fiber.New()
	application.Get("/", Hello)

	userRouter := application.Group("/user")
	userRepository := user.NewUserRepository(connection)
	userUseCase := user.NewUserUseCase(log, loader.App, userRepository)
	userMiddleware := user.NewUserMiddleware(log, userUseCase)
	user.NewUserHandler(userRouter, userUseCase, *userMiddleware)

	log.Println("Application running at: " + loader.Server.Host + ":" + loader.Server.Port)

	_ = application.Listen(loader.Server.Host + ":" + loader.Server.Port)
}
