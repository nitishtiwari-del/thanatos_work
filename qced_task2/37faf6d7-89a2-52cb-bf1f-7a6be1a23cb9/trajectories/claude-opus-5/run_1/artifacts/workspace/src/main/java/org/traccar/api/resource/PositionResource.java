/*
 * Copyright 2015 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.ApiStreamingOutput;
import org.traccar.api.BaseResource;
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
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.util.ArrayList;
import java.util.Date;
import java.util.LinkedList;
import java.util.List;
import java.util.zip.ZipEntry;
import java.util.zip.ZipOutputStream;
import javax.xml.stream.XMLStreamException;

@Singleton
public class PositionResource extends BaseResource {

    @Inject
    private KmlExportProvider kmlExportProvider;

    @Inject
    private CsvExportProvider csvExportProvider;

    @Inject
    private GpxExportProvider gpxExportProvider;

    @Inject
    private Config config;

    @Override
    public String path() {
        return "positions";
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("").handler(this::getJson);
        routes.delete("{id}").handler(this::removeById);
        routes.delete("").handler(this::remove);
        routes.get("{extension:kml|kmz}").handler(this::getKml);
        routes.get("csv").produces(ApiMediaTypes.CSV).handler(this::getCsv);
        routes.get("gpx").produces(ApiMediaTypes.GPX).handler(this::getGpx);
    }

    private ApiResponse getJson(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        long deviceId = request.getQueryLong("deviceId");
        List<Long> positionIds = request.getQueryLongs("id");
        long geofenceId = request.getQueryLong("geofenceId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");

        if (!positionIds.isEmpty()) {
            permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
            var positions = new ArrayList<Position>();
            for (long positionId : positionIds) {
                Position position = storage.getObject(Position.class, new Request(
                        new Columns.All(), new Condition.Equals("id", positionId)));
                permissionsService.checkPermission(Device.class, userId, position.getDeviceId());
                positions.add(position);
            }
            return ApiResponse.ok(positions.stream());
        } else if (deviceId > 0) {
            permissionsService.checkPermission(Device.class, userId, deviceId);
            if (from != null && to != null) {
                permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);

                Geofence geofence = geofenceId == 0 ? null : storage.getObject(Geofence.class, new Request(
                        new Columns.All(), new Condition.Equals("id", geofenceId)));

                return ApiResponse.ok(PositionUtil.getPositionsStream(
                        storage, deviceId, from, to, config.getInteger(Keys.REPORT_MAX_POSITIONS))
                        .filter(position -> geofence == null || geofence.containsPosition(position)));
            } else {
                return ApiResponse.ok(storage.getObjectsStream(Position.class, new Request(
                        new Columns.All(), new Condition.LatestPositions(deviceId))));
            }
        } else {
            return ApiResponse.ok(PositionUtil.getLatestPositions(storage, userId).stream());
        }
    }

    private ApiResponse removeById(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        long positionId = request.getPathLong("id");
        permissionsService.checkRestriction(userId, UserRestrictions::getReadonly);

        Request query = new Request(new Columns.All(), new Condition.Equals("id", positionId));
        Position position = storage.getObject(Position.class, query);
        if (position == null) {
            return ApiResponse.status(Status.NOT_FOUND_404.code());
        }

        permissionsService.checkPermission(Device.class, userId, position.getDeviceId());

        storage.removeObject(Position.class, query);
        return ApiResponse.status(Status.NO_CONTENT_204.code());
    }

    private ApiResponse remove(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        long deviceId = request.getQueryLong("deviceId");
        permissionsService.checkPermission(Device.class, userId, deviceId);
        permissionsService.checkRestriction(userId, UserRestrictions::getReadonly);

        var conditions = new LinkedList<Condition>();
        conditions.add(new Condition.Equals("deviceId", deviceId));
        conditions.add(new Condition.Between("fixTime", request.getQueryDate("from"), request.getQueryDate("to")));
        storage.removeObject(Position.class, new Request(Condition.merge(conditions)));

        return ApiResponse.status(Status.NO_CONTENT_204.code());
    }

    private ApiResponse getKml(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        String extension = request.getPathParameter("extension");
        long deviceId = request.getQueryLong("deviceId");
        long geofenceId = request.getQueryLong("geofenceId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkPermission(Device.class, userId, deviceId);
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        ApiStreamingOutput stream = output -> {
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
                throw new IOException(e);
            }
        };
        String mediaType = extension.equals("kmz") ? ApiMediaTypes.KMZ : ApiMediaTypes.KML;
        return ApiResponse.ok(stream, mediaType).header(
                HeaderNames.CONTENT_DISPOSITION.defaultCase(), "attachment; filename=positions." + extension);
    }

    private ApiResponse getCsv(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        long deviceId = request.getQueryLong("deviceId");
        long geofenceId = request.getQueryLong("geofenceId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkPermission(Device.class, userId, deviceId);
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        ApiStreamingOutput stream = output -> {
            try {
                csvExportProvider.generate(output, userId, deviceId, geofenceId, from, to);
            } catch (StorageException e) {
                throw new IOException(e);
            }
        };
        return ApiResponse.ok(stream).header(
                HeaderNames.CONTENT_DISPOSITION.defaultCase(), "attachment; filename=positions.csv");
    }

    private ApiResponse getGpx(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        long deviceId = request.getQueryLong("deviceId");
        long geofenceId = request.getQueryLong("geofenceId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkPermission(Device.class, userId, deviceId);
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        ApiStreamingOutput stream = output -> {
            try {
                gpxExportProvider.generate(output, deviceId, geofenceId, from, to);
            } catch (XMLStreamException | StorageException e) {
                throw new IOException(e);
            }
        };
        return ApiResponse.ok(stream).header(
                HeaderNames.CONTENT_DISPOSITION.defaultCase(), "attachment; filename=positions.gpx");
    }

}
