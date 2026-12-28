package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"k8s.io/apimachinery/pkg/api/resource"
)

func main() {
	e := newServer()
	if err := e.Start(":8090"); err != nil {
		e.Logger.Error("failed to start echo server", "error", err)
	}
}

func newServer() *echo.Echo {
	e := echo.New()
	e.GET("/stream", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextPlain)
		c.Response().WriteHeader(http.StatusOK)

		intervalS := c.QueryParam("interval")
		if intervalS == "" {
			intervalS = "1s"
		}
		interval, err := time.ParseDuration(intervalS)
		if err != nil {
			interval = time.Second
		}
		// Echo's Flush discards write errors and panics for unsupported
		// writers. After committing the headers, flush the underlying writer
		// directly but keep all writes going through Echo for accounting.
		w := c.Response()
		if r, ok := w.(*echo.Response); ok {
			w = r.Unwrap()
		}
		controller := http.NewResponseController(w)
		enc := json.NewEncoder(c.Response())
		for {
			if err := enc.Encode(fmt.Sprintf("%s / %s", time.Now(), os.Getenv("KUBE_NODE_NAME"))); err != nil {
				return err
			}
			if err := controller.Flush(); err != nil {
				return err
			}
			time.Sleep(interval)
		}
	})

	e.GET("/hello", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextPlain)
		c.Response().WriteHeader(http.StatusOK)

		enc := json.NewEncoder(c.Response())
		return enc.Encode(fmt.Sprintf("%s / %s", time.Now(), os.Getenv("KUBE_NODE_NAME")))
	})

	e.POST("/echo", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextPlain)
		c.Response().WriteHeader(http.StatusOK)

		data := c.FormValue("data")

		enc := json.NewEncoder(c.Response())
		return enc.Encode(fmt.Sprintf("%s / %s / %v", time.Now(), os.Getenv("KUBE_NODE_NAME"), data))
	})

	e.GET("/headers", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextPlain)
		c.Response().WriteHeader(http.StatusOK)

		enc := json.NewEncoder(c.Response())
		for name, headers := range c.Request().Header {
			for _, h := range headers {
				if err := enc.Encode(fmt.Sprintf("%s: %s", name, h)); err != nil {
					return err
				}
			}
		}
		return nil
	})

	e.GET("/speed", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextPlain)
		c.Response().WriteHeader(http.StatusOK)

		sizeS := c.QueryParam("size")
		if sizeS == "" {
			sizeS = "10Mi"
		}
		quantity, err := resource.ParseQuantity(sizeS)
		if err != nil {
			return c.String(http.StatusInternalServerError, fmt.Sprintf("failed to parse quantity: %v\n", err))
		}

		data := make([]byte, quantity.Value())

		_, err = c.Response().Write(data)
		return err
	})

	e.GET("/", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextPlain)
		c.Response().WriteHeader(http.StatusOK)

		help := `Usage:
> curl http://example.com/headers
> curl http://example.com/hello
> curl http://example.com/stream
> curl http://example.com/stream?interval=0.5s
> curl http://example.com/speed?size=10Gi -o /dev/null
> echo -n "blafasel"| curl  --data-urlencode data@- http://example.com/echo
`

		_, err := c.Response().Write([]byte(help))
		return err
	})

	e.Use(middleware.RequestLogger())
	return e
}
