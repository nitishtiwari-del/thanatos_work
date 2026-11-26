---
name: Bug report
about: Create a report to help us improve
title: ''
labels: ''
assignees: ''

---

**Describe the bug**
A clear and concise description of what the bug is.

**To Reproduce**

Write a **runnable** JUnit test, or a request for the `yup` command, that shows the problem:

```java
@Test
void showsTheProblem() {
  assertEquals("5", Yup.string().cast(5.0, null));
}
```

> NOTE: if you do not provide a runnable reproduction the chances of getting feedback are
> significantly lower

**Expected behavior**
A clear and concise description of what you expected to happen.

**Platform (please complete the following information):**
 - JDK vendor and version [e.g. Temurin 21.0.1]
 - yup version [e.g. 1.7.0]

**Additional context**
Add any other context about the problem here.
