/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.apache.tika.server.core.web;

/**
 * The error that a request ends in. The server answers the request with the
 * status of the error and, if the error carries one, the response that the
 * resource built for it: its status, entity and headers.
 */
public class TikaWebException extends RuntimeException {

    private static final long serialVersionUID = -5737965548367829204L;

    private final TikaResponse response;

    /**
     * An error that the request is answered with the given status and no body.
     *
     * @param status the status code of the error
     */
    public TikaWebException(int status) {
        super("HTTP " + status);
        this.response = TikaResponse.status(status);
    }

    /**
     * An error that the request is answered with the given status and no body.
     *
     * @param message the message that tells the log what went wrong
     * @param status  the status code of the error
     */
    public TikaWebException(String message, int status) {
        super(message);
        this.response = TikaResponse.status(status);
    }

    /**
     * An error with a cause that the request is answered with the given status
     * and no body.
     *
     * @param message the message that tells the log what went wrong
     * @param cause   the cause of the error
     * @param status  the status code of the error
     */
    public TikaWebException(String message, Throwable cause, int status) {
        super(message, cause);
        this.response = TikaResponse.status(status);
    }

    /**
     * An error with a cause that the request is answered with the given status
     * and no body.
     *
     * @param cause  the cause of the error
     * @param status the status code of the error
     */
    public TikaWebException(Throwable cause, int status) {
        super(cause == null ? "HTTP " + status : cause.getMessage(), cause);
        this.response = TikaResponse.status(status);
    }

    /**
     * An error that the request is answered with the response that a resource
     * built for it.
     *
     * @param message  the message that tells the log what went wrong
     * @param response the response that the request is answered with
     */
    public TikaWebException(String message, TikaResponse response) {
        super(message);
        this.response = response;
    }

    /**
     * An error with a cause that the request is answered with a server error
     * and no body.
     *
     * @param cause the cause of the error
     */
    public TikaWebException(Throwable cause) {
        this(cause == null ? "HTTP 500" : cause.getMessage(), cause, 500);
    }

    /**
     * An error that the request is answered with the status and no body.
     *
     * @param status the status of the error
     */
    public TikaWebException(TikaResponse.Status status) {
        this(status.getStatusCode());
    }

    /**
     * An error that the request is answered with the status and no body.
     *
     * @param message the message that tells the log what went wrong
     * @param status  the status of the error
     */
    public TikaWebException(String message, TikaResponse.Status status) {
        this(message, status.getStatusCode());
    }

    /**
     * An error with a cause that the request is answered with the status and
     * no body.
     *
     * @param cause  the cause of the error
     * @param status the status of the error
     */
    public TikaWebException(Throwable cause, TikaResponse.Status status) {
        this(cause, status.getStatusCode());
    }

    /**
     * An error with a cause that the request is answered with the status and
     * no body.
     *
     * @param message the message that tells the log what went wrong
     * @param cause   the cause of the error
     * @param status  the status of the error
     */
    public TikaWebException(String message, Throwable cause, TikaResponse.Status status) {
        this(message, cause, status.getStatusCode());
    }

    /**
     * The response that the request is answered with: the status of the error
     * and, if the resource built one, its entity and headers.
     *
     * @return the response, never {@code null}
     */
    public TikaResponse getResponse() {
        return response;
    }

    /**
     * The status that the request is answered with.
     *
     * @return the status code
     */
    public int getStatus() {
        return response.getStatus();
    }
}
