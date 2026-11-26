# otp: One Time Password utilities for Java

[![Build Status](https://travis-ci.org/pquerna/otp.svg?branch=master)](https://travis-ci.org/pquerna/otp)

One Time Passwords (OTPs) are a mechanism to improve security over passwords alone. When a Time-based OTP (TOTP) is
stored on a user's phone, and combined with something the user knows (a password), you have an easy on-ramp to
[Multi-factor authentication](http://en.wikipedia.org/wiki/Multi-factor_authentication) without adding a dependency on
a SMS provider. This password and TOTP combination is used by many popular websites including Google, GitHub, Facebook,
Salesforce and many others.

This `otp` library enables you to easily add TOTPs to your own application, increasing your user's security against
mass-password breaches and malware.

Because TOTP is standardized and widely deployed, there are many
[mobile clients and software implementations](http://en.wikipedia.org/wiki/Time-based_One-time_Password_Algorithm#Client_implementations).

## `otp` Supports:

* Generating QR Code images for easy user enrollment.
* Time-based One-time Password Algorithm (TOTP) (RFC 6238): Time based OTP, the most commonly used method.
* HMAC-based One-time Password Algorithm (HOTP) (RFC 4226): Counter based OTP, which TOTP is based upon.
* Generation and Validation of codes for either algorithm.

## Maven coordinates

```xml
<dependency>
  <groupId>com.github.pquerna</groupId>
  <artifactId>otp</artifactId>
  <version>1.0.0</version>
</dependency>
```

The library requires Java 17 or later. It renders its QR code images itself, byte for byte as the original
Go library did; [ZXing](https://github.com/zxing/zxing) (`com.google.zxing:core`) is a compile-time
dependency and is handy for reading the images back, as the tests show.

## Java usage

The package `com.github.pquerna.otp` implements both HOTP and TOTP based one time passcodes in a Google Authenticator
compatible manner. To enroll a user, generate a key with the `Totp.generate` method:

```java
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.totp.Totp;

Key key = Totp.generate(new Totp.GenerateOpts()
        .issuer("Example.com")
        .accountName("alice@example.com"));

// Convert the TOTP key into a QR code encoded as a PNG image.
java.awt.image.BufferedImage image = key.image(200, 200);
javax.imageio.ImageIO.write(image, "png", new java.io.File("qr-code.png"));

// display the QR code to the user.
System.out.println("Secret: " + key.secret());
```

Validating a TOTP passcode is very easy, just prompt the user for a passcode and retrieve the associated user's
previously stored secret:

```java
import com.github.pquerna.otp.totp.Totp;

String passcode = promptForPasscode();
String secret = getSecret("alice@example.com");

boolean valid = Totp.validate(passcode, secret);

if (valid) {
    // Success! continue login process.
}
```

If you need to store the secret persistently, it is recommended to store the secret in an encrypted field in your
datastore. Due to how TOTP works, it is not possible to store a hash for the secret value like you would a password.

For counter based (HOTP) passcodes, use `com.github.pquerna.otp.hotp.Hotp` in the same way:

```java
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.hotp.Hotp;

Key key = Hotp.generate(new Hotp.GenerateOpts()
        .issuer("Example.com")
        .accountName("alice@example.com"));

String passcode = Hotp.generateCode(key.secret(), 1L);

boolean valid = Hotp.validate(passcode, 1L, key.secret());
```

Both `Hotp.generateCodeCustom`/`Totp.generateCodeCustom` and `Hotp.validateCustom`/`Totp.validateCustom` accept an
options object for custom parameters, such as the digest (`Algorithm`), the number of `Digits`, the `Encoder`
(the default or Steam Guard's) and, for TOTP, the period and skew.

## Implementing TOTP in your application:

### User Enrollment

For an example of a working enrollment work flow, [GitHub has documented theirs](https://help.github.com/articles/configuring-two-factor-authentication-via-a-totp-mobile-app/),
but the basics are:

1. Generate new TOTP Key for a User. `Key key = Totp.generate(...)`.
1. Display the Key's Secret and QR-Code for the User. `key.secret()` and `key.image(...)`.
1. Test that the user can successfully use their TOTP. `Totp.validate(...)`.
1. Store TOTP Secret for the User in your backend. `key.secret()`
1. Provide the user with "recovery codes". (See Recovery Codes below)

### Code Generation

* In either TOTP or HOTP cases, use the `generateCode` function and a counter or a `java.time.Instant` to generate a
  valid code compatible with most implementations.
* For uncommon or custom settings, or to catch unlikely errors, use `generateCodeCustom` in either class.

### Validation

1. Prompt and validate User's password as normal.
1. If the user has TOTP enabled, prompt for TOTP passcode.
1. Retrieve the User's TOTP Secret from your backend.
1. Validate the user's passcode. `Totp.validate(...)`.

### Recovery Codes

When a user loses access to their TOTP device, they would no longer have access to their account. Since TOTPs are often
configured on mobile devices that can be lost, stolen or damaged, this is a common problem. For this reason many
providers give their users "backup codes" or "recovery codes". These are a set of one time use codes that can be used
instead of the TOTP. These can simply be randomly generated strings that you store in your backend.
[Github's documentation provides an overview of the user experience](https://help.github.com/articles/downloading-your-two-factor-authentication-recovery-codes/).

## Improvements, bugs, adding feature, etc:

Please [open issues in Github](https://github.com/pquerna/otp/issues) for ideas, bugs, and general thoughts.
Pull requests are of course preferred :)

## License

`otp` is licensed under the [Apache License, Version 2.0](./LICENSE)
