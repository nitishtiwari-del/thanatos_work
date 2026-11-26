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

import fastapi

from sushy_tools.emulator import api_utils
from sushy_tools import error


update_service = fastapi.APIRouter(
    prefix='/redfish/v1/UpdateService',
    route_class=api_utils.RedfishRoute)


@api_utils.route(update_service, '')
def update_service_resource(request: fastapi.Request):
    request.app.logger.debug('Serving update service resources')

    return request.app.render_template(
        'update_service.json'
    )


@api_utils.route(update_service, '/FirmwareInventory')
def firmware_inventory_collection(request: fastapi.Request):
    if request.app.feature_set != "full":
        raise error.FeatureNotAvailable("FirmwareInventory")

    # Stub: advertise an empty firmware inventory (no members).
    request.app.logger.debug(
        'Serving firmware inventory (stub, empty collection)')
    return request.app.render_template('firmware_inventory_collection.json')


@api_utils.route(update_service, '/Actions/UpdateService.SimpleUpdate',
                 methods=['POST'])
def update_service_simple_update(request: fastapi.Request,
                                 body: api_utils.JsonBody):
    image_uri = body.get('ImageURI')
    targets = body.get('Targets')
    request.app.logger.debug('Received Targets: "%s"', targets)
    if not image_uri or not targets:
        message = "Missing ImageURI and/or Targets."
        return api_utils.JsonResponse(
            request.app.render_template('error.json', message=message),
            status_code=400)

    for target in targets:
        # NOTE(janders) since we only support BIOS let's ignore Manager targets
        if "Manager" in target:
            message = "Manager is not currently a supported Target."
            return api_utils.JsonResponse(
                request.app.render_template('error.json', message=message),
                status_code=400)
        try:
            name = target.rstrip("/").rsplit('/', 1)[-1]
            uuid = request.app.systems.uuid(name)
        except error.AliasAccessError as exc:
            request.app.logger.debug(
                'Received a redirect in response to GET System '
                '"%s". New System ID: "%s"', name, exc)
            uuid = str(exc)
        except Exception as exc:
            request.app.logger.debug(
                'Encountered exception "%s" while attempting to '
                'GET System "%s"', exc, name)
            raise

        # NOTE(janders) iterate over the array? narrow down which one is needed
        # first? I suppose the former since we may want to update multiple
        request.app.logger.debug('Fetching BIOS information for System "%s"',
                                 uuid)
        try:
            versions = request.app.systems.get_versions(uuid)

        except error.NotSupportedError as ex:
            request.app.logger.warning(
                'System failed to fetch BIOS information with exception %s',
                ex)
            message = "Failed fetching BIOS information"
            return api_utils.JsonResponse(
                request.app.render_template('error.json', message=message),
                status_code=500)

        bios_version = versions.get('BiosVersion')

        request.app.logger.debug(
            'Current BIOS version for System "%s" is "%s" ,'
            'attempting upgrade.', uuid, bios_version)

        bios_version = bios_version.split('.')
        bios_version[1] = str(int(bios_version[1]) + 1)
        bios_version = '.'.join(bios_version)
        firmware_versions = {"BiosVersion": bios_version}

        try:
            request.app.systems.set_pending_versions(
                uuid, firmware_versions)
        except error.NotSupportedError as ex:
            request.app.logger.warning(
                'System failed to update bios with exception %s', ex)
            message = "Failed updating BIOS version"
            return api_utils.JsonResponse(
                request.app.render_template('error.json', message=message),
                status_code=500)

        request.app.logger.info(
            'Emulated BIOS upgrade staged for System %s, '
            'new version "%s" will be applied on next reboot.',
            uuid, bios_version)

    return api_utils.JsonResponse(
        status_code=204,
        headers={'Location': '/redfish/v1/TaskService/Tasks/42'})
