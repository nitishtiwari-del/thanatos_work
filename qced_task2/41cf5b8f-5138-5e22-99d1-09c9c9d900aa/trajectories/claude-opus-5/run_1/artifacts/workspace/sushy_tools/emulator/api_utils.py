#    Licensed under the Apache License, Version 2.0 (the "License"); you may
#    not use this file except in compliance with the License. You may obtain
#    a copy of the License at
#
#         http://www.apache.org/licenses/LICENSE-2.0
#
#    Unless required by applicable law or agreed to in writing, software
#    distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
#    WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
#    License for the specific language governing permissions and limitations
#    under the License.

import logging
import typing

import fastapi

from sushy_tools import error


LOG = logging.getLogger(__name__)


class JsonResponse(fastapi.Response):
    """Response carrying an already rendered JSON document"""

    media_type = 'application/json'


class RedfishRoute(fastapi.routing.APIRoute):
    """Route turning emulator errors into Redfish error documents"""

    def get_route_handler(self):
        handler = super().get_route_handler()

        async def redfish_route_handler(request: fastapi.Request):
            try:
                return await handler(request)

            except Exception as exc:
                return request.app.error_response(request, exc)

        return redfish_route_handler


def route(router, path, methods=('GET',), **kwargs):
    """Register a handler for a Redfish resource

    The handler is registered both with and without a trailing slash
    since Redfish clients use either form. Readable resources also
    answer HEAD requests.

    :param router: application or router to register the handler at
    :param path: path of the resource, without a trailing slash
    :param methods: HTTP methods served by the handler
    :param kwargs: extra arguments of the route
    :returns: a decorator registering the decorated handler
    """
    route_methods = list(methods)
    if 'GET' in route_methods:
        route_methods.append('HEAD')

    def decorator(handler):
        bare_path = path.rstrip('/')
        for variant in (bare_path, bare_path + '/'):
            router.add_api_route(
                variant, handler, methods=route_methods, **kwargs)
        return handler

    return decorator


def instance_denied(config, **kwargs):
    deny = True

    try:
        deny = (kwargs['identity'] not in
                config['SUSHY_EMULATOR_ALLOWED_INSTANCES'])

    except KeyError:
        deny = False

    finally:
        if deny:
            LOG.warning('Instance %s access denied', kwargs.get('identity'))

        return deny


def ensure_instance_access(request: fastapi.Request):
    """Reject requests addressing instances that are not allowed"""
    if instance_denied(request.app.config, **request.path_params):
        raise error.NotFound()


#: Dependencies restricting a resource to the allowed instances
INSTANCE_ACCESS = [fastapi.Depends(ensure_instance_access)]


def _is_json(content_type):
    mimetype = (content_type or '').split(';', 1)[0].strip().lower()
    return (mimetype == 'application/json'
            or (mimetype.startswith('application/')
                and mimetype.endswith('+json')))


async def json_body(request: fastapi.Request) -> typing.Any:
    """Return the JSON document carried by the request body

    :param request: request being served
    :returns: the parsed JSON document
    :raises: FishyError with code 415 if the body is not declared as JSON,
        BadRequest if the body is not a valid JSON document
    """
    if not _is_json(request.headers.get('content-type')):
        raise error.FishyError(
            'Did not attempt to load JSON data because the request '
            'Content-Type was not "application/json"', code=415)

    try:
        return await request.json()

    except ValueError as exc:
        LOG.error('Could not decode the JSON request body: %s', exc)
        raise error.BadRequest('Request must be a valid JSON')


#: Annotation injecting the JSON document carried by the request body
JsonBody = typing.Annotated[typing.Any, fastapi.Depends(json_body)]
