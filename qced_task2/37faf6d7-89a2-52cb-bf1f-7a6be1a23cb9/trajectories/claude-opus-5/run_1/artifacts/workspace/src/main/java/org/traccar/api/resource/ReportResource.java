/*
 * Copyright 2016 - 2026 Anton Tananaev (anton@traccar.org)
 * Copyright 2016 - 2017 Andrey Kunitsyn (andrey@traccar.org)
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
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.ApiStreamingOutput;
import org.traccar.api.SimpleObjectResource;
import org.traccar.helper.LogAction;
import org.traccar.model.Report;
import org.traccar.model.UserRestrictions;
import org.traccar.reports.CombinedReportProvider;
import org.traccar.reports.DevicesReportProvider;
import org.traccar.reports.EventsReportProvider;
import org.traccar.reports.GeofenceReportProvider;
import org.traccar.reports.RouteReportProvider;
import org.traccar.reports.StopsReportProvider;
import org.traccar.reports.SummaryReportProvider;
import org.traccar.reports.TripsReportProvider;
import org.traccar.reports.common.ReportExecutor;
import org.traccar.reports.common.ReportMailer;
import org.traccar.storage.StorageException;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.util.Date;
import java.util.List;

@Singleton
public class ReportResource extends SimpleObjectResource<Report> {

    @Inject
    private CombinedReportProvider combinedReportProvider;

    @Inject
    private EventsReportProvider eventsReportProvider;

    @Inject
    private GeofenceReportProvider geofenceReportProvider;

    @Inject
    private RouteReportProvider routeReportProvider;

    @Inject
    private StopsReportProvider stopsReportProvider;

    @Inject
    private SummaryReportProvider summaryReportProvider;

    @Inject
    private TripsReportProvider tripsReportProvider;

    @Inject
    private DevicesReportProvider devicesReportProvider;

    @Inject
    private ReportMailer reportMailer;

    @Inject
    private LogAction actionLogger;

    public ReportResource() {
        super(Report.class, "description", List.of("description"));
    }

    @Override
    public String path() {
        return "reports";
    }

    @Override
    public void routes(ApiRoutes routes) {
        super.routes(routes);
        routes.get("combined").handler(this::getCombined);
        routes.get("geofences").handler(this::getGeofences);
        routes.get("route").produces(ApiMediaTypes.EXCEL).handler(request -> getRouteExcel(request, null));
        routes.get("route").handler(this::getRoute);
        routes.get("route/{type:xlsx|mail}").produces(ApiMediaTypes.EXCEL)
                .handler(request -> getRouteExcel(request, request.getPathParameter("type")));
        routes.get("events").produces(ApiMediaTypes.EXCEL).handler(request -> getEventsExcel(request, null));
        routes.get("events").handler(this::getEvents);
        routes.get("events/{type:xlsx|mail}").produces(ApiMediaTypes.EXCEL)
                .handler(request -> getEventsExcel(request, request.getPathParameter("type")));
        routes.get("summary").produces(ApiMediaTypes.EXCEL).handler(request -> getSummaryExcel(request, null));
        routes.get("summary").handler(this::getSummary);
        routes.get("summary/{type:xlsx|mail}").produces(ApiMediaTypes.EXCEL)
                .handler(request -> getSummaryExcel(request, request.getPathParameter("type")));
        routes.get("trips").produces(ApiMediaTypes.EXCEL).handler(request -> getTripsExcel(request, null));
        routes.get("trips").handler(this::getTrips);
        routes.get("trips/{type:xlsx|mail}").produces(ApiMediaTypes.EXCEL)
                .handler(request -> getTripsExcel(request, request.getPathParameter("type")));
        routes.get("stops").produces(ApiMediaTypes.EXCEL).handler(request -> getStopsExcel(request, null));
        routes.get("stops").handler(this::getStops);
        routes.get("stops/{type:xlsx|mail}").produces(ApiMediaTypes.EXCEL)
                .handler(request -> getStopsExcel(request, request.getPathParameter("type")));
        routes.get("devices/{type:xlsx|mail}").produces(ApiMediaTypes.EXCEL).handler(this::getDevicesExcel);
    }

    private ApiResponse executeReport(long userId, boolean mail, ReportExecutor executor) {
        if (mail) {
            reportMailer.sendAsync(userId, executor);
            return ApiResponse.noContent();
        } else {
            ApiStreamingOutput stream = output -> {
                try {
                    executor.execute(output);
                } catch (StorageException e) {
                    throw new IOException(e);
                }
            };
            return ApiResponse.ok(stream).header(
                    HeaderNames.CONTENT_DISPOSITION.defaultCase(), "attachment; filename=report.xlsx");
        }
    }

    private boolean isMail(WebRequest request, String type) {
        return type != null ? type.equals("mail") : request.getQueryBoolean("mail");
    }

    private ApiResponse getCombined(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        actionLogger.report(request, userId, false, "combined", from, to, deviceIds, groupIds);
        return ApiResponse.ok(combinedReportProvider.getObjects(userId, deviceIds, groupIds, from, to));
    }

    private ApiResponse getRoute(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        actionLogger.report(request, userId, false, "route", from, to, deviceIds, groupIds);
        return ApiResponse.ok(routeReportProvider.getObjects(userId, deviceIds, groupIds, from, to));
    }

    private ApiResponse getRouteExcel(WebRequest request, String type) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        return executeReport(userId, isMail(request, type), stream -> {
            actionLogger.report(request, userId, false, "route", from, to, deviceIds, groupIds);
            routeReportProvider.getExcel(stream, userId, deviceIds, groupIds, from, to);
        });
    }

    private ApiResponse getEvents(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        List<String> types = request.getQueryParameters("type");
        List<String> alarms = request.getQueryParameters("alarm");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        actionLogger.report(request, userId, false, "events", from, to, deviceIds, groupIds);
        return ApiResponse.ok(
                eventsReportProvider.getObjects(userId, deviceIds, groupIds, types, alarms, from, to));
    }

    private ApiResponse getEventsExcel(WebRequest request, String type) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        List<String> types = request.getQueryParameters("type");
        List<String> alarms = request.getQueryParameters("alarm");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        return executeReport(userId, isMail(request, type), stream -> {
            actionLogger.report(request, userId, false, "events", from, to, deviceIds, groupIds);
            eventsReportProvider.getExcel(stream, userId, deviceIds, groupIds, types, alarms, from, to);
        });
    }

    private ApiResponse getGeofences(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        List<Long> geofenceIds = request.getQueryLongs("geofenceId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        actionLogger.report(request, userId, false, "geofences", from, to, deviceIds, groupIds);
        return ApiResponse.ok(
                geofenceReportProvider.getObjects(userId, deviceIds, groupIds, geofenceIds, from, to));
    }

    private ApiResponse getSummary(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        boolean daily = request.getQueryBoolean("daily");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        actionLogger.report(request, userId, false, "summary", from, to, deviceIds, groupIds);
        return ApiResponse.ok(summaryReportProvider.getObjects(userId, deviceIds, groupIds, from, to, daily));
    }

    private ApiResponse getSummaryExcel(WebRequest request, String type) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        boolean daily = request.getQueryBoolean("daily");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        return executeReport(userId, isMail(request, type), stream -> {
            actionLogger.report(request, userId, false, "summary", from, to, deviceIds, groupIds);
            summaryReportProvider.getExcel(stream, userId, deviceIds, groupIds, from, to, daily);
        });
    }

    private ApiResponse getTrips(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        actionLogger.report(request, userId, false, "trips", from, to, deviceIds, groupIds);
        return ApiResponse.ok(tripsReportProvider.getObjects(userId, deviceIds, groupIds, from, to));
    }

    private ApiResponse getTripsExcel(WebRequest request, String type) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        return executeReport(userId, isMail(request, type), stream -> {
            actionLogger.report(request, userId, false, "trips", from, to, deviceIds, groupIds);
            tripsReportProvider.getExcel(stream, userId, deviceIds, groupIds, from, to);
        });
    }

    private ApiResponse getStops(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        actionLogger.report(request, userId, false, "stops", from, to, deviceIds, groupIds);
        return ApiResponse.ok(stopsReportProvider.getObjects(userId, deviceIds, groupIds, from, to));
    }

    private ApiResponse getStopsExcel(WebRequest request, String type) throws StorageException {
        long userId = getUserId(request);
        List<Long> deviceIds = request.getQueryLongs("deviceId");
        List<Long> groupIds = request.getQueryLongs("groupId");
        Date from = request.getQueryDate("from");
        Date to = request.getQueryDate("to");
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        return executeReport(userId, isMail(request, type), stream -> {
            actionLogger.report(request, userId, false, "stops", from, to, deviceIds, groupIds);
            stopsReportProvider.getExcel(stream, userId, deviceIds, groupIds, from, to);
        });
    }

    private ApiResponse getDevicesExcel(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        permissionsService.checkRestriction(userId, UserRestrictions::getDisableReports);
        return executeReport(userId, isMail(request, request.getPathParameter("type")), stream -> {
            devicesReportProvider.getExcel(stream, userId);
        });
    }

}
