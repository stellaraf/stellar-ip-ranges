package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.stellar.af/stellar-ip-ranges/constants"
	"go.stellar.af/stellar-ip-ranges/lib"
	"go.stellar.af/stellar-ip-ranges/types"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	r.RequestURI = r.URL.String()
	app := echo.New()

	app.Use(middleware.Recover())
	app.Use(middleware.Gzip())
	app.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAccessControlAllowOrigin},
	}))

	app.GET("/rapid7*", lib.Rapid7Handler)

	app.GET("/crowdstrike*", lib.CrowdstrikeHandler)

	app.GET("/geofeed*", lib.GeofeedHandler)

	app.GET("/ip/gotoassist", textListHandler(constants.GOTOASSIST_IP4))
	app.GET("/url/gotoassist", textListHandler(constants.GOTOASSIST_DOMAINS))
	app.GET("/ip/ninja", textListHandler(constants.NINJA_IP4))
	app.GET("/url/ninja", textListHandler(constants.NINJA_DOMAINS))
	app.GET("/badips", textListHandler(constants.BAD_IPS))

	app.GET("/*", lib.BaseHandler)

	app.ServeHTTP(w, r)
}

func textListHandler(list types.List) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		ctx.Response().Header().Set(echo.HeaderAccessControlAllowOrigin, "*")
		return ctx.String(http.StatusOK, list.Text())
	}
}
