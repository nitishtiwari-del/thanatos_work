/*
 * Copyright 2025 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.netty.buffer.ByteBuf;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.ApiStreamingOutput;
import org.traccar.api.BaseResource;
import org.traccar.media.VideoStreamManager;
import org.traccar.model.Device;
import org.traccar.storage.StorageException;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;

@Singleton
public class VideoStreamResource extends BaseResource {

    @Inject
    private VideoStreamManager streamManager;

    @Override
    public String path() {
        return "stream";
    }

    @Override
    public String consumes() {
        return null;
    }

    @Override
    public String produces() {
        return null;
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("{deviceId}/{channel}/live.m3u8").handler(this::playlist);
        routes.get("{deviceId}/{channel}/{index}.ts").handler(this::segment);
    }

    private ApiResponse playlist(WebRequest request) throws StorageException {
        long deviceId = request.getPathLong("deviceId");
        int channel = request.getPathInteger("channel");

        permissionsService.checkPermission(Device.class, getUserId(request), deviceId);
        return ApiResponse.ok(streamManager.getPlaylist(deviceId, channel), ApiMediaTypes.PLAYLIST);
    }

    private ApiResponse segment(WebRequest request) throws StorageException {
        long deviceId = request.getPathLong("deviceId");
        int channel = request.getPathInteger("channel");
        int index = request.getPathInteger("index");

        permissionsService.checkPermission(Device.class, getUserId(request), deviceId);
        ByteBuf data = streamManager.getSegment(deviceId, channel, index);
        ApiStreamingOutput stream = output -> data.getBytes(data.readerIndex(), output, data.readableBytes());
        return ApiResponse.ok(stream, ApiMediaTypes.VIDEO_SEGMENT);
    }

}
