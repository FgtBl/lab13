import asyncio
import json
import uuid
import logging

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

from nats.aio.client import Client as NATS


# =========================
# Логирование
# =========================

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s"
)

logger = logging.getLogger(__name__)


# =========================
# FastAPI
# =========================

app = FastAPI(
    title="Real Estate MAS API"
)


# =========================
# Модель запроса
# =========================

class PropertyRequest(BaseModel):

    city: str
    district: str
    price: float
    area: float


# =========================
# NATS
# =========================

nc = NATS()


# =========================
# Подключение при старте
# =========================

@app.on_event("startup")
async def startup():

    await nc.connect("nats://127.0.0.1:4222")

    logger.info("Connected to NATS")


# =========================
# Закрытие соединения
# =========================

@app.on_event("shutdown")
async def shutdown():

    await nc.close()

    logger.info("NATS connection closed")


# =========================
# API endpoint
# =========================

@app.post("/analyze")

async def analyze_property(request: PropertyRequest):

    request_id = str(uuid.uuid4())

    logger.info(f"New request: {request_id}")

    response_future = asyncio.Future()

    # =====================
    # Обработчик ответа
    # =====================

    async def response_handler(msg):

        data = json.loads(msg.data.decode())

        # Проверяем ID запроса
        if data.get("request_id") == request_id:

            logger.info(
                f"Response received for {request_id}"
            )

            if not response_future.done():
                response_future.set_result(data)

    # Подписка на ответы
    sub = await nc.subscribe(
        "realestate.price.response",
        cb=response_handler
    )

    # Формирование задачи
    task = {
        "request_id": request_id,
        "city": request.city,
        "district": request.district,
        "price": request.price,
        "area": request.area
    }

    # Отправка задачи агенту
    await nc.publish(
        "realestate.price.request",
        json.dumps(task).encode()
    )

    logger.info(f"Task sent: {request_id}")

    try:

        # Ожидание результата
        result = await asyncio.wait_for(
            response_future,
            timeout=5.0
        )

        return {
            "status": "success",
            "data": result
        }

    except asyncio.TimeoutError:

        logger.error(
            f"Timeout for request {request_id}"
        )

        raise HTTPException(
            status_code=504,
            detail="Agent timeout"
        )

    finally:

        # Отписка
        await sub.unsubscribe()