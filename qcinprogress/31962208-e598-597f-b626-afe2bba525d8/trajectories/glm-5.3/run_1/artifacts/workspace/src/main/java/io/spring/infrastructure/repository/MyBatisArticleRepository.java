package io.spring.infrastructure.repository;

import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.core.article.Tag;
import io.spring.infrastructure.mybatis.MyBatisSessions;
import io.spring.infrastructure.mybatis.mapper.ArticleMapper;
import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.util.Optional;

@Singleton
public class MyBatisArticleRepository implements ArticleRepository {
  private ArticleMapper articleMapper;
  private MyBatisSessions sessions;

  @Inject
  public MyBatisArticleRepository(ArticleMapper articleMapper, MyBatisSessions sessions) {
    this.articleMapper = articleMapper;
    this.sessions = sessions;
  }

  @Override
  public void save(Article article) {
    sessions.inTransaction(
        () -> {
          if (articleMapper.findById(article.getId()) == null) {
            createNew(article);
          } else {
            articleMapper.update(article);
          }
          return null;
        });
  }

  private void createNew(Article article) {
    for (Tag tag : article.getTags()) {
      Tag targetTag =
          Optional.ofNullable(articleMapper.findTag(tag.getName()))
              .orElseGet(
                  () -> {
                    articleMapper.insertTag(tag);
                    return tag;
                  });
      articleMapper.insertArticleTagRelation(article.getId(), targetTag.getId());
    }
    articleMapper.insert(article);
  }

  @Override
  public Optional<Article> findById(String id) {
    return Optional.ofNullable(articleMapper.findById(id));
  }

  @Override
  public Optional<Article> findBySlug(String slug) {
    return Optional.ofNullable(articleMapper.findBySlug(slug));
  }

  @Override
  public void remove(Article article) {
    articleMapper.delete(article.getId());
  }
}
