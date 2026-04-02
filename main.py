from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field, field_validator
from typing import List

app = FastAPI()

# Модель для входящего запроса
class CalculateRequest(BaseModel):
    numbers: List[float] = Field(..., description="List of numbers to calculate")
    
    # Валидатор для проверки каждого числа
    @field_validator('numbers')
    def validate_numbers(cls, v):
        if not v:
            raise ValueError('Numbers array cannot be empty')
        
        if len(v) > 100:
            raise ValueError('Numbers array cannot contain more than 100 elements')
        
        for i, num in enumerate(v):
            if num < -1000 or num > 1000:
                raise ValueError(f'Number at index {i} is out of range. All numbers must be between -1000 and 1000')
        
        return v

# Модель для ответа
class CalculateResponse(BaseModel):
    sum: float
    count: int
    average: float

# GET /ping
@app.get("/ping")
async def ping():
    return {"message": "pong"}

# GET /hello/{name}
@app.get("/hello/{name}")
async def hello(name: str):
    return {"message": f"Hello, {name}!"}

# POST /calculate
@app.post("/calculate", response_model=CalculateResponse)
async def calculate(request: CalculateRequest):
    numbers = request.numbers
    
    # Вычисляем сумму
    total = sum(numbers)
    
    # Количество элементов
    count = len(numbers)
    
    # Среднее значение
    average = total / count
    
    return CalculateResponse(
        sum=total,
        count=count,
        average=average
    )

# Обработчик ошибок валидации
@app.exception_handler(HTTPException)
async def validation_exception_handler(request, exc):
    return {"error": exc.detail}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)