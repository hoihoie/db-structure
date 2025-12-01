package router

import (
	"context"
	"eCommerce/config"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Router struct {
	config *config.Config

	engine *gin.Engine
}

func NewRouter(config *config.Config) (*Router, error) {
	r := &Router{
		config: config,
		engine: gin.New(),
	}

	//서버 실행 코드
	r.engine.Use(r.requestTimeOutMiddleWare(5 * time.Second))

	return r, r.engine.Run(config.ServerInfo.Port)
}

func (r *Router) requestTimeOutMiddleWare(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)

		defer cancel()

		c.Request = c.Request.WithContext(ctx)
		done := make(chan struct{})

		go func() {
			defer close(done)
		}()

		select {
		case <-done:
		case <-ctx.Done():
			c.AbortWithStatusJSON(http.StatusRequestTimeout, gin.H{"error": "Request timeout"})
		}
	}
}
