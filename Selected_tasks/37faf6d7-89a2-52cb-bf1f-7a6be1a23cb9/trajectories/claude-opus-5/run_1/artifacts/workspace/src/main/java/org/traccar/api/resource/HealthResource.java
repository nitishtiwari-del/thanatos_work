/*
 * Copyright 2022 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.helidon.http.Status;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseResource;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.database.StatisticsManager;
import org.traccar.model.Server;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;

@Singleton
public class HealthResource extends BaseResource {

    @Inject
    private Config config;

    @Inject
    private StatisticsManager statisticsManager;

    private static long messageLastTotal;
    private static long messageLastCheck;

    @Override
    public String path() {
        return "health";
    }

    @Override
    public String consumes() {
        return ApiMediaTypes.TEXT;
    }

    @Override
    public String produces() {
        return ApiMediaTypes.TEXT;
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("").permitAll().handler(this::health);
    }

    private ApiResponse health(WebRequest request) {
        try {
            checkMessages();
            checkDatabase();
            return ApiResponse.ok("OK");
        } catch (Exception ignore) {
            return ApiResponse.status(Status.INTERNAL_SERVER_ERROR_500.code());
        }
    }

    private void checkMessages() {
        synchronized (HealthResource.class) {
            long messageCurrentTotal = statisticsManager.messageStoredCount();
            long messageCurrentCheck = messageCurrentTotal - messageLastTotal;
            long messagePreviousCheck = messageLastCheck;
            messageLastTotal = messageCurrentTotal;
            messageLastCheck = messageCurrentCheck;
            double dropThreshold = config.getDouble(Keys.WEB_HEALTH_CHECK_DROP_THRESHOLD);
            if (dropThreshold > 0 && messagePreviousCheck > 0 && messageCurrentCheck > 0) {
                double ratio = messageCurrentCheck / (double) messagePreviousCheck;
                if (ratio < dropThreshold) {
                    throw new IllegalStateException("Message health check failed with ratio " + ratio);
                }
            }
        }
    }

    private void checkDatabase() throws StorageException {
        storage.getObject(Server.class, new Request(new Columns.All()));
    }

}
