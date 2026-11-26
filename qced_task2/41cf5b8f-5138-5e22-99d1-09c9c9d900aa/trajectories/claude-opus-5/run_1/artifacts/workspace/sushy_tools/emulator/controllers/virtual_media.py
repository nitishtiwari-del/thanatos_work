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


virtual_media = fastapi.APIRouter(
    prefix='/redfish/v1/Systems/{identity}/VirtualMedia',
    route_class=api_utils.RedfishRoute)


@api_utils.route(virtual_media, '')
def virtual_media_collection_resource(request: fastapi.Request, identity: str):
    request.app.logger.debug(
        'Serving virtual media resources for system "%s"', identity)

    return request.app.render_template(
        'virtual_media_collection.json',
        identity=identity,
        uuid=request.app.systems.uuid(identity),
        devices=request.app.vmedia.devices
    )


@api_utils.route(virtual_media, '/{device}')
def virtual_media_resource(request: fastapi.Request, identity: str,
                           device: str):
    device_name = request.app.vmedia.get_device_name(
        identity, device)

    media_types = request.app.vmedia.get_device_media_types(
        identity, device)

    device_info = request.app.vmedia.get_device_image_info(
        identity, device)

    request.app.logger.debug('Serving virtual media %s at system "%s"',
                             device, identity)

    return request.app.render_template(
        'virtual_media.json',
        identity=identity,
        device=device,
        name=device_name,
        media_types=media_types,
        image_url=device_info.image_url,
        image_name=device_info.image_name,
        inserted=device_info.inserted,
        write_protected=device_info.write_protected,
        username=device_info.username,
        password=device_info.password,
        verify_certificate=device_info.verify,
    )


@api_utils.route(virtual_media, '/{device}', methods=['PATCH'])
def virtual_media_patch(request: fastapi.Request, identity: str, device: str,
                        body: api_utils.JsonBody):
    request.app.systems.uuid(identity)
    if not body:
        raise error.BadRequest("Empty or malformed patch")

    request.app.logger.debug('Updating virtual media %s at system "%s"',
                             device, identity)

    verify = body.get('VerifyCertificate')
    if verify is not None:
        if not isinstance(verify, bool):
            raise error.BadRequest("VerifyCertificate must be a boolean")

        request.app.vmedia.update_device_info(
            identity, device, verify=verify)
        return api_utils.JsonResponse(status_code=204)
    else:
        raise error.BadRequest("Empty or malformed patch")


@api_utils.route(virtual_media, '/{device}/Certificates')
def virtual_media_certificates(request: fastapi.Request, identity: str,
                               device: str):
    request.app.systems.uuid(identity)
    location = \
        f'/redfish/v1/Systems/{identity}/VirtualMedia/{device}/Certificates'
    certificates = request.app.vmedia.list_certificates(identity, device)
    return request.app.render_template(
        'certificate_collection.json',
        location=location,
        certificates=[cert.id for cert in certificates],
    )


@api_utils.route(virtual_media, '/{device}/Certificates', methods=['POST'])
def virtual_media_add_certificate(request: fastapi.Request, identity: str,
                                  device: str, body: api_utils.JsonBody):
    request.app.systems.uuid(identity)
    if not body:
        raise error.BadRequest("Empty or malformed certificate")

    try:
        cert_string = body['CertificateString']
        cert_type = body['CertificateType']
    except KeyError as exc:
        raise error.BadRequest(f"Missing required parameter {exc}")

    if cert_type != 'PEM':
        raise error.BadRequest(
            f"Only PEM certificates are supported, got {cert_type}")

    request.app.logger.debug('Adding certificate for virtual media %s at '
                             'system "%s"', device, identity)

    cert = request.app.vmedia.add_certificate(
        identity, device, cert_string, cert_type)

    location = (
        f'/redfish/v1/Systems/{identity}/VirtualMedia/{device}'
        f'/Certificates/{cert.id}'
    )
    return api_utils.JsonResponse(status_code=204,
                                  headers={'Location': location})


@api_utils.route(virtual_media, '/{device}/Certificates/{cert_id}')
def virtual_media_get_certificate(request: fastapi.Request, identity: str,
                                  device: str, cert_id: str):
    request.app.systems.uuid(identity)
    location = (
        f'/redfish/v1/Systems/{identity}/VirtualMedia/{device}'
        f'/Certificates/{cert_id}'
    )
    certificates = request.app.vmedia.list_certificates(identity, device)
    try:
        cert = next(c for c in certificates if c.id == cert_id)
    except StopIteration:
        raise error.NotFound()

    return request.app.render_template(
        'certificate.json',
        location=location,
        cert_id=cert.id,
        cert_string=cert.string,
        cert_type=cert.type_,
    )


@api_utils.route(virtual_media, '/{device}/Certificates/{cert_id}',
                 methods=['DELETE'])
def virtual_media_delete_certificate(request: fastapi.Request, identity: str,
                                     device: str, cert_id: str):
    request.app.systems.uuid(identity)
    request.app.logger.debug('Removing certificate %s for virtual media %s at '
                             'system "%s"', cert_id, device, identity)
    request.app.vmedia.delete_certificate(identity, device, cert_id)
    return api_utils.JsonResponse(status_code=204)


@api_utils.route(virtual_media, '/{device}/Actions/VirtualMedia.InsertMedia',
                 methods=['POST'])
def virtual_media_insert(request: fastapi.Request, identity: str, device: str,
                         body: api_utils.JsonBody):
    image = body.get('Image')
    inserted = body.get('Inserted', True)
    write_protected = body.get('WriteProtected', True)
    username = body.get('UserName', '')
    password = body.get('Password', '')

    if (not username and password) or (username and not password):
        message = "UserName and Password must be passed together"
        return api_utils.JsonResponse(
            request.app.render_template('error.json', message=message),
            status_code=400)

    system = request.app.systems.uuid(identity)

    image_path = request.app.vmedia.insert_image(
        identity, device, image, inserted, write_protected,
        username=username, password=password)

    try:
        request.app.systems.set_boot_image(
            system, device, boot_image=image_path,
            write_protected=write_protected)

    except error.NotSupportedError as ex:
        request.app.logger.warning(
            'System %s failed to set boot image %s on device %s: '
            '%s', system, image_path, device, ex)
    else:
        request.app.logger.info(
            'Virtual media placed into device %(dev)s for '
            'system %(sys)s. Image %(img)s inserted %(ins)s',
            {'dev': device, 'sys': identity,
             'img': image or '<empty>', 'ins': inserted})

    return api_utils.JsonResponse(status_code=204)


@api_utils.route(virtual_media, '/{device}/Actions/VirtualMedia.EjectMedia',
                 methods=['POST'])
def virtual_media_eject(request: fastapi.Request, identity: str,
                        device: str):
    request.app.vmedia.eject_image(identity, device)

    try:
        request.app.systems.set_boot_image(identity, device)

    except error.NotSupportedError as ex:
        request.app.logger.warning(
            'System %s failed to remove boot image from device %s: '
            '%s', identity, device, ex)
    else:
        request.app.logger.info(
            'Virtual media ejected from device %s system %s',
            device, identity)

    return api_utils.JsonResponse(status_code=204)
