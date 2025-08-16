package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Mubassir likes to swim around in his diapers while gooning to skibidi toilet")
	})
	e.Logger.Fatal(e.Start(":1323"))
}
