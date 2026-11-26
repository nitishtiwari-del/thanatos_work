package io.spring.core.service;

/** Hashes and verifies user passwords. */
public interface PasswordEncoder {

  String encode(String rawPassword);

  boolean matches(String rawPassword, String encodedPassword);
}
