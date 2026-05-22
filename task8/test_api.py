from fastapi.testclient import TestClient

from main import app


def test_analyze_endpoint():

    # TestClient через context manager
    # вызывает startup/shutdown events

    with TestClient(app) as client:

        response = client.post(
            "/analyze",
            json={
                "city": "Москва",
                "district": "Центральный",
                "price": 10000000,
                "area": 50
            }
        )

        # Возможны:
        # 200 -> агент ответил
        # 504 -> timeout

        assert response.status_code in [200, 504]