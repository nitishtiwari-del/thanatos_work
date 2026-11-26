# otp: One Time Password utilities Java

# Why One Time Passwords?

One Time Passwords (OTPs) are an mechanism to  improve security over passwords alone. When a Time-based OTP (TOTP) is stored on a user's phone, and combined with something the user knows (Password), you have an easy on-ramp to [Multi-factor authentication](http://en.wikipedia.org/wiki/Multi-factor_authentication) without adding a dependency on a SMS provider.  This Password and TOTP combination is used by many popular websites including Google, GitHub, Facebook, Salesforce and many others.

The `otp` library enables you to easily add TOTPs to your own application, increasing your user's security against mass-password breaches and malware.

Because TOTP is standardized and widely deployed, there are many [mobile clients and software implementations](http://en.wikipedia.org/wiki/Time-based_One-time_Password_Algorithm#Client_implementations).

## `otp` Supports:

* Generating QR Code images for easy user enrollment.
* Time-based One-time Password Algorithm (TOTP) (RFC 6238): Time based OTP, the most commonly used method.
* HMAC-based One-time Password Algorithm (HOTP) (RFC 4226): Counter based OTP, which TOTP is based upon.
* Generation and Validation of codes for either algorithm.

## Adding `otp` to your build:

The library is built with Maven and needs Java 17 or later.

```xml
<dependency>
  <groupId>com.github.pquerna</groupId>
  <artifactId>otp</artifactId>
  <version>1.0.0-SNAPSHOT</version>
</dependency>
```

## Implementing TOTP in your application:

### User Enrollment

For an example of a working enrollment work flow, [GitHub has documented theirs](https://help.github.com/articles/configuring-two-factor-authentication-via-a-totp-mobile-app/
),  but the basics are:

1. Generate new TOTP Key for a User. `Key key = Totp.generate(...);`
1. Display the Key's Secret and QR-Code for the User. `key.secret()` and `key.image(...)`.
1. Test that the user can successfully use their TOTP. `Totp.validate(...)`.
1. Store TOTP Secret for the User in your backend. `key.secret()`
1. Provide the user with "recovery codes". (See Recovery Codes bellow)

```java
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.totp.Totp;

import javax.imageio.ImageIO;
import java.io.ByteArrayOutputStream;

Key key = Totp.generate(new Totp.GenerateOpts()
        .issuer("Example.com")
        .accountName("alice@example.com"));

// Convert TOTP key into a QR code encoded as a PNG image.
ByteArrayOutputStream buf = new ByteArrayOutputStream();
ImageIO.write(key.image(200, 200), "png", buf);

// display the QR code to the user.
display(buf.toByteArray());

// Now Validate that the user's successfully added the passcode.
String passcode = promptForPasscode();
if (Totp.validate(passcode, key.secret())) {
    // User successfully used their TOTP, save it to your backend!
    storeSecret("alice@example.com", key.secret());
}
```

### Code Generation

* In either TOTP or HOTP cases, use the `generateCode` method and a counter or
  an `Instant` to generate a valid code compatible with most implementations.
* For uncommon or custom settings, or to catch unlikely errors, use `generateCodeCustom`
  in either package.

### Validation

1. Prompt and validate User's password as normal.
1. If the user has TOTP enabled, prompt for TOTP passcode.
1. Retrieve the User's TOTP Secret from your backend.
1. Validate the user's passcode. `Totp.validate(...)`

```java
String passcode = promptForPasscode();
String secret = getSecret("alice@example.com");

if (Totp.validate(passcode, secret)) {
    // Success! continue login process.
}
```

### Recovery Codes

When a user loses access to their TOTP device, they would no longer have access to their account.  Because TOTPs are often configured on mobile devices that can be lost, stolen or damaged, this is a common problem. For this reason many providers give their users "backup codes" or "recovery codes".  These are a set of one time use codes that can be used instead of the TOTP.  These can simply be randomly generated strings that you store in your backend.  [Github's documentation provides an overview of the user experience](
https://help.github.com/articles/downloading-your-two-factor-authentication-recovery-codes/).

## Example program

`com.github.pquerna.otp.example.Example` enrolls a user, writes the QR code of
the new key to `qr-code.png` in the working directory and validates the
passcode they type in:

```sh
mvn -q package
java -cp target/classes:path/to/zxing-core-3.5.3.jar \
    com.github.pquerna.otp.example.Example
```

## Building and testing

```sh
mvn package
mvn test
```

## Improvements, bugs, adding feature, etc:

Please [open issues in Github](https://github.com/pquerna/otp/issues) for ideas, bugs, and general thoughts.  Pull requests are of course preferred :)

## License

`otp` is licensed under the [Apache License, Version 2.0](./LICENSE)
