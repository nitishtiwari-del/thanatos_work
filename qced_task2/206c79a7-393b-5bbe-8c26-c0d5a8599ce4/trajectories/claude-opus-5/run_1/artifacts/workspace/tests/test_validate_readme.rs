use validate_readme::{
    classify_exception, classify_status, normalize_url, validate_churn, validate_text, LinkError,
    Severity,
};

const VALID: &str = "# List

### Books

- [A Book](https://example.com/book): A useful book.
";

#[test]
fn valid_resource() {
    let validation = validate_text(VALID);
    assert_eq!(1, validation.resources.len());
    assert_eq!(Vec::<String>::new(), validation.errors);
    assert_eq!(Vec::<String>::new(), validation.warnings);
}

#[test]
fn malformed_resource() {
    let validation = validate_text("### Books\n\n- [A Book](http://example.com): No TLS.\n");
    assert!(validation.errors[0].contains("malformed resource entry"));
}

#[test]
fn duplicate_title_and_normalized_url() {
    let text = "### Books

- [A Book](https://EXAMPLE.com/book/): First entry.
- [a book](https://example.com/book#section): Second entry.
";
    let validation = validate_text(text);
    assert!(validation
        .errors
        .iter()
        .any(|error| error.contains("duplicate title")));
    assert!(validation
        .errors
        .iter()
        .any(|error| error.contains("duplicate URL")));
}

#[test]
fn empty_category() {
    let validation = validate_text("### Books\n\nSome prose.\n");
    assert!(validation.errors[0].contains("category 'Books' has no resources"));
}

#[test]
fn level_two_heading_resets_category() {
    let text =
        format!("{VALID}\n## Contributing\n\n- [A Tool](https://example.com/tool): A tool.\n");
    let validation = validate_text(&text);
    assert!(validation
        .errors
        .iter()
        .any(|error| error.contains("outside a level-three category")));
}

#[test]
fn same_category_name_in_different_sections() {
    let text = "## First

### Tools

## Second

### Tools

- [A Tool](https://example.com/tool): A tool.
";
    let validation = validate_text(text);
    assert!(validation
        .errors
        .iter()
        .any(|error| error.contains("section 'First'")));
}

#[test]
fn description_needs_period() {
    let validation =
        validate_text("### Books\n\n- [A Book](https://example.com/book): Missing punctuation\n");
    assert!(validation.errors[0].contains("description must end with a period"));
}

#[test]
fn normalize_url_drops_noise() {
    assert_eq!(
        Ok("https://example.com/path?q=1".to_string()),
        normalize_url("HTTPS://EXAMPLE.COM:443/path/?q=1#fragment")
    );
}

#[test]
fn invalid_url_is_an_error() {
    let validation =
        validate_text("### Books\n\n- [A Book](https://example.com:bad/book): Invalid port.\n");
    assert!(validation.errors[0].contains("invalid URL"));
}

#[test]
fn link_status_classification() {
    let url = "https://example.com";
    assert_eq!(Severity::Error, classify_status(404, url).unwrap().0);
    assert_eq!(Severity::Error, classify_status(400, url).unwrap().0);
    assert_eq!(Severity::Error, classify_status(451, url).unwrap().0);
    assert_eq!(Severity::Warning, classify_status(403, url).unwrap().0);
    assert_eq!(Severity::Warning, classify_status(408, url).unwrap().0);
    assert_eq!(Severity::Warning, classify_status(503, url).unwrap().0);
    assert_eq!(None, classify_status(200, url));
}

#[test]
fn link_exception_classification() {
    let url = "https://example.invalid";
    assert_eq!(
        Severity::Error,
        classify_exception(LinkError::Dns, url, "not found").0
    );
    assert_eq!(
        Severity::Error,
        classify_exception(LinkError::Tls, url, "bad certificate").0
    );
    assert_eq!(
        Severity::Warning,
        classify_exception(LinkError::Timeout, url, "timed out").0
    );
}

#[test]
fn churn_limits() {
    let mut base =
        "## Learn\n\n### Books\n\n- [Book](https://example.com/book): A book.\n\n".to_string();
    base.push_str("## Build\n\n### Tools\n\n");
    base.push_str(
        &(0..6)
            .map(|index| format!("- [Tool {index}](https://example.com/{index}): A tool."))
            .collect::<Vec<_>>()
            .join("\n"),
    );

    let acceptable = base.replace("A tool.", "A better tool.");
    assert_eq!(Vec::<String>::new(), validate_churn(&base, &acceptable));

    let too_many = format!("{acceptable}\n- [Tool 7](https://example.com/7): A tool.\n");
    assert!(validate_churn(&base, &too_many)
        .iter()
        .any(|error| error.contains("resource entries")));

    let four_additions = format!(
        "{base}\n{}",
        (0..4)
            .map(|index| format!("- [New {index}](https://example.com/new-{index}): A tool."))
            .collect::<Vec<_>>()
            .join("\n")
    );
    assert!(validate_churn(&base, &four_additions)
        .iter()
        .any(|error| error.contains("net entries")));

    let two_foundations = base.replace("A book.", "A revised book.").replace(
        "\n## Build",
        "\n- [Second Book](https://example.com/book-2): A book.\n\n## Build",
    );
    assert!(validate_churn(&base, &two_foundations)
        .iter()
        .any(|error| error.contains("foundational entries")));

    let moved_to_foundations = base.replace("A book.", "A revised book.").replace(
        "\n## Build\n\n### Tools\n\n- [Tool 0](https://example.com/0): A tool.",
        "\n- [Tool 0](https://example.com/0): A tool.\n\n## Build\n\n### Tools",
    );
    assert!(validate_churn(&base, &moved_to_foundations)
        .iter()
        .any(|error| error.contains("foundational entries")));
}
