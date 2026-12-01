package main

import (
	"log"
	"net/http"
	"os"

	"fabd-newsh-service/internal/article"
	"fabd-newsh-service/internal/auth"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func main() {
	_ = godotenv.Load()

	host := getEnv("APP_HOST", "localhost")
	port := getEnv("APP_PORT", "8082")
	introspectURL := getEnv("AUTH_INTROSPECT_URL", "http://localhost:8081/api/v1/oauth/introspect")

	verifier := auth.NewIntrospectVerifier(introspectURL)
	store := article.NewStore()
	articleHandler := article.NewHandler(store)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173", "http://localhost:5174", "http://localhost:5175",
		},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":         "ok",
				"service":        "fabd-newsh-service",
				"introspect_url": introspectURL,
			})
		})

		newsh := v1.Group("/newsh")
		{
			newsh.GET("/articles", verifier.RequireScope("List Articles"), articleHandler.ListArticles)
			newsh.GET("/articles/:articleId", verifier.RequireScope("Get Article Detail"), articleHandler.GetArticle)
			newsh.POST("/articles", verifier.RequireScope("Publish Article"), articleHandler.PublishArticle)
			newsh.DELETE("/articles/:articleId", verifier.RequireScope("Delete Article"), articleHandler.DeleteArticle)
		}
	}

	address := host + ":" + port
	log.Printf("NEWSH standalone service running on %s (verifying tokens via %s)", address, introspectURL)
	if err := r.Run(address); err != nil {
		log.Fatal(err)
	}
}
