package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"l04/internal/cache"

	"github.com/gin-gonic/gin"
)

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisStorage, err := cache.NewRedisClient(redisAddr)
	if err != nil {
		log.Fatalf("Não foi possível conectar ao Redis: %v", err)
	}
	log.Println("Cliente Redis inicializado.")

	inMemoryStorage := cache.NewInMemoryClient()
	log.Println("Cliente de cache em memória inicializado.")

	// Carrega a configuração do rate limiter uma vez.
	blockTime := getBlockTimeFromEnv()
	blockRequestLimit := getBlockRequestLimitFromEnv()
	log.Println("BLOCK_TIME:", blockTime)
	log.Println("BLOCK_REQUEST_LIMIT:", blockRequestLimit)

	r := gin.Default()

	r.GET("/time/redis", rateLimiter(redisStorage, blockRequestLimit, blockTime), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"time":         time.Now().Format(time.RFC3339),
			"cache_source": "redis",
		})
	})

	r.GET("/time/inmemory", rateLimiter(inMemoryStorage, blockRequestLimit, blockTime), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"time":         time.Now().Format(time.RFC3339),
			"cache_source": "in-memory",
		})
	})
	r.Run()
}

func rateLimiter(storage cache.Storage, limit int, limitDuration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		identifier := c.GetHeader("API_KEY")
		if identifier == "" {
			identifier = c.ClientIP()
		}

		count, err := storage.IncrementWithTTL(identifier, limitDuration)
		if err != nil {
			log.Printf("Erro ao incrementar chave no cache: %v", err)
			c.Next()
			return
		}

		if count > int64(limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "you have reached the maximum number of requests or actions allowed within a certain time frame"})
			return
		}
		c.Next()
	}
}

func getBlockTimeFromEnv() time.Duration {
	envStr := os.Getenv("BLOCK_TIME")
	if envStr == "" {
		log.Print("Sem valor para BLOCK_TIME, usando padrão (90s).")
		return 90 * time.Second
	}

	env, err := time.ParseDuration(envStr)
	if err != nil {
		log.Printf("Valor inválido para BLOCK_TIME: '%s'. Usando padrão (90s). Erro: %v", envStr, err)
		return 90 * time.Second
	}

	return env
}

func getBlockRequestLimitFromEnv() int {
	envStr := os.Getenv("BLOCK_REQUEST_LIMIT")
	if envStr == "" {
		log.Print("Sem valor para BLOCK_REQUEST_LIMIT, usando padrão (10).")
		return 10
	}

	env, err := strconv.Atoi(envStr)
	if err != nil {
		log.Printf("Valor inválido para BLOCK_REQUEST_LIMIT: '%s'. Usando padrão (10). Erro: %v", envStr, err)
		return 10
	}

	return env
}
