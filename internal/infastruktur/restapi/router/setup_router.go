package router

import (
	"github.com/SyarifKA/konis-be/pkg/config"
	"github.com/labstack/echo"
	"gorm.io/gorm"
)

func SetupRouter(g *echo.Group, db *gorm.DB, conf *config.Config) {
	RegisterAuth(g.Group("/auth"), db, conf)
}
