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
package org.traccar.api;

import com.google.inject.Injector;
import com.google.inject.Provider;
import org.traccar.api.resource.AttributeResource;
import org.traccar.api.resource.AuditResource;
import org.traccar.api.resource.CalendarResource;
import org.traccar.api.resource.CommandResource;
import org.traccar.api.resource.DeviceResource;
import org.traccar.api.resource.DriverResource;
import org.traccar.api.resource.EventResource;
import org.traccar.api.resource.GeofenceResource;
import org.traccar.api.resource.GroupResource;
import org.traccar.api.resource.HealthResource;
import org.traccar.api.resource.MaintenanceResource;
import org.traccar.api.resource.NotificationResource;
import org.traccar.api.resource.OidcResource;
import org.traccar.api.resource.OrderResource;
import org.traccar.api.resource.PasswordResource;
import org.traccar.api.resource.PermissionsResource;
import org.traccar.api.resource.PositionResource;
import org.traccar.api.resource.ReportResource;
import org.traccar.api.resource.ServerResource;
import org.traccar.api.resource.SessionResource;
import org.traccar.api.resource.ShareResource;
import org.traccar.api.resource.StatisticsResource;
import org.traccar.api.resource.UserResource;
import org.traccar.api.resource.VideoStreamResource;

import jakarta.inject.Inject;
import java.util.List;

/**
 * Routing table of the API. Every endpoint the original API answered is registered here, with
 * the media types it consumes and produces and the access it allows.
 */
public class Routes implements Provider<RouteTable> {

    public static final String PREFIX = "/api";

    private static final List<String> JSON = List.of(MediaType.APPLICATION_JSON);
    private static final List<String> FORM = List.of(MediaType.APPLICATION_FORM_URLENCODED);
    private static final List<String> TEXT = List.of(MediaType.TEXT_PLAIN);
    private static final List<String> EXCEL = List.of(MediaType.EXCEL);
    private static final List<String> ANY = List.of();
    private static final String CSV = "text/csv";
    private static final String GPX = "application/gpx+xml";
    private static final String IMAGE = "image/*";
    private static final String KML = "{extension:kml|kmz}";
    private static final String REPORT_TYPE = "{type:xlsx|mail}";

    private final Injector injector;

    @Inject
    public Routes(Injector injector) {
        this.injector = injector;
    }

    @Override
    public RouteTable get() {
        RouteTable routes = new RouteTable();
        registerSimple(routes, "calendars", CalendarResource.class);
        registerSimple(routes, "groups", GroupResource.class);
        registerSimple(routes, "orders", OrderResource.class);
        registerSimple(routes, "reports", ReportResource.class);
        registerExtended(routes, "attributes/computed", AttributeResource.class);
        registerExtended(routes, "commands", CommandResource.class);
        registerExtended(routes, "drivers", DriverResource.class);
        registerExtended(routes, "geofences", GeofenceResource.class);
        registerExtended(routes, "maintenance", MaintenanceResource.class);
        registerExtended(routes, "notifications", NotificationResource.class);
        registerObject(routes, "devices", DeviceResource.class);
        routes.add(new Route("GET", PREFIX + "/devices", JSON, JSON, false,
                context -> resource(DeviceResource.class).get(context)));
        registerObject(routes, "users", UserResource.class, true);
        routes.add(new Route("GET", PREFIX + "/users", JSON, JSON, false,
                context -> resource(UserResource.class).get(context)));

        routes.add(new Route("GET", PREFIX + "/commands/send", JSON, JSON, false,
                context -> resource(CommandResource.class).getCommands(context)));
        routes.add(new Route("POST", PREFIX + "/commands/send", JSON, JSON, false,
                context -> resource(CommandResource.class).send(context)));
        routes.add(new Route("GET", PREFIX + "/commands/types", JSON, JSON, false,
                context -> resource(CommandResource.class).getTypes(context)));

        routes.add(new Route("PUT", PREFIX + "/devices/{id}/accumulators", JSON, JSON, false,
                context -> resource(DeviceResource.class).updateAccumulators(context)));
        routes.add(new Route("POST", PREFIX + "/devices/{id}/image", List.of(IMAGE), JSON, false,
                context -> resource(DeviceResource.class).uploadImage(context)));

        routes.add(new Route("POST", PREFIX + "/users/totp", JSON, JSON, true,
                context -> resource(UserResource.class).generateTotpKey(context)));

        routes.add(new Route("POST", PREFIX + "/share/device", FORM, JSON, false,
                context -> resource(ShareResource.class).shareDevice(context)));
        routes.add(new Route("POST", PREFIX + "/share/group", FORM, JSON, false,
                context -> resource(ShareResource.class).shareGroup(context)));

        routes.add(new Route("GET", PREFIX + "/audit", JSON, JSON, false,
                context -> resource(AuditResource.class).get(context)));

        routes.add(new Route("GET", PREFIX + "/health", TEXT, TEXT, true,
                context -> resource(HealthResource.class).health(context)));

        routes.add(new Route("GET", PREFIX + "/permissions", JSON, JSON, false,
                context -> resource(PermissionsResource.class).get(context)));
        routes.add(new Route("POST", PREFIX + "/permissions", JSON, JSON, false,
                context -> resource(PermissionsResource.class).add(context)));
        routes.add(new Route("POST", PREFIX + "/permissions/bulk", JSON, JSON, false,
                context -> resource(PermissionsResource.class).addBulk(context)));
        routes.add(new Route("DELETE", PREFIX + "/permissions", JSON, JSON, false,
                context -> resource(PermissionsResource.class).remove(context)));
        routes.add(new Route("DELETE", PREFIX + "/permissions/bulk", JSON, JSON, false,
                context -> resource(PermissionsResource.class).removeBulk(context)));

        routes.add(new Route("GET", PREFIX + "/positions", JSON, JSON, false,
                context -> resource(PositionResource.class).getJson(context)));
        routes.add(new Route("DELETE", PREFIX + "/positions", JSON, JSON, false,
                context -> resource(PositionResource.class).remove(context)));
        routes.add(new Route("GET", PREFIX + "/positions/" + KML, JSON, JSON, false,
                context -> resource(PositionResource.class).getKml(context)));
        routes.add(new Route("GET", PREFIX + "/positions/csv", JSON, List.of(CSV), false,
                context -> resource(PositionResource.class).getCsv(context)));
        routes.add(new Route("GET", PREFIX + "/positions/gpx", JSON, List.of(GPX), false,
                context -> resource(PositionResource.class).getGpx(context)));
        routes.add(new Route("DELETE", PREFIX + "/positions/{id}", JSON, JSON, false,
                context -> resource(PositionResource.class).removeById(context)));

        routes.add(new Route("GET", PREFIX + "/events/{id}", JSON, JSON, false,
                context -> resource(EventResource.class).get(context)));

        routes.add(new Route("GET", PREFIX + "/statistics", JSON, JSON, false,
                context -> resource(StatisticsResource.class).get(context)));

        routes.add(new Route("GET", PREFIX + "/server", JSON, JSON, true,
                context -> resource(ServerResource.class).get(context)));
        routes.add(new Route("PUT", PREFIX + "/server", JSON, JSON, false,
                context -> resource(ServerResource.class).update(context)));
        routes.add(new Route("GET", PREFIX + "/server/geocode", JSON, JSON, false,
                context -> resource(ServerResource.class).geocode(context)));
        routes.add(new Route("GET", PREFIX + "/server/timezones", JSON, JSON, false,
                context -> resource(ServerResource.class).timezones(context)));
        routes.add(new Route("POST", PREFIX + "/server/file/{path}", ANY, JSON, false,
                context -> resource(ServerResource.class).uploadFile(context)));
        routes.add(new Route("GET", PREFIX + "/server/gc", JSON, JSON, false,
                context -> resource(ServerResource.class).gc(context)));
        routes.add(new Route("GET", PREFIX + "/server/cache", JSON, JSON, false,
                context -> resource(ServerResource.class).cache(context)));
        routes.add(new Route("POST", PREFIX + "/server/reboot", JSON, JSON, false,
                context -> {
                    resource(ServerResource.class).reboot(context);
                    return null;
                }));

        routes.add(new Route("GET", PREFIX + "/session", FORM, JSON, true,
                context -> resource(SessionResource.class).get(context)));
        routes.add(new Route("GET", PREFIX + "/session/{id}", FORM, JSON, false,
                context -> resource(SessionResource.class).getUser(context)));
        routes.add(new Route("POST", PREFIX + "/session", FORM, JSON, true,
                context -> resource(SessionResource.class).add(context)));
        routes.add(new Route("DELETE", PREFIX + "/session", FORM, JSON, false,
                context -> resource(SessionResource.class).remove(context)));
        routes.add(new Route("POST", PREFIX + "/session/token", FORM, JSON, false,
                context -> resource(SessionResource.class).requestToken(context)));
        routes.add(new Route("POST", PREFIX + "/session/token/revoke", FORM, JSON, false,
                context -> resource(SessionResource.class).revokeToken(context)));
        routes.add(new Route("GET", PREFIX + "/session/openid/auth", FORM, JSON, true,
                context -> resource(SessionResource.class).openIdAuth(context)));
        routes.add(new Route("GET", PREFIX + "/session/openid/callback", FORM, JSON, true,
                context -> resource(SessionResource.class).openIdCallback(context)));

        routes.add(new Route("POST", PREFIX + "/password/reset", FORM, JSON, true,
                context -> resource(PasswordResource.class).reset(context)));
        routes.add(new Route("POST", PREFIX + "/password/update", FORM, JSON, true,
                context -> resource(PasswordResource.class).update(context)));

        routes.add(new Route("GET", PREFIX + "/oidc/authorize", FORM, JSON, false,
                context -> resource(OidcResource.class).authorize(context)));
        routes.add(new Route("POST", PREFIX + "/oidc/token", FORM, JSON, true,
                context -> resource(OidcResource.class).token(context)));
        routes.add(new Route("GET", PREFIX + "/oidc/userinfo", FORM, JSON, false,
                context -> resource(OidcResource.class).userInfo(context)));
        routes.add(new Route("GET", PREFIX + "/oidc/jwks", FORM, JSON, true,
                context -> resource(OidcResource.class).jwks(context)));

        routes.add(new Route("GET", PREFIX + "/notifications/types", JSON, JSON, false,
                context -> resource(NotificationResource.class).getTypes(context)));
        routes.add(new Route("GET", PREFIX + "/notifications/notificators", JSON, JSON, false,
                context -> resource(NotificationResource.class).getNotificators(context)));
        routes.add(new Route("POST", PREFIX + "/notifications/test", JSON, JSON, false,
                context -> resource(NotificationResource.class).testMessage(context)));
        routes.add(new Route("POST", PREFIX + "/notifications/test/{notificator}", JSON, JSON,
                false, context -> resource(NotificationResource.class).testNotificator(context)));
        routes.add(new Route("POST", PREFIX + "/notifications/send/{notificator}", JSON, JSON,
                false, context -> resource(NotificationResource.class).sendMessage(context)));

        registerReports(routes, "combined");
        registerReports(routes, "events");
        registerReports(routes, "geofences");
        registerReports(routes, "summary");
        registerReports(routes, "trips");
        registerReports(routes, "stops");
        registerReports(routes, "route");
        routes.add(new Route("GET", PREFIX + "/reports/devices/" + REPORT_TYPE, JSON, EXCEL,
                false, context -> resource(ReportResource.class).getDevicesExcel(context)));

        routes.add(new Route("GET", PREFIX + "/stream/{deviceId}/{channel}/live.m3u8",
                ANY, ANY, false,
                context -> resource(VideoStreamResource.class).playlist(context)));
        routes.add(new Route("GET", PREFIX + "/stream/{deviceId}/{channel}/{index}.ts",
                ANY, ANY, false,
                context -> resource(VideoStreamResource.class).segment(context)));

        return routes;
    }

    /**
     * Resolves the resource that serves a request. Resources hold the state of a single request,
     * so a new instance is resolved for every request the API serves.
     */
    private <T extends BaseResource> T resource(Class<T> type) {
        return injector.getInstance(type);
    }

    /**
     * Registers the endpoints a simple object resource serves: the collection and the single
     * object it is addressed by.
     */
    private void registerSimple(
            RouteTable routes, String path, Class<? extends SimpleObjectResource<?>> type) {
        registerObject(routes, path, type);
        routes.add(new Route("GET", PREFIX + "/" + path, JSON, JSON, false,
                context -> resource(type).get(context)));
    }

    private void registerExtended(
            RouteTable routes, String path, Class<? extends ExtendedObjectResource<?>> type) {
        registerObject(routes, path, type);
        routes.add(new Route("GET", PREFIX + "/" + path, JSON, JSON, false,
                context -> resource(type).get(context)));
    }

    private void registerObject(
            RouteTable routes, String path, Class<? extends BaseObjectResource<?>> type) {
        registerObject(routes, path, type, false);
    }

    /**
     * Registers the endpoints an object resource serves. The add endpoint of a resource that
     * lets clients register themselves is public, the way the original declared it.
     */
    private void registerObject(
            RouteTable routes, String path, Class<? extends BaseObjectResource<?>> type,
            boolean publicAdd) {
        routes.add(new Route("GET", PREFIX + "/" + path + "/{id}", JSON, JSON, false,
                context -> resource(type).getSingle(context)));
        routes.add(new Route("POST", PREFIX + "/" + path, JSON, JSON, publicAdd,
                context -> resource(type).add(context)));
        routes.add(new Route("PUT", PREFIX + "/" + path + "/{id}", JSON, JSON, false,
                context -> resource(type).update(context)));
        routes.add(new Route("DELETE", PREFIX + "/" + path + "/{id}", JSON, JSON, false,
                context -> resource(type).remove(context)));
    }

    /**
     * Registers the endpoints of a single report: the collection in the media type of the API
     * and the spreadsheet export, both for the plain path and for the path that selects the
     * format.
     */
    private void registerReports(RouteTable routes, String path) {
        routes.add(new Route("GET", PREFIX + "/reports/" + path, JSON, JSON, false,
                context -> reportCollection(path, context)));
        routes.add(new Route("GET", PREFIX + "/reports/" + path, JSON, EXCEL, false,
                context -> reportExcel(path, context, false)));
        routes.add(new Route("GET", PREFIX + "/reports/" + path + "/" + REPORT_TYPE, JSON, EXCEL,
                false, context -> reportExcel(path, context, true)));
    }

    /**
     * Serves the collection of the report the path addresses.
     */
    private Object reportCollection(String path, ApiContext context) throws Exception {
        ReportResource reports = resource(ReportResource.class);
        return switch (path) {
            case "combined" -> reports.getCombined(context);
            case "events" -> reports.getEvents(context);
            case "geofences" -> reports.getGeofences(context);
            case "summary" -> reports.getSummary(context);
            case "trips" -> reports.getTrips(context);
            case "stops" -> reports.getStops(context);
            case "route" -> reports.getRoute(context);
            default -> throw new IllegalArgumentException("Unknown report " + path);
        };
    }

    /**
     * Builds the spreadsheet of the report the path addresses.
     */
    private Object reportExcel(String path, ApiContext context, boolean typed) throws Exception {
        ReportResource reports = injector.getInstance(ReportResource.class);
        boolean mail = typed && context.pathParam("type").equals("mail");
        return switch (path) {
            case "events" -> reports.getEventsExcel(context, mail);
            case "route" -> reports.getRouteExcel(context, mail);
            case "stops" -> reports.getStopsExcel(context, mail);
            case "summary" -> reports.getSummaryExcel(context, mail);
            case "trips" -> reports.getTripsExcel(context, mail);
            default -> throw new IllegalArgumentException("Unknown report " + path);
        };
    }

}
