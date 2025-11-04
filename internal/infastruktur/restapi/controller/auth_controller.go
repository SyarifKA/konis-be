package controller

import (
	"net/http"

	"github.com/SyarifKA/konis-be/internal/application/dto"
	"github.com/SyarifKA/konis-be/internal/application/usecase"
	"github.com/labstack/echo"
)

type AuthController struct {
	auth *usecase.AuthUseCase
}

func NewAuthController(auth *usecase.AuthUseCase) *AuthController {
	return &AuthController{
		auth: auth,
	}
}

func (a *AuthController) Register(c echo.Context) error {
	form := new(dto.CreateUserReq)
	if err := c.Bind(form); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "invalid request body",
		})
	}

	user, err := a.auth.Register(*form)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "user registered successfully",
		"data":    user,
	})
}

func (a *AuthController) Login(c echo.Context) error {
	var status *dto.ApiStatus
	form := new(dto.LoginUserReq)
	if err := c.Bind(form); err != nil {
		status = dto.StatusBadRequest
		return c.JSON(status.Code, status.Response(nil))
	}

	result, status := a.auth.Login(*form)
	if status != nil {
		return c.JSON(status.Code, status.Response(nil))
	}

	status = dto.StatusOK

	return c.JSON(status.Code, status.Response(result))
}
