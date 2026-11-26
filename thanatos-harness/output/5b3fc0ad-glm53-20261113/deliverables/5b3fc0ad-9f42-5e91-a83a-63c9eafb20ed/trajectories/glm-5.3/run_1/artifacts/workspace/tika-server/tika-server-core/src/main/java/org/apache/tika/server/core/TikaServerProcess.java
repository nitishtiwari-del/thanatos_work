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
package org.apache.tika.server.core;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.BindException;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

import org.apache.commons.cli.CommandLine;
import org.apache.commons.cli.CommandLineParser;
import org.apache.commons.cli.DefaultParser;
import org.apache.commons.cli.Options;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.boot.builder.SpringApplicationBuilder;
import org.xml.sax.SAXException;

import org.apache.tika.Tika;
import org.apache.tika.config.ServiceLoader;
import org.apache.tika.config.TikaConfig;
import org.apache.tika.exception.TikaException;
import org.apache.tika.parser.DigestingParser;
import org.apache.tika.parser.digestutils.BouncyCastleDigester;
import org.apache.tika.parser.digestutils.CommonsDigester;
import org.apache.tika.pipes.fetcher.FetcherManager;
import org.apache.tika.server.core.resource.AsyncResource;
import org.apache.tika.server.core.resource.DetectorResource;
import org.apache.tika.server.core.resource.LanguageResource;
import org.apache.tika.server.core.resource.MetadataResource;
import org.apache.tika.server.core.resource.PipesResource;
import org.apache.tika.server.core.resource.RecursiveMetadataResource;
import org.apache.tika.server.core.resource.TikaDetectors;
import org.apache.tika.server.core.resource.TikaMimeTypes;
import org.apache.tika.server.core.resource.TikaParsers;
import org.apache.tika.server.core.resource.TikaResource;
import org.apache.tika.server.core.resource.TikaServerResource;
import org.apache.tika.server.core.resource.TikaServerStatus;
import org.apache.tika.server.core.resource.TikaVersion;
import org.apache.tika.server.core.resource.TikaWelcome;
import org.apache.tika.server.core.resource.TranslateResource;
import org.apache.tika.server.core.resource.UnpackerResource;
import org.apache.tika.server.core.writer.CSVMessageBodyWriter;
import org.apache.tika.server.core.writer.JSONMessageBodyWriter;
import org.apache.tika.server.core.writer.JSONObjWriter;
import org.apache.tika.server.core.writer.MetadataListMessageBodyWriter;
import org.apache.tika.server.core.writer.TarWriter;
import org.apache.tika.server.core.writer.TikaServerWriter;
import org.apache.tika.server.core.writer.TextMessageBodyWriter;
import org.apache.tika.server.core.writer.ZipWriter;
import org.apache.tika.utils.StringUtils;

/**
 * The process of a server: it reads the command line and the configuration of
 * the deployment, loads the resources and writers that the server answers
 * with, and starts the server that hands the requests to them.
 */
public class TikaServerProcess {

    public static final Set<String> LOG_LEVELS = new HashSet<>(Arrays.asList("debug", "info"));
    public static final int BIND_EXCEPTION = 42;
    private static final Logger LOG = LoggerFactory.getLogger(TikaServerProcess.class);
    public static int DO_NOT_RESTART_EXIT_VALUE = -100;

    private static Options getOptions() {
        Options options = new Options();
        options.addOption("h", "host", true, "host name, use * for all)");
        options.addOption("p", "port", true, "listen port");
        options.addOption("c", "config", true, "Tika Configuration file to override default config with.");
        options.addOption("i", "id", true, "id to use for server in server status endpoint");
        options.addOption("?", "help", false, "this help message");
        options.addOption("noFork", "noFork", false, "if launched in no fork mode");
        options.addOption("forkedStatusFile", true,
                "Not allowed in -noFork: temporary file used to communicate " + "with forking process -- do not use this! " + "Should only be invoked by forking process.");
        options.addOption("tmpFilePrefix", true, "Not allowed in -noFork: prefix for temp file - for debugging only");
        options.addOption("numRestarts", true, "Not allowed in -noFork: number of times that " + "the forked server has had to be restarted.");
        return options;
    }

    public static void main(String[] args) throws Exception {
        LOG.info("Starting {} server", Tika.getString());
        try {
            Options options = getOptions();
            CommandLineParser cliParser = new DefaultParser();
            CommandLine line = cliParser.parse(options, args);
            TikaServerConfig tikaServerConfig = TikaServerConfig.load(line);
            LOG.debug("forked config: {}", tikaServerConfig);

            ServerDetails serverDetails = initServer(tikaServerConfig);
            startServer(serverDetails, tikaServerConfig);

        } catch (Exception e) {
            LOG.error("Can't start: ", e);
            System.exit(-1);
        }
    }

    private static boolean isBindException(Throwable e) {
        if (e == null) {
            return false;
        }
        if (e instanceof BindException) {
            return true;
        }
        return isBindException(e.getCause());
    }

    private static void startServer(ServerDetails serverDetails, TikaServerConfig tikaServerConfig) throws Exception {

        try {
            //start the server
            TikaServerConfiguration.start(serverDetails, tikaServerConfig);
        } catch (RuntimeException e) {
            LOG.warn("exception starting server", e);
            if (isBindException(e)) {
                System.exit(BIND_EXCEPTION);
            }
            System.exit(DO_NOT_RESTART_EXIT_VALUE);
        }

        if (!tikaServerConfig.isNoFork()) {
            //redirect
            InputStream in = System.in;
            System.setIn(new ByteArrayInputStream(new byte[0]));

            String forkedStatusFile = tikaServerConfig.getForkedStatusFile();
            Thread serverThread = new Thread(new ServerStatusWatcher(serverDetails.getServerStatus(), in, Paths.get(forkedStatusFile), tikaServerConfig));

            serverThread.start();
        }

        LOG.info("Started Apache Tika server {} at {}", serverDetails.getServerId(), serverDetails.getUrl());
    }

    //This returns the server, configured and ready to be started.
    private static ServerDetails initServer(TikaServerConfig tikaServerConfig) throws Exception {
        String host = tikaServerConfig.getHost();
        int[] ports = tikaServerConfig.getPorts();
        if (ports.length > 1) {
            throw new IllegalArgumentException("there must be only one port here! " + "I see: " + tikaServerConfig.getPort());
        }

        int port = ports[0];
        // The Tika Configuration to use throughout
        TikaConfig tika;

        if (tikaServerConfig.hasConfigFile()) {
            LOG.info("Using custom config: {}", tikaServerConfig.getConfigPath());
            tika = new TikaConfig(tikaServerConfig.getConfigPath());
        } else {
            tika = TikaConfig.getDefaultConfig();
        }

        DigestingParser.Digester digester = null;
        if (!StringUtils.isBlank(tikaServerConfig.getDigest())) {
            try {
                digester = new CommonsDigester(tikaServerConfig.getDigestMarkLimit(), tikaServerConfig.getDigest());
            } catch (IllegalArgumentException commonsException) {
                try {
                    digester = new BouncyCastleDigester(tikaServerConfig.getDigestMarkLimit(), tikaServerConfig.getDigest());
                } catch (IllegalArgumentException bcException) {
                    throw new IllegalArgumentException(
                            "Tried both CommonsDigester (" + commonsException.getMessage() + ") and BouncyCastleDigester (" + bcException.getMessage() + ")", bcException);
                }
            }
        }

        //TODO -- clean this up -- only load as necessary
        FetcherManager fetcherManager = null;
        InputStreamFactory inputStreamFactory = null;
        if (tikaServerConfig.isEnableUnsecureFeatures()) {
            //tolerate configs that enable unsecure features (e.g. for the status endpoint)
            //without declaring any fetchers
            fetcherManager = FetcherManager.loadOrEmpty(tikaServerConfig.getConfigPath());
            inputStreamFactory = new FetcherStreamFactory(fetcherManager);
        } else {
            inputStreamFactory = new DefaultInputStreamFactory();
        }

        String serverId = tikaServerConfig.getId();
        LOG.debug("SERVER ID:" + serverId);
        ServerStatus serverStatus;

        if (tikaServerConfig.isNoFork()) {
            serverStatus = new ServerStatus(serverId, 0, true);
        } else {
            serverStatus = new ServerStatus(serverId, tikaServerConfig.getNumRestarts(), false);
            System.setOut(System.err);
        }
        TikaResource.init(tika, tikaServerConfig, digester, inputStreamFactory, serverStatus);

        List<Object> resources = loadCoreResources(tikaServerConfig, serverStatus);
        resources.add(new TikaWelcome(resources));

        List<Object> writers = new ArrayList<>();
        writers.add(new TarWriter());
        writers.add(new ZipWriter());
        writers.add(new CSVMessageBodyWriter());
        writers.add(new MetadataListMessageBodyWriter());
        writers.add(new JSONMessageBodyWriter());
        writers.add(new TextMessageBodyWriter());
        writers.addAll(loadWriterServices());
        writers.add(new TikaServerParseExceptionMapper(tikaServerConfig.isReturnStackTrace()));
        writers.add(new JSONObjWriter());

        List<String> allowOrigins = null;
        if (!StringUtils.isBlank(tikaServerConfig.getCors())) {
            allowOrigins = new ArrayList<>();
            String url = tikaServerConfig.getCors();
            if (!"*".equals(url)) {
                // Empty list allows all origins.
                allowOrigins.add(url);
            }
        }

        TikaLoggingFilter logFilter = null;
        if (!StringUtils.isBlank(tikaServerConfig.getLogLevel())) {
            String logLevel = tikaServerConfig.getLogLevel();
            if (LOG_LEVELS.contains(logLevel)) {
                logFilter = new TikaLoggingFilter("info".equals(logLevel));
            } else {
                LOG.warn("Unsupported request URI log level: {}", logLevel);
            }
        }

        String protocol = tikaServerConfig
                .getTlsConfig()
                .isActive() ? "https" : "http";
        String url = protocol + "://" + host + ":" + port + "/";

        ServerDetails details = new ServerDetails();
        details.config(tikaServerConfig).resources(resources).writers(writers).allowOrigins(allowOrigins)
                .logFilter(logFilter).url(url).serverId(serverId).serverStatus(serverStatus);
        return details;
    }

    private static List<Object> loadCoreResources(TikaServerConfig tikaServerConfig, ServerStatus serverStatus) throws TikaException, IOException, SAXException {
        List<Object> resources = new ArrayList<>();
        boolean addAsyncResource = false;
        boolean addPipesResource = false;
        if (tikaServerConfig
                .getEndpoints()
                .size() == 0) {
            resources.add(new MetadataResource());
            resources.add(new RecursiveMetadataResource());
            resources.add(new DetectorResource(serverStatus));
            resources.add(new LanguageResource());
            resources.add(new TranslateResource(serverStatus, tikaServerConfig.getTaskTimeoutMillis()));
            resources.add(new TikaResource());
            resources.add(new UnpackerResource());
            resources.add(new TikaMimeTypes());
            resources.add(new TikaDetectors());
            resources.add(new TikaParsers());
            resources.add(new TikaVersion());
            if (tikaServerConfig.isEnableUnsecureFeatures()) {
                //check to make sure there are both fetchers and emitters
                //specified.  It is possible that users may only specify fetchers
                //for legacy endpoints.
                if (tikaServerConfig
                        .getSupportedFetchers()
                        .size() > 0 && tikaServerConfig
                        .getSupportedEmitters()
                        .size() > 0) {
                    addAsyncResource = true;
                    addPipesResource = true;
                }
                resources.add(new TikaServerStatus(serverStatus));
            }
        } else {
            for (String endPoint : tikaServerConfig.getEndpoints()) {
                if ("meta".equals(endPoint)) {
                    resources.add(new MetadataResource());
                } else if ("rmeta".equals(endPoint)) {
                    resources.add(new RecursiveMetadataResource());
                } else if ("detect".equals(endPoint)) {
                    resources.add(new DetectorResource(serverStatus));
                } else if ("language".equals(endPoint)) {
                    resources.add(new LanguageResource());
                } else if ("translate".equals(endPoint)) {
                    resources.add(new TranslateResource(serverStatus, tikaServerConfig.getTaskTimeoutMillis()));
                } else if ("tika".equals(endPoint)) {
                    resources.add(new TikaResource());
                } else if ("unpack".equals(endPoint)) {
                    resources.add(new UnpackerResource());
                } else if ("mime".equals(endPoint)) {
                    resources.add(new TikaMimeTypes());
                } else if ("detectors".equals(endPoint)) {
                    resources.add(new TikaDetectors());
                } else if ("parsers".equals(endPoint)) {
                    resources.add(new TikaParsers());
                } else if ("version".equals(endPoint)) {
                    resources.add(new TikaVersion());
                } else if ("pipes".equals(endPoint)) {
                    addPipesResource = true;
                } else if ("async".equals(endPoint)) {
                    addAsyncResource = true;
                } else if ("status".equals(endPoint)) {
                    resources.add(new TikaServerStatus(serverStatus));
                }
            }
        }

        if (addAsyncResource) {
            final AsyncResource localAsyncResource = new AsyncResource(tikaServerConfig.getConfigPath(), tikaServerConfig.getSupportedFetchers());
            Runtime
                    .getRuntime()
                    .addShutdownHook(new Thread(() -> {
                        try {
                            localAsyncResource.shutdownNow();
                        } catch (Exception e) {
                            LOG.warn("problem shutting down local async resource", e);
                        }
                    }));
            resources.add(localAsyncResource);
        }
        if (addPipesResource) {
            final PipesResource localPipesResource = new PipesResource(tikaServerConfig.getConfigPath());
            Runtime
                    .getRuntime()
                    .addShutdownHook(new Thread(() -> {
                        try {
                            localPipesResource.close();
                        } catch (Exception e) {
                            LOG.warn("exception closing local pipes resource", e);
                        }
                    }));
            resources.add(localPipesResource);
        }
        resources.addAll(loadResourceServices(serverStatus));
        return resources;
    }

    private static List<TikaServerResource> loadResourceServices(ServerStatus serverStatus) {
        List<TikaServerResource> resources = new ServiceLoader(TikaServerProcess.class.getClassLoader()).loadServiceProviders(TikaServerResource.class);
        for (TikaServerResource r : resources) {
            LOG.info("loading resource from SPI: " + r.getClass());
            if (r instanceof ServerStatusResource) {
                ((ServerStatusResource) r).setServerStatus(serverStatus);
            }
        }
        return resources;
    }

    private static List<Object> loadWriterServices() {
        return new ArrayList<>(new ServiceLoader(TikaServerProcess.class.getClassLoader())
                .loadServiceProviders(TikaServerWriter.class));
    }

    /**
     * What a deployment brings to its server: the resources that answer the
     * requests, the writers that write the answers, the cross-origin rules and
     * the logging that the deployment asks for.
     */
    public static class ServerDetails {
        private TikaServerConfig config;
        private List<Object> resources;
        private List<Object> writers;
        private List<String> allowOrigins;
        private TikaLoggingFilter logFilter;
        private String serverId;
        private String url;
        private ServerStatus serverStatus;

        /**
         * Sets the configuration that the server reads its options from.
         *
         * @param config the configuration
         * @return these details
         */
        public ServerDetails config(TikaServerConfig config) {
            this.config = config;
            return this;
        }

        /**
         * Sets the resources that the server answers with.
         *
         * @param resources the resources, in the order in which they answer
         * @return these details
         */
        public ServerDetails resources(List<Object> resources) {
            this.resources = resources;
            return this;
        }

        /**
         * Sets the writers that the server writes its answers with.
         *
         * @param writers the writers
         * @return these details
         */
        public ServerDetails writers(List<Object> writers) {
            this.writers = writers;
            return this;
        }

        /**
         * Sets the origins that the server accepts cross-origin requests from.
         *
         * @param allowOrigins the origins
         * @return these details
         */
        public ServerDetails allowOrigins(List<String> allowOrigins) {
            this.allowOrigins = allowOrigins;
            return this;
        }

        /**
         * Sets the filter that logs the requests that the server answers.
         *
         * @param logFilter the filter
         * @return these details
         */
        public ServerDetails logFilter(TikaLoggingFilter logFilter) {
            this.logFilter = logFilter;
            return this;
        }

        /**
         * Sets the identifier that the server reports itself with.
         *
         * @param serverId the identifier
         * @return these details
         */
        public ServerDetails serverId(String serverId) {
            this.serverId = serverId;
            return this;
        }

        /**
         * Sets the address that the server answers on.
         *
         * @param url the address
         * @return these details
         */
        public ServerDetails url(String url) {
            this.url = url;
            return this;
        }

        /**
         * Sets the state of the server, its forks and its tasks.
         *
         * @param serverStatus the state
         * @return these details
         */
        public ServerDetails serverStatus(ServerStatus serverStatus) {
            this.serverStatus = serverStatus;
            return this;
        }

        /**
         * The configuration that the server reads its options from.
         *
         * @return the configuration
         */
        public TikaServerConfig getConfig() {
            return config;
        }

        /**
         * The resources that the server answers with.
         *
         * @return the resources
         */
        public List<Object> getResources() {
            return resources;
        }

        /**
         * The writers that the server writes its answers with.
         *
         * @return the writers
         */
        public List<Object> getWriters() {
            return writers;
        }

        /**
         * The origins that the server accepts cross-origin requests from.
         *
         * @return the origins, {@code null} when the server accepts none
         */
        public List<String> getAllowOrigins() {
            return allowOrigins;
        }

        /**
         * The filter that logs the requests that the server answers.
         *
         * @return the filter, {@code null} when the server logs none
         */
        public TikaLoggingFilter getLogFilter() {
            return logFilter;
        }

        /**
         * The identifier that the server reports itself with.
         *
         * @return the identifier
         */
        public String getServerId() {
            return serverId;
        }

        /**
         * The address that the server answers on.
         *
         * @return the address
         */
        public String getUrl() {
            return url;
        }

        /**
         * The state of the server, its forks and its tasks.
         *
         * @return the state
         */
        public ServerStatus getServerStatus() {
            return serverStatus;
        }
    }
}
