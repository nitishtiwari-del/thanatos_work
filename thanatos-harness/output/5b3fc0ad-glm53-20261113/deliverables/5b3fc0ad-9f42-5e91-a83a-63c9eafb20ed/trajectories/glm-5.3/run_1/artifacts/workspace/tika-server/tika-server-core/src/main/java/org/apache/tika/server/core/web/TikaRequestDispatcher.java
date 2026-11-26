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

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.PrintWriter;
import java.io.StringWriter;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Parameter;
import java.nio.charset.Charset;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Map;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import org.springframework.http.HttpHeaders;
import org.springframework.util.MultiValueMap;
import org.springframework.web.bind.annotation.PathVariable;

import org.apache.tika.server.core.TikaServerParseException;
import org.apache.tika.server.core.TikaServerParseExceptionMapper;

/**
 * The one place that turns a request into an answer. It reads the request,
 * lets the cross-origin rules take part in it, routes it, hands the values of
 * the request to the resource method that answers it and writes the answer the
 * way the wire format expects it: the status and the headers of the answer
 * first, then its entity written by the writer that the entity and the content
 * type of the answer select, the whole body compressed when the request
 * accepts that and the answer is long enough for it.
 * <p>
 * A request that no resource method answers is answered here too, with the
 * status and the {@code Allow} headers of the routing, and so is every error
 * that a resource or a writer runs into, with the answer of the exception
 * handler of the server. An error that happens while the body is being
 * written leaves the answer empty rather than half written.
 */
public final class TikaRequestDispatcher {

    private static final Logger LOG = LoggerFactory.getLogger(TikaRequestDispatcher.class);

    private static final String CONTENT_TYPE = "Content-Type";

    private static final String CONTENT_LENGTH = "Content-Length";

    private final TikaRouteRegistry registry;

    private final TikaEntityWriter writer;

    private final TikaServerParseExceptionMapper exceptionMapper;

    private final TikaCorsFilter corsFilter;

    /**
     * The dispatching of the requests of a server.
     *
     * @param registry        the routing of the server
     * @param writer          the writer of the entities of the answers
     * @param exceptionMapper the answers for the documents that could not be
     *                         parsed
     * @param corsFilter      the cross-origin rules, {@code null} when the
     *                         deployment takes no part in cross-origin requests
     */
    public TikaRequestDispatcher(TikaRouteRegistry registry, TikaEntityWriter writer,
            TikaServerParseExceptionMapper exceptionMapper, TikaCorsFilter corsFilter) {
        this.registry = registry;
        this.writer = writer;
        this.exceptionMapper = exceptionMapper;
        this.corsFilter = corsFilter;
    }

    /**
     * Reads a request, routes it and writes its answer.
     *
     * @param request  the request to answer
     * @param response the answer to write
     * @throws IOException when the answer cannot be written
     */
    public void dispatch(HttpServletRequest request, HttpServletResponse response) throws IOException {
        HttpHeaders headers = TikaRequestHeaders.read(request);

        TikaRouteRequest routeRequest =
                new TikaRouteRequest(request.getMethod(), request.getRequestURI(),
                        TikaRequestHeaders.contentType(headers), TikaRequestHeaders.accept(headers));
        TikaCorsFilter.TikaCors cors = corsFilter == null ? null : corsFilter.filter(routeRequest, headers);
        if (cors != null && cors.getAborted() != null) {
            write(cors.getAborted(), request, headers, response, null);
            return;
        }
        TikaRoute route;
        try {
            route = registry.route(routeRequest);
        } catch (RuntimeException e) {
            LOG.error("The request {} {} could not be routed", request.getMethod(), request.getRequestURI(), e);
            write(failure(e), request, headers, response, null);
            return;
        }
        if (!route.isFound()) {
            TikaResponse answer = error(route);
            TikaCorsFilter.filterResponse(cors, answer);
            write(answer, request, headers, response, route.getResponseType());
            return;
        }
        TikaResponse answer;
        try {
            answer = invoke(route, request, headers);
        } catch (Exception e) {
            answer = failure(e instanceof InvocationTargetException ? e.getCause() : e);
        }
        TikaCorsFilter.filterResponse(cors, answer);
        write(answer, request, headers, response, route.getResponseType());
    }

    /**
     * The answer that a request which no resource method answers is given:
     * the status that the routing decided on, with the HTTP methods that the
     * resources of the server answer with.
     *
     * @param route the routing of the request
     * @return the answer of the error, never {@code null}
     */
    private static TikaResponse error(TikaRoute route) {
        TikaResponse answer = TikaResponse.status(route.getStatus());
        for (String method : route.getAllowedMethods()) {
            answer.header("Allow", method);
        }
        return answer;
    }

    /**
     * The answer of the resource method that a request routes to: the values of
     * the request handed to the method and its return value read as an answer.
     * A resource that returns no answer is read as an answer without a body.
     *
     * @param route   the routing of the request
     * @param request the request to answer
     * @param headers the headers of the request
     * @return the answer of the resource, never {@code null}
     */
    private TikaResponse invoke(TikaRoute route, HttpServletRequest request, HttpHeaders headers)
            throws Exception {
        TikaRouteMethod routeMethod = route.getMethod();
        Method method = routeMethod.getMethod();
        Object[] arguments = arguments(routeMethod, route.getValues(), request, headers);
        Object result = method.invoke(routeMethod.getInstance(), arguments);
        if (result instanceof TikaResponse) {
            return (TikaResponse) result;
        }
        return result == null ? TikaResponse.status(204) : TikaResponse.ok(result);
    }

    /**
     * The values that a resource method is handed for a request: the values
     * that the path of the request read, the body of the request as it is or
     * as the parts of the form that it carries, the headers of the request
     * and the path of the request itself.
     *
     * @param routeMethod the method to hand the values to
     * @param values      the values that the path of the request read
     * @param request     the request to answer
     * @param headers     the headers of the request
     * @return the values of the parameters of the method, never {@code null}
     */
    private Object[] arguments(TikaRouteMethod routeMethod, MultiValueMap<String, String> values,
            HttpServletRequest request, HttpHeaders headers) throws IOException {
        Parameter[] parameters = routeMethod.getMethod().getParameters();
        Object[] arguments = new Object[parameters.length];
        for (int i = 0; i < parameters.length; i++) {
            arguments[i] = argument(parameters[i], values, request, headers);
        }
        return arguments;
    }

    /**
     * The value of one parameter of a resource method: the value that the path
     * of the request gave it, the body of the request, the first part of the
     * form that the body carries, the headers of the request or the path of
     * the request itself.
     *
     * @param parameter the parameter to hand a value to
     * @param values    the values that the path of the request read
     * @param request   the request to answer
     * @param headers   the headers of the request
     * @return the value of the parameter, may be {@code null}
     */
    private Object argument(Parameter parameter, MultiValueMap<String, String> values, HttpServletRequest request,
            HttpHeaders headers) throws IOException {
        Class<?> type = parameter.getType();
        PathVariable path = parameter.getAnnotation(PathVariable.class);
        if (path != null) {
            String name = path.value().isEmpty() ? parameter.getName() : path.value();
            String value = values.getFirst(name);
            return value == null ? null : TikaUriTemplate.pathDecode(value);
        }
        if (type == InputStream.class) {
            return TikaGzip.body(request.getInputStream(), headers);
        }
        if (type == TikaAttachment.class) {
            return TikaAttachment.firstPart(request.getInputStream(), TikaRequestHeaders.contentType(headers));
        }
        if (type == HttpHeaders.class) {
            return headers;
        }
        if (type == TikaUriInfo.class) {
            return new TikaUriInfo(request.getRequestURI(), request.getQueryString());
        }
        if (type == String.class) {
            return bodyAsString(request, headers);
        }
        throw new IllegalArgumentException("No value for a parameter of type " + type.getName());
    }

    /**
     * The body of a request as text, in the character set that the request
     * declared for it and utf-8 when it declared none.
     *
     * @param request the request to read the body of
     * @param headers the headers of the request
     * @return the body as text, never {@code null}
     */
    private static String bodyAsString(HttpServletRequest request, HttpHeaders headers) throws IOException {
        String charset = HttpMediaType.parse(TikaRequestHeaders.contentType(headers)).getParameter("charset");
        byte[] body = TikaGzip.body(request.getInputStream(), headers).readAllBytes();
        return new String(body, charset == null ? StandardCharsets.UTF_8 : Charset.forName(charset));
    }

    /**
     * The answer of an error that the server runs into: the answers that the
     * exception handler of the server gives for the documents that could not
     * be parsed, the answers that the resources built for the errors of the
     * wire format themselves, and a plain error for everything else.
     *
     * @param cause what went wrong
     * @return the answer of the error, never {@code null}
     */
    private TikaResponse failure(Throwable cause) {
        if (cause instanceof TikaServerParseException) {
            return exceptionMapper.toResponse((TikaServerParseException) cause);
        }
        if (cause instanceof TikaWebException) {
            return ((TikaWebException) cause).getResponse();
        }
        StringWriter trace = new StringWriter();
        cause.printStackTrace(new PrintWriter(trace));
        return TikaResponse.status(500).entity(trace.toString()).type(CONTENT_TYPE);
    }

    /**
     * Writes an answer the way the wire format expects it: the status and the
     * headers of the answer first, the content type of the answer the one
     * that the resource named or the one that the routing negotiated, then the
     * entity written by the writer that the entity and the content type
     * select, and the whole body compressed when the request accepts that and
     * the answer is long enough for it.
     *
     * @param answer         the answer to write
     * @param request        the request that the answer answers
     * @param requestHeaders the headers of the request
     * @param response       the answer to write to
     * @param negotiated     the content type that the routing negotiated, or
     *                       {@code null} when the request was not routed
     */
    private void write(TikaResponse answer, HttpServletRequest request, HttpHeaders requestHeaders,
            HttpServletResponse response, HttpMediaType negotiated) throws IOException {
        if (!writeEntity(answer, request, requestHeaders, response, negotiated)) {
            return;
        }
        response.flushBuffer();
    }

    /**
     * Writes the entity of an answer, and the answer of an error that writing
     * it runs into in its place: the error that the body of a document names,
     * such as a document that could not be parsed, is only met while the
     * answer is written, and the server answers it as it answers the errors
     * that it meets before. An answer without an entity names the length of
     * its body instead of writing it.
     *
     * @param answer         the answer to write
     * @param request        the request that the answer answers
     * @param requestHeaders the headers of the request
     * @param response       the answer to write to
     * @param negotiated     the content type that the routing negotiated, or
     *                       {@code null} when the request was not routed
     * @return {@code true} when the answer is written, {@code false} when
     *         another answer was written in its place
     */
    private boolean writeEntity(TikaResponse answer, HttpServletRequest request, HttpHeaders requestHeaders,
            HttpServletResponse response, HttpMediaType negotiated) throws IOException {
        TikaResponseHeaders headers = new TikaResponseHeaders();
        headers.putAll(answer.getHeaders());
        if (answer.getType() != null) {
            headers.putSingle(CONTENT_TYPE, HttpMediaTypes.toString(answer.getType()));
        }
        Object entity = answer.getEntity();
        if (entity != null && headers.getFirst(CONTENT_TYPE) == null && negotiated != null) {
            headers.putSingle(CONTENT_TYPE, HttpMediaTypes.toString(negotiated));
        }
        if ("HEAD".equals(request.getMethod()) && answer.getStatus() == 200) {
            entity = null;
        }
        response.setStatus(answer.getStatus());
        if (entity == null) {
            headers.putSingle(CONTENT_LENGTH, "0");
            for (String name : headers.names()) {
                response.setHeader(name, joined(headers, name));
            }
            return true;
        }
        try {
            TikaGzip.AnswerCompression compression = TikaGzip.answerCompression(requestHeaders);
            OutputStream body = TikaGzip.compressing(response.getOutputStream(), headers, compression,
                    compressed -> {
                        for (String name : new String[] {HttpHeaders.CONTENT_ENCODING, HttpHeaders.VARY}) {
                            response.setHeader(name, joined(compressed, name));
                        }
                    });
            for (String name : headers.names()) {
                response.setHeader(name, joined(headers, name));
            }
            writer.writeTo(entity, entity.getClass(), HttpMediaType.parse((String) headers.getFirst(CONTENT_TYPE)),
                    headers, body);
            body.close();
        } catch (IOException | RuntimeException e) {
            return writeFailed(e, request, requestHeaders, response);
        }
        return true;
    }

    /**
     * The answer of an error that the server runs into while it writes the
     * body of an answer: the answer that the error deserves, as the errors
     * that the server meets before it writes get, or a plain error when even
     * that answer cannot be written.
     *
     * @param cause          what went wrong
     * @param request        the request that the answer answers
     * @param requestHeaders the headers of the request
     * @param response       the answer to write to
     * @return {@code true} when an answer is written, {@code false} when none
     *         could be
     */
    private boolean writeFailed(Throwable cause, HttpServletRequest request, HttpHeaders requestHeaders,
            HttpServletResponse response) {
        LOG.error("The answer of {} {} could not be written", request.getMethod(), request.getRequestURI(), cause);
        response.reset();
        try {
            writeEntity(failure(cause), request, requestHeaders, response, null);
            return true;
        } catch (IOException | RuntimeException e) {
            LOG.error("The error answer of {} {} could not be written", request.getMethod(),
                    request.getRequestURI(), e);
            response.reset();
            response.setStatus(500);
            return false;
        }
    }

    /**
     * The values of one header of an answer, as the wire format writes them:
     * one value, the values of the header separated by commas.
     *
     * @param headers the headers of the answer
     * @param name    the name of the header
     * @return the value of the header, {@code null} when the answer sets none
     */
    private static String joined(TikaResponseHeaders headers, String name) {
        List<Object> values = headers.get(name);
        if (values == null || values.isEmpty()) {
            return null;
        }
        StringBuilder joined = new StringBuilder();
        for (int i = 0; i < values.size(); i++) {
            Object value = values.get(i);
            if (value != null) {
                joined.append(value.toString());
            }
            if (i != values.size() - 1) {
                joined.append(',');
            }
        }
        return joined.toString();
    }
}
