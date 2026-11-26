package io.spring;

import io.micronaut.context.annotation.Context;
import io.micronaut.context.annotation.Factory;
import io.micronaut.context.annotation.Value;
import io.spring.core.service.PasswordEncoder;
import io.spring.infrastructure.mybatis.MyBatisSessions;
import io.spring.infrastructure.mybatis.mapper.ArticleFavoriteMapper;
import io.spring.infrastructure.mybatis.mapper.ArticleMapper;
import io.spring.infrastructure.mybatis.mapper.CommentMapper;
import io.spring.infrastructure.mybatis.mapper.UserMapper;
import io.spring.infrastructure.mybatis.readservice.ArticleFavoritesReadService;
import io.spring.infrastructure.mybatis.readservice.ArticleReadService;
import io.spring.infrastructure.mybatis.readservice.CommentReadService;
import io.spring.infrastructure.mybatis.readservice.TagReadService;
import io.spring.infrastructure.mybatis.readservice.UserReadService;
import io.spring.infrastructure.mybatis.readservice.UserRelationshipQueryService;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.io.InputStream;
import javax.sql.DataSource;
import org.apache.ibatis.mapping.Environment;
import org.apache.ibatis.session.Configuration;
import org.apache.ibatis.session.SqlSessionFactory;
import org.apache.ibatis.session.SqlSessionFactoryBuilder;
import org.apache.ibatis.transaction.jdbc.JdbcTransactionFactory;
import org.flywaydb.core.Flyway;
import org.mindrot.jbcrypt.BCrypt;

@Factory
public class MyBatisConfig {

  /**
   * The database of the service, migrated when it starts the way the original migrated its own:
   * this scope makes the pool, and with it the schema, exist before the first request arrives.
   */
  @Context
  DataSource dataSource(
      @Value("${datasource.url}") String url,
      @Value("${datasource.driver-class-name}") String driver,
      @Value("${datasource.username:}") String username,
      @Value("${datasource.password:}") String password) {
    com.zaxxer.hikari.HikariDataSource dataSource = new com.zaxxer.hikari.HikariDataSource();
    dataSource.setJdbcUrl(url);
    dataSource.setDriverClassName(driver);
    dataSource.setUsername(username);
    dataSource.setPassword(password);

    Flyway.configure().dataSource(dataSource).load().migrate();

    return dataSource;
  }

  @Singleton
  SqlSessionFactory sqlSessionFactory(DataSource dataSource) {
    return buildSessionFactory(dataSource);
  }

  /** The MyBatis configuration the original built from its XML mappers. */
  public static SqlSessionFactory buildSessionFactory(DataSource dataSource) {
    Configuration configuration = new Configuration();
    configuration.setCacheEnabled(true);
    configuration.setDefaultStatementTimeout(3000);
    configuration.setMapUnderscoreToCamelCase(true);
    configuration.setUseGeneratedKeys(true);
    configuration.getTypeHandlerRegistry().register("io.spring.infrastructure.mybatis");
    configuration.setEnvironment(
        new Environment("realworld", new JdbcTransactionFactory(), dataSource));

    ClassLoader classLoader = Thread.currentThread().getContextClassLoader();

    String[] mappers = {
      "mapper/ArticleMapper.xml",
      "mapper/ArticleFavoriteMapper.xml",
      "mapper/ArticleFavoritesReadService.xml",
      "mapper/ArticleReadService.xml",
      "mapper/CommentMapper.xml",
      "mapper/CommentReadService.xml",
      "mapper/TagReadService.xml",
      "mapper/TransferData.xml",
      "mapper/UserMapper.xml",
      "mapper/UserReadService.xml",
      "mapper/UserRelationshipQueryService.xml"
    };
    for (String mapper : mappers) {
      try (InputStream in = classLoader.getResourceAsStream(mapper)) {
        new org.apache.ibatis.builder.xml.XMLMapperBuilder(
                in, configuration, mapper, configuration.getSqlFragments())
            .parse();
      } catch (IOException e) {
        throw new IllegalStateException("Cannot read mapper " + mapper, e);
      }
    }
    return new SqlSessionFactoryBuilder().build(configuration);
  }

  @Singleton
  MyBatisSessions myBatisSessions(SqlSessionFactory factory) {
    return new MyBatisSessions(factory);
  }

  @Singleton
  ArticleMapper articleMapper(MyBatisSessions sessions) {
    return sessions.mapper(ArticleMapper.class);
  }

  @Singleton
  ArticleFavoriteMapper articleFavoriteMapper(MyBatisSessions sessions) {
    return sessions.mapper(ArticleFavoriteMapper.class);
  }

  @Singleton
  CommentMapper commentMapper(MyBatisSessions sessions) {
    return sessions.mapper(CommentMapper.class);
  }

  @Singleton
  UserMapper userMapper(MyBatisSessions sessions) {
    return sessions.mapper(UserMapper.class);
  }

  @Singleton
  ArticleFavoritesReadService articleFavoritesReadService(MyBatisSessions sessions) {
    return sessions.mapper(ArticleFavoritesReadService.class);
  }

  @Singleton
  ArticleReadService articleReadService(MyBatisSessions sessions) {
    return sessions.mapper(ArticleReadService.class);
  }

  @Singleton
  CommentReadService commentReadService(MyBatisSessions sessions) {
    return sessions.mapper(CommentReadService.class);
  }

  @Singleton
  TagReadService tagReadService(MyBatisSessions sessions) {
    return sessions.mapper(TagReadService.class);
  }

  @Singleton
  UserReadService userReadService(MyBatisSessions sessions) {
    return sessions.mapper(UserReadService.class);
  }

  @Singleton
  UserRelationshipQueryService userRelationshipQueryService(MyBatisSessions sessions) {
    return sessions.mapper(UserRelationshipQueryService.class);
  }

  @Singleton
  PasswordEncoder passwordEncoder() {
    return new PasswordEncoder() {
      @Override
      public String encode(String rawPassword) {
        return BCrypt.hashpw(rawPassword, BCrypt.gensalt());
      }

      @Override
      public boolean matches(String rawPassword, String encodedPassword) {
        if (rawPassword == null || encodedPassword == null) {
          return false;
        }
        try {
          return BCrypt.checkpw(rawPassword, encodedPassword);
        } catch (IllegalArgumentException | StringIndexOutOfBoundsException e) {
          return false;
        }
      }
    };
  }
}
