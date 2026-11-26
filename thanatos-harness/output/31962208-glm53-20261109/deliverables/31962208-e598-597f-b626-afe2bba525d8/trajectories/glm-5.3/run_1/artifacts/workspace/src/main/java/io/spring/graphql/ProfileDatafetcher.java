package io.spring.graphql;

import graphql.schema.DataFetchingEnvironment;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.application.ProfileQueryService;
import io.spring.application.data.ArticleData;
import io.spring.application.data.CommentData;
import io.spring.application.data.ProfileData;
import io.spring.core.user.User;
import io.spring.graphql.types.ProfilePayload;
import jakarta.inject.Singleton;
import java.util.Map;

@Singleton
public class ProfileDatafetcher {
  private final ProfileQueryService profileQueryService;

  public ProfileDatafetcher(ProfileQueryService profileQueryService) {
    this.profileQueryService = profileQueryService;
  }

  public io.spring.graphql.types.Profile getUserProfile(DataFetchingEnvironment environment) {
    User user = environment.getLocalContext();
    return queryProfile(environment, user.getUsername());
  }

  public io.spring.graphql.types.Profile getAuthor(DataFetchingEnvironment environment) {
    Map<String, ArticleData> map = environment.getLocalContext();
    io.spring.graphql.types.Article article = environment.getSource();
    return queryProfile(environment, map.get(article.getSlug()).getProfileData().getUsername());
  }

  public io.spring.graphql.types.Profile getCommentAuthor(DataFetchingEnvironment environment) {
    io.spring.graphql.types.Comment comment = environment.getSource();
    Map<String, CommentData> map = environment.getLocalContext();
    return queryProfile(environment, map.get(comment.getId()).getProfileData().getUsername());
  }

  public ProfilePayload queryProfile(DataFetchingEnvironment environment) {
    io.spring.graphql.types.Profile profile =
        queryProfile(environment, environment.getArgument("username"));
    return new ProfilePayload(profile);
  }

  private io.spring.graphql.types.Profile queryProfile(
      DataFetchingEnvironment environment, String username) {
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    ProfileData profileData =
        profileQueryService
            .findByUsername(username, current)
            .orElseThrow(ResourceNotFoundException::new);
    return new io.spring.graphql.types.Profile(
        profileData.getUsername(),
        profileData.getBio(),
        profileData.getImage(),
        profileData.isFollowing());
  }
}
