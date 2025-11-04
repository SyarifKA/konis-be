package router

import (
	"github.com/SyarifKA/konis-be/internal/application/usecase"
	"github.com/SyarifKA/konis-be/internal/infastruktur/restapi/controller"
	"github.com/SyarifKA/konis-be/pkg/config"
	"github.com/labstack/echo"
	"gorm.io/gorm"
)

func RegisterAuth(g *echo.Group, db *gorm.DB, conf *config.Config) {
	const resource = "auth"

	// rbac.AddAcl(resource, enum.RoleAdmin, rbac.Delete, rbac.View, rbac.Update)
	// rbac.AddAcl(resource, enum.RoleUser, rbac.Delete, rbac.View, rbac.Update)
	// rbac.AddAcl(resource, enum.RoleViewer, rbac.Delete, rbac.View, rbac.Update)

	auth := usecase.NewAuthUseCase(db, conf)
	ctrl := controller.NewAuthController(auth)
	// m := middleware.NewJwtMiddleware(conf.JwtSecret, resource, usecase.NewRoleUseCase(db))

	g.POST("/register", ctrl.Register)
	g.POST("/login", ctrl.Login)
	// g.GET("/oauth2/callback", ctrl.Oauth2Callback)
	// g.POST("/oauth2/token/refresh", ctrl.Oauth2RefreshToken)

	// g.GET("/session", ctrl.Session)
	// g.GET("/logout", ctrl.Logout)
}
