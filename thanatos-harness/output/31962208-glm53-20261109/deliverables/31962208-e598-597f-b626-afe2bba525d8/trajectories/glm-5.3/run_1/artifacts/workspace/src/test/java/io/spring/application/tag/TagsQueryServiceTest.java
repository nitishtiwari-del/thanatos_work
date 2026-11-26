package io.spring.application.tag;

import io.spring.application.TagsQueryService;
import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.infrastructure.DbTestBase;
import io.spring.infrastructure.mybatis.mapper.ArticleMapper;
import io.spring.infrastructure.mybatis.readservice.TagReadService;
import io.spring.infrastructure.repository.MyBatisArticleRepository;
import java.util.Arrays;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

public class TagsQueryServiceTest extends DbTestBase {
  private TagsQueryService tagsQueryService;

  private ArticleRepository articleRepository;

  @BeforeEach
  public void setUp() {
    articleRepository =
        new MyBatisArticleRepository(sessions.mapper(ArticleMapper.class), sessions);
    tagsQueryService = new TagsQueryService(sessions.mapper(TagReadService.class));
  }

  @Test
  public void should_get_all_tags() {
    articleRepository.save(new Article("test", "test", "test", Arrays.asList("java"), "123"));
    Assertions.assertTrue(tagsQueryService.allTags().contains("java"));
  }
}
