package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type CalculateRequest struct {
	Numbers []float64 `json:"numbers" binding:"required"`
}

type CalculateResponse struct {
	Sum     float64 `json:"sum"`
	Count   int     `json:"count"`
	Average float64 `json:"average"`
}

func main() {
	// Создаем роутер Gin
	r := gin.Default()

	// GET /ping
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// GET /hello/:name
	r.GET("/hello/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name + "!",
		})
	})

	// POST /calculate
	r.POST("/calculate", func(c *gin.Context) {
		var req CalculateRequest

		// Парсим JSON из тела запроса
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid request body. Expected: {\"numbers\": [1,2,3,4,5]}",
			})
			return
		}

		// Проверяем, что массив не пустой
		if len(req.Numbers) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Numbers array cannot be empty",
			})
			return
		}

		// Валидация: массив не должен содержать больше 100 чисел
		if len(req.Numbers) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Numbers array cannot contain more than 100 elements",
			})
			return
		}

		// Валидация: каждое число должно быть в диапазоне от -1000 до 1000
		for i, num := range req.Numbers {
			if num < -1000 || num > 1000 {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": fmt.Sprintf("Number at index %d is out of range. All numbers must be between -1000 and 1000", i),
				})
				return
			}
		}

		// Вычисляем сумму
		var sum float64
		for _, num := range req.Numbers {
			sum += num
		}

		// Формируем ответ
		count := len(req.Numbers)
		average := sum / float64(count)

		resp := CalculateResponse{
			Sum:     sum,
			Count:   count,
			Average: average,
		}

		c.JSON(http.StatusOK, resp)
	})

	// Настройка HTTP сервера
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Запускаем сервер в отдельной горутине
	go func() {
		log.Println("Starting server on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Настройка graceful shutdown
	quit := make(chan os.Signal, 1)
	// Отслеживаем сигналы SIGINT (Ctrl+C) и SIGTERM (завершение процесса)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	
	// Ожидаем сигнал
	<-quit
	log.Println("Shutting down gracefully...")

	// Создаем контекст с таймаутом в 5 секунд для завершения текущих запросов
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Пытаемся gracefully завершить сервер
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}