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

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.api.ApiContext;
import org.traccar.api.ExtendedObjectResource;
import org.traccar.api.ResourceResponse;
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

import jakarta.inject.Inject;
import java.lang.reflect.Field;
import java.lang.reflect.Modifier;
import java.util.ArrayList;
import java.util.Collection;
import java.util.LinkedList;
import java.util.List;
import java.util.Set;
import java.util.concurrent.ExecutionException;
import java.util.stream.Collectors;

public class NotificationResource extends ExtendedObjectResource<Notification> {

    private static final Logger LOGGER = LoggerFactory.getLogger(NotificationResource.class);

    @Inject
    private NotificatorManager notificatorManager;

    public NotificationResource() {
        super(Notification.class, "description", List.of("description"));
    }

    public Collection<Typed> getTypes(ApiContext context) {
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
        return types;
    }

    public Collection<Typed> getNotificators(ApiContext context) {
        boolean announcement = context.queryBoolean("announcement");
        Set<String> announcementsUnsupported = Set.of("command", "web");
        return notificatorManager.getAllNotificatorTypes().stream()
                .filter(typed -> !announcement || !announcementsUnsupported.contains(typed.type()))
                .collect(Collectors.toUnmodifiableSet());
    }

    public ResourceResponse testMessage(ApiContext context)
            throws ExecutionException, InterruptedException, StorageException {
        User user = permissionsService.getUser(getUserId(context));
        for (Typed method : notificatorManager.getAllNotificatorTypes()) {
            notificatorManager.getNotificator(method.type()).sendAsync(null, user, new Event("test", 0), null).get();
        }
        return ResourceResponse.noContent();
    }

    public ResourceResponse testNotificator(ApiContext context)
            throws ExecutionException, InterruptedException, StorageException {
        String notificator = context.pathParam("notificator");
        User user = permissionsService.getUser(getUserId(context));
        notificatorManager.getNotificator(notificator).sendAsync(null, user, new Event("test", 0), null).get();
        return ResourceResponse.noContent();
    }

    public ResourceResponse sendMessage(ApiContext context)
            throws ExecutionException, InterruptedException, StorageException {
        String notificator = context.pathParam("notificator");
        List<Long> userIds = context.queryLongs("userId");
        NotificationMessage message = context.entity(NotificationMessage.class);
        permissionsService.checkManager(getUserId(context));
        List<User> users;
        if (userIds.isEmpty()) {
            if (permissionsService.notAdmin(getUserId(context))) {
                users = storage.getObjects(User.class, new Request(new Columns.All(),
                        new Condition.Permission(User.class, getUserId(context), ManagedUser.class).excludeGroups()));
            } else {
                users = storage.getObjects(User.class, new Request(new Columns.All()));
            }
        } else {
            users = new ArrayList<>();
            for (long userId : userIds) {
                var conditions = new LinkedList<Condition>();
                conditions.add(new Condition.Equals("id", userId));
                if (permissionsService.notAdmin(getUserId(context))) {
                    conditions.add(new Condition.Permission(
                            User.class, getUserId(context), ManagedUser.class).excludeGroups());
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
        return ResourceResponse.noContent();
    }

}
