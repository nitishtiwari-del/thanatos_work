# -*- coding:utf-8 -*-
# !/usr/bin/env python
"""
Date: 2022/9/28 15:05
Desc: 主程序入口文件
"""
import os
import sys
from typing import Any, Callable, Optional

# 添加 package 查找路径，该行必须在前面，否则不能导入相关的模块
sys.path.append(os.path.dirname(os.path.dirname(__file__)))

import akshare
import aktools
from flask import Flask, Response, jsonify, render_template, request, send_file
from flask.json.provider import DefaultJSONProvider
from flask_cors import CORS
from werkzeug.exceptions import HTTPException
from werkzeug.routing import Rule

from aktools.core.api import app_core
from aktools.datasets import get_favicon_path, get_homepage_html, get_template_path
from aktools.login import app_user_login
from aktools.utils import get_latest_version
from aktools.schema.version import VersionBase

favicon_path = get_favicon_path(file="favicon.ico")
html_path = get_homepage_html(file="homepage.html")
template_path = get_template_path()


class AKToolsRule(Rule):
    """
    路由规则，只接受路由中显式声明的请求方法，不自动添加 HEAD 方法
    """

    def __init__(self, string: str, **kwargs: Any) -> None:
        super().__init__(string, **kwargs)
        methods = kwargs.get("methods")
        if methods is not None and "HEAD" not in {item.upper() for item in methods}:
            self.methods.discard("HEAD")


class AKToolsJSONProvider(DefaultJSONProvider):
    """
    JSON 序列化配置，保证中文原样输出且不改变字段的顺序
    """

    ensure_ascii = False
    sort_keys = False

    def response(self, *args: Any, **kwargs: Any) -> Response:
        obj = self._prepare_response_obj(args, kwargs)
        content = self.dumps(obj, separators=(",", ":"), allow_nan=False)
        return self._app.response_class(content, mimetype=self.mimetype)


class AKTools(Flask):
    """
    AKTools 的 Flask 应用，路由只接受显式声明的请求方法
    """

    url_rule_class = AKToolsRule
    json_provider_class = AKToolsJSONProvider

    def add_url_rule(
        self,
        rule: str,
        endpoint: Optional[str] = None,
        view_func: Optional[Callable[..., Any]] = None,
        provide_automatic_options: Optional[bool] = None,
        **options: Any,
    ) -> None:
        if provide_automatic_options is None:
            provide_automatic_options = False
        super().add_url_rule(
            rule, endpoint, view_func, provide_automatic_options, **options
        )


app = AKTools(__name__, static_folder=None, template_folder=str(template_path))


@app.route(rule="/favicon.ico", methods=["GET"])
def favicon() -> Response:
    """
    返回自定义的 favicon
    替换 aktools/assets/images/favicon.ico 文件则可以替换 icon
    :return: favicon 的响应
    :rtype: Response
    """
    return send_file(favicon_path)


@app.route(rule="/", methods=["GET"])
def get_homepage() -> str:
    """
    主要展示网站首页
    :return: 网站首页
    :rtype: str
    """
    return render_template(
        "homepage.html",  # 此处的 homepage.html 可以自定义，主要采用 jinja2 模版
        ip_address=request.headers["host"],
        ak_current_version=akshare.__version__,
        at_current_version=aktools.__version__,
        ak_latest_version=get_latest_version("akshare"),
        at_latest_version=get_latest_version("aktools"),
    )


@app.route(rule="/version", methods=["GET"])
def get_version() -> Response:
    """
    获取 AKTools 和 AKShare 的版本
    :return: 开源库的版本
    :rtype: Response
    """
    version = VersionBase(
        ak_current_version=akshare.__version__,
        at_current_version=aktools.__version__,
        ak_latest_version=get_latest_version("akshare"),
        at_latest_version=get_latest_version("aktools"),
    )
    return jsonify(version.model_dump())


@app.errorhandler(HTTPException)
def handle_http_exception(error: HTTPException) -> Response:
    """
    以 JSON 格式返回 HTTP 错误信息
    :param error: 请求处理过程中产生的 HTTP 错误
    :type error: HTTPException
    :return: 错误响应
    :rtype: Response
    """
    response = jsonify({"detail": error.name})
    response.status_code = error.code
    for key, value in error.get_response().headers.items():
        if key.lower() not in {"content-type", "content-length"}:
            response.headers[key] = value
    return response


@app.after_request
def add_vary_origin(response: Response) -> Response:
    """
    响应的内容与请求中的 Origin 相关，需要始终声明 Vary: Origin
    :param response: 待返回的响应
    :type response: Response
    :return: 带有 Vary 响应头的响应
    :rtype: Response
    """
    response.vary.add("Origin")
    return response


origins = ["*"]  # 此处设置可以访问的协议，IP和端口信息

CORS(
    app=app,
    origins=origins,
    supports_credentials=True,
    max_age=600,
)

app.register_blueprint(app_core, url_prefix="/api")
app.register_blueprint(app_user_login, url_prefix="/auth")

if __name__ == "__main__":
    app.run(host="127.0.0.1", port=8080)
