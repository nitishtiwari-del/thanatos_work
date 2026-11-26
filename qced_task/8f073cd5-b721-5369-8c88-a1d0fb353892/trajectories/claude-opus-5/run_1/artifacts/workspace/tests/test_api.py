# -*- coding:utf-8 -*-
# /usr/bin/env python
"""
Date: 2025/10/29 17:20
Desc: HTTP 接口测试文件
运行 `python -m pytest tests/test_api.py` 进行测试
"""
import pytest

from aktools.main import app


@pytest.fixture()
def client():
    """
    测试用的客户端
    """
    return app.test_client()


def test_unknown_path(client) -> None:
    """
    测试未定义的路径
    """
    response = client.get("/not-exist")
    assert response.status_code == 404
    assert response.headers["Content-Type"] == "application/json"
    assert response.get_json() == {"detail": "Not Found"}


@pytest.mark.parametrize("path", ["/docs", "/redoc", "/openapi.json"])
def test_docs_removed(client, path: str) -> None:
    """
    测试不再提供在线文档的接口
    """
    assert client.get(path).status_code == 404


def test_method_not_allowed(client) -> None:
    """
    测试接口只接受声明的请求方法
    """
    response = client.post("/api/public/stock_zh_a_hist")
    assert response.status_code == 405
    assert response.headers["Allow"] == "GET"
    assert response.get_json() == {"detail": "Method Not Allowed"}
    assert client.head("/api/show").status_code == 405


def test_interface_not_found(client) -> None:
    """
    测试请求不存在的数据接口
    """
    response = client.get("/api/public/not_an_interface")
    assert response.status_code == 404
    assert response.headers["Content-Type"] == "application/json"
    assert "未找到该接口" in response.get_json()["error"]
    assert "未找到该接口".encode("utf-8") in response.data  # 中文不转义为 ASCII 字符


def test_private_interface_without_token(client) -> None:
    """
    测试未携带令牌访问私人接口
    """
    response = client.get("/api/private/stock_zh_a_hist")
    assert response.status_code == 401
    assert response.headers["WWW-Authenticate"] == "Bearer"
    assert response.get_json() == {"detail": "Not authenticated"}


def test_private_interface_with_invalid_scheme(client) -> None:
    """
    测试携带错误的认证方式访问私人接口
    """
    response = client.get(
        "/api/private/stock_zh_a_hist", headers={"Authorization": "Basic akshare"}
    )
    assert response.status_code == 401
    assert response.get_json() == {"detail": "Not authenticated"}


def test_private_interface_with_unknown_token(client) -> None:
    """
    测试携带无效的令牌访问私人接口
    """
    response = client.get(
        "/api/private/stock_zh_a_hist", headers={"Authorization": "Bearer nobody"}
    )
    assert response.status_code == 401
    assert response.headers["WWW-Authenticate"] == "Bearer"
    assert response.get_json() == {"detail": "Invalid authentication credentials"}


def test_login(client) -> None:
    """
    测试获取令牌
    """
    response = client.post(
        "/auth/token", data={"username": "akshare", "password": "akfamily"}
    )
    assert response.status_code == 200
    assert response.get_json() == {"access_token": "akshare", "token_type": "bearer"}


def test_login_with_incorrect_password(client) -> None:
    """
    测试使用错误的密码获取令牌
    """
    response = client.post(
        "/auth/token", data={"username": "akshare", "password": "wrong"}
    )
    assert response.status_code == 400
    assert response.get_json() == {"detail": "Incorrect username or password"}


def test_login_without_form_data(client) -> None:
    """
    测试缺少表单数据时获取令牌
    """
    response = client.post("/auth/token")
    assert response.status_code == 422
    assert response.get_json() == {
        "detail": [
            {
                "type": "missing",
                "loc": ["body", "username"],
                "msg": "Field required",
                "input": None,
            },
            {
                "type": "missing",
                "loc": ["body", "password"],
                "msg": "Field required",
                "input": None,
            },
        ]
    }


def test_login_with_invalid_grant_type(client) -> None:
    """
    测试使用错误的授权类型获取令牌
    """
    response = client.post(
        "/auth/token",
        data={"username": "akshare", "password": "akfamily", "grant_type": "bogus"},
    )
    assert response.status_code == 422
    assert response.get_json()["detail"][0]["type"] == "string_pattern_mismatch"


def test_pyscript_page(client) -> None:
    """
    测试展示 PyScript 的页面
    """
    response = client.get("/api/show")
    assert response.status_code == 200
    assert response.headers["Content-Type"] == "text/html; charset=utf-8"
    assert "pyscript" in response.get_data(as_text=True)


def test_pyscript_template_page(client) -> None:
    """
    测试展示指定接口的 PyScript 页面
    """
    response = client.get("/api/show-temp/stock_zh_a_hist")
    assert response.status_code == 200
    assert response.headers["Content-Type"] == "text/html; charset=utf-8"
    assert "/api/public/stock_zh_a_hist" in response.get_data(as_text=True)


def test_favicon(client) -> None:
    """
    测试获取 favicon
    """
    response = client.get("/favicon.ico")
    assert response.status_code == 200
    assert response.headers["Content-Type"] == "image/vnd.microsoft.icon"


def test_cors_headers(client) -> None:
    """
    测试跨域访问的响应头
    """
    response = client.get(
        "/api/public/not_an_interface", headers={"Origin": "http://127.0.0.1:3000"}
    )
    assert response.headers["Access-Control-Allow-Origin"] == "http://127.0.0.1:3000"
    assert response.headers["Access-Control-Allow-Credentials"] == "true"
    assert response.headers["Vary"] == "Origin"


def test_without_origin_header(client) -> None:
    """
    测试非跨域访问时不返回 Access-Control-Allow-Origin 响应头
    """
    response = client.get("/api/public/not_an_interface")
    assert "Access-Control-Allow-Origin" not in response.headers
    assert response.headers["Vary"] == "Origin"
