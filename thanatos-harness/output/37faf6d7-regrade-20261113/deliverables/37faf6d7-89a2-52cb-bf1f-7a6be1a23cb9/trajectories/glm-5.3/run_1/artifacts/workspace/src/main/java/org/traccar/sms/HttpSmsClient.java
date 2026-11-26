/*
 * Copyright 2018 - 2023 Anton Tananaev (anton@traccar.org)
 * Copyright 2018 Andrey Kunitsyn (andrey@traccar.org)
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
package org.traccar.sms;

import com.fasterxml.jackson.core.io.JsonStringEncoder;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.DataConverter;
import org.traccar.helper.HttpClient;
import org.traccar.notification.MessageException;

import java.io.UnsupportedEncodingException;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.util.Map;
import java.util.concurrent.CompletableFuture;

public class HttpSmsClient implements SmsManager {

    private final HttpClient client;
    private final String url;
    private final String authorizationHeader;
    private final String authorization;
    private final String template;
    private final String mediaType;

    public HttpSmsClient(Config config, HttpClient client) {
        this.client = client;
        url = config.getString(Keys.SMS_HTTP_URL);
        authorizationHeader = config.getString(Keys.SMS_HTTP_AUTHORIZATION_HEADER);
        if (config.hasKey(Keys.SMS_HTTP_AUTHORIZATION)) {
            authorization = config.getString(Keys.SMS_HTTP_AUTHORIZATION);
        } else {
            String user = config.getString(Keys.SMS_HTTP_USER);
            String password = config.getString(Keys.SMS_HTTP_PASSWORD);
            if (user != null && password != null) {
                authorization = "Basic "
                        + DataConverter.printBase64((user + ":" + password).getBytes(StandardCharsets.UTF_8));
            } else {
                authorization = null;
            }
        }
        template = config.getString(Keys.SMS_HTTP_TEMPLATE).trim();
        if (template.charAt(0) == '<') {
            mediaType = "application/xml";
        } else if (template.charAt(0) == '{' || template.charAt(0) == '[') {
            mediaType = "application/json";
        } else {
            mediaType = "application/x-www-form-urlencoded";
        }
    }

    private String prepareValue(String value) throws UnsupportedEncodingException {
        if (mediaType.equals("application/x-www-form-urlencoded")) {
            return URLEncoder.encode(value, StandardCharsets.UTF_8);
        }
        if (mediaType.equals("application/json")) {
            return new String(JsonStringEncoder.getInstance().quoteAsString(value));
        }
        return value;
    }

    private String preparePayload(String phone, String message) {
        try {
            return template
                    .replace("{phone}", prepareValue(phone))
                    .replace("{message}", prepareValue(message));
        } catch (UnsupportedEncodingException e) {
            throw new RuntimeException(e);
        }
    }

    private Map<String, String> getRequestHeaders() {
        Map<String, String> headers = Map.of();
        if (authorization != null) {
            headers = Map.of(authorizationHeader, authorization);
        }
        return headers;
    }

    @Override
    public CompletableFuture<Void> sendMessage(String phone, String message, boolean command) {
        var entity = new HttpClient.Entity(
                mediaType + ";charset=UTF-8", preparePayload(phone, message).getBytes(StandardCharsets.UTF_8));
        var future = new CompletableFuture<Void>();
        client.post(url, entity, getRequestHeaders()).whenComplete((response, throwable) -> {
            if (throwable != null) {
                future.completeExceptionally(throwable);
            } else if (response.status() / 100 != 2) {
                future.completeExceptionally(new MessageException(response.text()));
            } else {
                future.complete(null);
            }
        });
        return future;
    }

}
