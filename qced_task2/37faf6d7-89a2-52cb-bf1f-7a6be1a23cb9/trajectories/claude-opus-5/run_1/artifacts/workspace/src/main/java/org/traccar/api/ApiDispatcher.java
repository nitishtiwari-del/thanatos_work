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
import io.helidon.common.media.type.MediaTypes;
import io.helidon.http.HeaderNames;
import io.helidon.http.HttpMediaType;
import io.helidon.http.Method;
import io.helidon.http.Status;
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
import org.traccar.api.security.ApiAuthenticator;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * Resolves a request against the API route table and produces the answer. Path matching, method selection, content
 * negotiation and authentication all happen here, and every failure is turned into an answer by
 * {@link ResourceErrorHandler}.
 */
@Singleton
public class ApiDispatcher {

    private static final List<Class<? extends ApiResource>> RESOURCES = List.of(
            AttributeResource.class,
            AuditResource.class,
            CalendarResource.class,
            CommandResource.class,
            DeviceResource.class,
            DriverResource.class,
            EventResource.class,
            GeofenceResource.class,
            GroupResource.class,
            HealthResource.class,
            MaintenanceResource.class,
            NotificationResource.class,
            OidcResource.class,
            OrderResource.class,
            PasswordResource.class,
            PermissionsResource.class,
            PositionResource.class,
            ReportResource.class,
            ServerResource.class,
            SessionResource.class,
            ShareResource.class,
            StatisticsResource.class,
            UserResource.class,
            VideoStreamResource.class);

    private final Map<String, List<ApiRoute>> patterns = new LinkedHashMap<>();
    private final ApiAuthenticator authenticator;
    private final ResourceErrorHandler errorHandler;

    @Inject
    public ApiDispatcher(Injector injector, ApiAuthenticator authenticator, ResourceErrorHandler errorHandler) {
        this.authenticator = authenticator;
        this.errorHandler = errorHandler;
        ApiRoutes routes = new ApiRoutes();
        RESOURCES.forEach(resource -> routes.register(injector.getInstance(resource)));
        // routes come sorted from the most to the least specific path, which the grouping keeps
        routes.getRoutes().forEach(route -> patterns
                .computeIfAbsent(route.path().getTemplate(), key -> new ArrayList<>())
                .add(route));
    }

    /**
     * Methods allowed on a path. The answer lists them in the iteration order of a hash set, the way the original
     * runtime did.
     */
    private static Set<String> allowedMethods(List<ApiRoute> pattern, boolean head) {
        List<String> methods = new ArrayList<>();
        if (head && pattern.stream().anyMatch(route -> route.method().equals(Method.GET.text()))) {
            methods.add(Method.HEAD.text());
        }
        pattern.forEach(route -> methods.add(route.method()));
        methods.add(Method.OPTIONS.text());
        return new HashSet<>(methods);
    }

    private static boolean acceptable(String produces, HttpMediaType accepted) {
        return produces == null || accepted.test(MediaTypes.create(produces));
    }

    private static boolean consumable(ApiRoute route, WebRequest request) {
        if (route.consumes() == null || !request.getHeaders().contains(HeaderNames.CONTENT_TYPE)) {
            return true;
        }
        return HttpMediaType.create(route.consumes()).test(request.getHeaders().contentType().orElseThrow());
    }

    public ApiResult dispatch(WebRequest request) {
        String path = request.getPath();
        if (path.length() > 1 && path.endsWith("/")) {
            path = path.substring(0, path.length() - 1);
        }
        String method = request.getMethod();
        String effective = method.equals(Method.HEAD.text()) ? Method.GET.text() : method;

        List<ApiRoute> firstPattern = null;
        for (List<ApiRoute> pattern : patterns.values()) {
            Map<String, String> parameters = pattern.getFirst().path().match(path);
            if (parameters == null) {
                continue;
            }
            if (firstPattern == null) {
                firstPattern = pattern;
            }
            List<ApiRoute> candidates = pattern.stream()
                    .filter(route -> route.method().equals(effective))
                    .toList();
            if (candidates.isEmpty()) {
                continue;
            }
            request.setPathParameters(parameters);
            return negotiate(candidates, request);
        }

        if (firstPattern == null) {
            return new ApiResult(errorHandler.toResponse(new ApiException(Status.NOT_FOUND_404.code())), null);
        }
        if (method.equals(Method.OPTIONS.text())) {
            Set<String> methods = allowedMethods(firstPattern, true);
            return new ApiResult(ApiResponse
                    .ok(String.join(", ", methods), ApiMediaTypes.TEXT)
                    .header(HeaderNames.ALLOW.defaultCase(), String.join(",", methods)), ApiMediaTypes.TEXT);
        }
        Set<String> methods = allowedMethods(firstPattern, false);
        return new ApiResult(errorHandler
                .toResponse(new ApiException(Status.METHOD_NOT_ALLOWED_405.code()))
                .header(HeaderNames.ALLOW.defaultCase(), String.join(",", methods)), null);
    }

    private ApiResult negotiate(List<ApiRoute> candidates, WebRequest request) {
        List<ApiRoute> consumable = candidates.stream().filter(route -> consumable(route, request)).toList();
        if (consumable.isEmpty()) {
            return new ApiResult(errorHandler
                    .toResponse(new ApiException(Status.UNSUPPORTED_MEDIA_TYPE_415.code())), null);
        }
        List<HttpMediaType> accepted = request.getHeaders().acceptedTypes();
        if (accepted.isEmpty()) {
            return invoke(consumable.getFirst(), request);
        }
        for (HttpMediaType type : accepted) {
            for (ApiRoute route : consumable) {
                if (acceptable(route.produces(), type)) {
                    return invoke(route, request);
                }
            }
        }
        return new ApiResult(errorHandler.toResponse(new ApiException(Status.NOT_ACCEPTABLE_406.code())), null);
    }

    private ApiResult invoke(ApiRoute route, WebRequest request) {
        String produces = route.produces() != null ? route.produces() : ApiMediaTypes.TEXT;
        try {
            if (!authenticator.authenticate(request) && !route.permitAll()) {
                return new ApiResult(errorHandler.toResponse(unauthorized(request)), produces);
            }
            return new ApiResult(route.handler().handle(request), produces);
        } catch (EntityReadException e) {
            return new ApiResult(errorHandler.toResponse(e.getCause()), ApiMediaTypes.TEXT);
        } catch (Exception e) {
            return new ApiResult(errorHandler.toResponse(e), produces);
        }
    }

    private static ApiException unauthorized(WebRequest request) {
        String accept = request.getHeader(HeaderNames.ACCEPT);
        if (accept != null && accept.contains(ApiMediaTypes.HTML)) {
            return new ApiException(
                    Status.UNAUTHORIZED_401.code(), Map.of("WWW-Authenticate", "Basic realm=\"api\""));
        }
        return new ApiException(Status.UNAUTHORIZED_401.code());
    }

}
