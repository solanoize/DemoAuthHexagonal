package user

import (
	"demoauthhexagonal/src/core/domain"
	"demoauthhexagonal/src/core/port"

	"github.com/gofiber/fiber/v3"
)

type userHandler struct {
	Router      fiber.Router
	UserUseCase port.UserUseCase
}

func NewUserHandler(
	router fiber.Router,
	userUseCase port.UserUseCase,
	userMiddleware UserMiddleware,
) {

	handler := &userHandler{UserUseCase: userUseCase, Router: router}

	router.Post("/register", handler.Register)
	router.Post("/signin", handler.SignIn)
	router.Get("/profile", userMiddleware.IsAuthenticated(), handler.Profile)
}

func (u *userHandler) Profile(ctx fiber.Ctx) error {
	email := ctx.Locals("email")

	return ctx.JSON(fiber.Map{"detail": email})
}

func (a *userHandler) Register(ctx fiber.Ctx) error {
	reqDTO := UserRegisterDTO{}

	err := ctx.Bind().JSON(&reqDTO)
	if err != nil {
		ctx.Status(fiber.StatusBadRequest)
		return ctx.JSON(map[string]string{"detail": err.Error()})
	}

	user := domain.User{
		Username:  reqDTO.Username,
		Email:     reqDTO.Email,
		Password:  reqDTO.Password,
		FirstName: reqDTO.FirstName,
		LastName:  reqDTO.LastName,
		IsActive:  true,
	}

	user, err = a.UserUseCase.Register(user)

	if err != nil {
		ctx.Status(fiber.StatusBadRequest)
		return ctx.JSON(map[string]string{"detail": err.Error()})
	}

	ctx.Status(fiber.StatusCreated)
	return ctx.JSON(UserResponseDTO{
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}

func (a *userHandler) SignIn(ctx fiber.Ctx) error {
	reqDTO := UserSignInDTO{}

	err := ctx.Bind().JSON(&reqDTO)
	if err != nil {
		ctx.Status(fiber.StatusBadRequest)
		return ctx.JSON(map[string]string{"detail": err.Error()})
	}

	token, err := a.UserUseCase.SignIn(reqDTO.Email, reqDTO.Password)
	if err != nil {
		ctx.Status(fiber.StatusBadRequest)
		return ctx.JSON(map[string]string{"detail": err.Error()})
	}

	respDTO := UserResponseTokenDTO{
		Token: token,
	}

	ctx.Status(fiber.StatusOK)
	return ctx.JSON(respDTO)

}
