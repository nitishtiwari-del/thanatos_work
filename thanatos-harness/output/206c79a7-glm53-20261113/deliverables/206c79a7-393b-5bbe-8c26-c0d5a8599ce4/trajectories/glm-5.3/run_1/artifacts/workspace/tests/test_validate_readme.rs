use validate_readme::{
    classify_exception, classify_status, normalize_url, validate_churn, validate_text, LinkError,
    Severity, Validation,
};

const VALID: &str = "# List\n\n### Books\n\n- [A Book](https://example.com/book): A useful book.\n";

fn errors_of(text: &str) -> Vec<String> {
    validate_text(text).errors
}

#[test]
fn valid_resource() {
    let Validation { resources, errors, warnings } = validate_text(VALID);
    assert_eq!(1, resources.len());
    assert!(errors.is_empty());
    assert!(warnings.is_empty());
}

#[test]
fn malformed_resource() {
    let errors = errors_of("### Books\n\n- [A Book](http://example.com): No TLS.\n");
    assert!(errors[0].contains("malformed resource entry"));
}

#[test]
fn duplicate_title_and_normalized_url() {
    let text = "### Books\n\n- [A Book](https://EXAMPLE.com/book/): First entry.\n- [a book](https://example.com/book#section): Second entry.\n";
    let errors = errors_of(text);
    assert!(errors.iter().any(|error| error.contains("duplicate title")));
    assert!(errors.iter().any(|error| error.contains("duplicate URL")));
}

#[test]
fn empty_category() {
    let errors = errors_of("### Books\n\nSome prose.\n");
    assert!(errors[0].contains("category 'Books' has no resources"));
}

#[test]
fn level_two_heading_resets_category() {
    let text = VALID.to_string() + "\n## Contributing\n\n- [A Tool](https://example.com/tool): A tool.\n";
    let errors = errors_of(&text);
    assert!(errors
        .iter()
        .any(|error| error.contains("outside a level-three category")));
}

#[test]
fn same_category_name_in_different_sections() {
    let text = "## First\n\n### Tools\n\n## Second\n\n### Tools\n\n- [A Tool](https://example.com/tool): A tool.\n";
    let errors = errors_of(text);
    assert!(errors.iter().any(|error| error.contains("section 'First'")));
}

#[test]
fn description_needs_period() {
    let errors = errors_of("### Books\n\n- [A Book](https://example.com/book): Missing punctuation\n");
    assert!(errors[0].contains("description must end with a period"));
}

#[test]
fn normalize_url_lowercase_and_default_port() {
    assert_eq!(
        Ok("https://example.com/path?q=1".to_string()),
        normalize_url("HTTPS://EXAMPLE.COM:443/path/?q=1#fragment")
    );
}

#[test]
fn invalid_url_is_an_error() {
    let errors = errors_of("### Books\n\n- [A Book](https://example.com:bad/book): Invalid port.\n");
    assert!(errors[0].contains("invalid URL"));
}

#[test]
fn link_status_classification() {
    let url = "https://example.com";
    assert_eq!(Some((Severity::Error, "broken link (404): https://example.com".to_string())), classify_status(404, url));
    assert_eq!(Some((Severity::Error, "broken link (400): https://example.com".to_string())), classify_status(400, url));
    assert_eq!(Some((Severity::Error, "broken link (451): https://example.com".to_string())), classify_status(451, url));
    assert_eq!(Some((Severity::Warning, "link check blocked (403): https://example.com".to_string())), classify_status(403, url));
    assert_eq!(Some((Severity::Warning, "link check timed out (408): https://example.com".to_string())), classify_status(408, url));
    assert_eq!(Some((Severity::Warning, "remote server error (503): https://example.com".to_string())), classify_status(503, url));
    assert_eq!(None, classify_status(200, url));
}

#[test]
fn link_exception_classification() {
    let url = "https://example.invalid";
    let (dns_severity, dns_message) = classify_exception(LinkError::Dns, url, "not found");
    assert_eq!(Severity::Error, dns_severity);
    assert_eq!("unreachable link: https://example.invalid (not found)", dns_message);
    let (tls_severity, tls_message) = classify_exception(LinkError::Tls, url, "bad certificate");
    assert_eq!(Severity::Error, tls_severity);
    assert_eq!("unreachable link: https://example.invalid (bad certificate)", tls_message);
    let (timeout_severity, timeout_message) = classify_exception(LinkError::Timeout, url, "timed out");
    assert_eq!(Severity::Warning, timeout_severity);
    assert_eq!("link check timed out: https://example.invalid (timed out)", timeout_message);
}

#[test]
fn churn_limits() {
    let mut base = "## Learn\n\n### Books\n\n- [Book](https://example.com/book): A book.\n\n".to_string();
    base += "## Build\n\n### Tools\n\n";
    base += &["- [Tool 0](https://example.com/0): A tool.".to_string(),
              "- [Tool 1](https://example.com/1): A tool.".to_string(),
              "- [Tool 2](https://example.com/2): A tool.".to_string(),
              "- [Tool 3](https://example.com/3): A tool.".to_string(),
              "- [Tool 4](https://example.com/4): A tool.".to_string(),
              "- [Tool 5](https://example.com/5): A tool.".to_string()]
        .join("\n");

    let acceptable = base.replace("A tool.", "A better tool.");
    assert!(validate_churn(&base, &acceptable).is_empty());

    let too_many = acceptable + "\n- [Tool 7](https://example.com/7): A tool.\n";
    assert!(validate_churn(&base, &too_many)
        .iter()
        .any(|error| error.contains("resource entries")));

    let four_additions = format!(
        "{base}\n{}",
        ["- [New 0](https://example.com/new-0): A tool.",
         "- [New 1](https://example.com/new-1): A tool.",
         "- [New 2](https://example.com/new-2): A tool.",
         "- [New 3](https://example.com/new-3): A tool."]
            .join("\n")
    );
    assert!(validate_churn(&base, &four_additions)
        .iter()
        .any(|error| error.contains("net entries")));

    let mut two_foundations = base.replace("A book.", "A revised book.");
    two_foundations = two_foundations.replacen(
        "\n## Build",
        "\n- [Second Book](https://example.com/book-2): A book.\n\n## Build",
        1,
    );
    assert!(validate_churn(&base, &two_foundations)
        .iter()
        .any(|error| error.contains("foundational entries")));

    let mut moved_to_foundations = base.replace("A book.", "A revised book.");
    moved_to_foundations = moved_to_foundations.replacen(
        "\n## Build\n\n### Tools\n\n- [Tool 0](https://example.com/0): A tool.",
        "\n- [Tool 0](https://example.com/0): A tool.\n\n## Build\n\n### Tools",
        1,
    );
    assert!(validate_churn(&base, &moved_to_foundations)
        .iter()
        .any(|error| error.contains("foundational entries")));
}
