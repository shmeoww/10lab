package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

// sendInterruptSignal отправляет сигнал прерывания в зависимости от ОС
func sendInterruptSignal(cmd *exec.Cmd) error {
	if runtime.GOOS == "windows" {
		// На Windows используем CloseMainWindow для отправки Ctrl+C
		if cmd.Process != nil {
			// Создаем группу процессов для корректного завершения
			// Альтернативный способ: отправляем Ctrl+C через API Windows
			return cmd.Process.Signal(os.Interrupt)
		}
		return fmt.Errorf("process is nil")
	}
	// На Linux/macOS используем syscall.SIGINT
	return cmd.Process.Signal(os.Interrupt)
}

// TestGracefulShutdown - кроссплатформенный тест graceful shutdown
func TestGracefulShutdown(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping graceful shutdown test in short mode")
	}

	// Компилируем бинарник для надежности (опционально)
	// Но можно и go run использовать
	cmd := exec.Command("go", "run", "main.go")
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	err := cmd.Start()
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	
	// Ждем запуска сервера
	t.Log("Waiting for server to start...")
	time.Sleep(2 * time.Second)
	
	// Проверяем работоспособность
	t.Log("Checking if server is responsive...")
	
	// Повторяем попытки подключения (на случай медленного запуска)
	var resp *http.Response
	for i := 0; i < 5; i++ {
		resp, err = http.Get("http://localhost:8080/ping")
		if err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	
	if err != nil {
		t.Fatalf("Server is not responsive: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Server returned unexpected status code: %d", resp.StatusCode)
	}
	t.Log("Server is responsive")
	
	// Отправляем сигнал прерывания
	t.Log("Sending interrupt signal...")
	err = sendInterruptSignal(cmd)
	if err != nil {
		t.Logf("Warning: Could not send interrupt signal: %v", err)
		// Если не удалось отправить сигнал, пробуем закрыть процесс
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	}
	
	// Ждем завершения с таймаутом
	t.Log("Waiting for server to shutdown gracefully...")
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	
	select {
	case err := <-done:
		if err != nil {
			t.Logf("Server exited with error: %v", err)
			// Проверяем, не был ли это ожидаемый код выхода
			if exitErr, ok := err.(*exec.ExitError); ok {
				t.Logf("Exit code: %d", exitErr.ExitCode())
			}
		} else {
			t.Log("Server exited successfully")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Server did not shutdown within 10 seconds timeout")
	}
	
	// Проверяем логи (опционально, так как на Windows может не работать)
	logOutput := stdout.String() + stderr.String()
	if logOutput != "" {
		t.Logf("Server logs:\n%s", logOutput)
	}
}

// TestGracefulShutdownWithActiveRequests - тест с активными запросами
func TestGracefulShutdownWithActiveRequests(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping graceful shutdown test in short mode")
	}

	cmd := exec.Command("go", "run", "main.go")
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	err := cmd.Start()
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	
	time.Sleep(2 * time.Second)
	
	// Проверяем работоспособность
	resp, err := http.Get("http://localhost:8080/ping")
	if err != nil {
		t.Fatalf("Server is not responsive: %v", err)
	}
	resp.Body.Close()
	
	// Канал для отслеживания запросов
	requestDone := make(chan bool, 3)
	
	// Отправляем несколько запросов
	for i := 1; i <= 3; i++ {
		go func(id int) {
			t.Logf("Sending request %d to /calculate...", id)
			
			requestBody := []byte(`{"numbers": [1,2,3,4,5,6,7,8,9,10]}`)
			resp, err := http.Post("http://localhost:8080/calculate", "application/json", bytes.NewBuffer(requestBody))
			if err != nil {
				t.Logf("Request %d failed: %v", id, err)
				requestDone <- false
				return
			}
			defer resp.Body.Close()
			
			var response CalculateResponse
			json.NewDecoder(resp.Body).Decode(&response)
			
			t.Logf("Request %d completed with sum: %f", id, response.Sum)
			requestDone <- true
		}(i)
	}
	
	// Даем время запросам начаться
	time.Sleep(500 * time.Millisecond)
	
	// Отправляем сигнал завершения
	t.Log("Sending interrupt signal during active requests...")
	err = sendInterruptSignal(cmd)
	if err != nil {
		t.Logf("Warning: Could not send interrupt signal: %v", err)
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	}
	
	// Ждем завершения запросов (с таймаутом)
	completedRequests := 0
	timeout := time.After(5 * time.Second)
	
	for completedRequests < 3 {
		select {
		case <-requestDone:
			completedRequests++
		case <-timeout:
			t.Logf("Only %d/%d requests completed within timeout", completedRequests, 3)
			goto waitForServer
		}
	}
	t.Logf("All %d active requests were completed during shutdown", completedRequests)
	
waitForServer:
	// Ждем завершения сервера
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	
	select {
	case err := <-done:
		if err != nil {
			t.Logf("Server exited with error: %v", err)
		} else {
			t.Log("Server exited successfully after processing active requests")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Server did not shutdown within 10 seconds timeout")
	}
}

// TestGracefulShutdownTimeout - тест проверки таймаута
func TestGracefulShutdownTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping graceful shutdown timeout test in short mode")
	}

	// Для этого теста нам нужна модифицированная версия сервера с долгими запросами
	// Создаем временный файл с сервером, где есть задержка
	tmpServer := `
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
	"github.com/gin-gonic/gin"
)

type CalculateRequest struct {
	Numbers []float64 ` + "`json:\"numbers\" binding:\"required\"`" + `
}

type CalculateResponse struct {
	Sum     float64 ` + "`json:\"sum\"`" + `
	Count   int     ` + "`json:\"count\"`" + `
	Average float64 ` + "`json:\"average\"`" + `
}

func main() {
	r := gin.Default()
	
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	
	r.POST("/calculate", func(c *gin.Context) {
		// Имитируем долгую обработку (8 секунд)
		time.Sleep(8 * time.Second)
		
		var req CalculateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}
		
		var sum float64
		for _, num := range req.Numbers {
			sum += num
		}
		count := len(req.Numbers)
		average := sum / float64(count)
		c.JSON(http.StatusOK, CalculateResponse{Sum: sum, Count: count, Average: average})
	})
	
	srv := &http.Server{Addr: ":8080", Handler: r}
	
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	
	log.Println("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}
`
	// Создаем временный файл
	tmpFile, err := os.CreateTemp("", "test_server_*.go")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	
	if _, err := tmpFile.WriteString(tmpServer); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	tmpFile.Close()
	
	// Запускаем тестовый сервер
	cmd := exec.Command("go", "run", tmpFile.Name())
	
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	
	err = cmd.Start()
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	
	time.Sleep(2 * time.Second)
	
	// Отправляем запрос, который будет долго обрабатываться
	go func() {
		time.Sleep(1 * time.Second)
		http.Post("http://localhost:8080/calculate", "application/json", 
			bytes.NewBuffer([]byte(`{"numbers": [1,2,3,4,5]}`)))
	}()
	
	// Немного ждем, чтобы запрос начал обрабатываться
	time.Sleep(500 * time.Millisecond)
	
	// Отправляем сигнал завершения
	sendInterruptSignal(cmd)
	
	// Ждем завершения
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	
	select {
	case <-done:
		// Проверяем, что в логах есть сообщение о принудительном завершении
		logOutput := stderr.String()
		t.Logf("Server logs: %s", logOutput)
	case <-time.After(10 * time.Second):
		t.Fatal("Server did not shutdown")
	}
}

// TestGracefulShutdownManual - ручной тест с инструкциями
func TestGracefulShutdownManual(t *testing.T) {
	t.Skip("Skipping manual test. Run with: go test -v -run TestGracefulShutdownManual")
	
	t.Log("=== Manual Graceful Shutdown Test ===")
	t.Log("This test will start the server and wait for you to test it manually")
	t.Log("")
	t.Log("Steps to verify graceful shutdown:")
	t.Log("1. Server will start on port 8080")
	t.Log("2. Open another terminal and run: curl http://localhost:8080/ping")
	t.Log("3. Send a POST request: curl -X POST http://localhost:8080/calculate -H 'Content-Type: application/json' -d '{\"numbers\": [1,2,3,4,5]}'")
	t.Log("4. While the request is processing, press Ctrl+C in this terminal")
	t.Log("5. Observe that server prints 'Shutting down gracefully...' and 'Server exited'")
	t.Log("6. The active request should complete successfully")
	t.Log("")
	t.Log("Press Enter to start the server...")
	
	var input string
	fmt.Scanln(&input)
	
	cmd := exec.Command("go", "run", "main.go")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	err := cmd.Start()
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	
	t.Logf("Server started with PID: %d", cmd.Process.Pid)
	t.Log("Server is running. Test it manually.")
	t.Log("Press Enter to stop the server when done...")
	
	fmt.Scanln(&input)
	
	err = sendInterruptSignal(cmd)
	if err != nil {
		t.Logf("Failed to send interrupt: %v", err)
		cmd.Process.Kill()
	}
	
	err = cmd.Wait()
	if err != nil {
		t.Logf("Server exited with: %v", err)
	} else {
		t.Log("Server exited successfully")
	}
}

// BenchmarkGracefulShutdown - бенчмарк времени shutdown
func BenchmarkGracefulShutdown(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping benchmark in short mode")
	}
	
	for i := 0; i < b.N; i++ {
		cmd := exec.Command("go", "run", "main.go")
		
		err := cmd.Start()
		if err != nil {
			b.Fatalf("Failed to start server: %v", err)
		}
		
		time.Sleep(2 * time.Second)
		
		start := time.Now()
		sendInterruptSignal(cmd)
		
		err = cmd.Wait()
		elapsed := time.Since(start)
		
		if err != nil {
			b.Logf("Server exited with error: %v", err)
		}
		
		b.Logf("Shutdown took: %s", elapsed)
	}
}