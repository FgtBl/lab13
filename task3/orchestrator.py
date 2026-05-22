import asyncio
import json
from nats.aio.client import Client as NATS


async def main():

    # Подключение к NATS
    nc = NATS()

    await nc.connect("nats://127.0.0.1:4222")

    print("Orchestrator connected to NATS")

    # Событие ожидания ответа
    response_future = asyncio.Future()

    # Обработчик ответа от агента
    async def message_handler(msg):

        data = json.loads(msg.data.decode())

        print("\nReceived response:")
        print(json.dumps(data, indent=4, ensure_ascii=False))

        # Передаём результат в future
        if not response_future.done():
            response_future.set_result(data)

    # Подписка на очередь ответов
    await nc.subscribe(
        "realestate.price.response",
        cb=message_handler
    )

    # Формирование задачи
    task = {
        "id": 101,
        "city": "Москва",
        "district": "Центральный",
        "price": 12500000,
        "area": 55
    }

    # Отправка задачи агенту
    await nc.publish(
        "realestate.price.request",
        json.dumps(task).encode()
    )

    print("\nTask sent to agent")

    try:
        # Ожидание результата с таймаутом
        result = await asyncio.wait_for(
            response_future,
            timeout=5.0
        )

        print("\nTask completed successfully")

    except asyncio.TimeoutError:
        print("\nERROR: Agent response timeout")

    # Закрытие соединения
    await nc.close()


if __name__ == "__main__":
    asyncio.run(main())