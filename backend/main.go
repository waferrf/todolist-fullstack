package main

import (
    "log"
    "os"

    "todo-backend/database"
    "todo-backend/handlers"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
)

func main() {
    db := database.InitDB()
    defer db.Close()

    todoHandler := &handlers.TodoHandler{DB: db}

    r := gin.Default()

    // CORS (gin-contrib/cors de votre go.mod)
    corsConfig := cors.DefaultConfig()
    corsConfig.AllowOrigins = []string{"http://localhost:3000"}
    corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
    corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
    r.Use(cors.New(corsConfig))

    api := r.Group("/api")
    {
        api.GET("/todos", todoHandler.GetTodos)
        api.POST("/todos", todoHandler.CreateTodo)
        api.PUT("/todos/:id", todoHandler.UpdateTodo)
        api.DELETE("/todos/:id", todoHandler.DeleteTodo)
    }

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("🚀 Serveur sur http://localhost:%s", port)
    r.Run(":" + port)
}