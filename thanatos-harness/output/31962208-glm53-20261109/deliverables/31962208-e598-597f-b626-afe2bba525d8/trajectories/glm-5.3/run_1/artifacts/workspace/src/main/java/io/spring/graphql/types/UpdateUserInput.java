package io.spring.graphql.types;

/*
 * The UpdateUserInput of the original's schema, as its code generation wrote it: a mutable value with a
 * no-argument constructor.
 */
public class UpdateUserInput {
  private String username;
  private String email;
  private String password;
  private String bio;
  private String image;

  public UpdateUserInput() {}

  public UpdateUserInput(String username, String email, String password, String bio, String image) {
    this.username = username;
    this.email = email;
    this.password = password;
    this.bio = bio;
    this.image = image;
  }

  public String getUsername() {
    return username;
  }

  public void setUsername(String username) {
    this.username = username;
  }

  public String getEmail() {
    return email;
  }

  public void setEmail(String email) {
    this.email = email;
  }

  public String getPassword() {
    return password;
  }

  public void setPassword(String password) {
    this.password = password;
  }

  public String getBio() {
    return bio;
  }

  public void setBio(String bio) {
    this.bio = bio;
  }

  public String getImage() {
    return image;
  }

  public void setImage(String image) {
    this.image = image;
  }
}
