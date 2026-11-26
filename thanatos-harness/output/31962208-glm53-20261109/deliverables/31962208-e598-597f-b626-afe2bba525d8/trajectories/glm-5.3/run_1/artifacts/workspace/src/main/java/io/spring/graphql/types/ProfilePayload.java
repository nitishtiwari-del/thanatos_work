package io.spring.graphql.types;

/** The payload of the profile queries and mutations. */
public class ProfilePayload {
  private final Profile profile;

  public ProfilePayload(Profile profile) {
    this.profile = profile;
  }

  public Profile getProfile() {
    return profile;
  }
}
