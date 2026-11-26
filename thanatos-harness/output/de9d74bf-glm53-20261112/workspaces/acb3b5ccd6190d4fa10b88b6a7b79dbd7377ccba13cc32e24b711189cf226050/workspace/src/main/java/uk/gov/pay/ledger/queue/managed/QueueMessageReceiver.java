package uk.gov.pay.ledger.queue.managed;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.DisposableBean;
import org.springframework.beans.factory.InitializingBean;
import org.springframework.context.annotation.Condition;
import org.springframework.context.annotation.ConditionContext;
import org.springframework.context.annotation.Conditional;
import org.springframework.core.type.AnnotatedTypeMetadata;
import org.springframework.stereotype.Component;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.app.config.QueueMessageReceiverConfig;
import uk.gov.pay.ledger.queue.EventMessageHandler;

import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.TimeUnit;

/**
 * Polls the payment event queue while the service runs, as the original service's managed queue
 * message receiver does: one scheduled thread per configured reader, each polling the queue at
 * the configured delay. The original service registers the receiver only while background
 * processing is enabled.
 */
@Component
@Conditional(QueueMessageReceiver.BackgroundProcessingEnabled.class)
public class QueueMessageReceiver implements InitializingBean, DisposableBean {

    private static final String QUEUE_MESSAGE_RECEIVER_THREAD_NAME = "queue-message-receiver-%d";
    private static final Logger LOGGER = LoggerFactory.getLogger(QueueMessageReceiver.class);
    private final QueueMessageReceiverConfig config;

    private final int queueReadScheduleNumberOfThreads;

    private ScheduledExecutorService scheduledExecutorService;
    private EventMessageHandler eventMessageHandler;

    public QueueMessageReceiver(
            LedgerConfig configuration,
            EventMessageHandler eventMessageHandler) {
        this.eventMessageHandler = eventMessageHandler;
        this.config = configuration.getQueueMessageReceiverConfig();
        this.queueReadScheduleNumberOfThreads = config.getNumberOfThreads();

        scheduledExecutorService = Executors.newScheduledThreadPool(
                queueReadScheduleNumberOfThreads,
                runnable -> {
                    var thread = new Thread(runnable);
                    thread.setName(QUEUE_MESSAGE_RECEIVER_THREAD_NAME.formatted(thread.getId()));
                    return thread;
                });
    }

    /**
     * Background processing enabled, read from the environment as the service's configuration
     * reads it.
     */
    static class BackgroundProcessingEnabled implements Condition {

        @Override
        public boolean matches(ConditionContext context, AnnotatedTypeMetadata metadata) {
            String value = System.getenv("BACKGROUND_PROCESSING_ENABLED");
            return value == null || value.isEmpty() || Boolean.parseBoolean(value);
        }
    }

    @Override
    public void afterPropertiesSet() {
        long initialDelay = config.getThreadDelayInMilliseconds();
        long delay = config.getThreadDelayInMilliseconds();

        for (int i = 0; i < queueReadScheduleNumberOfThreads; i++) {
            scheduledExecutorService.scheduleWithFixedDelay(
                    this::receive,
                    initialDelay,
                    delay,
                    TimeUnit.MILLISECONDS
            );
        }
    }

    private void receive() {
        LOGGER.info("Queue message receiver thread polling queue");
        try {
            eventMessageHandler.handle();
        } catch (Exception e) {
            LOGGER.error("Queue message receiver thread exception", e);
        }
    }

    @Override
    public void destroy() {
        scheduledExecutorService.shutdown();
    }
}
