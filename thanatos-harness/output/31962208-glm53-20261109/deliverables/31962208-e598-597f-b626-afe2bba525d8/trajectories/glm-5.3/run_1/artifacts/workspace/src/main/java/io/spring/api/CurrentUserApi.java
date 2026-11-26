package io.spring.api;

import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.application.UserQueryService;
import io.spring.application.data.UserData;
import io.spring.application.data.UserWithToken;
import io.spring.application.user.UpdateUserCommand;
import io.spring.application.user.UpdateUserParam;
import io.spring.application.user.UserService;
import io.spring.core.user.User;
import jakarta.inject.Singleton;
import java.util.HashMap;
import java.util.Map;

@Singleton
public class CurrentUserApi {
  private UserQueryService userQueryService;
  private UserService userService;

  public CurrentUserApi(UserQueryService userQueryService, UserService userService) {
    this.userQueryService = userQueryService;
    this.userService = userService;
  }

  public ApiResult currentUser(ApiRequest request) {
    User user = request.getUser();
    UserData userData = userQueryService.findById(user.getId()).get();
    return ApiResult.ok(
        userResponse(new UserWithToken(userData, request.header("Authorization").split(" ")[1])));
  }

  public ApiResult updateProfile(ApiRequest request) {
    User user = request.getUser();
    UpdateUserParam updateUserParam = request.bind(UpdateUserParam.class);
    userService.updateUser(new UpdateUserCommand(user, updateUserParam));
    UserData userData = userQueryService.findById(user.getId()).get();
    return ApiResult.ok(
        userResponse(new UserWithToken(userData, request.header("Authorization").split(" ")[1])));
  }

  private Map<String, Object> userResponse(UserWithToken userWithToken) {
    return new HashMap<String, Object>() {
      {
        put("user", userWithToken);
      }
    };
  }
}
