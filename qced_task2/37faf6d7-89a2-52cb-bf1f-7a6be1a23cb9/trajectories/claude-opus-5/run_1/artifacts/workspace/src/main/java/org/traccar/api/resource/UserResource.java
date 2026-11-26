/*
 * Copyright 2015 - 2026 Anton Tananaev (anton@traccar.org)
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

import com.warrenstrange.googleauth.GoogleAuthenticator;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseObjectResource;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.LogAction;
import org.traccar.helper.SessionHelper;
import org.traccar.helper.model.UserUtil;
import org.traccar.model.Device;
import org.traccar.model.ManagedUser;
import org.traccar.model.Permission;
import org.traccar.model.User;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Order;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;
import org.traccar.web.WebSession;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.util.LinkedList;
import java.util.List;

@Singleton
public class UserResource extends BaseObjectResource<User> {

    @Inject
    private Config config;

    @Inject
    private LogAction actionLogger;

    public UserResource() {
        super(User.class);
    }

    @Override
    public String path() {
        return "users";
    }

    @Override
    public void routes(ApiRoutes routes) {
        super.routes(routes);
        routes.get("").handler(this::get);
        routes.post("totp").permitAll().handler(this::generateTotpKey);
    }

    @Override
    protected ApiRoutes.Builder createRoute(ApiRoutes routes) {
        return routes.post("").permitAll();
    }

    private ApiResponse get(WebRequest request) throws StorageException {
        long currentUserId = getUserId(request);
        long userId = request.getQueryLong("userId");
        long deviceId = request.getQueryLong("deviceId");
        boolean excludeAttributes = request.getQueryBoolean("excludeAttributes");
        int limit = request.getQueryInteger("limit");
        int offset = request.getQueryInteger("offset");
        String keyword = request.getQueryString("keyword");

        var conditions = new LinkedList<Condition>();
        if (userId > 0) {
            permissionsService.checkUser(currentUserId, userId);
            conditions.add(new Condition.Permission(User.class, userId, ManagedUser.class).excludeGroups());
        } else if (permissionsService.notAdmin(currentUserId)) {
            conditions.add(new Condition.Permission(User.class, currentUserId, ManagedUser.class).excludeGroups());
        }
        if (deviceId > 0) {
            permissionsService.checkManager(currentUserId);
            permissionsService.checkPermission(Device.class, currentUserId, deviceId);
            conditions.add(new Condition.Permission(User.class, Device.class, deviceId).excludeGroups());
        }
        if (keyword != null) {
            conditions.add(new Condition.Contains(List.of("name", "email"), keyword));
        }
        Columns columns = excludeAttributes ? new Columns.Exclude("attributes") : new Columns.All();
        return ApiResponse.ok(storage.getObjectsStream(baseClass, new Request(
                columns, Condition.merge(conditions), new Order("name", false, limit, offset))));
    }

    @Override
    protected ApiResponse add(WebRequest request) throws StorageException {
        long currentUserId = getUserId(request);
        User entity = readEntity(request, User.class);
        User currentUser = currentUserId > 0 ? permissionsService.getUser(currentUserId) : null;
        if (currentUser == null || !currentUser.getAdministrator()) {
            permissionsService.checkUserUpdate(currentUserId, new User(), entity);
            if (currentUser != null && currentUser.getUserLimit() != 0) {
                int userLimit = currentUser.getUserLimit();
                if (userLimit > 0) {
                    int userCount = storage.getObjects(baseClass, new Request(
                            new Columns.All(),
                            new Condition.Permission(User.class, currentUserId, ManagedUser.class).excludeGroups()))
                            .size();
                    if (userCount >= userLimit) {
                        throw new SecurityException("Manager user limit reached");
                    }
                }
            } else {
                if (UserUtil.isEmpty(storage)) {
                    entity.setAdministrator(true);
                } else if (!permissionsService.getServer().getRegistration()) {
                    throw new SecurityException("Registration disabled");
                }
                if (permissionsService.getServer().getBoolean(Keys.WEB_TOTP_FORCE.getKey())
                        && entity.getTotpKey() == null) {
                    throw new SecurityException("One-time password key is required");
                }
                UserUtil.setUserDefaults(entity, config);
            }
        }

        entity.setId(storage.addObject(entity, new Request(new Columns.Exclude("id"))));
        storage.updateObject(entity, new Request(
                new Columns.Include("hashedPassword", "salt"),
                new Condition.Equals("id", entity.getId())));

        actionLogger.create(request, currentUserId, entity);

        if (currentUser != null && currentUser.getUserLimit() != 0) {
            storage.addPermission(new Permission(User.class, currentUserId, ManagedUser.class, entity.getId()));
            actionLogger.link(request, currentUserId, User.class, currentUserId, ManagedUser.class, entity.getId());
        }
        return ApiResponse.ok(entity);
    }

    @Override
    protected ApiResponse remove(WebRequest request) throws Exception {
        long id = request.getPathLong("id");
        ApiResponse response = super.remove(request, id);
        if (getUserId(request) == id) {
            WebSession session = request.getSession(true);
            session.removeAttribute(SessionHelper.USER_ID_KEY);
        }
        return response;
    }

    private ApiResponse generateTotpKey(WebRequest request) throws StorageException {
        if (!permissionsService.getServer().getBoolean(Keys.WEB_TOTP_ENABLE.getKey())) {
            throw new SecurityException("One-time password is disabled");
        }
        return ApiResponse.ok(new GoogleAuthenticator().createCredentials().getKey());
    }

}
