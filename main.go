package main

import (
	"fmt"
	"net/http"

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

	// Запускаем сервер на порту 8080
	r.Run(":8080")
}