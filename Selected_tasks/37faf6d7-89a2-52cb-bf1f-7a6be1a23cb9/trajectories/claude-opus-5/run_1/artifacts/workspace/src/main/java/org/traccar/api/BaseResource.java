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
package org.traccar.api;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.traccar.api.security.PermissionsService;
import org.traccar.api.security.UserPrincipal;
import org.traccar.storage.Storage;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import java.io.IOException;

public abstract class BaseResource implements ApiResource {

    @Inject
    protected Storage storage;

    @Inject
    protected PermissionsService permissionsService;

    @Inject
    protected ObjectMapper objectMapper;

    protected UserPrincipal getUserPrincipal(WebRequest request) {
        return request.getPrincipal();
    }

    protected long getUserId(WebRequest request) {
        return request.getUserId();
    }

    /**
     * Reads the request entity. An empty entity is read as null, the way the original runtime did.
     */
    protected <T> T readEntity(WebRequest request, Class<T> clazz) {
        byte[] content = readContent(request);
        try {
            return content.length > 0 ? objectMapper.readValue(content, clazz) : null;
        } catch (IOException e) {
            throw new EntityReadException(e);
        }
    }

    protected <T> T readEntity(WebRequest request, TypeReference<T> type) {
        byte[] content = readContent(request);
        try {
            return content.length > 0 ? objectMapper.readValue(content, type) : null;
        } catch (IOException e) {
            throw new EntityReadException(e);
        }
    }

    private byte[] readContent(WebRequest request) {
        try {
            return request.getContent().readAllBytes();
        } catch (IOException e) {
            throw new EntityReadException(e);
        }
    }

}
