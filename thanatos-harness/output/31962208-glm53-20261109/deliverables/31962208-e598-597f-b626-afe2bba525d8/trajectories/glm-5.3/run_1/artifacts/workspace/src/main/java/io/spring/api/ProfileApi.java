package io.spring.api;

import io.spring.api.exception.ResourceNotFoundException;
import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.application.ProfileQueryService;
import io.spring.core.user.FollowRelation;
import io.spring.core.user.User;
import io.spring.core.user.UserRepository;
import jakarta.inject.Singleton;
import java.util.HashMap;
import java.util.Optional;

@Singleton
public class ProfileApi {
  private ProfileQueryService profileQueryService;
  private UserRepository userRepository;

  public ProfileApi(ProfileQueryService profileQueryService, UserRepository userRepository) {
    this.profileQueryService = profileQueryService;
    this.userRepository = userRepository;
  }

  public ApiResult getProfile(ApiRequest request) {
    return profileQueryService
        .findByUsername(request.pathVariable("username"), request.getUser())
        .map(this::profileResponse)
        .orElseThrow(ResourceNotFoundException::new);
  }

  public ApiResult follow(ApiRequest request) {
    User user = request.getUser();
    String username = request.pathVariable("username");
    return userRepository
        .findByUsername(username)
        .map(
            target -> {
              FollowRelation followRelation = new FollowRelation(user.getId(), target.getId());
              userRepository.saveRelation(followRelation);
              return profileResponse(profileQueryService.findByUsername(username, user).get());
            })
        .orElseThrow(ResourceNotFoundException::new);
  }

  public ApiResult unfollow(ApiRequest request) {
    User user = request.getUser();
    String username = request.pathVariable("username");
    Optional<User> userOptional = userRepository.findByUsername(username);
    if (userOptional.isPresent()) {
      User target = userOptional.get();
      return userRepository
          .findRelation(user.getId(), target.getId())
          .map(
              relation -> {
                userRepository.removeRelation(relation);
                return profileResponse(profileQueryService.findByUsername(username, user).get());
              })
          .orElseThrow(ResourceNotFoundException::new);
    } else {
      throw new ResourceNotFoundException();
    }
  }

  private ApiResult profileResponse(io.spring.application.data.ProfileData profile) {
    return ApiResult.ok(
        new HashMap<String, Object>() {
          {
            put("profile", profile);
          }
        });
  }
}
