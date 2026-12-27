package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"our-home-server/db"
	"our-home-server/routers"
)

func main() {
	db.InitPostgresDb()

	r := gin.Default()
	r.Use(cors.Default())
	routers.InitItemsRouter(r)
	routers.InitRoomsRouter(r)
	routers.InitCommentsRouter(r)
	routers.InitTransactionsRouter(r)
	routers.InitTransactionCategoriesRouter(r)
	routers.InitOwnersRouter(r)
	routers.InitGoalsRouter(r)
	routers.InitConfigRouter(r)
	routers.InitReportingRouter(r)
	r.Run("0.0.0.0:3001")
}
