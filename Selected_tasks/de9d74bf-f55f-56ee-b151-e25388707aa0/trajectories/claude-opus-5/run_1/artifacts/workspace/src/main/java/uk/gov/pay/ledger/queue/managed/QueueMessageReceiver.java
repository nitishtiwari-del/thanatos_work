package uk.gov.pay.ledger.queue.managed;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.context.SmartLifecycle;
import org.springframework.scheduling.concurrent.CustomizableThreadFactory;
import org.springframework.stereotype.Component;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.app.config.QueueMessageReceiverConfig;
import uk.gov.pay.ledger.queue.EventMessageHandler;

import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.TimeUnit;

/**
 * Polls the payment event queue for as long as the service runs.
 */
@Component
@ConditionalOnProperty(name = "ledger.queue-message-receiver-config.background-processing-enabled",
        havingValue = "true")
public class QueueMessageReceiver implements SmartLifecycle {

    private static final String QUEUE_MESSAGE_RECEIVER_THREAD_NAME = "queue-message-receiver-";
    private static final Logger LOGGER = LoggerFactory.getLogger(QueueMessageReceiver.class);

    private final QueueMessageReceiverConfig config;
    private final int queueReadScheduleNumberOfThreads;
    private final EventMessageHandler eventMessageHandler;

    private ScheduledExecutorService scheduledExecutorService;

    public QueueMessageReceiver(LedgerConfig configuration, EventMessageHandler eventMessageHandler) {
        this.eventMessageHandler = eventMessageHandler;
        this.config = configuration.getQueueMessageReceiverConfig();
        this.queueReadScheduleNumberOfThreads = config.getNumberOfThreads();
    }

    @Override
    public void start() {
        scheduledExecutorService = Executors.newScheduledThreadPool(queueReadScheduleNumberOfThreads,
                new CustomizableThreadFactory(QUEUE_MESSAGE_RECEIVER_THREAD_NAME));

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
    public void stop() {
        scheduledExecutorService.shutdown();
    }

    @Override
    public boolean isRunning() {
        return scheduledExecutorService != null && !scheduledExecutorService.isShutdown();
    }
}
