package response

import "github.com/gin-gonic/gin"

type ErrorResponse struct {
	Message string `json:"message"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}

func JSONError(c *gin.Context, status int, message string) {
	c.JSON(status, ErrorResponse{Message: message})
}

func JSONMessage(c *gin.Context, status int, message string) {
	c.JSON(status, SuccessResponse{Message: message})
}

func JSONData(c *gin.Context, status int, data any) {
	c.JSON(status, data)
}
