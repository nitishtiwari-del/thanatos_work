package io.spring.graphql;

import graphql.execution.DataFetcherResult;
import graphql.schema.DataFetchingEnvironment;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.application.UserQueryService;
import io.spring.core.service.JwtService;
import io.spring.core.user.User;
import jakarta.inject.Singleton;

@Singleton
public class MeDatafetcher {
  private final UserQueryService userQueryService;
  private final JwtService jwtService;

  public MeDatafetcher(UserQueryService userQueryService, JwtService jwtService) {
    this.userQueryService = userQueryService;
    this.jwtService = jwtService;
  }

  public DataFetcherResult<io.spring.graphql.types.User> getMe(
      DataFetchingEnvironment environment) {
    GraphqlContext context = GraphqlContext.of(environment);
    if (context.authorization() == null) {
      throw new io.spring.graphql.exception.RequiredHeaderException("Authorization");
    }
    User user = context.currentUser().orElse(null);
    if (user == null) {
      return null;
    }
    io.spring.application.data.UserData userData =
        userQueryService.findById(user.getId()).orElseThrow(ResourceNotFoundException::new);
    String token =
        context.authorization() != null && context.authorization().split(" ").length > 1
            ? context.authorization().split(" ")[1]
            : context.authorization();
    io.spring.graphql.types.User result =
        new io.spring.graphql.types.User(userData.getEmail(), userData.getUsername(), token);
    return DataFetcherResult.<io.spring.graphql.types.User>newResult()
        .data(result)
        .localContext(user)
        .build();
  }

  public DataFetcherResult<io.spring.graphql.types.User> getUserPayloadUser(
      DataFetchingEnvironment environment) {
    User user = environment.getLocalContext();
    io.spring.graphql.types.User result =
        new io.spring.graphql.types.User(
            user.getEmail(), user.getUsername(), jwtService.toToken(user));
    return DataFetcherResult.<io.spring.graphql.types.User>newResult()
        .data(result)
        .localContext(user)
        .build();
  }
}
