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

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.BaseProtocol;
import org.traccar.ServerManager;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.ExtendedObjectResource;
import org.traccar.command.CommandSender;
import org.traccar.command.CommandSenderManager;
import org.traccar.database.CommandsManager;
import org.traccar.helper.LogAction;
import org.traccar.helper.model.DeviceUtil;
import org.traccar.model.Command;
import org.traccar.model.Device;
import org.traccar.model.Group;
import org.traccar.model.Position;
import org.traccar.model.QueuedCommand;
import org.traccar.model.Typed;
import org.traccar.model.User;
import org.traccar.model.UserRestrictions;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.lang.reflect.Field;
import java.lang.reflect.Modifier;
import java.util.ArrayList;
import java.util.Collection;
import java.util.List;

@Singleton
public class CommandResource extends ExtendedObjectResource<Command> {

    private static final Logger LOGGER = LoggerFactory.getLogger(CommandResource.class);

    @Inject
    private CommandsManager commandsManager;

    @Inject
    private ServerManager serverManager;

    @Inject
    private LogAction actionLogger;

    @Inject
    private CommandSenderManager commandSenderManager;

    public CommandResource() {
        super(Command.class, "description", List.of("description"));
    }

    @Override
    public String path() {
        return "commands";
    }

    @Override
    public void routes(ApiRoutes routes) {
        super.routes(routes);
        routes.get("send").handler(this::getSupported);
        routes.post("send").handler(this::send);
        routes.get("types").handler(this::getTypes);
    }

    private BaseProtocol getDeviceProtocol(long deviceId) throws StorageException {
        Position position = storage.getObject(Position.class, new Request(
                new Columns.All(), new Condition.LatestPositions(deviceId)));
        if (position != null) {
            return serverManager.getProtocol(position.getProtocol());
        } else {
            return null;
        }
    }

    private ApiResponse getSupported(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        long deviceId = request.getQueryLong("deviceId");
        permissionsService.checkPermission(Device.class, userId, deviceId);
        BaseProtocol protocol = getDeviceProtocol(deviceId);

        var commands = storage.getObjects(baseClass, new Request(
                new Columns.All(),
                Condition.merge(List.of(
                        new Condition.Permission(User.class, userId, baseClass),
                        new Condition.Permission(Device.class, deviceId, baseClass)
                ))));

        return ApiResponse.ok(commands.stream().filter(command -> {
            String type = command.getType();
            if (protocol != null) {
                return command.getTextChannel() && protocol.getSupportedTextCommands().contains(type)
                        || !command.getTextChannel() && protocol.getSupportedDataCommands().contains(type);
            } else {
                return type.equals(Command.TYPE_CUSTOM);
            }
        }).toList());
    }

    private ApiResponse send(WebRequest request) throws Exception {
        long userId = getUserId(request);
        long groupId = request.getQueryLong("groupId");
        Command entity = readEntity(request, Command.class);

        if (entity.getId() > 0) {
            permissionsService.checkPermission(baseClass, userId, entity.getId());
            long deviceId = entity.getDeviceId();
            entity = storage.getObject(baseClass, new Request(
                    new Columns.All(), new Condition.Equals("id", entity.getId())));
            entity.setDeviceId(deviceId);
        } else {
            permissionsService.checkRestriction(userId, UserRestrictions::getLimitCommands);
        }

        if (groupId > 0) {
            permissionsService.checkPermission(Group.class, userId, groupId);
            var devices = DeviceUtil.getAccessibleDevices(storage, userId, List.of(), List.of(groupId));
            List<QueuedCommand> queuedCommands = new ArrayList<>();
            for (Device device : devices) {
                Command command = QueuedCommand.fromCommand(entity).toCommand();
                command.setDeviceId(device.getId());
                QueuedCommand queuedCommand = commandsManager.sendCommand(command);
                if (queuedCommand != null) {
                    queuedCommands.add(queuedCommand);
                }
            }
            if (!queuedCommands.isEmpty()) {
                return ApiResponse.accepted(queuedCommands);
            }
        } else {
            permissionsService.checkPermission(Device.class, userId, entity.getDeviceId());
            QueuedCommand queuedCommand = commandsManager.sendCommand(entity);
            if (queuedCommand != null) {
                return ApiResponse.accepted(queuedCommand);
            }
        }

        actionLogger.command(request, userId, groupId, entity.getDeviceId(), entity.getType());
        return ApiResponse.ok(entity);
    }

    private ApiResponse getTypes(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        long deviceId = request.getQueryLong("deviceId");
        boolean textChannel = request.getQueryBoolean("textChannel");
        if (deviceId != 0) {
            permissionsService.checkPermission(Device.class, userId, deviceId);

            Device device = storage.getObject(Device.class, new Request(
                    new Columns.All(), new Condition.Equals("id", deviceId)));
            CommandSender sender = commandSenderManager.getSender(device);
            if (sender != null) {
                return ApiResponse.ok(sender.getSupportedCommands().stream().map(Typed::new).toList());
            }

            BaseProtocol protocol = getDeviceProtocol(deviceId);
            if (protocol != null) {
                if (textChannel) {
                    return ApiResponse.ok(protocol.getSupportedTextCommands().stream().map(Typed::new).toList());
                } else {
                    return ApiResponse.ok(protocol.getSupportedDataCommands().stream().map(Typed::new).toList());
                }
            } else {
                return ApiResponse.ok(List.of(new Typed(Command.TYPE_CUSTOM)));
            }
        } else {
            Collection<Typed> result = new ArrayList<>();
            Field[] fields = Command.class.getDeclaredFields();
            for (Field field : fields) {
                if (Modifier.isStatic(field.getModifiers()) && field.getName().startsWith("TYPE_")) {
                    try {
                        result.add(new Typed(field.get(null).toString()));
                    } catch (IllegalArgumentException | IllegalAccessException error) {
                        LOGGER.warn("Get command types error", error);
                    }
                }
            }
            return ApiResponse.ok(result);
        }
    }

}
