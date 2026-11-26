/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.traccar.api.resource;

import org.traccar.api.ApiContext;
import org.traccar.api.ApiException;
import org.traccar.api.BaseResource;
import org.traccar.api.ResourceResponse;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.model.PositionUtil;
import org.traccar.model.Device;
import org.traccar.model.Geofence;
import org.traccar.model.Position;
import org.traccar.model.UserRestrictions;
import org.traccar.reports.CsvExportProvider;
import org.traccar.reports.GpxExportProvider;
import org.traccar.reports.KmlExportProvider;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;

import jakarta.inject.Inject;
import java.util.ArrayList;
import java.util.Date;
import java.util.LinkedList;
import java.util.List;
import java.util.stream.Stream;
import java.util.zip.ZipEntry;
import java.util.zip.ZipOutputStream;
import javax.xml.stream.XMLStreamException;

public class PositionResource extends BaseResource {

    @Inject
    private Config config;

    @Inject
    private KmlExportProvider kmlExportProvider;

    @Inject
    private CsvExportProvider csvExportProvider;

    @Inject
    private GpxExportProvider gpxExportProvider;

    public Stream<Position> getJson(ApiContext context) throws StorageException {
        long deviceId = context.queryLong("deviceId");
        List<Long> positionIds = context.queryLongs("id");
        long geofenceId = context.queryLong("geofenceId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        if (!positionIds.isEmpty()) {
            permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
            var positions = new ArrayList<Position>();
            for (long positionId : positionIds) {
                Position position = storage.getObject(Position.class, new Request(
                        new Columns.All(), new Condition.Equals("id", positionId)));
                permissionsService.checkPermission(Device.class, getUserId(context), position.getDeviceId());
                positions.add(position);
            }
            return positions.stream();
        } else if (deviceId > 0) {
            permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
            if (from != null && to != null) {
                permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);

                Geofence geofence = geofenceId == 0 ? null : storage.getObject(Geofence.class, new Request(
                        new Columns.All(), new Condition.Equals("id", geofenceId)));

                return PositionUtil.getPositionsStream(
                        storage, deviceId, from, to, config.getInteger(Keys.REPORT_MAX_POSITIONS))
                        .filter(position -> geofence == null || geofence.containsPosition(position));
            } else {
                return storage.getObjectsStream(Position.class, new Request(
                        new Columns.All(), new Condition.LatestPositions(deviceId)));
            }
        } else {
            return PositionUtil.getLatestPositions(storage, getUserId(context)).stream();
        }
    }

    public ResourceResponse removeById(ApiContext context) throws StorageException {
        long positionId = context.pathLong("id");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getReadonly);

        Request request = new Request(new Columns.All(), new Condition.Equals("id", positionId));
        Position position = storage.getObject(Position.class, request);
        if (position == null) {
            return ResourceResponse.status(404);
        }

        permissionsService.checkPermission(Device.class, getUserId(context), position.getDeviceId());

        storage.removeObject(Position.class, request);
        return ResourceResponse.noContent();
    }

    public ResourceResponse remove(ApiContext context) throws StorageException {
        long deviceId = context.queryLong("deviceId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getReadonly);

        var conditions = new LinkedList<Condition>();
        conditions.add(new Condition.Equals("deviceId", deviceId));
        conditions.add(new Condition.Between("fixTime", from, to));
        storage.removeObject(Position.class, new Request(Condition.merge(conditions)));

        return ResourceResponse.noContent();
    }

    public ResourceResponse getKml(ApiContext context) throws StorageException {
        String extension = context.pathParam("extension");
        long deviceId = context.queryLong("deviceId");
        long geofenceId = context.queryLong("geofenceId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        ResourceResponse.Content stream = output -> {
            try {
                if (extension.equals("kmz")) {
                    try (ZipOutputStream zipStream = new ZipOutputStream(output)) {
                        zipStream.putNextEntry(new ZipEntry("doc.kml"));
                        kmlExportProvider.generate(zipStream, deviceId, geofenceId, from, to);
                        zipStream.closeEntry();
                    }
                } else {
                    kmlExportProvider.generate(output, deviceId, geofenceId, from, to);
                }
            } catch (XMLStreamException | StorageException e) {
                throw new ApiException(500, e);
            }
        };
        String mediaType = extension.equals("kmz")
                ? "application/vnd.google-earth.kmz"
                : "application/vnd.google-earth.kml+xml";
        return ResourceResponse.ok(stream, mediaType)
                .header("Content-Disposition", "attachment; filename=positions." + extension);
    }

    public ResourceResponse getCsv(ApiContext context) throws StorageException {
        long deviceId = context.queryLong("deviceId");
        long geofenceId = context.queryLong("geofenceId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        ResourceResponse.Content stream = output -> {
            try {
                csvExportProvider.generate(output, getUserId(context), deviceId, geofenceId, from, to);
            } catch (StorageException e) {
                throw new ApiException(500, e);
            }
        };
        return ResourceResponse.ok(stream)
                .header("Content-Disposition", "attachment; filename=positions.csv");
    }

    public ResourceResponse getGpx(ApiContext context) throws StorageException {
        long deviceId = context.queryLong("deviceId");
        long geofenceId = context.queryLong("geofenceId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        ResourceResponse.Content stream = output -> {
            try {
                gpxExportProvider.generate(output, deviceId, geofenceId, from, to);
            } catch (XMLStreamException | StorageException e) {
                throw new ApiException(500, e);
            }
        };
        return ResourceResponse.ok(stream)
                .header("Content-Disposition", "attachment; filename=positions.gpx");
    }

}
