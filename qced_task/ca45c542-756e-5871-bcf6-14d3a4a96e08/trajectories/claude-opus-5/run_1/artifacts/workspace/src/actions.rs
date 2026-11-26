//! The actions that lex rules apply when they match.

use crate::analyzer::{Analyzer, Flow};
use crate::comment::Comment;
use crate::error::{bracket_error, fatal, Error, Result};
use crate::jinja_lexer;
use crate::line::Line;
use crate::node::NodeId;
use crate::pyutil::{char_pos, char_prefix};
use crate::rule::{cached_program, group, Match, MAYBE_WHITESPACES};
use crate::rules::RuleSet;
use crate::tokens::{Token, TokenType};

/// Which node the new node should treat as its predecessor.
#[derive(Clone, Copy, Debug)]
enum Previous {
    /// The analyzer's most recently lexed node.
    FromAnalyzer,
    /// An explicit node (or the start of the query).
    Node(Option<NodeId>),
}

#[derive(Clone, Debug)]
pub enum Action {
    AddNodeToBuffer(TokenType),
    SafeAddNodeToBuffer {
        token_type: TokenType,
        fallback_token_type: TokenType,
    },
    AddCommentToBuffer,
    AddJinjaCommentToBuffer,
    HandleNewline,
    HandleSemicolon,
    HandleDdlAs,
    HandleClosingAngleBracket,
    HandleSetOperator,
    HandleNumber,
    HandleReservedKeyword(Box<Action>),
    HandleNonreservedTopLevelKeyword(Box<Action>),
    LexRuleset(RuleSet),
    HandleJinjaBlockStart,
    HandleJinjaBlockKeyword,
    HandleJinjaDataBlockStart {
        /// `None` keeps lexing with the active rule set.
        new_ruleset: Option<RuleSet>,
        raises: bool,
    },
    HandleJinjaBlockEnd {
        reset_sql_depth: bool,
    },
    HandleJinja {
        start_name: &'static str,
        end_name: &'static str,
        token_type: TokenType,
    },
    HandlePotentiallyNestedTokens {
        start_name: &'static str,
        end_name: &'static str,
        token_type: TokenType,
    },
    RaiseSqlfmtBracketError,
}

pub fn apply(action: &Action, analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<Flow> {
    match action {
        Action::AddNodeToBuffer(token_type) => {
            add_node_to_buffer(analyzer, source, m, *token_type, Previous::FromAnalyzer)?;
            Ok(Flow::Continue)
        }
        Action::SafeAddNodeToBuffer {
            token_type,
            fallback_token_type,
        } => {
            safe_add_node_to_buffer(analyzer, source, m, *token_type, *fallback_token_type)?;
            Ok(Flow::Continue)
        }
        Action::AddCommentToBuffer => {
            add_comment_to_buffer(analyzer, source, m)?;
            Ok(Flow::Continue)
        }
        Action::AddJinjaCommentToBuffer => {
            add_comment_to_buffer(analyzer, source, m)?;
            Ok(Flow::StopRuleset)
        }
        Action::HandleNewline => {
            handle_newline(analyzer, source, m)?;
            Ok(Flow::Continue)
        }
        Action::HandleSemicolon => {
            handle_semicolon(analyzer, source, m)?;
            Ok(Flow::Continue)
        }
        Action::HandleDdlAs => {
            handle_ddl_as(analyzer, source, m)?;
            Ok(Flow::Continue)
        }
        Action::HandleClosingAngleBracket => {
            handle_closing_angle_bracket(analyzer, source, m)?;
            Ok(Flow::Continue)
        }
        Action::HandleSetOperator => {
            handle_set_operator(analyzer, source, m)?;
            Ok(Flow::Continue)
        }
        Action::HandleNumber => {
            handle_number(analyzer, source, m)?;
            Ok(Flow::Continue)
        }
        Action::HandleReservedKeyword(inner) => handle_reserved_keyword(analyzer, source, m, inner),
        Action::HandleNonreservedTopLevelKeyword(inner) => {
            handle_nonreserved_top_level_keyword(analyzer, source, m, inner)
        }
        Action::LexRuleset(new_ruleset) => lex_ruleset(analyzer, source, *new_ruleset),
        Action::HandleJinjaBlockStart => {
            add_node_to_buffer(
                analyzer,
                source,
                m,
                TokenType::JinjaBlockStart,
                Previous::FromAnalyzer,
            )?;
            Ok(Flow::StopRuleset)
        }
        Action::HandleJinjaBlockKeyword => handle_jinja_block_keyword(analyzer, source, m),
        Action::HandleJinjaDataBlockStart {
            new_ruleset,
            raises,
        } => handle_jinja_data_block_start(analyzer, source, m, *new_ruleset, *raises),
        Action::HandleJinjaBlockEnd { reset_sql_depth } => {
            handle_jinja_block_end(analyzer, source, m, *reset_sql_depth)
        }
        Action::HandleJinja {
            start_name,
            end_name,
            token_type,
        } => {
            handle_potentially_nested_tokens(
                analyzer,
                source,
                m,
                start_name,
                end_name,
                *token_type,
            )?;
            Ok(Flow::StopRuleset)
        }
        Action::HandlePotentiallyNestedTokens {
            start_name,
            end_name,
            token_type,
        } => {
            handle_potentially_nested_tokens(
                analyzer,
                source,
                m,
                start_name,
                end_name,
                *token_type,
            )?;
            Ok(Flow::Continue)
        }
        Action::RaiseSqlfmtBracketError => raise_sqlfmt_bracket_error(source, m),
    }
}

fn raise_sqlfmt_bracket_error<T>(source: &str, m: &Match) -> Result<T> {
    let (spos, epos) = m.group;
    bracket_error(format!(
        "Encountered closing bracket '{}' at position {}, before matching opening \
         bracket. Context: {}",
        &source[spos..epos],
        char_pos(source, spos),
        char_prefix(&source[spos..], 50)
    ))
}

/// Create a token of token_type from the match, then create a Node from that
/// token and append it to the Analyzer's buffer.
fn add_node_to_buffer(
    analyzer: &mut Analyzer,
    source: &str,
    m: &Match,
    token_type: TokenType,
    previous: Previous,
) -> Result<()> {
    let previous_node = match previous {
        Previous::FromAnalyzer => analyzer.previous_node(),
        Previous::Node(node) => node,
    };
    let token = Token::from_match(source, m, token_type);
    let epos = token.epos;
    let node = analyzer
        .node_manager
        .create_node(&mut analyzer.arena, token, previous_node)?;
    analyzer.node_buffer.push(node);
    analyzer.pos = epos;
    Ok(())
}

/// Try to create a token of token_type from the match; if that fails with a
/// bracket error, create a token of fallback_token_type instead.
fn safe_add_node_to_buffer(
    analyzer: &mut Analyzer,
    source: &str,
    m: &Match,
    token_type: TokenType,
    fallback_token_type: TokenType,
) -> Result<()> {
    match add_node_to_buffer(analyzer, source, m, token_type, Previous::FromAnalyzer) {
        Err(Error::Sqlfmt(crate::error::SqlfmtError::Bracket(_))) => add_node_to_buffer(
            analyzer,
            source,
            m,
            fallback_token_type,
            Previous::FromAnalyzer,
        ),
        other => other,
    }
}

/// Create a COMMENT token from the match, then create a Comment from that
/// token and append it to the Analyzer's buffer.
fn add_comment_to_buffer(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<()> {
    let token = Token::from_match(source, m, TokenType::Comment);
    let is_standalone = analyzer.node_buffer.is_empty() || token.token.contains('\n');
    let epos = token.epos;
    let comment = Comment::new(token, is_standalone, analyzer.previous_node());
    analyzer.comment_buffer.push(comment);
    analyzer.pos = epos;
    Ok(())
}

/// When a newline is encountered in the source, we typically want to create a
/// new line in the Analyzer's line_buffer, flushing the node_buffer and
/// comment_buffer in the process.
///
/// However, if we have lexed a standalone comment, we do not want to create a
/// Line with only that comment; instead, it must be added to the next Line
/// that contains Nodes.
///
/// That deferral is a formatting decision, so it must not apply where
/// formatting is disabled: holding the comment back also swallows the newline
/// that terminates it, and then every blank line that follows lands in the
/// same branch and is dropped too. Flushing instead keeps the source verbatim,
/// and costs nothing, because render_with_comments already skips a line whose
/// content is empty once it has rendered a standalone comment.
fn handle_newline(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<()> {
    let nl_token = Token::from_match(source, m, TokenType::Newline);
    let epos = nl_token.epos;
    let previous_node = analyzer.previous_node();
    let nl_node =
        analyzer
            .node_manager
            .create_node(&mut analyzer.arena, nl_token, previous_node)?;
    if !analyzer.node_buffer.is_empty()
        || analyzer.comment_buffer.is_empty()
        || analyzer.arena.get(nl_node).formatting_disabled()
    {
        analyzer.node_buffer.push(nl_node);
        let line = Line::from_nodes(
            &analyzer.arena,
            analyzer.previous_line_node(),
            std::mem::take(&mut analyzer.node_buffer),
            std::mem::take(&mut analyzer.comment_buffer),
        );
        analyzer.line_buffer.push(line);
    } else {
        // standalone comments; don't create a line, since these need to be
        // attached to the next line with contents
    }
    analyzer.pos = epos;
    Ok(())
}

/// When we hit a semicolon, the next token may require a different rule set,
/// so we need to reset the analyzer's rule stack, if new rules have been
/// pushed.
fn handle_semicolon(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<()> {
    if !analyzer.rule_stack.is_empty() {
        analyzer.rules = analyzer.rule_stack[0];
        analyzer.rule_stack.clear();
    }
    add_node_to_buffer(
        analyzer,
        source,
        m,
        TokenType::Semicolon,
        Previous::FromAnalyzer,
    )
}

/// When we hit "as" in a create function or table statement, the following
/// syntax should be parsed using the main (select) rules, unless the next
/// token is a quoted name.
fn handle_ddl_as(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<()> {
    add_node_to_buffer(
        analyzer,
        source,
        m,
        TokenType::UntermKeyword,
        Previous::FromAnalyzer,
    )?;

    let comment_pattern = &analyzer
        .get_rule("comment")
        .expect("ruleset has no comment rule")
        .pattern;
    let quoted_name_pattern = &analyzer
        .get_rule("quoted_name")
        .expect("ruleset has no quoted_name rule")
        .pattern;
    let pattern = format!(r"({comment_pattern}|\s)*{quoted_name_pattern}");

    if !cached_program(&pattern).is_match_at(source, analyzer.pos) {
        if analyzer.rule_stack.is_empty() {
            return fatal(format!(
                "Internal Error! Open an issue. Could not parse DDL 'as' at pos {}. \
                 Context: {}",
                char_pos(source, analyzer.pos),
                char_prefix(&source[analyzer.pos..], 50)
            ));
        }
        analyzer.pop_rules();
    }
    Ok(())
}

/// When we hit ">", it could be a closing bracket, the ">" operator, or the
/// first character of another operator, like ">>". We need to first assume
/// it's a closing bracket, but if that raises a lexing error, we need to try
/// to match the source again against the operator rule, to get the whole
/// operator token.
fn handle_closing_angle_bracket(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<()> {
    match add_node_to_buffer(
        analyzer,
        source,
        m,
        TokenType::BracketClose,
        Previous::FromAnalyzer,
    ) {
        Err(Error::Sqlfmt(crate::error::SqlfmtError::Bracket(_))) => {
            let operator_pattern = format!(
                r"\s*{}",
                analyzer
                    .get_rule("operator")
                    .expect("ruleset has no operator rule")
                    .pattern
            );
            let program = cached_program(&operator_pattern);
            match program.match_at(source, analyzer.pos) {
                None => fatal(format!(
                    "Internal Error! Open an issue. Could not parse closing bracket \
                     '>' at pos {}. Context: {}",
                    char_pos(source, analyzer.pos),
                    char_prefix(&source[analyzer.pos..], 10)
                )),
                Some(operator_match) => add_node_to_buffer(
                    analyzer,
                    source,
                    &operator_match,
                    TokenType::Operator,
                    Previous::FromAnalyzer,
                ),
            }
        }
        other => other,
    }
}

/// Mostly, when we encounter a set operator (like union) we just want to add a
/// token with a SET_OPERATOR type. However, EXCEPT is an overloaded keyword in
/// some dialects (BigQuery) that support `select * except (fields)`. In this
/// case, except should be a WORD_OPERATOR.
fn handle_set_operator(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<()> {
    let previous_node = analyzer.previous_node();
    let mut token = Token::from_match(source, m, TokenType::SetOperator);
    let (prev_token, _) = analyzer.arena.previous_token_of(previous_node);
    if token.token.to_lowercase() == "except"
        && prev_token.is_some_and(|t| t.token_type == TokenType::Star)
    {
        token.token_type = TokenType::WordOperator;
    }
    let epos = token.epos;
    let node = analyzer
        .node_manager
        .create_node(&mut analyzer.arena, token, previous_node)?;
    analyzer.node_buffer.push(node);
    analyzer.pos = epos;
    Ok(())
}

/// We don't know if a token like "-3" or "+4" is properly a unary operator, or
/// a poorly-spaced binary operator, so we have to check the previous node.
fn handle_number(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<()> {
    let first_char = source[m.group.0..].chars().next();
    if matches!(first_char, Some('+') | Some('-')) && analyzer.previous_node().is_some() {
        let (prev_token, _) = analyzer.arena.previous_token_of(analyzer.previous_node());
        let is_binary = prev_token.is_some_and(|t| {
            matches!(
                t.token_type,
                TokenType::Number
                    | TokenType::Name
                    | TokenType::QuotedName
                    | TokenType::StatementEnd
                    | TokenType::BracketClose
            )
        });
        if is_binary {
            // This is a binary operator. Create a new match for only the
            // operator token
            let op_match = cached_program(r"\s*(\+|-)").match_at(source, analyzer.pos);
            let Some(op_match) = op_match else {
                return fatal("Internal error! Could not match symbol of binary operator");
            };
            // we don't have to handle the rest of the number; this will get
            // called again by analyzer.lex
            return add_node_to_buffer(
                analyzer,
                source,
                &op_match,
                TokenType::Operator,
                Previous::FromAnalyzer,
            );
        }
    }

    // in all other cases, this is a number with/out a unary operator, and we
    // lex it as a single token
    add_node_to_buffer(
        analyzer,
        source,
        m,
        TokenType::Number,
        Previous::FromAnalyzer,
    )
}

/// Reserved keywords can be used in most dialects as table or column names
/// without quoting if they are qualified.
/// <https://github.com/tconbeer/sqlfmt/issues/599>
///
/// This checks if the previous token is a period, and if so, lexes this token
/// as a name; otherwise this action executes the passed action (which likely
/// adds the node as some kind of keyword).
fn handle_reserved_keyword(
    analyzer: &mut Analyzer,
    source: &str,
    m: &Match,
    action: &Action,
) -> Result<Flow> {
    let previous_node = analyzer.previous_node();
    if previous_node.is_none() {
        return apply(action, analyzer, source, m);
    }

    let (previous_token, _) = analyzer.arena.previous_token_of(previous_node);
    if previous_token.is_some_and(|t| t.token_type == TokenType::Dot) {
        let token = Token::from_match(source, m, TokenType::Name);
        if token.prefix.is_empty() {
            let epos = token.epos;
            let node =
                analyzer
                    .node_manager
                    .create_node(&mut analyzer.arena, token, previous_node)?;
            analyzer.node_buffer.push(node);
            analyzer.pos = epos;
            return Ok(Flow::Continue);
        }
    }

    // in all other cases, this is a keyword.
    apply(action, analyzer, source, m)
}

/// Checks to see if we're at depth 0 (assuming this is a name); if so, then
/// take the passed action, otherwise lex it as a name.
///
/// For example, this allows us to lex these differently:
/// `explain select 1;` and `select explain, 1;`
fn handle_nonreserved_top_level_keyword(
    analyzer: &mut Analyzer,
    source: &str,
    m: &Match,
    action: &Action,
) -> Result<Flow> {
    let token = Token::from_match(source, m, TokenType::Name);
    let epos = token.epos;
    let previous_node = analyzer.previous_node();
    let node = analyzer
        .node_manager
        .create_node(&mut analyzer.arena, token, previous_node)?;
    if analyzer.arena.get(node).depth().0 > 0 {
        analyzer.node_buffer.push(node);
        analyzer.pos = epos;
        Ok(Flow::Continue)
    } else {
        handle_reserved_keyword(analyzer, source, m, action)
    }
}

/// Makes a nested call to analyzer.lex, with the new ruleset activated.
fn lex_ruleset(analyzer: &mut Analyzer, source: &str, new_ruleset: RuleSet) -> Result<Flow> {
    analyzer.push_rules(new_ruleset);
    if analyzer.lex(source, None)? == Flow::StopRuleset {
        analyzer.pop_rules();
    }
    Ok(Flow::Continue)
}

/// Lex tags like `{% elif ... %}` and `{% else %}` that continue an open jinja
/// block.
fn handle_jinja_block_keyword(analyzer: &mut Analyzer, source: &str, m: &Match) -> Result<Flow> {
    let Some(previous_node) = analyzer.previous_node() else {
        return raise_sqlfmt_bracket_error(source, m);
    };

    // `{% if foo %}{% else %}` is allowed, but then previous node won't have
    // any open jinja blocks yet. When creating the node, we check to make sure
    // these match.
    let start_tag = analyzer
        .arena
        .get(previous_node)
        .open_jinja_blocks
        .last()
        .copied()
        .unwrap_or(previous_node);

    let previous_node = analyzer.arena.get(start_tag).previous_node;

    add_node_to_buffer(
        analyzer,
        source,
        m,
        TokenType::JinjaBlockKeyword,
        Previous::Node(previous_node),
    )?;
    Ok(Flow::StopRuleset)
}

/// Lex tags like `{% set foo %}` and `{% call my_macro %}` that open a jinja
/// block that can contain arbitrary data.
///
/// This can get called from the JINJA ruleset, in which case we need to stop
/// lexing with that ruleset after the JINJA_DATA segment is fully lexed.
fn handle_jinja_data_block_start(
    analyzer: &mut Analyzer,
    source: &str,
    m: &Match,
    new_ruleset: Option<RuleSet>,
    raises: bool,
) -> Result<Flow> {
    add_node_to_buffer(
        analyzer,
        source,
        m,
        TokenType::JinjaBlockStart,
        Previous::FromAnalyzer,
    )?;
    let new_ruleset = new_ruleset.unwrap_or(analyzer.rules);
    lex_ruleset(analyzer, source, new_ruleset)?;
    if raises {
        Ok(Flow::StopRuleset)
    } else {
        Ok(Flow::Continue)
    }
}

/// Lex tags like `{% endif %}` and `{% endfor %}` that close an open jinja
/// block.
fn handle_jinja_block_end(
    analyzer: &mut Analyzer,
    source: &str,
    m: &Match,
    reset_sql_depth: bool,
) -> Result<Flow> {
    let Some(previous_node) = analyzer.previous_node() else {
        // No open jinja blocks or none that match this token
        return raise_sqlfmt_bracket_error(source, m);
    };

    let start_tag = analyzer
        .arena
        .get(previous_node)
        .open_jinja_blocks
        .last()
        .copied()
        .unwrap_or(previous_node);

    add_node_to_buffer(
        analyzer,
        source,
        m,
        TokenType::JinjaBlockEnd,
        Previous::FromAnalyzer,
    )?;

    if reset_sql_depth {
        let open_brackets = analyzer.arena.get(start_tag).open_brackets.clone();
        if let Some(previous_node) = analyzer.previous_node() {
            analyzer.arena.get_mut(previous_node).open_brackets = open_brackets;
        }
    }

    Ok(Flow::StopRuleset)
}

/// Lex potentially nested statements, like jinja statements or c-style block
/// comments.
fn handle_potentially_nested_tokens(
    analyzer: &mut Analyzer,
    source: &str,
    m: &Match,
    start_name: &str,
    end_name: &str,
    token_type: TokenType,
) -> Result<()> {
    let start_rule = analyzer
        .get_rule(start_name)
        .expect("ruleset has no start rule");
    let end_rule = analyzer
        .get_rule(end_name)
        .expect("ruleset has no end rule");

    // extract properties from matching start of token
    let pos = m.start;
    let (spos, mut epos) = m.group;
    let prefix = source[pos..spos].to_string();

    // construct a new regex that will match the first instance of either the
    // ending or nesting rules
    let pattern = format!(
        "{MAYBE_WHITESPACES}{}",
        group(&[&start_rule.pattern, &end_rule.pattern])
    );
    let program = cached_program(&pattern);

    loop {
        epos = analyzer.search_for_terminating_token(
            start_name,
            &program,
            &start_rule.program,
            source,
            epos,
        )?;
        if start_name != "jinja_expression_start" {
            break;
        }
        // jinja expressions can contain nested dictionaries whose brackets
        // might incorrectly match; e.g., {{ {'a': {'b': 1}} }}. We use the
        // jinja lexer on our match to ensure that the last token is a jinja
        // variable_end token; if it's not, we keep searching.
        if jinja_lexer::ends_with_variable_end(&source[spos..epos])? {
            break;
        }
    }

    let token = Token::new(
        token_type,
        prefix,
        source[spos..epos].to_string(),
        pos,
        epos,
    );
    let previous_node = analyzer.previous_node();
    let node = analyzer
        .node_manager
        .create_node(&mut analyzer.arena, token, previous_node)?;
    analyzer.node_buffer.push(node);
    analyzer.pos = epos;
    Ok(())
}
