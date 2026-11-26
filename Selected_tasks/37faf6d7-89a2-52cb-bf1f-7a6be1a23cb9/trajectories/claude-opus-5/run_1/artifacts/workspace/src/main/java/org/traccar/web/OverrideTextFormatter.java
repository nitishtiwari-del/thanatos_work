/*
 * Copyright 2023 - 2026 Anton Tananaev (anton@traccar.org)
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
package org.traccar.web;

import io.helidon.common.media.type.MediaType;
import org.traccar.api.security.PermissionsService;
import org.traccar.model.Server;
import org.traccar.storage.StorageException;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;

/**
 * Substitutes the branding placeholders of the web app in HTML documents and in the web manifest.
 */
@Singleton
public class OverrideTextFormatter {

    private static final String MANIFEST_FILE = "manifest.webmanifest";

    private final PermissionsService permissionsService;

    @Inject
    public OverrideTextFormatter(PermissionsService permissionsService) {
        this.permissionsService = permissionsService;
    }

    /**
     * Returns the formatted content of a document, or null when the file needs no formatting.
     */
    public byte[] format(MediaType contentType, Path file) throws IOException {
        boolean html = contentType != null && contentType.text().contains("text/html");
        boolean manifest = file.getFileName().toString().equals(MANIFEST_FILE);
        if (!html && !manifest) {
            return null;
        }

        Server server;
        try {
            server = permissionsService.getServer();
        } catch (StorageException e) {
            throw new RuntimeException(e);
        }

        String title = server.getString("title", "Traccar");
        String description = server.getString("description", "Traccar GPS Tracking System");
        String colorPrimary = server.getString("colorPrimary", "#1a237e");

        return new String(Files.readAllBytes(file), StandardCharsets.UTF_8)
                .replace("${title}", title)
                .replace("${description}", description)
                .replace("${colorPrimary}", colorPrimary)
                .getBytes(StandardCharsets.UTF_8);
    }

}
