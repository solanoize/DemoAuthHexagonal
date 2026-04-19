package user

import (
	"demoauthhexagonal/src/core/port"
	"log"

	"github.com/gofiber/fiber/v3"
)

type UserMiddleware struct {
	Log         *log.Logger
	UserUseCase port.UserUseCase
}

func NewUserMiddleware(log *log.Logger, userUseCase port.UserUseCase) *UserMiddleware {
	return &UserMiddleware{
		Log:         log,
		UserUseCase: userUseCase,
	}
}

func (a *UserMiddleware) IsAuthenticated() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		token := ctx.Get("Authorization")

		if token == "" {
			ctx.Status(fiber.StatusUnauthorized)
			return ctx.JSON(fiber.Map{"detail": "Unauthorized"})
		}

		email, err := a.UserUseCase.VerifyJWTToken(token)
		if err != nil {
			a.Log.Println(err.Error())
			ctx.Status(fiber.StatusUnauthorized)
			return ctx.JSON(fiber.Map{"detail": "Invalid token credentials."})
		}

		// TODO: get user object from db using email and cache to redis.
		ctx.Locals("email", email)

		return ctx.Next()
	}
}
