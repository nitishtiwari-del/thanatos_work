package io.spring.infrastructure;

import io.spring.MyBatisConfig;
import io.spring.infrastructure.mybatis.MyBatisSessions;
import java.io.PrintWriter;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.SQLException;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.logging.Logger;
import javax.sql.DataSource;
import org.apache.ibatis.session.SqlSessionFactory;
import org.flywaydb.core.Flyway;
import org.junit.jupiter.api.BeforeEach;

/**
 * The migrated database the original's database slice ran on: an in-memory SQLite database the
 * tests share through its name, migrated by Flyway the way the service migrates its own.
 */
public abstract class DbTestBase {

  private static final AtomicInteger DATABASES = new AtomicInteger();

  private Connection keepAlive;
  protected MyBatisSessions sessions;

  @BeforeEach
  public void setUpDatabase() throws SQLException {
    String name = "testdb" + DATABASES.incrementAndGet();
    String url = "jdbc:sqlite:file:" + name + "?mode=memory&cache=shared";
    keepAlive = DriverManager.getConnection(url);
    DataSource dataSource = new SingleUrlDataSource(url);
    Flyway.configure().dataSource(dataSource).load().migrate();
    SqlSessionFactory factory = MyBatisConfig.buildSessionFactory(dataSource);
    sessions = new MyBatisSessions(factory);
  }

  /** A tiny data source over one JDBC url, for the tests only. */
  private static final class SingleUrlDataSource implements DataSource {

    private final String url;

    private SingleUrlDataSource(String url) {
      this.url = url;
    }

    @Override
    public Connection getConnection() throws SQLException {
      return DriverManager.getConnection(url);
    }

    @Override
    public Connection getConnection(String username, String password) throws SQLException {
      return getConnection();
    }

    @Override
    public <T> T unwrap(Class<T> iface) throws SQLException {
      throw new SQLException("Not a wrapper");
    }

    @Override
    public boolean isWrapperFor(Class<?> iface) {
      return false;
    }

    @Override
    public PrintWriter getLogWriter() {
      return null;
    }

    @Override
    public void setLogWriter(PrintWriter out) {}

    @Override
    public void setLoginTimeout(int seconds) {}

    @Override
    public int getLoginTimeout() {
      return 0;
    }

    @Override
    public Logger getParentLogger() {
      return null;
    }
  }
}
