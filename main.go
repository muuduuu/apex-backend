package main

import (
    "context"
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/joho/godotenv"

    "yourproject/handlers" // replace with your actual module name
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: Could not load .env file: %v", err)
    }

    // Get the database URL
    dbURL := os.Getenv("DATABASE_URL")
    if dbURL == "" {
        log.Fatal("DATABASE_URL environment variable is not set")
    }

    // Initialize the database connection
    ctx := context.Background()
    dbPool, err := pgxpool.New(ctx, dbURL)
    if err != nil {
        log.Fatalf("Unable to connect to database: %v", err)
    }
    defer dbPool.Close()

    // Initialize Gin router
    router := gin.Default()

    // Register health check route
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "OK"})
    })

    // Register employee routes
    router.GET("/api/employees", handlers.GetEmployees(dbPool))
    router.POST("/api/employees", handlers.CreateEmployee(dbPool))

    port := os.Getenv("PORT")
    if port == "" {
        port = "5000"
    }

    log.Printf("Server is running on port %s", port)
    router.Run(":" + port)
}
