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

import java.io.IOException;
import java.io.InputStream;

/**
 * Request information the API reads. It is implemented for requests the web server receives and
 * for requests the API serves in process.
 */
public interface ApiRequest {

    /**
     * Path of the request.
     */
    String path();

    /**
     * Query string of the request as it was received, or null when there is none.
     */
    String query();

    /**
     * Value of a request header, or null when the request does not carry the header.
     */
    String header(String name);

    /**
     * Address the request was received from.
     */
    String remoteAddress();

    /**
     * Entity of the request, empty when the request carries none.
     */
    InputStream content() throws IOException;

}
