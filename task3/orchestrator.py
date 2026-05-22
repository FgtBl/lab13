import asyncio
import json
import logging

from nats.aio.client import Client as NATS


# Настройка логирования
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    handlers=[
        logging.FileHandler("orchestrator.log"),
        logging.StreamHandler()
    ]
)

logger = logging.getLogger(__name__)

# Счётчик задач
processed_tasks = 0


async def main():

    global processed_tasks

    nc = NATS()

    try:
        await nc.connect("nats://127.0.0.1:4222")

        logger.info("Connected to NATS")

    except Exception as e:

        logger.error(f"NATS connection failed: {e}")

        return

    response_future = asyncio.Future()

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

    await nc.subscribe(
        "realestate.price.response",
        cb=message_handler
    )

    task = {
        "id": 101,
        "city": "Москва",
        "district": "Центральный",
        "price": 12500000,
        "area": 55
    }

    logger.info("Sending task to agent")

    await nc.publish(
        "realestate.price.request",
        json.dumps(task).encode()
    )

    try:

        result = await asyncio.wait_for(
            response_future,
            timeout=5.0
        )

        logger.info(
            f"Task completed successfully: {result}"
        )

    except asyncio.TimeoutError:

        logger.error("Agent response timeout")

    await nc.close()

    logger.info("Connection closed")


if __name__ == "__main__":
    asyncio.run(main())