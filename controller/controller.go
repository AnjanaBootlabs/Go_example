package controller

import (
	"fmt"
	"gin-server/service"
	"github.com/gin-gonic/gin"
)

func UserHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "hello world",
	})
}

//	func DynamicRouter(ctx *gin.Context) {
//		userid := ctx.Param("id")
//		person, err := service.FetchUser(ctx, userid)
//		if err != nil {
//			ctx.JSON(http.StatusNotFound, gin.H{
//				"error": "not found",
//			})
//			return
//		}
//		ctx.JSON(http.StatusOK, person)
//	}

type User struct {
	Id string
}

//func UserGetter(ctx *gin.Context) {
//	logger := ctx.Request.Context().Value("logger").(*logrus.Entry)
//	user, err := service.GettingUser(ctx.Request.Context())
//
//	if err != nil {
//		errors.New("error")
//	}
//	ctx.JSON(http.StatusOK, gin.H{
//		"message": User{
//			Id: user,
//		},
//	})
//	logger.WithField("user", user).Info("user")
//}

//	func UserGetter(ctx *gin.Context) {
//		togle, ok := ctx.Get("traceid")
//		if ok {
//			fmt.Println("TraceID:", togle)
//		}
//		logger := logrus.WithContext(ctx)
//		user, err := service.GettingUser(ctx)
//		if err != nil {
//			errors.New("error")
//		}
//		ctx.JSON(http.StatusOK, gin.H{
//			"message": User{
//				Id: user,
//			},
//		})
//		logger.Print("tetsing")
//	}

//func Fetching(c *gin.Context) {
//	res, err := service.FetchDta(c)
//	if err != nil {
//		c.JSON(200, gin.H{
//			"message": err,
//		})
//	}
//	c.JSON(200, gin.H{
//		"message": res,
//	})
//}

func Register(c *gin.Context) {
	users, err := service.RunPipeline(c)
	if err != nil {
		fmt.Printf("RunPipeline failed", err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, users)
}
