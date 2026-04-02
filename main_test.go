package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Настройка тестового режима Gin
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	
	// Регистрируем все эндпоинты (копируем из main.go)
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	router.GET("/hello/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name + "!",
		})
	})

	router.POST("/calculate", func(c *gin.Context) {
		var req CalculateRequest
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid request body. Expected: {\"numbers\": [1,2,3,4,5]}",
			})
			return
		}
		
		if len(req.Numbers) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Numbers array cannot be empty",
			})
			return
		}
		
		var sum float64
		for _, num := range req.Numbers {
			sum += num
		}
		
		count := len(req.Numbers)
		average := sum / float64(count)
		
		resp := CalculateResponse{
			Sum:     sum,
			Count:   count,
			Average: average,
		}
		
		c.JSON(http.StatusOK, resp)
	})
	
	return router
}

// Тест 1: GET /ping
func TestPingEndpoint(t *testing.T) {
	// Создаем тестовый роутер
	router := setupTestRouter()
	
	// Создаем тестовый HTTP запрос
	req, err := http.NewRequest(http.MethodGet, "/ping", nil)
	assert.NoError(t, err)
	
	// Создаем recorder для записи ответа
	w := httptest.NewRecorder()
	
	// Выполняем запрос через роутер
	router.ServeHTTP(w, req)
	
	// Проверяем статус код
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Проверяем тело ответа
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	assert.Equal(t, "pong", response["message"])
}

// Тест 2: GET /hello/:name
func TestHelloEndpoint(t *testing.T) {
	// Создаем тестовый роутер
	router := setupTestRouter()
	
	// Тест с именем Alice
	req, err := http.NewRequest(http.MethodGet, "/hello/Alice", nil)
	assert.NoError(t, err)
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Hello, Alice!", response["message"])
	
	// Дополнительный тест с другим именем
	req2, err := http.NewRequest(http.MethodGet, "/hello/Bob", nil)
	assert.NoError(t, err)
	
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	
	assert.Equal(t, http.StatusOK, w2.Code)
	
	var response2 map[string]string
	err = json.Unmarshal(w2.Body.Bytes(), &response2)
	assert.NoError(t, err)
	assert.Equal(t, "Hello, Bob!", response2["message"])
}

// Тест 3: POST /calculate с числами [1,2,3]
func TestCalculateEndpoint(t *testing.T) {
	// Создаем тестовый роутер
	router := setupTestRouter()
	
	// Подготавливаем тело запроса
	requestBody := CalculateRequest{
		Numbers: []float64{1, 2, 3},
	}
	
	jsonBody, err := json.Marshal(requestBody)
	assert.NoError(t, err)
	
	// Создаем POST запрос
	req, err := http.NewRequest(http.MethodPost, "/calculate", bytes.NewBuffer(jsonBody))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Проверяем статус код
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Проверяем тело ответа
	var response CalculateResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	// Проверяем значения
	assert.Equal(t, 6.0, response.Sum)
	assert.Equal(t, 3, response.Count)
	assert.Equal(t, 2.0, response.Average)
}

// Дополнительный тест: POST /calculate с другими числами
func TestCalculateEndpointWithDifferentNumbers(t *testing.T) {
	router := setupTestRouter()
	
	testCases := []struct {
		name     string
		numbers  []float64
		expectedSum     float64
		expectedCount   int
		expectedAverage float64
	}{
		{
			name:     "Test with [1,2,3,4,5]",
			numbers:  []float64{1, 2, 3, 4, 5},
			expectedSum:     15,
			expectedCount:   5,
			expectedAverage: 3,
		},
		{
			name:     "Test with [10,20,30]",
			numbers:  []float64{10, 20, 30},
			expectedSum:     60,
			expectedCount:   3,
			expectedAverage: 20,
		},
		{
			name:     "Test with [5]",
			numbers:  []float64{5},
			expectedSum:     5,
			expectedCount:   1,
			expectedAverage: 5,
		},
		{
			name:     "Test with [1.5, 2.5, 3.0]",
			numbers:  []float64{1.5, 2.5, 3.0},
			expectedSum:     7,
			expectedCount:   3,
			expectedAverage: 2.3333333333333335,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			requestBody := CalculateRequest{Numbers: tc.numbers}
			jsonBody, err := json.Marshal(requestBody)
			assert.NoError(t, err)
			
			req, err := http.NewRequest(http.MethodPost, "/calculate", bytes.NewBuffer(jsonBody))
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusOK, w.Code)
			
			var response CalculateResponse
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			
			assert.Equal(t, tc.expectedSum, response.Sum)
			assert.Equal(t, tc.expectedCount, response.Count)
			assert.Equal(t, tc.expectedAverage, response.Average)
		})
	}
}

// Тест на ошибку: пустой массив
func TestCalculateEndpointWithEmptyArray(t *testing.T) {
	router := setupTestRouter()
	
	requestBody := CalculateRequest{Numbers: []float64{}}
	jsonBody, err := json.Marshal(requestBody)
	assert.NoError(t, err)
	
	req, err := http.NewRequest(http.MethodPost, "/calculate", bytes.NewBuffer(jsonBody))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Numbers array cannot be empty", response["error"])
}

// Тест на ошибку: неверный JSON
func TestCalculateEndpointWithInvalidJSON(t *testing.T) {
	router := setupTestRouter()
	
	// Отправляем неверный JSON
	invalidJSON := `{"numbers": [1,2,3` // отсутствует закрывающая скобка
	
	req, err := http.NewRequest(http.MethodPost, "/calculate", bytes.NewBufferString(invalidJSON))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "Invalid request body")
}

// Тест с использованием gin.CreateTestContext()
func TestHelloEndpointWithGinContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Создаем тестовый контекст
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	// Создаем запрос
	req, err := http.NewRequest(http.MethodGet, "/hello/Alice", nil)
	assert.NoError(t, err)
	c.Request = req
	
	// Добавляем параметр в контекст
	c.Params = gin.Params{
		{Key: "name", Value: "Alice"},
	}
	
	// Вызываем handler напрямую
	handler := func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name + "!",
		})
	}
	handler(c)
	
	// Проверяем результат
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Hello, Alice!", response["message"])
}