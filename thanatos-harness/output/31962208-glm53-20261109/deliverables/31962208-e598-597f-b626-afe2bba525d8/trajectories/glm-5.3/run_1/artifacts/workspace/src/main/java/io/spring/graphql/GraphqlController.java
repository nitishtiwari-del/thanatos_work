package io.spring.graphql;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.exc.MismatchedInputException;
import graphql.ExecutionInput;
import graphql.ExecutionResult;
import graphql.GraphQL;
import graphql.execution.UnknownOperationException;
import graphql.schema.idl.RuntimeWiring;
import graphql.schema.idl.SchemaGenerator;
import graphql.schema.idl.SchemaParser;
import graphql.schema.idl.TypeDefinitionRegistry;
import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.graphql.exception.GraphQLCustomizeExceptionHandler;
import jakarta.inject.Singleton;
import java.io.InputStream;
import java.net.URLDecoder;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The GraphQL API of the original's transport: the schema it loaded, the data fetchers behind its
 * fields and the request and answer shapes it produced for them.
 */
@Singleton
public class GraphqlController {

  private static final TypeReference<Map<String, Object>> DOCUMENT_TYPE =
      new TypeReference<Map<String, Object>>() {};

  private final GraphQL graphQl;
  private final ObjectMapper objectMapper;

  public GraphqlController(
      ArticleDatafetcher articleDatafetcher,
      ArticleMutation articleMutation,
      CommentDatafetcher commentDatafetcher,
      CommentMutation commentMutation,
      MeDatafetcher meDatafetcher,
      ProfileDatafetcher profileDatafetcher,
      RelationMutation relationMutation,
      TagDatafetcher tagDatafetcher,
      UserMutation userMutation,
      GraphqlJson json) {
    this.objectMapper = json.mapper();
    this.graphQl =
        GraphQL.newGraphQL(
                schema(
                    wiring(
                        articleDatafetcher,
                        articleMutation,
                        commentDatafetcher,
                        commentMutation,
                        meDatafetcher,
                        profileDatafetcher,
                        relationMutation,
                        tagDatafetcher,
                        userMutation)))
            .defaultDataFetcherExceptionHandler(new GraphQLCustomizeExceptionHandler())
            .build();
  }

  /** The /graphql endpoint of the original: every method reads the body the same way. */
  public ApiResult graphql(ApiRequest request) {
    String contentType = request.header("Content-Type");
    String text = requestBody(request, contentType);
    if (text.isEmpty()) {
      return badRequest("Invalid GraphQL request - no request body was provided");
    }
    String query;
    String operationName;
    Map<String, Object> variables;
    if (contentType != null && contentType.startsWith("application/graphql")) {
      query = text;
      operationName = null;
      variables = null;
    } else {
      Map<String, Object> document;
      try {
        document = objectMapper.readValue(text, DOCUMENT_TYPE);
      } catch (JsonProcessingException e) {
        if (e instanceof MismatchedInputException) {
          return badRequest("Invalid query - No content to map to input.");
        }
        String message =
            e.getMessage() == null ? "no details found in the error message" : e.getMessage();
        return badRequest("Invalid query - " + message + ".");
      }
      if (document == null) {
        // The original failed reading a null request the way its transport dereferenced it.
        throw new IllegalStateException("No request body");
      }
      Object queryValue = document.get("query");
      query = queryValue instanceof String ? (String) queryValue : null;
      Object operationValue = document.get("operationName");
      if (operationValue != null) {
        if (!(operationValue instanceof String)) {
          return badRequest("Invalid GraphQL request - operationName must be a String");
        }
        operationName = (String) operationValue;
      } else {
        operationName = null;
      }
      Object variablesValue = document.get("variables");
      if (variablesValue != null && !(variablesValue instanceof Map)) {
        // The original failed the cast of its variables, which its error page answered.
        throw new IllegalStateException("variables must be an object");
      }
      @SuppressWarnings("unchecked")
      Map<String, Object> cast = (Map<String, Object>) variablesValue;
      variables = cast;
    }
    if (query == null || query.isEmpty()) {
      return executionResult(null, List.of(queryIsNullError()), false);
    }
    GraphqlContext context = new GraphqlContext(request.getUser(), request.header("Authorization"));
    ExecutionInput input =
        ExecutionInput.newExecutionInput()
            .query(query)
            .operationName(operationName)
            .variables(variables == null ? new HashMap<>() : variables)
            .context(context)
            .build();
    ExecutionResult result;
    try {
      result = graphQl.execute(input);
    } catch (UnknownOperationException e) {
      // The original's executor answered the unknown operation as a validation error on null data.
      return executionResult(null, List.of(validationError(e.getMessage())), true);
    }
    return executionResult(result.getData(), result.getErrors(), false);
  }

  private graphql.GraphQLError validationError(String message) {
    return new graphql.GraphQLError() {
      @Override
      public String getMessage() {
        return message;
      }

      @Override
      public List<graphql.language.SourceLocation> getLocations() {
        return null;
      }

      @Override
      public graphql.ErrorType getErrorType() {
        return graphql.ErrorType.ValidationError;
      }
    };
  }

  /**
   * The body the original's transport read: a form body arrived as its parameters re-encoded, and
   * only a POST form did — the methods its form filter took over arrived empty.
   */
  private String requestBody(ApiRequest request, String contentType) {
    if (contentType == null || !contentType.startsWith("application/x-www-form-urlencoded")) {
      return request.getBodyText();
    }
    if (!"POST".equals(request.getMethod())) {
      return "";
    }
    StringBuilder reencoded = new StringBuilder();
    for (String pair : request.getBodyText().split("&")) {
      if (pair.isEmpty()) {
        continue;
      }
      int equals = pair.indexOf('=');
      String name = equals < 0 ? pair : pair.substring(0, equals);
      String value = equals < 0 ? "" : pair.substring(equals + 1);
      if (reencoded.length() > 0) {
        reencoded.append('&');
      }
      reencoded
          .append(URLEncoder.encode(formDecode(name), StandardCharsets.UTF_8))
          .append('=')
          .append(URLEncoder.encode(formDecode(value), StandardCharsets.UTF_8));
    }
    return reencoded.toString();
  }

  private static String formDecode(String value) {
    return URLDecoder.decode(value, StandardCharsets.UTF_8);
  }

  private ApiResult badRequest(String message) {
    return ApiResult.raw(400, message.getBytes(StandardCharsets.UTF_8), "application/json");
  }

  private graphql.GraphQLError queryIsNullError() {
    return new GraphQLCustomizeExceptionHandler.TypedError(
        "BAD_REQUEST", "The query is null or empty.", null, null);
  }

  /** Writes the answer the original's transport produced: errors first, then the data. */
  private ApiResult executionResult(
      Object data, List<graphql.GraphQLError> errors, boolean dataPresent) {
    Map<String, Object> response = new LinkedHashMap<>();
    if (!errors.isEmpty()) {
      List<Map<String, Object>> errorList = new ArrayList<>();
      for (graphql.GraphQLError error : errors) {
        errorList.add(error.toSpecification());
      }
      response.put("errors", errorList);
    }
    if (data != null || dataPresent) {
      response.put("data", data);
    }
    byte[] serialized;
    try {
      serialized = objectMapper.writeValueAsBytes(response);
    } catch (JsonProcessingException e) {
      throw new IllegalStateException(e);
    }
    return ApiResult.raw(200, serialized, "application/json");
  }

  private graphql.schema.GraphQLSchema schema(RuntimeWiring wiring) {
    try (InputStream schema = getClass().getResourceAsStream("/schema/schema.graphqls")) {
      String schemaText = new String(schema.readAllBytes(), StandardCharsets.UTF_8);
      TypeDefinitionRegistry registry = new SchemaParser().parse(schemaText);
      return new SchemaGenerator().makeExecutableSchema(registry, wiring);
    } catch (Exception e) {
      throw new IllegalStateException("Could not load the GraphQL schema", e);
    }
  }

  private RuntimeWiring wiring(
      ArticleDatafetcher articleDatafetcher,
      ArticleMutation articleMutation,
      CommentDatafetcher commentDatafetcher,
      CommentMutation commentMutation,
      MeDatafetcher meDatafetcher,
      ProfileDatafetcher profileDatafetcher,
      RelationMutation relationMutation,
      TagDatafetcher tagDatafetcher,
      UserMutation userMutation) {
    return RuntimeWiring.newRuntimeWiring()
        .type(
            "Query",
            builder ->
                builder
                    .dataFetcher("article", articleDatafetcher::findArticleBySlug)
                    .dataFetcher("articles", articleDatafetcher::getArticles)
                    .dataFetcher("feed", articleDatafetcher::getFeed)
                    .dataFetcher("me", meDatafetcher::getMe)
                    .dataFetcher("profile", profileDatafetcher::queryProfile)
                    .dataFetcher("tags", tagDatafetcher::getTags))
        .type(
            "Mutation",
            builder ->
                builder
                    .dataFetcher("createUser", userMutation::createUser)
                    .dataFetcher("login", userMutation::login)
                    .dataFetcher("updateUser", userMutation::updateUser)
                    .dataFetcher("followUser", relationMutation::follow)
                    .dataFetcher("unfollowUser", relationMutation::unfollow)
                    .dataFetcher("createArticle", articleMutation::createArticle)
                    .dataFetcher("updateArticle", articleMutation::updateArticle)
                    .dataFetcher("favoriteArticle", articleMutation::favoriteArticle)
                    .dataFetcher("unfavoriteArticle", articleMutation::unfavoriteArticle)
                    .dataFetcher("deleteArticle", articleMutation::deleteArticle)
                    .dataFetcher("addComment", commentMutation::createComment)
                    .dataFetcher("deleteComment", commentMutation::removeComment))
        .type(
            "Article",
            builder ->
                builder
                    .dataFetcher("author", profileDatafetcher::getAuthor)
                    .dataFetcher("comments", commentDatafetcher::articleComments))
        .type(
            "Comment",
            builder ->
                builder
                    .dataFetcher("article", articleDatafetcher::getCommentArticle)
                    .dataFetcher("author", profileDatafetcher::getCommentAuthor))
        .type("User", builder -> builder.dataFetcher("profile", profileDatafetcher::getUserProfile))
        .type(
            "UserPayload",
            builder -> builder.dataFetcher("user", meDatafetcher::getUserPayloadUser))
        .type(
            "ArticlePayload",
            builder -> builder.dataFetcher("article", articleDatafetcher::getArticle))
        .type(
            "CommentPayload",
            builder -> builder.dataFetcher("comment", commentDatafetcher::getComment))
        .type(
            "Profile",
            builder ->
                builder
                    .dataFetcher("articles", articleDatafetcher::userArticles)
                    .dataFetcher("favorites", articleDatafetcher::userFavorites)
                    .dataFetcher("feed", articleDatafetcher::userFeed))
        .type(
            "UserResult",
            builder ->
                builder.typeResolver(
                    environment ->
                        environment
                            .getSchema()
                            .getObjectType(environment.getObject().getClass().getSimpleName())))
        .build();
  }
}
