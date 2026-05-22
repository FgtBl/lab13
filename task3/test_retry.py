import pytest
import asyncio


MAX_RETRIES = 3


@pytest.mark.asyncio
async def test_retry_logic():

    attempts = 0

    async def fake_request():

        nonlocal attempts

        attempts += 1

        raise asyncio.TimeoutError()

    success = False

    for _ in range(MAX_RETRIES):

        try:

            await fake_request()

            success = True

            break

        except asyncio.TimeoutError:
            pass

    assert attempts == 3
    assert success is False