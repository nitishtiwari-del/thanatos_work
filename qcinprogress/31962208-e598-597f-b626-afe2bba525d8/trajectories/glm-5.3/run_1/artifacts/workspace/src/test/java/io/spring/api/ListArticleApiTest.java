package io.spring.api;

import static io.restassured.RestAssured.given;
import static io.spring.TestHelper.articleDataFixture;
import static java.util.Arrays.asList;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

import io.micronaut.runtime.server.EmbeddedServer;
import io.micronaut.test.annotation.MockBean;
import io.micronaut.test.extensions.junit5.annotation.MicronautTest;
import io.spring.application.ArticleQueryService;
import io.spring.application.Page;
import io.spring.application.article.ArticleCommandService;
import io.spring.application.data.ArticleDataList;
import io.spring.core.article.ArticleRepository;
import io.spring.core.service.JwtService;
import io.spring.core.user.UserRepository;
import io.spring.infrastructure.mybatis.readservice.UserReadService;
import jakarta.inject.Inject;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;

@MicronautTest
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
public class ListArticleApiTest extends TestWithCurrentUser {
  @Inject protected EmbeddedServer server;

  private final ArticleRepository articleRepository = mock(ArticleRepository.class);

  private final ArticleQueryService articleQueryService = mock(ArticleQueryService.class);

  private final ArticleCommandService articleCommandService = mock(ArticleCommandService.class);

  @Override
  @BeforeEach
  public void setUp() throws Exception {
    super.setUp();
  }

  @Test
  public void should_get_default_article_list() throws Exception {
    ArticleDataList articleDataList =
        new ArticleDataList(
            asList(articleDataFixture("1", user), articleDataFixture("2", user)), 2);
    when(articleQueryService.findRecentArticles(
            eq(null), eq(null), eq(null), eq(new Page(0, 20)), eq(null)))
        .thenReturn(articleDataList);
    given().when().get("/articles").prettyPeek().then().statusCode(200);
  }

  @Test
  public void should_get_feeds_401_without_login() throws Exception {
    given().when().get("/articles/feed").prettyPeek().then().statusCode(401);
  }

  @Test
  public void should_get_feeds_success() throws Exception {
    ArticleDataList articleDataList =
        new ArticleDataList(
            asList(articleDataFixture("1", user), articleDataFixture("2", user)), 2);
    when(articleQueryService.findUserFeed(eq(user), eq(new Page(0, 20))))
        .thenReturn(articleDataList);

    given()
        .header("Authorization", "Token " + token)
        .when()
        .get("/articles/feed")
        .prettyPeek()
        .then()
        .statusCode(200);
  }

  @MockBean(ArticleRepository.class)
  ArticleRepository articleRepository() {
    return articleRepository;
  }

  @MockBean(ArticleQueryService.class)
  ArticleQueryService articleQueryService() {
    return articleQueryService;
  }

  @MockBean(ArticleCommandService.class)
  ArticleCommandService articleCommandService() {
    return articleCommandService;
  }

  @MockBean(UserRepository.class)
  UserRepository userRepository() {
    return userRepository;
  }

  @MockBean(UserReadService.class)
  UserReadService userReadService() {
    return userReadService;
  }

  @MockBean(JwtService.class)
  JwtService jwtService() {
    return jwtService;
  }
}
