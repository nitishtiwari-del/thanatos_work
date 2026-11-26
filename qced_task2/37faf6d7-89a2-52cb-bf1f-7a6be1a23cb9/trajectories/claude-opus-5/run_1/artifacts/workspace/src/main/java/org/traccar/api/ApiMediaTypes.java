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

public final class ApiMediaTypes {

    public static final String JSON = "application/json";
    public static final String TEXT = "text/plain";
    public static final String HTML = "text/html";
    public static final String FORM = "application/x-www-form-urlencoded";
    public static final String ANY = "*/*";
    public static final String IMAGE = "image/*";
    public static final String EXCEL = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";
    public static final String CSV = "text/csv";
    public static final String GPX = "application/gpx+xml";
    public static final String KML = "application/vnd.google-earth.kml+xml";
    public static final String KMZ = "application/vnd.google-earth.kmz";
    public static final String PLAYLIST = "application/vnd.apple.mpegurl";
    public static final String VIDEO_SEGMENT = "video/mp2t";

    private ApiMediaTypes() {
    }

}
