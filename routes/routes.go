package routes

import (
	"site/controller"
	"site/middlewares"

	"github.com/gin-gonic/gin"
)

// import (
// 	"crud-app/handlers"

//	"github.com/gin-gonic/gin"
//
// )
func UserRoutes(r *gin.Engine) {
	r.POST("/register", controller.Register)
	r.POST("/login", controller.Login)

	r.GET("/resources", controller.ListResources)

	authRoutes := r.Group("/")
	authRoutes.Use(middlewares.AuthMiddleware())
	{
		authRoutes.GET("/me", controller.GetMe)
		authRoutes.POST("/bookings", controller.CreateBooking)
		authRoutes.GET("/bookings", controller.ListBookings)
		authRoutes.DELETE("/bookings/:id", controller.CancelBooking)
	}

}
