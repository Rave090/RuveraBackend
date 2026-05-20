package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
	"github.com/pravakarpaudel/RuveraAi/pkg/response"
)

const ClaimsKey = "claims"

func Auth(jwtSvc *jwtpkg.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, apierror.Unauthorized())
			c.Abort()
			return
		}
		claims, err := jwtSvc.Parse(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			response.Error(c, apierror.Unauthorized())
			c.Abort()
			return
		}
		c.Set(ClaimsKey, claims)
		c.Next()
	}
}

func Role(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		val, exists := c.Get(ClaimsKey)
		if !exists {
			response.Error(c, apierror.Unauthorized())
			c.Abort()
			return
		}
		claims, ok := val.(*jwtpkg.Claims)
		if !ok || !allowed[claims.Role] {
			response.Error(c, apierror.Unauthorized())
			c.Abort()
			return
		}
		c.Next()
	}
}
