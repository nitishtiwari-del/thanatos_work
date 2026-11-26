/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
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

import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.Collections;
import java.util.Comparator;
import java.util.HashMap;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeMap;

import org.springframework.core.annotation.AnnotatedElementUtils;
import org.springframework.util.LinkedMultiValueMap;
import org.springframework.util.MultiValueMap;
import org.springframework.web.bind.annotation.RequestMapping;

/**
 * The routing of the server: it reads the resources and their methods, decides
 * which method answers a request and builds the error responses for the
 * requests that no method answers. This is the one place that holds the rules
 * of the wire format: how the path, the HTTP method, the content type and the
 * accepted media types select a method, and what a request that selects none is
 * answered with.
 * <p>
 * The resources are read in the order in which they were registered. The paths
 * are matched from the outside in: the resources whose path template matches
 * the request path are ordered by how specifically they name it, and their
 * methods are then matched against the part of the path that the resource
 * template did not name. A method answers only if it consumes the media type of
 * the request and produces one of the media types that the request accepts;
 * among the methods that answer, the one that answers best wins.
 */
public final class TikaRouteRegistry {

    private static final Set<String> HTTP_METHODS =
            Set.of("GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS", "PATCH");

    private final List<TikaRouteResource> resources;

    private final TikaResourceComparator resourceComparator;

    private TikaRouteRegistry(List<TikaRouteResource> resources, TikaResourceComparator resourceComparator) {
        this.resources = resources;
        this.resourceComparator = resourceComparator;
    }

    /**
     * Reads the resources of the server: their paths, their methods and the
     * media types that the methods consume and produce.
     *
     * @param instances the resource instances, in the order in which they were registered
     * @param resourceComparator a comparator that a deployment may use to choose between
     *                           resources and methods, {@code null} for none
     * @return the registry of the resources
     * @throws IllegalStateException if a resource declares no readable path or media type
     */
    public static TikaRouteRegistry create(List<Object> instances, TikaResourceComparator resourceComparator) {
        List<TikaRouteResource> resources = new ArrayList<>();
        for (Object instance : instances) {
            resources.add(readResource(instance));
        }
        return new TikaRouteRegistry(Collections.unmodifiableList(resources), resourceComparator);
    }

    /**
     * The resources of the server, in the order in which they were registered.
     *
     * @return the resources, never {@code null}
     */
    public List<TikaRouteResource> getResources() {
        return resources;
    }

    private static TikaRouteResource readResource(Object instance) {
        Class<?> serviceClass = instance.getClass();
        String path = findClassPath(serviceClass);
        TikaUriTemplate template = TikaUriTemplate.parse(path);
        String[] classConsumes = declaredConsumes(serviceClass);
        String[] classProduces = declaredProduces(serviceClass);
        List<TikaRouteMethod> methods = new ArrayList<>();
        Set<String> seen = new HashSet<>();
        for (Method method : serviceClass.getMethods()) {
            if (method.isBridge() || method.isSynthetic() || !seen.add(methodKey(method))) {
                continue;
            }
            RequestMapping mapping = AnnotatedElementUtils.findMergedAnnotation(method, RequestMapping.class);
            if (mapping == null || mapping.method().length == 0) {
                continue;
            }
            String methodPath = mapping.path().length == 0 ? null : mapping.path()[0];
            List<HttpMediaType> consumes =
                    HttpMediaTypes.parseDeclared(mapping.consumes().length == 0 ? classConsumes
                            : mapping.consumes());
            List<HttpMediaType> produces =
                    HttpMediaTypes.parseDeclared(mapping.produces().length == 0 ? classProduces
                            : mapping.produces());
            methods.add(new TikaRouteMethod(instance, serviceClass, method, mapping.method()[0].name(),
                    TikaUriTemplate.parse(methodPath), consumes, produces));
        }
        return new TikaRouteResource(instance, template, Collections.unmodifiableList(methods));
    }

    private static String methodKey(Method method) {
        return method.getName() + ":" + List.of(method.getParameterTypes());
    }

    /**
     * The path of a resource, inherited from the class that it extends. A
     * resource without a path serves on the root path.
     *
     * @param serviceClass the class of the resource
     * @return the path, {@code null} if the class declares none
     */
    private static String findClassPath(Class<?> serviceClass) {
        RequestMapping mapping = findClassAnnotation(serviceClass);
        return mapping == null || mapping.path().length == 0 ? null : mapping.path()[0];
    }

    private static String[] declaredConsumes(Class<?> serviceClass) {
        RequestMapping mapping = findClassAnnotation(serviceClass);
        return mapping == null ? null : mapping.consumes();
    }

    private static String[] declaredProduces(Class<?> serviceClass) {
        RequestMapping mapping = findClassAnnotation(serviceClass);
        return mapping == null ? null : mapping.produces();
    }

    private static RequestMapping findClassAnnotation(Class<?> serviceClass) {
        if (serviceClass == null || serviceClass == Object.class) {
            return null;
        }
        RequestMapping mapping = AnnotatedElementUtils.findMergedAnnotation(serviceClass, RequestMapping.class);
        if (mapping != null) {
            return mapping;
        }
        for (Class<?> iface : serviceClass.getInterfaces()) {
            mapping = findClassAnnotation(iface);
            if (mapping != null) {
                return mapping;
            }
        }
        return findClassAnnotation(serviceClass.getSuperclass());
    }

    /**
     * Routes a request: the resource method that answers it, or the error that
     * the server answers it with.
     *
     * @param request the request to route
     * @return the routing result, never {@code null}
     */
    public TikaRoute route(TikaRouteRequest request) {
        List<HttpMediaType> acceptTypes;
        try {
            acceptTypes = HttpMediaTypes.sortByQuality(HttpMediaTypes.parse(request.getAccept()));
        } catch (IllegalArgumentException e) {
            return TikaRoute.notAcceptable();
        }
        request.setAcceptTypes(acceptTypes);
        Map<TikaRouteResource, MultiValueMap<String, String>> matched = selectResources(request);
        if (matched.isEmpty()) {
            return TikaRoute.notFound();
        }
        HttpMediaType contentType;
        try {
            contentType = HttpMediaType.parse(request.getContentType());
        } catch (IllegalArgumentException e) {
            return TikaRoute.unsupportedMediaType();
        }
        request.setParsedContentType(contentType);
        return findTargetMethod(matched, request);
    }

    /**
     * The resource method that answers a request with the given HTTP method at
     * the path of the request, as a preflight asks for it: any content and any
     * media type answers it. The comparison of the methods still reads the
     * media types that the request accepts, so that a preflight is told what
     * the request itself would be answered with.
     *
     * @param request the request whose path is asked about
     * @param httpMethod the HTTP method that the preflight asks for
     * @return the method that answers it, {@code null} when none does
     */
    public TikaRouteMethod findMethod(TikaRouteRequest request, String httpMethod) {
        TikaRouteRequest preflight = request.forPreflight(httpMethod);
        Map<TikaRouteResource, MultiValueMap<String, String>> matched = selectResources(preflight);
        if (matched.isEmpty()) {
            return null;
        }
        TikaRoute route = findTargetMethod(matched, preflight);
        return route.isFound() ? route.getMethod() : null;
    }

    /**
     * The resources whose path template matches the request path, together with
     * the values that the path read. Only the resources whose template names
     * the path as specifically as the best matching one are kept: a resource
     * that names the path less specifically does not answer it.
     *
     * @param request the request to route
     * @return the matching resources and their path values, in the order of the routing
     */
    private Map<TikaRouteResource, MultiValueMap<String, String>> selectResources(TikaRouteRequest request) {
        if (resources.size() == 1) {
            MultiValueMap<String, String> values = new LinkedMultiValueMap<>();
            TikaRouteResource resource = resources.get(0);
            return resource.getUriTemplate().match(request.getPath(), values)
                    ? Collections.singletonMap(resource, values)
                    : Collections.emptyMap();
        }
        Comparator<TikaRouteResource> comparator = new ResourceComparator(request);
        Map<TikaRouteResource, MultiValueMap<String, String>> sorted = new TreeMap<>(comparator);
        for (TikaRouteResource resource : resources) {
            MultiValueMap<String, String> values = new LinkedMultiValueMap<>();
            if (resource.getUriTemplate().match(request.getPath(), values)) {
                sorted.put(resource, values);
            }
        }
        if (sorted.isEmpty()) {
            return Collections.emptyMap();
        }
        Map<TikaRouteResource, MultiValueMap<String, String>> matched = new LinkedHashMap<>();
        TikaRouteResource best = null;
        for (Map.Entry<TikaRouteResource, MultiValueMap<String, String>> entry : sorted.entrySet()) {
            if (matched.isEmpty()) {
                best = entry.getKey();
                matched.put(entry.getKey(), entry.getValue());
            } else if (TikaUriTemplate.compareTemplates(best.getUriTemplate(),
                    entry.getKey().getUriTemplate()) == 0) {
                matched.put(entry.getKey(), entry.getValue());
            }
        }
        return matched;
    }

    private static String currentPath(MultiValueMap<String, String> values) {
        String rest = values.getFirst(TikaUriTemplate.FINAL_MATCH_GROUP);
        return rest == null ? "/" : rest;
    }

    /**
     * The method that answers the request, or the error to answer it with. A
     * method answers only if its path template matches the part of the path
     * that the resource template left, without leaving a rest.
     *
     * @param matched the matching resources and their path values
     * @param request the request to route
     * @return the routing result, never {@code null}
     */
    private TikaRoute findTargetMethod(Map<TikaRouteResource, MultiValueMap<String, String>> matched,
            TikaRouteRequest request) {
        Map<TikaRouteMethod, MultiValueMap<String, String>> candidates =
                new TreeMap<>(new MethodComparator(request));
        int pathMatches = 0;
        int methodMatches = 0;
        int consumeMatches = 0;
        for (Map.Entry<TikaRouteResource, MultiValueMap<String, String>> entry : matched.entrySet()) {
            String currentPath = currentPath(entry.getValue());
            for (TikaRouteMethod method : entry.getKey().getMethods()) {
                MultiValueMap<String, String> values = new LinkedMultiValueMap<>(entry.getValue());
                if (!method.getUriTemplate().match(currentPath, values)) {
                    continue;
                }
                String rest = values.getFirst(TikaUriTemplate.FINAL_MATCH_GROUP);
                if (rest != null && !rest.isEmpty() && !"/".equals(rest)) {
                    continue;
                }
                pathMatches++;
                if (!matchesHttpMethod(method.getHttpMethod(), request.getHttpMethod())) {
                    continue;
                }
                methodMatches++;
                if (!request.isGet() && !HttpMediaTypes.intersectAny(method.getConsumeTypes(),
                        request.getParsedContentType())) {
                    continue;
                }
                consumeMatches++;
                for (HttpMediaType acceptType : request.getAcceptTypes()) {
                    if (HttpMediaTypes.intersectAny(method.getProduceTypes(), acceptType)) {
                        candidates.put(method, values);
                        break;
                    }
                }
            }
        }
        if (candidates.isEmpty()) {
            return routingError(request, pathMatches, methodMatches, consumeMatches);
        }
        Map.Entry<TikaRouteMethod, MultiValueMap<String, String>> best = firstEntry(candidates);
        MultiValueMap<String, String> values = best.getValue();
        List<HttpMediaType> responseTypes =
                HttpMediaTypes.responseMatches(request.getAcceptTypes(), best.getKey().getProduceTypes());
        return TikaRoute.found(best.getKey(), values, responseTypes.get(0));
    }

    private static <K, V> Map.Entry<K, V> firstEntry(Map<K, V> map) {
        return map.entrySet().iterator().next();
    }

    /**
     * The error that a request selects no method for is answered with: 404 when
     * no method's path matched, 405 when the HTTP method matched none, 415 when
     * the request content matched none and 406 when the response matched none.
     * The error names the HTTP methods that the resources answer with, unless
     * the request already chose one. A request that asks for its options is
     * told what the server answers with rather than that it may not ask.
     *
     * @param request the request to route
     * @param pathMatches how many method paths matched
     * @param methodMatches how many of those matched the HTTP method
     * @param consumeMatches how many of those matched the request content
     * @return the routing result, never {@code null}
     */
    private TikaRoute routingError(TikaRouteRequest request, int pathMatches, int methodMatches,
            int consumeMatches) {
        boolean options = "OPTIONS".equalsIgnoreCase(request.getHttpMethod());
        int status = pathMatches == 0 ? 404 : methodMatches == 0 ? 405 : consumeMatches == 0 ? 415 : 406;
        boolean nameMethods = methodMatches == 0;
        if (status == 405 && options) {
            return TikaRoute.error(200, allowedMethods());
        }
        return TikaRoute.error(status, nameMethods ? allowedMethods() : Collections.emptyList());
    }

    /**
     * The HTTP methods that the resources of the server answer with, one entry
     * for the {@code Allow} headers of an error response. A server that answers
     * with GET also answers with HEAD, and a client may always ask for its
     * options.
     *
     * @return the allowed HTTP methods, never {@code null}
     */
    public List<String> allowedMethods() {
        Set<String> allowed = new HashSet<>();
        for (TikaRouteResource resource : resources) {
            allowed.addAll(resource.getAllowedMethods());
        }
        List<String> names = new ArrayList<>();
        for (String method : allowed) {
            if (HTTP_METHODS.contains(method)) {
                names.add(method);
            }
        }
        if (!names.contains("OPTIONS")) {
            names.add("OPTIONS");
        }
        if (!names.contains("HEAD") && names.contains("GET")) {
            names.add("HEAD");
        }
        return names;
    }

    private static boolean matchesHttpMethod(String httpMethod, String incomingMethod) {
        return httpMethod.equalsIgnoreCase(incomingMethod)
                || ("HEAD".equalsIgnoreCase(incomingMethod) && "GET".equals(httpMethod));
    }

    /**
     * Orders the resources that a request may answer: the custom comparator of
     * the deployment has the first word, still undecided the resource that
     * names the path more specifically comes first. Resources that name the
     * path exactly alike are kept in the order in which they were registered.
     */
    private final class ResourceComparator implements Comparator<TikaRouteResource> {

        private final TikaRouteRequest request;

        ResourceComparator(TikaRouteRequest request) {
            this.request = request;
        }

        @Override
        public int compare(TikaRouteResource first, TikaRouteResource second) {
            if (resourceComparator != null) {
                int result = resourceComparator.compare(first, second, request);
                if (result != 0) {
                    return result;
                }
            }
            int result =
                    TikaUriTemplate.compareTemplates(first.getUriTemplate(), second.getUriTemplate());
            return result == 0 ? -1 : result;
        }
    }

    /**
     * Orders the methods that a request may answer: the custom comparator of
     * the deployment has the first word, still undecided the methods are
     * ordered by the path they name, the content they consume and the media
     * types they produce for the request, and a request that asks with HEAD
     * prefers the method that answers GET.
     */
    private final class MethodComparator implements Comparator<TikaRouteMethod> {

        private final TikaRouteRequest request;

        MethodComparator(TikaRouteRequest request) {
            this.request = request;
        }

        @Override
        public int compare(TikaRouteMethod first, TikaRouteMethod second) {
            if (first == second) {
                return 0;
            }
            if (resourceComparator != null) {
                int result = resourceComparator.compare(first, second, request);
                if (result != 0) {
                    return result;
                }
            }
            int result = compareMethods(first, second);
            return result;
        }

        private int compareMethods(TikaRouteMethod first, TikaRouteMethod second) {
            if (!request.isGet() && "HEAD".equalsIgnoreCase(request.getHttpMethod())) {
                int head = compareWithHead(first.getHttpMethod(), second.getHttpMethod());
                if (head != 0) {
                    return head;
                }
            }
            int result =
                    TikaUriTemplate.compareTemplates(first.getUriTemplate(), second.getUriTemplate());
            if (result == 0) {
                boolean firstHasMethod = first.getHttpMethod() != null;
                boolean secondHasMethod = second.getHttpMethod() != null;
                if (firstHasMethod != secondHasMethod) {
                    return firstHasMethod ? -1 : 1;
                }
            }
            if (result == 0 && !request.isGet()) {
                result = HttpMediaTypes.compareConsumeLists(first.getConsumeTypes(), second.getConsumeTypes(),
                        request.getParsedContentType());
            }
            if (result == 0) {
                result = HttpMediaTypes.compareProduceLists(first.getProduceTypes(), second.getProduceTypes(),
                        request.getAcceptTypes());
            }
            if (result == 0) {
                result = compareParameters(first.getMethod().getParameterTypes(),
                        second.getMethod().getParameterTypes());
            }
            return result;
        }

        private int compareWithHead(String first, String second) {
            if ("HEAD".equals(first)) {
                return -1;
            }
            if ("HEAD".equals(second)) {
                return 1;
            }
            return 0;
        }

        private int compareParameters(Class<?>[] first, Class<?>[] second) {
            int shared = Math.min(first.length, second.length);
            for (int i = 0; i < shared; i++) {
                if (first[i].equals(second[i])) {
                    continue;
                }
                if (first[i].isAssignableFrom(second[i])) {
                    return 1;
                }
                if (second[i].isAssignableFrom(first[i])) {
                    return -1;
                }
                int order = first[i].getName().compareTo(second[i].getName());
                if (order != 0) {
                    return order;
                }
            }
            return Integer.compare(first.length, second.length);
        }
    }
}
