package api

import (
	"gin-server/controller"
	"github.com/gin-gonic/gin"
)

func Routes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/user", controller.Register)
		//api.GET("/hello", controller.UserGetter)

	}
}
