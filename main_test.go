package main

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	
	// Регистрируем все эндпоинты (копируем из main.go с валидацией)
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
	router := setupTestRouter()
	
	req, err := http.NewRequest(http.MethodGet, "/ping", nil)
	assert.NoError(t, err)
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	assert.Equal(t, "pong", response["message"])
}

// Тест 2: GET /hello/:name
func TestHelloEndpoint(t *testing.T) {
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
	router := setupTestRouter()
	
	requestBody := CalculateRequest{
		Numbers: []float64{1, 2, 3},
	}
	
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
	
	assert.Equal(t, 6.0, response.Sum)
	assert.Equal(t, 3, response.Count)
	assert.Equal(t, 2.0, response.Average)
}

// Тест на валидацию (table-driven)
func TestCalculateEndpointValidation(t *testing.T) {
	router := setupTestRouter()
	
	testCases := []struct {
		name           string
		numbers        []float64
		expectedStatus int
		expectedError  string
		checkSuccess   bool
		expectedSum    float64
		expectedCount  int
		expectedAvg    float64
	}{
		// Успешные случаи
		{
			name:           "Valid numbers within range",
			numbers:        []float64{10, 20, 30, 40, 50},
			expectedStatus: http.StatusOK,
			checkSuccess:   true,
			expectedSum:    150,
			expectedCount:  5,
			expectedAvg:    30,
		},
		{
			name:           "Boundary: number = 1000",
			numbers:        []float64{1000, 500, 200},
			expectedStatus: http.StatusOK,
			checkSuccess:   true,
			expectedSum:    1700,
			expectedCount:  3,
			expectedAvg:    566.6666666666666,
		},
		{
			name:           "Boundary: number = -1000",
			numbers:        []float64{-1000, 500, 200},
			expectedStatus: http.StatusOK,
			checkSuccess:   true,
			expectedSum:    -300,
			expectedCount:  3,
			expectedAvg:    -100,
		},
		{
			name:           "Boundary: exactly 100 numbers",
			numbers:        make([]float64, 100),
			expectedStatus: http.StatusOK,
			checkSuccess:   true,
			expectedSum:    0,
			expectedCount:  100,
			expectedAvg:    0,
		},
		
		// Ошибки валидации
		{
			name:           "Number greater than 1000",
			numbers:        []float64{100, 2000, 300},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Number at index 1 is out of range",
			checkSuccess:   false,
		},
		{
			name:           "Number less than -1000",
			numbers:        []float64{-1001, 500, 600},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Number at index 0 is out of range",
			checkSuccess:   false,
		},
		{
			name:           "More than 100 numbers (101 numbers)",
			numbers:        make([]float64, 101),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Numbers array cannot contain more than 100 elements",
			checkSuccess:   false,
		},
		{
			name:           "Empty array",
			numbers:        []float64{},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Numbers array cannot be empty",
			checkSuccess:   false,
		},
		{
			name:           "Multiple validation errors - first error reported",
			numbers:        []float64{2000, 2000, 2000}, // все числа >1000
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Number at index 0 is out of range",
			checkSuccess:   false,
		},
		{
			name:           "Negative number less than -1000 at different index",
			numbers:        []float64{500, -1500, 300},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Number at index 1 is out of range",
			checkSuccess:   false,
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
			
			assert.Equal(t, tc.expectedStatus, w.Code)
			
			if tc.checkSuccess {
				// Для успешных случаев проверяем вычисления
				var response CalculateResponse
				err = json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedSum, response.Sum)
				assert.Equal(t, tc.expectedCount, response.Count)
				assert.Equal(t, tc.expectedAvg, response.Average)
			} else {
				// Для ошибок проверяем сообщение
				var response map[string]string
				err = json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tc.expectedError)
			}
		})
	}
}

// Дополнительный тест: POST /calculate с другими числами (успешные случаи)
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
	invalidJSON := `{"numbers": [1,2,3`
	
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
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	req, err := http.NewRequest(http.MethodGet, "/hello/Alice", nil)
	assert.NoError(t, err)
	c.Request = req
	
	c.Params = gin.Params{
		{Key: "name", Value: "Alice"},
	}
	
	handler := func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name + "!",
		})
	}
	handler(c)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Hello, Alice!", response["message"])
}

// Специальный тест для граничных значений с большими массивами
func TestBoundaryValues(t *testing.T) {
	router := setupTestRouter()
	
	// Тест: ровно 100 чисел со значением 1000 (максимальное значение)
	numbers100 := make([]float64, 100)
	for i := range numbers100 {
		numbers100[i] = 1000
	}
	
	requestBody := CalculateRequest{Numbers: numbers100}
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
	assert.Equal(t, 100000.0, response.Sum)   // 100 * 1000
	assert.Equal(t, 100, response.Count)
	assert.Equal(t, 1000.0, response.Average)
	
	// Тест: 100 чисел со значением -1000 (минимальное значение)
	numbersNegative := make([]float64, 100)
	for i := range numbersNegative {
		numbersNegative[i] = -1000
	}
	
	requestBody2 := CalculateRequest{Numbers: numbersNegative}
	jsonBody2, err := json.Marshal(requestBody2)
	assert.NoError(t, err)
	
	req2, err := http.NewRequest(http.MethodPost, "/calculate", bytes.NewBuffer(jsonBody2))
	assert.NoError(t, err)
	req2.Header.Set("Content-Type", "application/json")
	
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	
	assert.Equal(t, http.StatusOK, w2.Code)
	
	var response2 CalculateResponse
	err = json.Unmarshal(w2.Body.Bytes(), &response2)
	assert.NoError(t, err)
	assert.Equal(t, -100000.0, response2.Sum)  // 100 * -1000
	assert.Equal(t, 100, response2.Count)
	assert.Equal(t, -1000.0, response2.Average)
}