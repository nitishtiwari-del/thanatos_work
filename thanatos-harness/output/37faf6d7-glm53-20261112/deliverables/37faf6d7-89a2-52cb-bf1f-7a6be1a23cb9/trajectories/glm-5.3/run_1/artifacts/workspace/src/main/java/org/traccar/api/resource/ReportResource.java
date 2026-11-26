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
import org.traccar.api.ResourceResponse;
import org.traccar.api.SimpleObjectResource;
import org.traccar.helper.LogAction;
import org.traccar.model.Event;
import org.traccar.model.Position;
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
import org.traccar.reports.model.CombinedReportItem;
import org.traccar.reports.model.GeofenceReportItem;
import org.traccar.reports.model.StopReportItem;
import org.traccar.reports.model.SummaryReportItem;
import org.traccar.reports.model.TripReportItem;
import org.traccar.storage.StorageException;

import jakarta.inject.Inject;
import java.util.Collection;
import java.util.Date;
import java.util.List;
import java.util.stream.Stream;

public class ReportResource extends SimpleObjectResource<Report> {

    private static final String EXCEL = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";
    private static final String DISPOSITION = "attachment; filename=report.xlsx";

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

    private ResourceResponse executeReport(ApiContext context, boolean mail, ReportExecutor executor) {
        if (mail) {
            reportMailer.sendAsync(getUserId(context), executor);
            return ResourceResponse.noContent();
        } else {
            return ResourceResponse.content(executor::execute, EXCEL)
                    .header("Content-Disposition", DISPOSITION);
        }
    }

    public Collection<CombinedReportItem> getCombined(ApiContext context) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        actionLogger.report(context.remoteAddress(), getUserId(context), false,
                "combined", from, to, deviceIds, groupIds);
        return combinedReportProvider.getObjects(getUserId(context), deviceIds, groupIds, from, to);
    }

    public Stream<Position> getRoute(ApiContext context) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        actionLogger.report(context.remoteAddress(), getUserId(context), false,
                "route", from, to, deviceIds, groupIds);
        return routeReportProvider.getObjects(getUserId(context), deviceIds, groupIds, from, to);
    }

    public ResourceResponse getRouteExcel(ApiContext context, boolean mail) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        return executeReport(context, mail, stream -> {
            actionLogger.report(context.remoteAddress(), getUserId(context), false,
                    "route", from, to, deviceIds, groupIds);
            routeReportProvider.getExcel(stream, getUserId(context), deviceIds, groupIds, from, to);
        });
    }

    public Stream<Event> getEvents(ApiContext context) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        List<String> types = context.queryParams("type");
        List<String> alarms = context.queryParams("alarm");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        actionLogger.report(context.remoteAddress(), getUserId(context), false,
                "events", from, to, deviceIds, groupIds);
        return eventsReportProvider.getObjects(
                getUserId(context), deviceIds, groupIds, types, alarms, from, to);
    }

    public ResourceResponse getEventsExcel(ApiContext context, boolean mail) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        List<String> types = context.queryParams("type");
        List<String> alarms = context.queryParams("alarm");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        return executeReport(context, mail, stream -> {
            actionLogger.report(context.remoteAddress(), getUserId(context), false,
                    "events", from, to, deviceIds, groupIds);
            eventsReportProvider.getExcel(
                    stream, getUserId(context), deviceIds, groupIds, types, alarms, from, to);
        });
    }

    public Collection<GeofenceReportItem> getGeofences(ApiContext context) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        List<Long> geofenceIds = context.queryLongs("geofenceId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        actionLogger.report(context.remoteAddress(), getUserId(context), false,
                "geofences", from, to, deviceIds, groupIds);
        return geofenceReportProvider.getObjects(
                getUserId(context), deviceIds, groupIds, geofenceIds, from, to);
    }

    public Collection<SummaryReportItem> getSummary(ApiContext context) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        boolean daily = context.queryBoolean("daily");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        actionLogger.report(context.remoteAddress(), getUserId(context), false,
                "summary", from, to, deviceIds, groupIds);
        return summaryReportProvider.getObjects(getUserId(context), deviceIds, groupIds, from, to, daily);
    }

    public ResourceResponse getSummaryExcel(ApiContext context, boolean mail) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        boolean daily = context.queryBoolean("daily");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        return executeReport(context, mail, stream -> {
            actionLogger.report(context.remoteAddress(), getUserId(context), false,
                    "summary", from, to, deviceIds, groupIds);
            summaryReportProvider.getExcel(stream, getUserId(context), deviceIds, groupIds, from, to, daily);
        });
    }

    public Collection<TripReportItem> getTrips(ApiContext context) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        actionLogger.report(context.remoteAddress(), getUserId(context), false,
                "trips", from, to, deviceIds, groupIds);
        return tripsReportProvider.getObjects(getUserId(context), deviceIds, groupIds, from, to);
    }

    public ResourceResponse getTripsExcel(ApiContext context, boolean mail) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        return executeReport(context, mail, stream -> {
            actionLogger.report(context.remoteAddress(), getUserId(context), false,
                    "trips", from, to, deviceIds, groupIds);
            tripsReportProvider.getExcel(stream, getUserId(context), deviceIds, groupIds, from, to);
        });
    }

    public Collection<StopReportItem> getStops(ApiContext context) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        actionLogger.report(context.remoteAddress(), getUserId(context), false,
                "stops", from, to, deviceIds, groupIds);
        return stopsReportProvider.getObjects(getUserId(context), deviceIds, groupIds, from, to);
    }

    public ResourceResponse getStopsExcel(ApiContext context, boolean mail) throws StorageException {
        List<Long> deviceIds = context.queryLongs("deviceId");
        List<Long> groupIds = context.queryLongs("groupId");
        Date from = context.queryDate("from");
        Date to = context.queryDate("to");
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        return executeReport(context, mail, stream -> {
            actionLogger.report(context.remoteAddress(), getUserId(context), false,
                    "stops", from, to, deviceIds, groupIds);
            stopsReportProvider.getExcel(stream, getUserId(context), deviceIds, groupIds, from, to);
        });
    }

    public ResourceResponse getDevicesExcel(ApiContext context) throws StorageException {
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getDisableReports);
        return executeReport(context, context.pathParam("type").equals("mail"),
                stream -> devicesReportProvider.getExcel(stream, getUserId(context)));
    }

}
