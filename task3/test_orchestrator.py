import asyncio
import pytest


# =========================
# Mock NATS
# =========================

class MockNATS:

    def __init__(self):

        self.published = []

    async def publish(self, subject, data):

        self.published.append(
            (subject, data)
        )

    async def subscribe(self, subject, cb):

        self.callback = cb

    async def close(self):
        pass


# =========================
# Тест отправки сообщения
# =========================

@pytest.mark.asyncio
async def test_publish_message():

    nc = MockNATS()

    task = {
        "id": 1,
        "city": "Москва"
    }

    await nc.publish(
        "realestate.price.request",
        str(task).encode()
    )

    assert len(nc.published) == 1

    subject, data = nc.published[0]

    assert subject == "realestate.price.request"


# =========================
# Тест timeout
# =========================

@pytest.mark.asyncio
async def test_timeout():

    future = asyncio.Future()

    with pytest.raises(asyncio.TimeoutError):

        await asyncio.wait_for(
            future,
            timeout=1
        )