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

import io.netty.buffer.ByteBuf;
import org.traccar.api.ApiContext;
import org.traccar.api.BaseResource;
import org.traccar.api.ResourceResponse;
import org.traccar.media.VideoStreamManager;
import org.traccar.model.Device;
import org.traccar.storage.StorageException;

import jakarta.inject.Inject;

public class VideoStreamResource extends BaseResource {

    @Inject
    private VideoStreamManager streamManager;

    public ResourceResponse playlist(ApiContext context) throws StorageException {
        long deviceId = context.pathLong("deviceId");
        int channel = context.pathInt("channel");
        permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
        return ResourceResponse.ok(streamManager.getPlaylist(deviceId, channel), "application/vnd.apple.mpegurl");
    }

    public ResourceResponse segment(ApiContext context) throws StorageException {
        long deviceId = context.pathLong("deviceId");
        int channel = context.pathInt("channel");
        int index = context.pathInt("index");
        permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
        ByteBuf data = streamManager.getSegment(deviceId, channel, index);
        ResourceResponse.Content stream = output -> data.getBytes(data.readerIndex(), output, data.readableBytes());
        return ResourceResponse.ok(stream, "video/mp2t");
    }

}
