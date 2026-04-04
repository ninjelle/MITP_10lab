from fastapi import FastAPI, status

app = FastAPI()

@app.get("/ping")
async def ping():
    return {"message": "pong"}

@app.get("/users/{user_id}")
async def get_user(user_id: int):
    return {"user_id": user_id, "name": "John"}

@app.post("/users", status_code=status.HTTP_201_CREATED)
async def create_user():
    return {"status": "created"}