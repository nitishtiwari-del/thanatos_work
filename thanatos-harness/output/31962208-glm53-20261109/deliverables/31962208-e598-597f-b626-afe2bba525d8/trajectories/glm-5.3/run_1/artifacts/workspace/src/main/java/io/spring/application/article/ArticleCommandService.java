package io.spring.application.article;

import io.spring.application.MethodValidator;
import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.core.user.User;
import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import javax.validation.Valid;

@Singleton
public class ArticleCommandService {

  private final ArticleRepository articleRepository;
  private final MethodValidator methodValidator;

  @Inject
  public ArticleCommandService(
      ArticleRepository articleRepository, MethodValidator methodValidator) {
    this.articleRepository = articleRepository;
    this.methodValidator = methodValidator;
  }

  public Article createArticle(@Valid NewArticleParam newArticleParam, User creator) {
    methodValidator.validate(this, "createArticle", newArticleParam, creator);
    Article article =
        new Article(
            newArticleParam.getTitle(),
            newArticleParam.getDescription(),
            newArticleParam.getBody(),
            newArticleParam.getTagList(),
            creator.getId());
    articleRepository.save(article);
    return article;
  }

  public Article updateArticle(Article article, @Valid UpdateArticleParam updateArticleParam) {
    methodValidator.validate(this, "updateArticle", article, updateArticleParam);
    article.update(
        updateArticleParam.getTitle(),
        updateArticleParam.getDescription(),
        updateArticleParam.getBody());
    articleRepository.save(article);
    return article;
  }
}
