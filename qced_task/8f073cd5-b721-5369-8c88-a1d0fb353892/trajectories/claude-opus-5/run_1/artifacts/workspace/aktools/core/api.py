# -*- coding:utf-8 -*-
# /usr/bin/env python
"""
Date: 2024/1/12 22:05
Desc: HTTP 模式主文件
"""
import json
import logging
import os
import urllib.parse
from http import HTTPStatus
from logging.handlers import TimedRotatingFileHandler

import akshare as ak
from flask import Blueprint, Response, jsonify, render_template, request

from aktools.datasets import get_pyscript_html
from aktools.login.user_login import get_current_active_user

app_core = Blueprint("api", __name__)

# 接口返回的提示信息
INTERFACE_NOT_FOUND_MESSAGE = (
    "未找到该接口，请升级 AKShare 到最新版本并在文档中确认该接口的使用方式：https://akshare.akfamily.xyz"
)
EMPTY_DATA_MESSAGE = "该接口返回数据为空，请确认参数是否正确：https://akshare.akfamily.xyz"
PARAMS_ERROR_MESSAGE = (
    "请输入正确的参数错误 {error}，请升级 AKShare 到最新版本并在文档中确认该接口的使用方式：https://akshare.akfamily.xyz"
)

# 创建一个日志记录器
logger = logging.getLogger(name='AKToolsLog')
logger.setLevel(logging.INFO)

# 创建一个TimedRotatingFileHandler来进行日志轮转
handler = TimedRotatingFileHandler(
    filename='/tmp/aktools_log.log' if os.getenv('VERCEL') == '1' else 'aktools_log.log',
        when='midnight', interval=1, backupCount=7, encoding='utf-8'
)
formatter = logging.Formatter('%(asctime)s - %(name)s - %(levelname)s - %(message)s')
handler.setFormatter(formatter)
logger.addHandler(handler)

# 使用日志记录器记录信息
logger.info('这是一个信息级别的日志消息')


def make_error_response(message: str) -> Response:
    """
    构造接口的错误响应
    :param message: 错误的提示信息
    :type message: str
    :return: 错误响应
    :rtype: Response
    """
    response = jsonify({"error": message})
    response.status_code = HTTPStatus.NOT_FOUND
    return response


def decode_query_params(query_string: bytes) -> str:
    """
    将请求中的查询参数解码为 `参数名=参数值` 形式的字符串
    :param query_string: 请求中原始的查询参数
    :type query_string: bytes
    :return: 解码后的查询参数
    :rtype: str
    """
    params = urllib.parse.parse_qsl(query_string.decode("latin-1"), keep_blank_values=True)
    return urllib.parse.unquote(urllib.parse.urlencode(params))


def fetch_interface_data(item_id: str, eval_str: str, log_result: bool) -> Response:
    """
    调用指定的 AKShare 接口并将获取到的数据转换为 JSON 响应
    :param item_id: 接口名称
    :type item_id: str
    :param eval_str: 调用接口时传递的参数
    :type eval_str: str
    :param log_result: 是否记录调用结果的日志
    :type log_result: bool
    :return: 指定 接口名称 和 参数 的数据
    :rtype: Response
    """
    try:
        received_df = eval("ak." + item_id + f"({eval_str})")
        if received_df is None:
            if log_result:
                logger.info(EMPTY_DATA_MESSAGE)
            return make_error_response(EMPTY_DATA_MESSAGE)
        temp_df = received_df.to_json(orient="records", date_format="iso")
    except KeyError as e:
        message = PARAMS_ERROR_MESSAGE.format(error=e)
        if log_result:
            logger.info(message)
        return make_error_response(message)
    if log_result:
        logger.info(f"获取到 {item_id} 的数据")
    return jsonify(json.loads(temp_df))


@app_core.route(rule="/private/<item_id>", methods=["GET"])
def private_root(item_id: str) -> Response:
    """
    接收请求参数及接口名称并返回 JSON 数据
    此处由于 AKShare 的请求中是同步模式，所以这边在定义 private_root 函数中没有使用异步来定义，这样可以开启多线程访问
    此处通过 get_current_active_user 进行用户的登录验证
    :param item_id: 必选参数; 测试接口名 ak.stock_dxsyl_em() 来获取 打新收益率 数据
    :type item_id: str
    :return: 指定 接口名称 和 参数 的数据
    :rtype: Response
    """
    _current_user, error_response = get_current_active_user()
    if error_response is not None:
        return error_response
    interface_list = dir(ak)
    decode_params = decode_query_params(request.query_string)
    if item_id not in interface_list:
        return make_error_response(INTERFACE_NOT_FOUND_MESSAGE)
    if not request.args:
        eval_str = ""
    else:
        eval_str = decode_params.replace("&", '", ').replace("=", '="') + '"'
    return fetch_interface_data(item_id, eval_str, log_result=False)


@app_core.route(rule="/public/<item_id>", methods=["GET"])
def root(item_id: str) -> Response:
    """
    接收请求参数及接口名称并返回 JSON 数据
    此处由于 AKShare 的请求中是同步模式，所以这边在定义 root 函数中没有使用异步来定义，这样可以开启多线程访问
    :param item_id: 必选参数; 测试接口名 stock_dxsyl_em 来获取 打新收益率 数据
    :type item_id: str
    :return: 指定 接口名称 和 参数 的数据
    :rtype: Response
    """
    interface_list = dir(ak)
    decode_params = decode_query_params(request.query_string)
    if item_id not in interface_list:
        logger.info(INTERFACE_NOT_FOUND_MESSAGE)
        return make_error_response(INTERFACE_NOT_FOUND_MESSAGE)
    if not request.args:
        eval_str = ""
    elif "cookie" in decode_params:
        eval_str = (
                decode_params.split(sep="=", maxsplit=1)[0]
                + "='"
                + decode_params.split(sep="=", maxsplit=1)[1]
                + "'"
        )
        eval_str = eval_str.replace("+", " ")
    else:
        eval_str = decode_params.replace("&", '", ').replace("=", '="') + '"'
        eval_str = eval_str.replace("+", " ")  # 处理传递的参数中带空格的情况
    return fetch_interface_data(item_id, eval_str, log_result=True)


def generate_html_response() -> Response:
    file_path = get_pyscript_html(file="akscript.html")
    with open(file_path, encoding="utf8") as f:
        html_content = f.read()
    return Response(response=html_content, status=HTTPStatus.OK, mimetype="text/html")


@app_core.route(rule="/show-temp/<interface>", methods=["GET"])
def akscript_temp(interface: str) -> str:
    """
    该接口主要展示 PyScript 游览器运行 Python 代码
    :param interface: 必选参数; 接口名称
    :type interface: str
    :return: 展示 PyScript 的页面
    :rtype: str
    """
    return render_template(
        "akscript.html",
        ip=request.headers["host"],
        interface=interface,
    )


@app_core.route(rule="/show", methods=["GET"])
def akscript() -> Response:
    """
    该接口主要展示 PyScript 游览器运行 Python 代码
    :return: 展示 PyScript 的页面
    :rtype: Response
    """
    return generate_html_response()
