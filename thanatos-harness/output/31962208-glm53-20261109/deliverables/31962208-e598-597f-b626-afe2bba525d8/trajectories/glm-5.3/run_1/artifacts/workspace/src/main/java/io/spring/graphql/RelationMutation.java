package io.spring.graphql;

import graphql.schema.DataFetchingEnvironment;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.application.ProfileQueryService;
import io.spring.application.data.ProfileData;
import io.spring.core.user.FollowRelation;
import io.spring.core.user.User;
import io.spring.core.user.UserRepository;
import io.spring.graphql.types.ProfilePayload;
import jakarta.inject.Singleton;

@Singleton
public class RelationMutation {
  private final UserRepository userRepository;
  private final ProfileQueryService profileQueryService;

  public RelationMutation(UserRepository userRepository, ProfileQueryService profileQueryService) {
    this.userRepository = userRepository;
    this.profileQueryService = profileQueryService;
  }

  public ProfilePayload follow(DataFetchingEnvironment environment) {
    String username = environment.getArgument("username");
    User user =
        GraphqlContext.of(environment)
            .currentUser()
            .orElseThrow(io.spring.graphql.exception.AuthenticationException::new);
    return userRepository
        .findByUsername(username)
        .map(
            target -> {
              FollowRelation followRelation = new FollowRelation(user.getId(), target.getId());
              userRepository.saveRelation(followRelation);
              return new ProfilePayload(buildProfile(username, user));
            })
        .orElseThrow(ResourceNotFoundException::new);
  }

  public ProfilePayload unfollow(DataFetchingEnvironment environment) {
    String username = environment.getArgument("username");
    User user =
        GraphqlContext.of(environment)
            .currentUser()
            .orElseThrow(io.spring.graphql.exception.AuthenticationException::new);
    User target =
        userRepository.findByUsername(username).orElseThrow(ResourceNotFoundException::new);
    return userRepository
        .findRelation(user.getId(), target.getId())
        .map(
            relation -> {
              userRepository.removeRelation(relation);
              return new ProfilePayload(buildProfile(username, user));
            })
        .orElseThrow(ResourceNotFoundException::new);
  }

  private io.spring.graphql.types.Profile buildProfile(String username, User current) {
    ProfileData profileData = profileQueryService.findByUsername(username, current).get();
    return new io.spring.graphql.types.Profile(
        profileData.getUsername(),
        profileData.getBio(),
        profileData.getImage(),
        profileData.isFollowing());
  }
}
