package middleware

import (
	"ai-tutor-backend/internal/helper"
	"ai-tutor-backend/internal/log"
	"strings"

	"github.com/gin-gonic/gin"
)

func SetAccessTokenMiddleware(logger log.Logger) gin.HandlerFunc {
	return func(c *gin.Context){
		header := c.GetHeader("Authorization")

		scheme, token, ok := strings.Cut(header, " ")

		if !ok || scheme != "Bearer" || token == ""{
			c.AbortWithStatus(401)
			return
		}

		ctx := helper.SetAccessToken(c.Request.Context(), token)

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}