package io.spring.infrastructure.mybatis;

import java.lang.reflect.InvocationHandler;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.concurrent.Callable;
import org.apache.ibatis.session.SqlSession;
import org.apache.ibatis.session.SqlSessionFactory;

/**
 * Runs every mapper call in its own MyBatis session, like the original's template did, and lets a
 * caller group several calls into one transaction ({@link #inTransaction(Callable)}).
 */
public class MyBatisSessions {

  private final SqlSessionFactory factory;
  private final ThreadLocal<SqlSession> bound = new ThreadLocal<>();

  public MyBatisSessions(SqlSessionFactory factory) {
    this.factory = factory;
  }

  /** A proxy that opens a session per call and joins the transaction bound to this thread. */
  @SuppressWarnings("unchecked")
  public <T> T mapper(final Class<T> type) {
    return (T)
        Proxy.newProxyInstance(
            type.getClassLoader(),
            new Class<?>[] {type},
            new InvocationHandler() {
              @Override
              public Object invoke(Object proxy, Method method, Object[] args) throws Throwable {
                SqlSession session = bound.get();
                boolean ownsSession = session == null;
                if (ownsSession) {
                  session = factory.openSession();
                  bound.set(session);
                }
                try {
                  return method.invoke(session.getMapper(type), args);
                } catch (java.lang.reflect.InvocationTargetException e) {
                  throw e.getCause();
                } finally {
                  if (ownsSession) {
                    bound.remove();
                    session.commit();
                    session.close();
                  }
                }
              }
            });
  }

  /** Runs the work in a single transaction: one commit at the end, rollback on any exception. */
  public <T> T inTransaction(Callable<T> work) {
    if (bound.get() != null) {
      try {
        return work.call();
      } catch (Exception e) {
        throw asRuntime(e);
      }
    }
    SqlSession session = factory.openSession(false);
    bound.set(session);
    try {
      T result = work.call();
      session.commit();
      return result;
    } catch (Exception e) {
      session.rollback();
      throw asRuntime(e);
    } finally {
      bound.remove();
      session.close();
    }
  }

  private RuntimeException asRuntime(Exception e) {
    return e instanceof RuntimeException ? (RuntimeException) e : new RuntimeException(e);
  }
}
