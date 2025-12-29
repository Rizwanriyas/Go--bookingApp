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

	// Keep this public so users can SEE what is available
	r.GET("/resources", controller.ListResources)

	// REMOVE THIS LINE: r.POST("/resources", controller.CreateResource)

	// Admin Group
	adminRoutes := r.Group("/admin")
	adminRoutes.Use(middlewares.AuthMiddleware(), middlewares.AdminMiddleware())
	{
		// This makes the full URL: http://localhost:8080/admin/resources
		adminRoutes.POST("/resources", controller.CreateResource)
		adminRoutes.GET("/pending-users", controller.ListPendingUsers)
		adminRoutes.PUT("/users/:id/verify", controller.VerifyUser)
	}

	// User Group
	authRoutes := r.Group("/")
	authRoutes.Use(middlewares.AuthMiddleware())
	{
		authRoutes.GET("/me", controller.GetMe)
		authRoutes.POST("/bookings", controller.CreateBooking)
		authRoutes.GET("/bookings", controller.ListBookings)
		authRoutes.DELETE("/bookings/:id", controller.CancelBooking)
		authRoutes.GET("/ws", controller.HandleChat)
		// require auth and admin for history
		r.GET("/chat/:userID", middlewares.AuthMiddleware(), middlewares.AdminMiddleware(), controller.GetChatHistory)
	}
}
