/*
 * Copyright 2016 - 2026 Anton Tananaev (anton@traccar.org)
 * Copyright 2016 - 2018 Andrey Kunitsyn (andrey@traccar.org)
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

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.ExtendedObjectResource;
import org.traccar.model.Event;
import org.traccar.model.ManagedUser;
import org.traccar.model.Notification;
import org.traccar.model.Typed;
import org.traccar.model.User;
import org.traccar.notification.NotificationMessage;
import org.traccar.notification.NotificatorManager;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.lang.reflect.Field;
import java.lang.reflect.Modifier;
import java.util.ArrayList;
import java.util.Collection;
import java.util.LinkedList;
import java.util.List;
import java.util.Set;
import java.util.concurrent.ExecutionException;
import java.util.stream.Collectors;

@Singleton
public class NotificationResource extends ExtendedObjectResource<Notification> {

    private static final Logger LOGGER = LoggerFactory.getLogger(NotificationResource.class);

    @Inject
    private NotificatorManager notificatorManager;

    public NotificationResource() {
        super(Notification.class, "description", List.of("description"));
    }

    @Override
    public String path() {
        return "notifications";
    }

    @Override
    public void routes(ApiRoutes routes) {
        super.routes(routes);
        routes.get("types").handler(this::getTypes);
        routes.get("notificators").handler(this::getNotificators);
        routes.post("test").handler(this::testMessage);
        routes.post("test/{notificator}").handler(this::testNotificator);
        routes.post("send/{notificator}").handler(this::sendMessage);
    }

    private ApiResponse getTypes(WebRequest request) {
        List<Typed> types = new LinkedList<>();
        Field[] fields = Event.class.getDeclaredFields();
        for (Field field : fields) {
            if (Modifier.isStatic(field.getModifiers()) && field.getName().startsWith("TYPE_")) {
                try {
                    types.add(new Typed(field.get(null).toString()));
                } catch (IllegalArgumentException | IllegalAccessException error) {
                    LOGGER.warn("Get event types error", error);
                }
            }
        }
        return ApiResponse.ok(types);
    }

    private ApiResponse getNotificators(WebRequest request) {
        boolean announcement = request.getQueryBoolean("announcement");
        Set<String> announcementsUnsupported = Set.of("command", "web");
        Collection<Typed> result = notificatorManager.getAllNotificatorTypes().stream()
                .filter(typed -> !announcement || !announcementsUnsupported.contains(typed.type()))
                .collect(Collectors.toUnmodifiableSet());
        return ApiResponse.ok(result);
    }

    private ApiResponse testMessage(WebRequest request)
            throws ExecutionException, InterruptedException, StorageException {
        User user = permissionsService.getUser(getUserId(request));
        for (Typed method : notificatorManager.getAllNotificatorTypes()) {
            notificatorManager.getNotificator(method.type()).sendAsync(null, user, new Event("test", 0), null).get();
        }
        return ApiResponse.noContent();
    }

    private ApiResponse testNotificator(WebRequest request)
            throws ExecutionException, InterruptedException, StorageException {
        User user = permissionsService.getUser(getUserId(request));
        notificatorManager.getNotificator(request.getPathParameter("notificator"))
                .sendAsync(null, user, new Event("test", 0), null).get();
        return ApiResponse.noContent();
    }

    private ApiResponse sendMessage(WebRequest request)
            throws ExecutionException, InterruptedException, StorageException {
        long currentUserId = getUserId(request);
        String notificator = request.getPathParameter("notificator");
        List<Long> userIds = request.getQueryLongs("userId");
        NotificationMessage message = readEntity(request, NotificationMessage.class);
        permissionsService.checkManager(currentUserId);
        List<User> users;
        if (userIds.isEmpty()) {
            if (permissionsService.notAdmin(currentUserId)) {
                users = storage.getObjects(User.class, new Request(new Columns.All(),
                        new Condition.Permission(User.class, currentUserId, ManagedUser.class).excludeGroups()));
            } else {
                users = storage.getObjects(User.class, new Request(new Columns.All()));
            }
        } else {
            users = new ArrayList<>();
            for (long userId : userIds) {
                var conditions = new LinkedList<Condition>();
                conditions.add(new Condition.Equals("id", userId));
                if (permissionsService.notAdmin(currentUserId)) {
                    conditions.add(new Condition.Permission(
                            User.class, currentUserId, ManagedUser.class).excludeGroups());
                }
                users.add(storage.getObject(
                        User.class, new Request(new Columns.All(), Condition.merge(conditions))));
            }
        }
        for (User user : users) {
            if (!user.getTemporary()) {
                notificatorManager.getNotificator(notificator).sendAsync(user, message, null, null).get();
            }
        }
        return ApiResponse.noContent();
    }

}
