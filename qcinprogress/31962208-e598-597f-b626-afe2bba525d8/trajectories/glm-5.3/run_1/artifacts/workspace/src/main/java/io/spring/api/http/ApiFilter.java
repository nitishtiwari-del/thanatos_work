package io.spring.api.http;

import io.micronaut.core.async.publisher.Publishers;
import io.micronaut.http.HttpRequest;
import io.micronaut.http.MutableHttpResponse;
import io.micronaut.http.annotation.Filter;
import io.micronaut.http.filter.HttpServerFilter;
import io.micronaut.http.filter.ServerFilterChain;
import io.micronaut.http.server.netty.NettyHttpRequest;
import jakarta.inject.Inject;
import org.reactivestreams.Publisher;

/**
 * The single entry point of the service: every request is handed to the API pipeline, which answers
 * it the way the original's filter chain, dispatcher and error page did.
 */
@Filter("/**")
public class ApiFilter implements HttpServerFilter {

  private final ApiDispatcher dispatcher;
  private final BodyReader bodyReader;

  @Inject
  public ApiFilter(ApiDispatcher dispatcher, BodyReader bodyReader) {
    this.dispatcher = dispatcher;
    this.bodyReader = bodyReader;
  }

  @Override
  public Publisher<MutableHttpResponse<?>> doFilter(
      HttpRequest<?> request, ServerFilterChain chain) {
    NettyHttpRequest<?> nettyRequest = (NettyHttpRequest<?>) request;
    return Publishers.fromCompletableFuture(
        nettyRequest
            .byteBody()
            .buffer()
            .thenApply(
                buffer -> {
                  byte[] body = new byte[0];
                  if (buffer != null) {
                    try (buffer) {
                      body = buffer.toByteArray();
                    } catch (Exception e) {
                      body = new byte[0];
                    }
                  }
                  ApiRequest apiRequest = new ApiRequest(request, body, bodyReader);
                  MutableHttpResponse<?> response = dispatcher.dispatch(apiRequest);
                  return response;
                }));
  }
}
