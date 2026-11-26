package io.spring.api.http;

import io.micronaut.context.event.BeanCreatedEvent;
import io.micronaut.context.event.BeanCreatedEventListener;
import io.micronaut.http.netty.channel.ChannelPipelineCustomizer;
import io.micronaut.http.server.netty.NettyEmbeddedServer;
import io.micronaut.http.server.netty.NettyServerCustomizer;
import io.micronaut.runtime.server.EmbeddedServer;
import io.netty.channel.Channel;
import io.netty.channel.ChannelFutureListener;
import io.netty.channel.ChannelHandlerContext;
import io.netty.channel.ChannelInboundHandlerAdapter;
import io.netty.channel.ChannelOutboundHandlerAdapter;
import io.netty.channel.ChannelPromise;
import io.netty.handler.codec.http.DefaultFullHttpResponse;
import io.netty.handler.codec.http.HttpRequest;
import io.netty.handler.codec.http.HttpResponseStatus;
import io.netty.handler.codec.http.HttpUtil;
import io.netty.handler.codec.http.HttpVersion;
import jakarta.inject.Singleton;
import java.nio.charset.StandardCharsets;

/**
 * The part of the original's HTTP firewall that shows on the wire: request targets with a double
 * slash never reached the application and were answered with a bare 401. Everything else the
 * original's firewall or container rejected was never sent to the service.
 */
@Singleton
public class FirewallCustomizer implements BeanCreatedEventListener<EmbeddedServer> {

  @Override
  public EmbeddedServer onCreated(BeanCreatedEvent<EmbeddedServer> event) {
    EmbeddedServer server = event.getBean();
    if (server instanceof NettyEmbeddedServer) {
      ((NettyEmbeddedServer) server).register(new Firewall());
    }
    return server;
  }

  /** Adds the firewall handler to each connection, before the request reaches the pipeline. */
  static final class Firewall implements NettyServerCustomizer {

    @Override
    public NettyServerCustomizer specializeForChannel(Channel channel, ChannelRole role) {
      if (role == ChannelRole.CONNECTION) {
        return new PerChannel(channel);
      }
      return this;
    }

    private static final class PerChannel implements NettyServerCustomizer {
      private final Channel channel;

      private PerChannel(Channel channel) {
        this.channel = channel;
      }

      @Override
      public void onInitialPipelineBuilt() {
        channel
            .pipeline()
            .addAfter(
                ChannelPipelineCustomizer.HANDLER_HTTP_SERVER_CODEC,
                "http-firewall",
                new FirewallHandler());
        channel
            .pipeline()
            .addAfter(
                ChannelPipelineCustomizer.HANDLER_HTTP_SERVER_CODEC,
                "http-outbound-response",
                new OutboundResponseHandler());
      }
    }
  }

  /** Rejects the targets the original's firewall rejected, with its bare 401. */
  static final class FirewallHandler extends ChannelInboundHandlerAdapter {

    @Override
    public void channelRead(ChannelHandlerContext ctx, Object message) throws Exception {
      if (message instanceof HttpRequest) {
        HttpRequest request = (HttpRequest) message;
        if (refusedCharacters(request.uri())) {
          byte[] page = CONTAINER_BAD_REQUEST_PAGE.getBytes(StandardCharsets.UTF_8);
          DefaultFullHttpResponse response =
              new DefaultFullHttpResponse(
                  HttpVersion.HTTP_1_1,
                  HttpResponseStatus.BAD_REQUEST,
                  io.netty.buffer.Unpooled.wrappedBuffer(page));
          response.headers().set("Content-Type", "text/html;charset=utf-8");
          response.headers().set("Content-Language", "en");
          HttpUtil.setContentLength(response, page.length);
          ctx.writeAndFlush(response).addListener(ChannelFutureListener.CLOSE);
          return;
        }
        if (rejected(request)) {
          DefaultFullHttpResponse response =
              new DefaultFullHttpResponse(HttpVersion.HTTP_1_1, HttpResponseStatus.UNAUTHORIZED);
          HttpUtil.setContentLength(response, 0);
          boolean keepAlive = HttpUtil.isKeepAlive(request);
          HttpUtil.setKeepAlive(response, keepAlive);
          if (keepAlive) {
            ctx.writeAndFlush(response);
          } else {
            ctx.writeAndFlush(response).addListener(ChannelFutureListener.CLOSE);
          }
          return;
        }
      }
      super.channelRead(ctx, message);
    }

    private static boolean refusedCharacters(String uri) {
      for (int i = 0; i < uri.length(); i++) {
        if (FORBIDDEN_CHARACTERS.indexOf(uri.charAt(i)) >= 0) {
          return true;
        }
      }
      return false;
    }

    private static final String FORBIDDEN_CHARACTERS = "{}|\"\\^`<>[]#";

    /**
     * The targets the original's strict firewall refused with its bare 401: an empty path segment
     * and an encoded percent sign, neither of which it allowed.
     */
    private static boolean rejected(HttpRequest request) {
      String uri = request.uri();
      return uri.contains("//") || uri.contains("%25");
    }
  }

  /**
   * The bad request page the original's container answered a target with characters it refused
   * with, without any of the headers its filters wrote.
   */
  static final String CONTAINER_BAD_REQUEST_PAGE =
      "<!doctype html><html lang=\"en\"><head><title>HTTP Status 400 \u2013 Bad Request</title>"
          + "<style type=\"text/css\">body {font-family:Tahoma,Arial,sans-serif;} "
          + "h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} "
          + "h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} "
          + ".line {height:1px;background-color:#525D76;border:none;}</style></head>"
          + "<body><h1>HTTP Status 400 \u2013 Bad Request</h1></body></html>";

  /** The header that marks an answer whose body the original wrote without a content type. */
  static final String SUPPRESS_CONTENT_TYPE = "X-Suppress-Content-Type";

  /**
   * Sends the status line the original's container sent — a bare code with no reason phrase — and
   * the answers whose body the original wrote without a content type.
   */
  static final class OutboundResponseHandler extends ChannelOutboundHandlerAdapter {

    @Override
    public void write(ChannelHandlerContext ctx, Object message, ChannelPromise promise)
        throws Exception {
      if (message instanceof io.netty.handler.codec.http.HttpResponse) {
        io.netty.handler.codec.http.HttpResponse response =
            (io.netty.handler.codec.http.HttpResponse) message;
        if (response.headers().contains(SUPPRESS_CONTENT_TYPE)) {
          response.headers().remove(SUPPRESS_CONTENT_TYPE);
          response.headers().remove("Content-Type");
        }
        HttpResponseStatus status = response.status();
        if (!status.reasonPhrase().isEmpty()) {
          response.setStatus(new HttpResponseStatus(status.code(), ""));
        }
      }
      ctx.write(message, promise);
    }
  }
}
