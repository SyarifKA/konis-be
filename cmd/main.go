package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/SyarifKA/konis-be/internal/infastruktur/database"
	"github.com/SyarifKA/konis-be/internal/infastruktur/restapi/router"
	"github.com/SyarifKA/konis-be/pkg/config"
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
)

func main() {
	conf, err := config.ParseConfig()
	if err != nil {
		log.Fatalf("Error when read configuration : %s", err.Error())
	}

	db, err := database.GormClient(conf.GetGormAddress())
	if err != nil {
		fmt.Println("Error when connect to database : %s", err.Error())
	}

	app := echo.New()

	// app.GET("/swagger/*", echoSwagger.WrapHandler)

	api := app.Group("/api/v1")
	// api.Use(mw.Slog4me(slg))
	api.Use(middleware.Secure())
	api.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://127.0.0.1:3000"},
		AllowMethods:     []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderAuthorization, echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		AllowCredentials: true,
	}))

	router.SetupRouter(api, db, conf)

	if err = app.Start(conf.GetListenAddress()); err != nil {
		log.Fatalf("Error when start restapi : %s", err.Error())
	}
}
