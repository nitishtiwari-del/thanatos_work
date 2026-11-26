# -*- coding:utf-8 -*-
# !/usr/bin/env python
"""
Date: 2022/8/18 20:16
Desc: 登录文件
"""
import re
from http import HTTPStatus
from typing import Any, Dict, List, Mapping, Optional, Tuple

from flask import Blueprint, Response, jsonify, request
from pydantic import BaseModel

app_user_login = Blueprint("auth", __name__)

# 用户伪数据库，此处需要修改为 SQLite 数据库
fake_users_db = {
    "akshare": {
        "username": "akshare",
        "full_name": "AKShare AKFamily",
        "email": "akfamily.akshare@gmail.com",
        "hashed_password": "fakehashedakfamily",
        "disabled": False,
    },
}

# 令牌的认证方式及获取令牌时表单的校验规则
TOKEN_SCHEME = "bearer"
GRANT_TYPE_PATTERN = "^password$"


def fake_hash_password(password: str):
    return "fakehashed" + password


class User(BaseModel):
    username: str
    email: Optional[str] = None
    full_name: Optional[str] = None
    disabled: Optional[bool] = None


class UserInDB(User):
    hashed_password: str


class PasswordRequestForm(BaseModel):
    """
    获取令牌的表单数据
    """

    username: str
    password: str


def get_user(db, username: str):
    if username in db:
        user_dict = db[username]
        return UserInDB(**user_dict)


def fake_decode_token(token):
    # This doesn't provide any security at all
    # Check the next version
    user = get_user(fake_users_db, token)
    return user


def make_detail_response(status_code: int, detail: Any, headers: Optional[Mapping[str, str]] = None) -> Response:
    """
    构造带有 detail 字段的 JSON 响应
    :param status_code: 响应的状态码
    :type status_code: int
    :param detail: 响应的详细信息
    :type detail: Any
    :param headers: 需要附加的响应头
    :type headers: Optional[Mapping[str, str]]
    :return: JSON 响应
    :rtype: Response
    """
    response = jsonify({"detail": detail})
    response.status_code = status_code
    if headers is not None:
        response.headers.extend(headers)
    return response


def get_token_from_request() -> Optional[str]:
    """
    从请求头中获取令牌，认证方式不是 Bearer 时返回 None
    :return: 请求头中携带的令牌
    :rtype: Optional[str]
    """
    authorization = request.headers.get("Authorization")
    if not authorization:
        return None
    scheme, _, token = authorization.partition(" ")
    if scheme.lower() != TOKEN_SCHEME:
        return None
    return token


def get_current_user() -> Tuple[Optional[UserInDB], Optional[Response]]:
    """
    获取当前请求的用户，认证失败时返回相应的错误响应
    :return: 当前用户及错误响应
    :rtype: Tuple[Optional[UserInDB], Optional[Response]]
    """
    token = get_token_from_request()
    if token is None:
        return None, make_detail_response(
            HTTPStatus.UNAUTHORIZED,
            "Not authenticated",
            headers={"WWW-Authenticate": "Bearer"},
        )
    user = fake_decode_token(token)
    if not user:
        return None, make_detail_response(
            HTTPStatus.UNAUTHORIZED,
            "Invalid authentication credentials",
            headers={"WWW-Authenticate": "Bearer"},
        )
    return user, None


def get_current_active_user() -> Tuple[Optional[UserInDB], Optional[Response]]:
    """
    获取当前请求的可用用户，用户不可用时返回相应的错误响应
    :return: 当前可用的用户及错误响应
    :rtype: Tuple[Optional[UserInDB], Optional[Response]]
    """
    current_user, error_response = get_current_user()
    if error_response is not None:
        return None, error_response
    if current_user.disabled:
        return None, make_detail_response(HTTPStatus.BAD_REQUEST, "Inactive user")
    return current_user, None


def missing_field_error(field: str) -> Dict[str, Any]:
    """
    构造表单字段缺失的错误信息
    :param field: 字段名称
    :type field: str
    :return: 错误信息
    :rtype: Dict[str, Any]
    """
    return {
        "type": "missing",
        "loc": ["body", field],
        "msg": "Field required",
        "input": None,
    }


def pattern_mismatch_error(field: str, value: str, pattern: str) -> Dict[str, Any]:
    """
    构造表单字段不满足格式要求的错误信息
    :param field: 字段名称
    :type field: str
    :param value: 字段的值
    :type value: str
    :param pattern: 字段需要满足的正则表达式
    :type pattern: str
    :return: 错误信息
    :rtype: Dict[str, Any]
    """
    return {
        "type": "string_pattern_mismatch",
        "loc": ["body", field],
        "msg": f"String should match pattern '{pattern}'",
        "input": value,
        "ctx": {"pattern": pattern},
    }


def parse_password_request_form() -> Tuple[Optional[PasswordRequestForm], Optional[Response]]:
    """
    读取并校验获取令牌的表单数据，校验不通过时返回相应的错误响应
    :return: 表单数据及错误响应
    :rtype: Tuple[Optional[PasswordRequestForm], Optional[Response]]
    """
    errors: List[Dict[str, Any]] = []
    grant_type = request.form.get("grant_type")
    if grant_type and not re.match(GRANT_TYPE_PATTERN, grant_type):
        errors.append(pattern_mismatch_error("grant_type", grant_type, GRANT_TYPE_PATTERN))
    username = request.form.get("username")
    password = request.form.get("password")
    for field, value in (("username", username), ("password", password)):
        if not value:
            errors.append(missing_field_error(field))
    if errors:
        return None, make_detail_response(HTTPStatus.UNPROCESSABLE_ENTITY, errors)
    return PasswordRequestForm(username=username, password=password), None


@app_user_login.route(rule="/token", methods=["POST"])
def login() -> Response:
    """
    用户获取 token 的接口
    """
    form_data, error_response = parse_password_request_form()
    if error_response is not None:
        return error_response
    user_dict = fake_users_db.get(form_data.username)
    if not user_dict:
        return make_detail_response(HTTPStatus.BAD_REQUEST, "Incorrect username or password")
    user = UserInDB(**user_dict)
    hashed_password = fake_hash_password(form_data.password)
    if not hashed_password == user.hashed_password:
        return make_detail_response(HTTPStatus.BAD_REQUEST, "Incorrect username or password")

    return jsonify({"access_token": user.username, "token_type": TOKEN_SCHEME})
