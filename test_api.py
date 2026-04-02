import pytest
import requests
import subprocess
import time
import signal
import sys
import os
import threading
from typing import Generator
import json

# Конфигурация
SERVER_HOST = "localhost"
SERVER_PORT = 8000
SERVER_URL = f"http://{SERVER_HOST}:{SERVER_PORT}"
SERVER_STARTUP_TIME = 3
SHUTDOWN_TIMEOUT = 10


# ==================== Фикстуры ====================

@pytest.fixture(scope="session")
def server() -> Generator[None, None, None]:
    """
    Фикстура для запуска и остановки сервера.
    """
    current_dir = os.path.dirname(os.path.abspath(__file__))
    server_path = os.path.join(current_dir, "main.py")
    
    if not os.path.exists(server_path):
        pytest.fail(f"Сервер не найден по пути: {server_path}")
    
    print(f"\n🚀 Запуск сервера из {server_path}...")
    
    if sys.platform == "win32":
        server_process = subprocess.Popen(
            [sys.executable, server_path],
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True,
            creationflags=subprocess.CREATE_NEW_PROCESS_GROUP if hasattr(subprocess, 'CREATE_NEW_PROCESS_GROUP') else 0
        )
    else:
        server_process = subprocess.Popen(
            [sys.executable, server_path],
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True
        )
    
    print(f"⏳ Ожидание запуска сервера ({SERVER_STARTUP_TIME} сек)...")
    time.sleep(SERVER_STARTUP_TIME)
    
    try:
        response = requests.get(f"{SERVER_URL}/ping", timeout=2)
        if response.status_code == 200:
            print(f"✅ Сервер успешно запущен на {SERVER_URL}")
        else:
            print(f"⚠️ Сервер запущен, но /ping вернул код {response.status_code}")
    except requests.exceptions.ConnectionError:
        stdout, _ = server_process.communicate(timeout=1)
        pytest.fail(f"❌ Сервер не запустился. Вывод:\n{stdout}")
    
    yield
    
    print("\n🛑 Остановка сервера...")
    if sys.platform == "win32":
        server_process.send_signal(signal.SIGBREAK)
    else:
        server_process.send_signal(signal.SIGINT)
    
    try:
        server_process.wait(timeout=SHUTDOWN_TIMEOUT)
        print("✅ Сервер остановлен корректно")
    except subprocess.TimeoutExpired:
        print("⚠️ Сервер не остановился, принудительное завершение")
        server_process.kill()
        server_process.wait()


@pytest.fixture
def client():
    """Фикстура для HTTP клиента"""
    class TestClient:
        def get(self, path: str, **kwargs):
            return requests.get(f"{SERVER_URL}{path}", **kwargs)
        
        def post(self, path: str, json_data: dict = None, **kwargs):
            return requests.post(f"{SERVER_URL}{path}", json=json_data, **kwargs)
    
    return TestClient()


# ==================== Тесты эндпоинтов ====================

class TestEndpoints:
    """Тестирование основных эндпоинтов"""
    
    def test_ping_endpoint(self, client):
        """GET /ping → {"message": "pong"}"""
        response = client.get("/ping")
        assert response.status_code == 200
        assert response.json() == {"message": "pong"}
    
    def test_hello_endpoint(self, client):
        """GET /hello/{name} → {"message": "Hello, {name}!"}"""
        name = "Alice"
        response = client.get(f"/hello/{name}")
        assert response.status_code == 200
        assert response.json() == {"message": f"Hello, {name}!"}
    
    def test_hello_endpoint_different_names(self, client):
        """Проверка с разными именами"""
        names = ["Bob", "John", "Мария"]
        for name in names:
            response = client.get(f"/hello/{name}")
            assert response.status_code == 200
            assert response.json() == {"message": f"Hello, {name}!"}
    
    def test_calculate_endpoint_valid(self, client):
        """POST /calculate с [1,2,3] → сумма=6, кол-во=3, среднее=2.0"""
        payload = {"numbers": [1, 2, 3]}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert data["sum"] == 6.0
        assert data["count"] == 3
        assert data["average"] == 2.0


# ==================== Тесты валидации ====================

class TestValidation:
    """Тестирование валидации входных данных"""
    
    @pytest.mark.parametrize("numbers,expected_sum,expected_count,expected_average", [
        ([1, 2, 3, 4, 5], 15.0, 5, 3.0),
        ([10, 20, 30], 60.0, 3, 20.0),
        ([5], 5.0, 1, 5.0),
        ([1.5, 2.5, 3.0], 7.0, 3, 7.0/3),
        ([1000, -1000], 0.0, 2, 0.0),
        ([1000], 1000.0, 1, 1000.0),
        ([-1000], -1000.0, 1, -1000.0),
    ])
    def test_valid_calculations(self, client, numbers, expected_sum, expected_count, expected_average):
        """Проверка корректных вычислений"""
        payload = {"numbers": numbers}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert data["sum"] == expected_sum
        assert data["count"] == expected_count
        assert abs(data["average"] - expected_average) < 0.0001
    
    @pytest.mark.parametrize("numbers,expected_error_substring", [
        ([1001, 2, 3], "out of range"),
        ([-1001, 2, 3], "out of range"),
        ([1000, 2000, 3000], "out of range"),
        ([500, -1500, 300], "out of range"),
    ])
    def test_numbers_out_of_range(self, client, numbers, expected_error_substring):
        """Числа вне диапазона [-1000, 1000] → ошибка"""
        payload = {"numbers": numbers}
        response = client.post("/calculate", json_data=payload)
        
        # FastAPI может возвращать 400 или 422 для ошибок валидации
        assert response.status_code in [400, 422]
        error_text = str(response.text).lower()
        assert expected_error_substring.lower() in error_text
    
    def test_empty_array(self, client):
        """Пустой массив → ошибка"""
        payload = {"numbers": []}
        response = client.post("/calculate", json_data=payload)
        
        # FastAPI может возвращать 400 или 422
        assert response.status_code in [400, 422]
        error_text = str(response.text).lower()
        assert "empty" in error_text or "validation" in error_text
    
    def test_too_many_numbers(self, client):
        """Более 100 чисел → ошибка"""
        payload = {"numbers": list(range(101))}
        response = client.post("/calculate", json_data=payload)
        
        assert response.status_code in [400, 422]
        error_text = str(response.text).lower()
        assert "more than 100" in error_text or "100 elements" in error_text or "validation" in error_text
    
    def test_exactly_100_numbers(self, client):
        """Ровно 100 чисел → успех"""
        payload = {"numbers": list(range(100))}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert data["count"] == 100
    
    def test_boundary_values_1000_and_minus_1000(self, client):
        """Граничные значения 1000 и -1000 → успех"""
        payload = {"numbers": [1000, -1000, 500]}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert data["sum"] == 500.0
        assert data["count"] == 3
        assert data["average"] == 500.0 / 3
    
    def test_invalid_json(self, client):
        """Неверный JSON → ошибка"""
        response = requests.post(
            f"{SERVER_URL}/calculate",
            data='{"numbers": [1,2,3',
            headers={"Content-Type": "application/json"}
        )
        # Неверный JSON возвращает 400 или 422
        assert response.status_code in [400, 422]


# ==================== Дополнительные тесты ====================

class TestEdgeCases:
    """Тестирование граничных случаев"""
    
    def test_large_numbers_array(self, client):
        """Тест с большим, но допустимым массивом (100 чисел)"""
        numbers = list(range(-50, 50))
        payload = {"numbers": numbers}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert data["count"] == 100
        assert data["sum"] == sum(numbers)
    
    def test_float_precision(self, client):
        """Тест точности для чисел с плавающей точкой"""
        payload = {"numbers": [0.1, 0.2, 0.3]}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert abs(data["sum"] - 0.6) < 0.0001
        assert abs(data["average"] - 0.2) < 0.0001
    
    def test_negative_numbers_only(self, client):
        """Тест с отрицательными числами"""
        payload = {"numbers": [-1, -2, -3, -4, -5]}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert data["sum"] == -15.0
        assert data["count"] == 5
        assert data["average"] == -3.0
    
    def test_mixed_positive_negative(self, client):
        """Тест с положительными и отрицательными числами"""
        payload = {"numbers": [-10, 20, -30, 40, -50]}
        response = client.post("/calculate", json_data=payload)
        assert response.status_code == 200
        data = response.json()
        assert data["sum"] == -30.0
        assert data["count"] == 5
        assert data["average"] == -6.0

# ==================== Запуск тестов ====================

if __name__ == "__main__":
    pytest.main([__file__, "-v"])