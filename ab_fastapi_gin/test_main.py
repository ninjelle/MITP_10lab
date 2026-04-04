from fastapi.testclient import TestClient
from main import app

client = TestClient(app)

def test_ping_response_structure():
    """Проверка структуры ответа /ping"""
    response = client.get("/ping")
    data = response.json()
    
    assert "message" in data
    assert data["message"] == "pong"

def test_get_user_response_structure():
    """Проверка структуры ответа GET /users/{id}"""
    response = client.get("/users/42")
    data = response.json()
    
    assert "user_id" in data
    assert "name" in data
    assert data["user_id"] == 42
    assert data["name"] == "John"

def test_create_user_response_structure():
    """Проверка структуры ответа POST /users"""
    response = client.post("/users")
    data = response.json()
    
    assert "status" in data
    assert data["status"] == "created"

def test_ping_integration():
    """GET /ping - успешный ответ"""
    response = client.get("/ping")
    assert response.status_code == 200
    assert response.json() == {"message": "pong"}

def test_get_user_integration():
    """GET /users/{id} - получение пользователя"""
    response = client.get("/users/123")
    assert response.status_code == 200
    assert response.json()["user_id"] == 123

def test_create_user_integration():
    """POST /users - создание пользователя"""
    response = client.post("/users")
    assert response.status_code == 201
    assert response.json() == {"status": "created"}

def test_not_found_integration():
    """Несуществующий маршрут"""
    response = client.get("/nonexistent")
    assert response.status_code == 404