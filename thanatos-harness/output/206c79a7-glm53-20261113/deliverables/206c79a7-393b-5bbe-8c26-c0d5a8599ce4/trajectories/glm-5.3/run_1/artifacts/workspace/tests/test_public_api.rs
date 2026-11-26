//! Checks the public library surface the rest of the code base relies on.

use validate_readme::{
    check_link, classify_exception, classify_status, normalize_url, validate_churn, validate_text,
    LinkError, Resource, Severity, Validation, USER_AGENT, ValueError,
};

const RESOURCE_TEXT: &str = "## Learn\n\n### Books\n\n- [A Book](https://example.com/book): A book.\n";

#[test]
fn user_agent_is_the_python_value() {
    assert_eq!("awesome-ai-resource-validator/1.0", USER_AGENT);
}

#[test]
fn resource_fields_follow_the_dataclass_order() {
    let Validation { resources, .. } = validate_text(RESOURCE_TEXT);
    assert_eq!(
        vec![Resource {
            line: 5,
            section: "Learn".to_string(),
            category: "Books".to_string(),
            title: "A Book".to_string(),
            url: "https://example.com/book".to_string(),
            description: "A book.".to_string(),
        }],
        resources
    );
    let Resource { line, section, category, title, url, description } = resources[0].clone();
    assert_eq!((5, "Learn", "Books", "A Book", "https://example.com/book", "A book."),
        (line, section.as_str(), category.as_str(), title.as_str(), url.as_str(), description.as_str()));
}

#[test]
fn validation_carries_errors_and_warnings() {
    let Validation { resources, errors, warnings } = validate_text(RESOURCE_TEXT);
    assert!(resources.len() == 1 && errors.is_empty() && warnings.is_empty());
    let Validation { errors, .. } = validate_text("### Books\n");
    assert_eq!(
        vec!["line 1: category 'Books' has no resources".to_string()],
        errors
    );
}

#[test]
fn severity_prints_the_python_words() {
    assert_eq!("error", Severity::Error.as_str());
    assert_eq!("warning", Severity::Warning.as_str());
    let (severity, message) = classify_status(404, "https://example.com").unwrap();
    assert_eq!((Severity::Error, "broken link (404): https://example.com"), (severity, message.as_str()));
    assert_eq!(None, classify_status(302, "https://example.com"));
}

#[test]
fn value_error_prints_only_its_message() {
    let error = normalize_url("https://example.com:bad/x").unwrap_err();
    assert_eq!(
        ValueError("Port could not be cast to integer value as 'bad'".to_string()),
        error
    );
    assert_eq!(
        "Port could not be cast to integer value as 'bad'",
        error.to_string()
    );
    assert_eq!(
        Ok("https://example.com/x".to_string()),
        normalize_url("HTTPS://Example.com:443/x/#f")
    );
}

#[test]
fn link_errors_cover_the_exception_families() {
    let kinds = [
        (LinkError::Timeout, Severity::Warning, "link check timed out"),
        (LinkError::Dns, Severity::Error, "unreachable link"),
        (LinkError::Tls, Severity::Error, "unreachable link"),
        (LinkError::Http, Severity::Warning, "link check interrupted"),
        (LinkError::Other, Severity::Error, "unreachable link"),
    ];
    for (kind, severity, prefix) in kinds {
        let (seen, message) = classify_exception(kind, "https://example.invalid", "the reason");
        assert_eq!(severity, seen);
        assert!(message.starts_with(prefix), "{message}");
        assert!(message.ends_with("(the reason)"), "{message}");
    }
}

#[test]
fn churn_reports_the_structural_guard() {
    assert_eq!(
        vec!["cannot calculate churn until both README versions are structurally valid".to_string()],
        validate_churn("### Bad\n", RESOURCE_TEXT)
    );
    assert!(validate_churn(RESOURCE_TEXT, RESOURCE_TEXT).is_empty());
}

#[test]
fn check_link_reports_unreachable_hosts() {
    let resource = Resource {
        line: 1,
        section: "Learn".to_string(),
        category: "Books".to_string(),
        title: "A Book".to_string(),
        url: "https://no-such-host.invalid/book".to_string(),
        description: "A book.".to_string(),
    };
    match check_link(&resource) {
        Some((Severity::Error, message)) => {
            assert!(message.starts_with("unreachable link: https://no-such-host.invalid/book"), "{message}");
        }
        other => panic!("expected an unreachable link error, got {other:?}"),
    }
}
