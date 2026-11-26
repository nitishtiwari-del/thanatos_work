package io.spring.api.http;

import com.fasterxml.jackson.databind.ObjectMapper;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.MutableHttpResponse;
import io.spring.api.ArticleApi;
import io.spring.api.ArticleFavoriteApi;
import io.spring.api.ArticlesApi;
import io.spring.api.CommentsApi;
import io.spring.api.CurrentUserApi;
import io.spring.api.ProfileApi;
import io.spring.api.TagsApi;
import io.spring.api.UsersApi;
import io.spring.api.exception.InvalidAuthenticationException;
import io.spring.api.exception.NoAuthorizationException;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.graphql.GraphqlController;
import jakarta.inject.Singleton;
import java.util.ArrayList;
import java.util.List;
import javax.validation.ConstraintViolationException;

/**
 * The pipeline the original assembled from its container, its security chain and its MVC framework:
 * authentication, CORS, authorization, routing, request binding, the controllers, and the one place
 * where exceptions become HTTP answers.
 */
@Singleton
public class ApiDispatcher {

  private static final org.slf4j.Logger LOG =
      org.slf4j.LoggerFactory.getLogger(ApiDispatcher.class);

  /** One mapped handler method. */
  private interface Handler {
    Object handle(ApiRequest request) throws Exception;
  }

  private static final class Route {
    private final Router.Mapping mapping;
    private final Handler handler;

    private Route(Router.Mapping mapping, Handler handler) {
      this.mapping = mapping;
      this.handler = handler;
    }
  }

  private final SecurityChain security;
  private final Cors cors;
  private final ErrorPages errorPages;
  private final ObjectMapper objectMapper;
  private final List<Route> routes = new ArrayList<>();

  public ApiDispatcher(
      SecurityChain security,
      Cors cors,
      ErrorPages errorPages,
      ObjectMapper objectMapper,
      ArticleApi articleApi,
      ArticleFavoriteApi articleFavoriteApi,
      ArticlesApi articlesApi,
      CommentsApi commentsApi,
      CurrentUserApi currentUserApi,
      ProfileApi profileApi,
      TagsApi tagsApi,
      UsersApi usersApi,
      GraphqlController graphqlController) {
    this.security = security;
    this.cors = cors;
    this.errorPages = errorPages;
    this.objectMapper = objectMapper;
    map("/articles/{slug}", "GET", false, articleApi::article);
    map("/articles/{slug}", "PUT", true, articleApi::updateArticle);
    map("/articles/{slug}", "DELETE", false, articleApi::deleteArticle);
    map("/articles/{slug}/favorite", "POST", false, articleFavoriteApi::favoriteArticle);
    map("/articles/{slug}/favorite", "DELETE", false, articleFavoriteApi::unfavoriteArticle);
    map("/articles", "POST", true, articlesApi::createArticle);
    map("/articles/feed", "GET", false, articlesApi::getFeed);
    map("/articles", "GET", false, articlesApi::getArticles);
    map("/articles/{slug}/comments", "POST", true, commentsApi::createComment);
    map("/articles/{slug}/comments", "GET", false, commentsApi::getComments);
    map("/articles/{slug}/comments/{id}", "DELETE", false, commentsApi::deleteComment);
    map("/user", "GET", false, currentUserApi::currentUser);
    map("/user", "PUT", true, currentUserApi::updateProfile);
    map("/profiles/{username}", "GET", false, profileApi::getProfile);
    map("/profiles/{username}/follow", "POST", false, profileApi::follow);
    map("/profiles/{username}/follow", "DELETE", false, profileApi::unfollow);
    map("/tags", "GET", false, tagsApi::getTags);
    map("/users", "POST", true, usersApi::createUser);
    map("/users/login", "POST", true, usersApi::userLogin);
    map("/error", "GET,POST,PUT,PATCH,DELETE", false, this::directErrorRequest);
    map("/graphql", "GET,POST,PUT,PATCH,DELETE", false, graphqlController::graphql);
  }

  private void map(String pattern, String methods, boolean consumesJson, Handler handler) {
    List<String> methodList = methods == null ? List.of() : List.of(methods.split(","));
    routes.add(new Route(new Router.Mapping(pattern, methodList, consumesJson), handler));
  }

  /** Handles one request and maps everything that failed into the original's answer. */
  MutableHttpResponse<?> dispatch(ApiRequest request) {
    try {
      MutableHttpResponse<?> response = handle(request);
      SecurityChain.addVaryHeaders(response);
      SecurityChain.addSecurityHeaders(response);
      return response;
    } catch (Exception e) {
      MutableHttpResponse<?> response = answer(request, translate(e));
      SecurityChain.addVaryHeaders(response);
      SecurityChain.addSecurityHeaders(response);
      return response;
    }
  }

  /** Runs the request through the pipeline the original's filters formed. */
  private MutableHttpResponse<?> handle(ApiRequest request) throws Exception {
    security.authenticate(request);
    MutableHttpResponse<?> corsAnswer = cors.process(request);
    if (corsAnswer != null) {
      return corsAnswer;
    }
    if (request.getUser() == null && !security.isPermitted(request)) {
      return SecurityChain.unauthorized();
    }
    List<Router.Mapping> matching = mappingsMatching(request.getPath());
    String requestedMethod = request.getMethod();
    if (matching.isEmpty()) {
      return errorPages.errorPage(request, 404, request.getRawPath());
    }
    if (requestedMethod.equals("OPTIONS") && !Router.acceptsMethod(matching, "OPTIONS")) {
      return optionsAnswer(matching);
    }
    String method = requestedMethod.equals("HEAD") ? "GET" : requestedMethod;
    Router.Mapping mapping = mappingAccepting(matching, method);
    if (mapping == null) {
      throw ApiException.methodNotAllowed(
          Cors.methodNotAllowedValue(Router.allowedMethods(matching)));
    }
    Router.bind(request, mapping);
    Object result = handlerOf(mapping).handle(request);
    MutableHttpResponse<?> response = write(request, result);
    if (request.header("Origin") != null) {
      response.header("Access-Control-Allow-Origin", "*");
    }
    return response;
  }

  private Object directErrorRequest(ApiRequest request) {
    throw ApiException.directError();
  }

  /** The OPTIONS answer the original's built in handler produced. */
  private MutableHttpResponse<?> optionsAnswer(List<Router.Mapping> matching) {
    MutableHttpResponse<?> response = Responses.empty(HttpStatus.OK);
    response.header(
        "Allow",
        matching.isEmpty()
            ? Cors.allMethodsValue()
            : Cors.allowValue(Router.allowedMethods(matching)));
    response.header("Accept-Patch", "");
    return response;
  }

  private List<Router.Mapping> mappingsMatching(String path) {
    List<Router.Mapping> matches = new ArrayList<>();
    for (Route route : routes) {
      if (Router.matchesPattern(route.mapping.pattern, path)) {
        matches.add(route.mapping);
      }
    }
    matches.sort(Router::compareSpecificity);
    return matches;
  }

  private Router.Mapping mappingAccepting(List<Router.Mapping> matches, String method) {
    for (Router.Mapping mapping : matches) {
      if (mapping.methods.contains(method)) {
        return mapping;
      }
    }
    return null;
  }

  private Handler handlerOf(Router.Mapping mapping) {
    for (Route route : routes) {
      if (route.mapping == mapping) {
        return route.handler;
      }
    }
    throw new IllegalStateException("No handler for " + mapping.pattern);
  }

  /** Writes a controller result, applying the original's content negotiation. */
  private MutableHttpResponse<?> write(ApiRequest request, Object result) {
    if (result == null) {
      throw ApiException.serverError();
    }
    ApiResult apiResult = (ApiResult) result;
    if (apiResult.rawBody() != null) {
      MutableHttpResponse<?> response =
          Responses.body(
              HttpStatus.valueOf(apiResult.status()),
              apiResult.rawBody(),
              apiResult.rawContentType());
      apiResult.headers().forEach(response::header);
      return response;
    }
    if (apiResult.body() == null) {
      MutableHttpResponse<?> response = Responses.empty(HttpStatus.valueOf(apiResult.status()));
      apiResult.headers().forEach(response::header);
      return response;
    }
    Negotiator.MediaType selected = negotiated(request);
    byte[] serialized;
    try {
      serialized = objectMapper.writeValueAsBytes(apiResult.body());
    } catch (Exception e) {
      throw ApiException.serverError();
    }
    if (selected != null && selected.charset() != null) {
      serialized =
          new String(serialized, java.nio.charset.StandardCharsets.UTF_8)
              .getBytes(selected.charset());
    }
    MutableHttpResponse<?> response =
        Responses.body(
            HttpStatus.valueOf(apiResult.status()),
            serialized,
            selected == null ? "application/json" : selected.toString());
    apiResult.headers().forEach(response::header);
    return response;
  }

  /**
   * The type the original's JSON converter wrote this answer with, or null for its own default. A
   * header its parser refused, a type it could not write in, or nothing it produced being
   * acceptable it answered with no content at all.
   */
  private Negotiator.MediaType negotiated(ApiRequest request) {
    List<Negotiator.MediaType> accepted;
    try {
      accepted = Negotiator.parseAccept(request.header("Accept"));
    } catch (Negotiator.ParseException e) {
      throw ApiException.notAcceptable();
    }
    Negotiator.MediaType selected;
    try {
      selected = Negotiator.selectJson(accepted);
    } catch (Negotiator.ParseException e) {
      throw ApiException.notAcceptable();
    }
    if (!Negotiator.writableJson(selected)) {
      throw ApiException.notAcceptable();
    }
    return selected;
  }

  /** The one place where exceptions turn into HTTP answers, as the original answered them. */
  private MutableHttpResponse<?> answer(ApiRequest request, ApiException e) {
    if (e.status() == 999) {
      MutableHttpResponse<?> response = errorPages.directErrorRequest(request);
      return response;
    }
    if (e.errorPage()) {
      MutableHttpResponse<?> page = errorPages.errorPage(request, e.status(), request.getRawPath());
      e.headers().forEach(page::header);
      return page;
    }
    if (e.body() == null) {
      MutableHttpResponse<?> response = Responses.empty(HttpStatus.valueOf(e.status()));
      e.headers().forEach(response::header);
      return response;
    }
    byte[] serialized;
    try {
      serialized = objectMapper.writeValueAsBytes(e.body());
    } catch (Exception failure) {
      return answer(request, ApiException.serverError());
    }
    MutableHttpResponse<?> response =
        Responses.body(HttpStatus.valueOf(e.status()), serialized, "application/json");
    e.headers().forEach(response::header);
    return response;
  }

  /**
   * The exceptions the original's exception advice and its status annotations answered, translated
   * into the answer they produced.
   */
  ApiException translate(Exception e) {
    if (!(e instanceof ApiException)
        && !(e instanceof ResourceNotFoundException)
        && !(e instanceof NoAuthorizationException)
        && !(e instanceof InvalidAuthenticationException)
        && !(e instanceof ConstraintViolationException)) {
      LOG.error("Unexpected failure while handling a request", e);
    }
    if (e instanceof ApiException) {
      return (ApiException) e;
    }
    if (e instanceof ResourceNotFoundException) {
      return ApiException.notFound();
    }
    if (e instanceof NoAuthorizationException) {
      return ApiException.forbidden();
    }
    if (e instanceof InvalidAuthenticationException) {
      return ApiException.unprocessableMessage(e.getMessage());
    }
    if (e instanceof ConstraintViolationException) {
      return ApiException.unprocessable(Errors.of((ConstraintViolationException) e));
    }
    return ApiException.serverError();
  }
}
