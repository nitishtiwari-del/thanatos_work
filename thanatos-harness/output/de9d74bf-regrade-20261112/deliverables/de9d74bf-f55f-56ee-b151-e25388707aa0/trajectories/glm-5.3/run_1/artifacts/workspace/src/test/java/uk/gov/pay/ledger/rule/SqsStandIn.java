package uk.gov.pay.ledger.rule;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HexFormat;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicLong;

/**
 * An in-process stand-in for Amazon SQS: it answers the AWS JSON protocol calls the service and
 * its tests make, keeping the messages sent to each queue until they are received, and making
 * them invisible for their visibility timeout and again visible after it.
 */
public class SqsStandIn {

    private static final Logger LOGGER = LoggerFactory.getLogger(SqsStandIn.class);

    private final HttpServer server;
    private final Map<String, List<Message>> queues = new ConcurrentHashMap<>();
    private final AtomicLong messageIds = new AtomicLong();

    private SqsStandIn(HttpServer server) {
        this.server = server;
    }

    private static int port;

    public static SqsStandIn start() {
        try {
            if (port == 0) {
                try (var socket = new java.net.ServerSocket()) {
                    socket.bind(new InetSocketAddress("127.0.0.1", 0));
                    port = socket.getLocalPort();
                }
            }
            HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", port), 0);
            SqsStandIn standIn = new SqsStandIn(server);
            server.createContext("/", standIn::handle);
            server.start();
            LOGGER.info("SQS stand-in listening on {}", standIn.endpoint());
            return standIn;
        } catch (IOException e) {
            throw new IllegalStateException("Cannot start the SQS stand-in", e);
        }
    }

    public void stop() {
        server.stop(0);
    }

    public int port() {
        return server.getAddress().getPort();
    }

    public String endpoint() {
        return "http://127.0.0.1:" + port();
    }

    public void clear() {
        queues.clear();
    }

    private void handle(HttpExchange exchange) throws IOException {
        String target = exchange.getRequestHeaders().getFirst("X-Amz-Target");
        String request = new String(exchange.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
        String response = respond(target == null ? "" : target.substring(target.lastIndexOf('.') + 1), request);
        byte[] body = response.getBytes(StandardCharsets.UTF_8);
        exchange.getResponseHeaders().set("Content-Type", "application/x-amz-json-1.0");
        exchange.sendResponseHeaders(200, body.length);
        try (OutputStream out = exchange.getResponseBody()) {
            out.write(body);
        }
    }

    private String respond(String operation, String request) {
        Map<String, Object> arguments = Json.of(request);
        switch (operation) {
            case "CreateQueue" -> {
                String queueName = (String) arguments.get("QueueName");
                queues.putIfAbsent(queue(queueName), new ArrayList<>());
                return Json.of(Map.of("QueueUrl", queueUrl(queueName)));
            }
            case "GetQueueUrl" -> {
                String queueName = (String) arguments.get("QueueName");
                queues.putIfAbsent(queue(queueName), new ArrayList<>());
                return Json.of(Map.of("QueueUrl", queueUrl(queueName)));
            }
            case "SendMessage", "SendMessageBatch" -> {
                if (request.contains("\"Entries\"")) {
                    return Json.of(Map.of());
                }
                String body = (String) arguments.get("MessageBody");
                String queueUrl = (String) arguments.get("QueueUrl");
                List<Message> queue = queues.computeIfAbsent(queueName(queueUrl), name -> new ArrayList<>());
                Message message = new Message("message-" + messageIds.incrementAndGet(),
                        "receipt-" + messageIds.get(), body);
                queue.add(message);
                return Json.of(Map.of("MessageId", message.id(), "MD5OfMessageBody", md5Of(body)));
            }
            case "ReceiveMessage" -> {
                String queueUrl = (String) arguments.get("QueueUrl");
                List<Map<String, Object>> messages = new ArrayList<>();
                List<Message> queue = queues.getOrDefault(queueName(queueUrl), List.of());
                for (Message message : queue) {
                    if (message.visibleAt() <= System.currentTimeMillis() && messages.size() < 10) {
                        messages.add(Map.of(
                                "MessageId", message.id(),
                                "ReceiptHandle", message.receiptHandle(),
                                "Body", message.body(),
                                "MD5OfBody", md5Of(message.body())));
                    }
                }
                return messages.isEmpty() ? Json.of(Map.of()) : Json.of(Map.of("Messages", messages));
            }
            case "DeleteMessage" -> {
                String queueUrl = (String) arguments.get("QueueUrl");
                String receiptHandle = (String) arguments.get("ReceiptHandle");
                List<Message> queue = queues.getOrDefault(queueName(queueUrl), List.of());
                queue.removeIf(message -> message.receiptHandle().equals(receiptHandle));
                return Json.of(Map.of());
            }
            case "ChangeMessageVisibility" -> {
                String queueUrl = (String) arguments.get("QueueUrl");
                String receiptHandle = (String) arguments.get("ReceiptHandle");
                int visibilityTimeout = arguments.get("VisibilityTimeout") instanceof Number number
                        ? number.intValue() : 30;
                List<Message> queue = queues.getOrDefault(queueName(queueUrl), List.of());
                for (Message message : queue) {
                    if (message.receiptHandle().equals(receiptHandle)) {
                        message.hideFor(visibilityTimeout);
                    }
                }
                return Json.of(Map.of());
            }
            case "GetQueueAttributes" -> {
                String queueUrl = (String) arguments.get("QueueUrl");
                String name = queueName(queueUrl);
                queues.putIfAbsent(name, new ArrayList<>());
                return Json.of(Map.of("Attributes", Map.of("QueueArn",
                        "arn:aws:sqs:region-1:123456789012:" + name)));
            }
            default -> {
                LOGGER.warn("SQS stand-in does not implement {}", operation);
                return Json.of(Map.of());
            }
        }
    }

    private String queueUrl(String queueName) {
        return endpoint() + "/queue/" + queueName;
    }

    private String queueName(String queueUrl) {
        String path = queueUrl == null ? "" : queueUrl;
        return path.substring(path.lastIndexOf("/queue/") + "/queue/".length());
    }

    private String queue(String queueName) {
        return queueName;
    }

    private static String md5Of(String body) {
        try {
            return HexFormat.of().formatHex(MessageDigest.getInstance("MD5").digest(body.getBytes(StandardCharsets.UTF_8)));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    /**
     * A queued message: its identifier, its receipt handle, its body, and the time from which it
     * is visible again.
     */
    private static final class Message {
        private final String id;
        private final String receiptHandle;
        private final String body;
        private long visibleAt;

        Message(String id, String receiptHandle, String body) {
            this.id = id;
            this.receiptHandle = receiptHandle;
            this.body = body;
            this.visibleAt = 0;
        }

        String id() {
            return id;
        }

        String receiptHandle() {
            return receiptHandle;
        }

        String body() {
            return body;
        }

        long visibleAt() {
            return visibleAt;
        }

        void hideFor(int seconds) {
            this.visibleAt = System.currentTimeMillis() + seconds * 1000L;
        }
    }

    /**
     * Reads and writes the plain JSON the AWS JSON protocol uses: object member values that are
     * strings, numbers or arrays of objects.
     */
    static final class Json {

        private Json() {
        }

        static String of(Map<?, ?> values) {
            StringBuilder json = new StringBuilder("{");
            for (Map.Entry<?, ?> entry : values.entrySet()) {
                if (json.length() > 1) {
                    json.append(",");
                }
                json.append("\"").append(entry.getKey()).append("\":").append(value(entry.getValue()));
            }
            return json.append("}").toString();
        }

        static Map<String, Object> of(String json) {
            Map<String, Object> values = new HashMap<>();
            int index = 0;
            while (index < json.length()) {
                int nameStart = json.indexOf('"', index);
                if (nameStart < 0) {
                    break;
                }
                int nameEnd = json.indexOf('"', nameStart + 1);
                String name = json.substring(nameStart + 1, nameEnd);
                int valueStart = json.indexOf(':', nameEnd + 1) + 1;
                index = valueStart;
                while (Character.isWhitespace(json.charAt(index))) {
                    index++;
                }
                Object value;
                if (json.charAt(index) == '{' || json.charAt(index) == '[') {
                    int depth = 0;
                    int end = index;
                    for (; end < json.length(); end++) {
                        char character = json.charAt(end);
                        if (character == '{' || character == '[') {
                            depth++;
                        } else if (character == '}' || character == ']') {
                            depth--;
                            if (depth == 0) {
                                break;
                            }
                        }
                    }
                    value = json.substring(index, end + 1);
                    index = end + 1;
                } else if (json.charAt(index) == '"') {
                    int end = json.indexOf('"', index + 1);
                    value = json.substring(index + 1, end);
                    index = end + 1;
                } else {
                    int end = index;
                    while (end < json.length() && ",}]".indexOf(json.charAt(end)) < 0) {
                        end++;
                    }
                    String token = json.substring(index, end).trim();
                    value = parseNumber(token);
                    index = end;
                }
                values.put(name, value);
            }
            return values;
        }

        private static Object parseNumber(String token) {
            try {
                return Long.parseLong(token);
            } catch (NumberFormatException e) {
                return token;
            }
        }

        private static String value(Object value) {
            if (value instanceof Number) {
                return value.toString();
            }
            if (value instanceof Map<?, ?> map) {
                return of(map);
            }
            if (value instanceof List<?> list) {
                StringBuilder json = new StringBuilder("[");
                for (Object item : list) {
                    if (json.length() > 1) {
                        json.append(",");
                    }
                    json.append(value(item));
                }
                return json.append("]").toString();
            }
            return "\"" + value.toString().replace("\\", "\\\\").replace("\"", "\\\"") + "\"";
        }
    }
}
