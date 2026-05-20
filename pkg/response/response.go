package response

import (
	"github.com/gin-gonic/gin"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
)

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, data)
}

func Error(c *gin.Context, err *apierror.AppError) {
	c.JSON(err.StatusCode, err)
}
