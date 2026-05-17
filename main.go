package main

import (
	"os"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/buffalo/render"
)

func status(c buffalo.Context) error {
	r := render.New(render.Options{})
	return c.Render(200, r.JSON(map[string]any{"service": "buffalo", "databaseConfigured": os.Getenv("DATABASE_URL") != ""}))
}

func main() {
	app := buffalo.New(buffalo.Options{Env: "production", Addr: ":8080"})
	app.GET("/", status)
	app.GET("/healthz", status)
	if err := app.Serve(); err != nil {
		panic(err)
	}
}
