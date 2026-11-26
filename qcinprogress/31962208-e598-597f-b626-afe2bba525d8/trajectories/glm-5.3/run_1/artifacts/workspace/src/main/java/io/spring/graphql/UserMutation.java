package io.spring.graphql;

import graphql.execution.DataFetcherResult;
import graphql.schema.DataFetchingEnvironment;
import io.spring.api.exception.InvalidAuthenticationException;
import io.spring.application.user.RegisterParam;
import io.spring.application.user.UpdateUserCommand;
import io.spring.application.user.UpdateUserParam;
import io.spring.application.user.UserService;
import io.spring.core.service.PasswordEncoder;
import io.spring.core.user.User;
import io.spring.core.user.UserRepository;
import io.spring.graphql.exception.GraphQLCustomizeExceptionHandler;
import io.spring.graphql.types.CreateUserInput;
import io.spring.graphql.types.UpdateUserInput;
import io.spring.graphql.types.UserPayload;
import io.spring.graphql.types.UserResult;
import jakarta.inject.Singleton;
import java.util.Optional;
import javax.validation.ConstraintViolationException;

@Singleton
public class UserMutation {
  private final UserRepository userRepository;
  private final PasswordEncoder encryptService;
  private final UserService userService;
  private final GraphqlInputs inputs;

  public UserMutation(
      UserRepository userRepository,
      PasswordEncoder encryptService,
      UserService userService,
      GraphqlInputs inputs) {
    this.userRepository = userRepository;
    this.encryptService = encryptService;
    this.userService = userService;
    this.inputs = inputs;
  }

  public DataFetcherResult<UserResult> createUser(DataFetchingEnvironment environment) {
    CreateUserInput input = inputs.get(environment, "input", CreateUserInput.class);
    RegisterParam registerParam =
        new RegisterParam(input.getEmail(), input.getUsername(), input.getPassword());
    User user;
    try {
      user = userService.createUser(registerParam);
    } catch (ConstraintViolationException exception) {
      return DataFetcherResult.<UserResult>newResult()
          .data(GraphQLCustomizeExceptionHandler.getErrorsAsData(exception))
          .build();
    }
    return DataFetcherResult.<UserResult>newResult()
        .data(new UserPayload(null))
        .localContext(user)
        .build();
  }

  public DataFetcherResult<UserPayload> login(DataFetchingEnvironment environment) {
    String email = environment.getArgument("email");
    String password = environment.getArgument("password");
    Optional<User> optional = userRepository.findByEmail(email);
    if (optional.isPresent() && encryptService.matches(password, optional.get().getPassword())) {
      return DataFetcherResult.<UserPayload>newResult()
          .data(new UserPayload(null))
          .localContext(optional.get())
          .build();
    } else {
      throw new InvalidAuthenticationException();
    }
  }

  public DataFetcherResult<UserPayload> updateUser(DataFetchingEnvironment environment) {
    User currentUser = GraphqlContext.of(environment).currentUser().orElse(null);
    if (currentUser == null) {
      return null;
    }
    UpdateUserInput updateUserInput = inputs.get(environment, "changes", UpdateUserInput.class);
    UpdateUserParam param =
        new UpdateUserParam(
            updateUserInput.getEmail(),
            updateUserInput.getPassword(),
            updateUserInput.getUsername(),
            updateUserInput.getBio(),
            updateUserInput.getImage());
    userService.updateUser(new UpdateUserCommand(currentUser, param));
    return DataFetcherResult.<UserPayload>newResult()
        .data(new UserPayload(null))
        .localContext(currentUser)
        .build();
  }
}
