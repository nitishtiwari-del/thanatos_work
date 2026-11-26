/*
 * Copyright 2017 - 2026 Anton Tananaev (anton@traccar.org)
 * Copyright 2017 Andrey Kunitsyn (andrey@traccar.org)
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

import com.fasterxml.jackson.core.type.TypeReference;
import io.helidon.http.Status;
import org.traccar.api.ApiException;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseResource;
import org.traccar.helper.LogAction;
import org.traccar.model.BaseModel;
import org.traccar.model.Permission;
import org.traccar.model.UserRestrictions;
import org.traccar.session.cache.CacheManager;
import org.traccar.storage.StorageException;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Set;

@Singleton
public class PermissionsResource extends BaseResource {

    private static final TypeReference<List<LinkedHashMap<String, Long>>> PERMISSION_LIST =
            new TypeReference<>() { };

    private static final TypeReference<LinkedHashMap<String, Long>> PERMISSION =
            new TypeReference<>() { };

    @Inject
    private CacheManager cacheManager;

    @Inject
    private LogAction actionLogger;

    @Override
    public String path() {
        return "permissions";
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("").handler(this::get);
        routes.post("bulk").handler(request -> add(request, readEntity(request, PERMISSION_LIST)));
        routes.post("").handler(
                request -> add(request, Collections.singletonList(readEntity(request, PERMISSION))));
        routes.delete("bulk").handler(request -> remove(request, readEntity(request, PERMISSION_LIST)));
        routes.delete("").handler(
                request -> remove(request, Collections.singletonList(readEntity(request, PERMISSION))));
    }

    private void checkPermission(WebRequest request, Permission permission) throws StorageException {
        long userId = getUserId(request);
        if (permissionsService.notAdmin(userId)) {
            permissionsService.checkPermission(permission.getOwnerClass(), userId, permission.getOwnerId());
            permissionsService.checkPermission(permission.getPropertyClass(), userId, permission.getPropertyId());
        }
    }

    private void checkPermissionTypes(List<LinkedHashMap<String, Long>> entities) {
        Set<String> keys = null;
        for (LinkedHashMap<String, Long> entity: entities) {
            if (keys != null & !entity.keySet().equals(keys)) {
                throw new ApiException(Status.BAD_REQUEST_400.code());
            }
            keys = entity.keySet();
        }
    }

    private ApiResponse get(WebRequest request) throws StorageException {
        permissionsService.checkAdmin(getUserId(request));
        String[] parameters = request.getQuery().rawValue().split("&");
        String[] owner = parameters[0].split("=");
        String[] property = parameters[1].split("=");
        Class<? extends BaseModel> ownerClass = Permission.getKeyClass(owner[0]);
        long ownerId = Long.parseLong(owner[1]);
        Class<? extends BaseModel> propertyClass = Permission.getKeyClass(property[0]);
        long propertyId = Long.parseLong(property[1]);
        return ApiResponse.ok(storage.getPermissions(ownerClass, ownerId, propertyClass, propertyId));
    }

    private ApiResponse add(WebRequest request, List<LinkedHashMap<String, Long>> entities) throws Exception {
        long userId = getUserId(request);
        permissionsService.checkRestriction(userId, UserRestrictions::getReadonly);
        checkPermissionTypes(entities);
        for (LinkedHashMap<String, Long> entity: entities) {
            Permission permission = new Permission(entity);
            checkPermission(request, permission);
            storage.addPermission(permission);
            cacheManager.invalidatePermission(
                    true,
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId(),
                    true);
            actionLogger.link(request, userId,
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId());
        }
        return ApiResponse.noContent();
    }

    private ApiResponse remove(WebRequest request, List<LinkedHashMap<String, Long>> entities) throws Exception {
        long userId = getUserId(request);
        permissionsService.checkRestriction(userId, UserRestrictions::getReadonly);
        checkPermissionTypes(entities);
        for (LinkedHashMap<String, Long> entity: entities) {
            Permission permission = new Permission(entity);
            checkPermission(request, permission);
            storage.removePermission(permission);
            cacheManager.invalidatePermission(
                    true,
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId(),
                    false);
            actionLogger.unlink(request, userId,
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId());
        }
        return ApiResponse.noContent();
    }

}
