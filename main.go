package main

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"os"

	"github.com/PedroBinotto/website/templates"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
	_ "github.com/lib/pq"
)

func main() {
	logFile, logFileErr := os.OpenFile("server.log.jsonl", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if logFileErr != nil {
		panic(logFileErr)
	}

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(getEnv("DB_USER", ""), getEnv("DB_PASSWORD", "")),
		Host:     getEnv("DB_HOST", "localhost") + ":" + getEnv("DB_PORT", "5432"),
		Path:     getEnv("DB_NAME", ""),
		RawQuery: "sslmode=disable",
	}
	db, err := sql.Open("postgres", dsn.String())
	if err != nil {
		panic("Unable to configure application database: " + err.Error())
	}
	// sql.Open only validates its arguments; Ping actually opens a connection.
	if err := db.Ping(); err != nil {
		panic("Unable to connect to application database: " + err.Error())
	}

	app := &App{db: db, siteURL: getEnv("SITE_URL", "https://pedrobinotto.xyz")}

	e := echo.New()
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		var he *echo.HTTPError
		if errors.As(err, &he) && he.Code == http.StatusNotFound && !c.Response().Committed {
			c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
			c.Response().WriteHeader(http.StatusNotFound)
			if renderErr := templates.Layout(templates.NotFound()).Render(c.Request().Context(), c.Response().Writer); renderErr != nil {
				c.Logger().Error(renderErr)
			}
			return
		}
		e.DefaultHTTPErrorHandler(err, c)
	}
	e.Logger.SetOutput(logFile)
	e.Logger.SetLevel(log.INFO)
	e.Use(middleware.Recover())
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Output: logFile,
	}))

	e.Static("/static", "static")
	e.Static("/css", "css")
	e.Static("/", "public")

	e.GET("/", staticPage(templates.Index()))
	e.GET("/hello", staticPage(templates.Hello()))
	e.GET("/resume", staticPage(templates.Resume()))
	e.GET("/playground", staticPage(templates.Playground()))

	e.GET("/blogs", app.handleBlogs)
	e.GET("/blog/:slug", app.handleBlog)
	e.GET("/tags/:slug", app.handleTag)
	e.GET("/sitemap.xml", app.handleSitemap)

	e.Logger.Info("Server starting...")
	e.Logger.Fatal(e.Start(":8080"))
}

// getEnv returns the value of the environment variable key, or fallback when it is unset or empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// render writes a templ component as an HTML response.
func render(c echo.Context, component templ.Component) error {
	c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
	return component.Render(c.Request().Context(), c.Response().Writer)
}

func staticPage(content templ.Component) echo.HandlerFunc {
	return func(c echo.Context) error {
		return render(c, templates.Layout(content))
	}
}
