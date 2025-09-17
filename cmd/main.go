package main

import (
	"golang-situs-forum/internal/handler/memberships"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	membershipsHandler := memberships.NewHandler(r)
	membershipsHandler.RegisterRoute()
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
