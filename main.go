package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/telmoDev/urlshortener/config"
	"github.com/telmoDev/urlshortener/router"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Sin .env, usando variables de entorno")
	}
	fmt.Println("DB_HOST:", os.Getenv("DB_HOST"))

	config.ConnectDB()
	config.ConnectRedis()

	r := router.Setup()
	r.Run(":" + os.Getenv("PORT"))
}
