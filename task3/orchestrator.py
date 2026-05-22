import asyncio
import json
import logging

from nats.aio.client import Client as NATS


# =========================
# Настройка логирования
# =========================

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    handlers=[
        logging.FileHandler("orchestrator.log"),
        logging.StreamHandler()
    ]
)

logger = logging.getLogger(__name__)


# =========================
# Конфигурация
# =========================

MAX_RETRIES = 3
TIMEOUT_SECONDS = 5


# =========================
# Метрика
# =========================

processed_tasks = 0


# =========================
# Основная функция
# =========================

async def main():

    global processed_tasks

    nc = NATS()

    try:

        await nc.connect("nats://127.0.0.1:4222")

        logger.info("Connected to NATS")

    except Exception as e:

        logger.error(f"NATS connection failed: {e}")

        return

    # Future для ожидания ответа
    response_future = asyncio.Future()

    # =========================
    # Обработчик ответа
    # =========================

    async def message_handler(msg):

        global processed_tasks

        data = json.loads(msg.data.decode())

        logger.info(f"Response received: {data}")

        processed_tasks += 1

        logger.info(
            f"Processed tasks total={processed_tasks}"
        )

        if not response_future.done():
            response_future.set_result(data)

    # Подписка на очередь ответов
    await nc.subscribe(
        "realestate.price.response",
        cb=message_handler
    )

    # =========================
    # Задача
    # =========================

    for i in range(1, 11):
        task = {
            "id": i,
            "city": "Москва",
            "district": "Центральный",
            "price": 10000000 + i * 100000,
            "area": 50 + i
        }

        await nc.publish(
            "realestate.price.request",
            json.dumps(task).encode()
        )

        logger.info(f"Task {i} sent")

    # =========================
    # Retry-механизм
    # =========================

    success = False

    for attempt in range(1, MAX_RETRIES + 1):

        logger.info(
            f"Sending task to agent "
            f"(attempt {attempt}/{MAX_RETRIES})"
        )

        try:

            # Сброс future
            response_future = asyncio.Future()

            # Отправка задачи
            await nc.publish(
                "realestate.price.request",
                json.dumps(task).encode()
            )

            # Ожидание ответа
            result = await asyncio.wait_for(
                response_future,
                timeout=TIMEOUT_SECONDS
            )

            logger.info(
                f"Task completed successfully: {result}"
            )

            success = True

            break

        except asyncio.TimeoutError:

            logger.error(
                f"Timeout waiting for response "
                f"(attempt {attempt})"
            )

        except Exception as e:

            logger.error(
                f"Unexpected error: {e}"
            )

        # Пауза перед retry
        await asyncio.sleep(2)

    # =========================
    # Ошибка после retry
    # =========================

    if not success:

        logger.error(
            "Task failed after maximum retries"
        )

    await nc.close()

    logger.info("Connection closed")


# =========================
# Запуск
# =========================

if __name__ == "__main__":
    asyncio.run(main())