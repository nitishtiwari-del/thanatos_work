//! The Analyzer lexes a source string into lines of nodes and comments.

use crate::comment::Comment;
use crate::exception::{ControlFlowError, FatalError, LexError, LexResult, SqlfmtError};
use crate::line::Line;
use crate::node::{NodeId, NodeTable};
use crate::node_manager::NodeManager;
use crate::query::Query;
use crate::rule::{
    compile_raw, group, match_program_at, search_first, Action, Rule, RuleMatch, RulesetId,
    MAYBE_WHITESPACES,
};
use crate::rules;
use crate::tokens::{Token, TokenType as T};

/// The analyzer is initialized by the dialect specified by the user.  The
/// dialect specifies the list of rules that the analyzer will attempt to
/// match to the source string during parsing.  The analyzer maintains
/// buffers of lexed nodes, comments, and lines.
pub struct Analyzer {
    pub line_length: usize,
    pub rules: &'static [Rule],
    pub node_manager: NodeManager,
    pub nodes: NodeTable,
    pub node_buffer: Vec<NodeId>,
    pub comment_buffer: Vec<Comment>,
    pub line_buffer: Vec<Line>,
    pub rule_stack: Vec<&'static [Rule]>,
    pub pos: usize,
}

impl Analyzer {
    pub fn new(line_length: usize, rules: &'static [Rule], node_manager: NodeManager) -> Self {
        Self {
            line_length,
            rules,
            node_manager,
            nodes: NodeTable::new(),
            node_buffer: Vec::new(),
            comment_buffer: Vec::new(),
            line_buffer: Vec::new(),
            rule_stack: Vec::new(),
            pos: 0,
        }
    }

    /// The most recently-lexed node, if it exists.
    pub fn previous_node(&self) -> Option<NodeId> {
        match self.node_buffer.last() {
            Some(id) => Some(*id),
            None => self.previous_line_node(),
        }
    }

    /// The last node of the last complete line.
    pub fn previous_line_node(&self) -> Option<NodeId> {
        self.line_buffer
            .last()
            .and_then(|line| line.nodes.last().copied())
    }

    /// Resets the analyzer's node, comment, and line buffers, and its
    /// position.  (It is possible for the same analyzer to be used to lex
    /// twice, so we need to reset buffers before lexing begins.)
    fn clear_buffers(&mut self) {
        self.node_buffer.clear();
        self.comment_buffer.clear();
        self.line_buffer.clear();
        self.nodes.clear();
        self.pos = 0;
        self.rules = self.rule_stack.first().copied().unwrap_or(self.rules);
        self.rule_stack.clear();
    }

    /// Writes the contents of the line buffer to the query's lines, taking
    /// care to flush the node and comment buffers first.
    fn write_buffers_to_query(&mut self, query: &mut Query) -> LexResult<()> {
        // append a final line if the file doesn't end with a newline
        if !self.node_buffer.is_empty() || !self.comment_buffer.is_empty() {
            let previous_node = self.previous_line_node();
            let nodes = std::mem::take(&mut self.node_buffer);
            let comments = std::mem::take(&mut self.comment_buffer);
            let mut line = Line::from_nodes(&self.nodes, previous_node, nodes, comments);
            self.node_manager
                .append_newline(&mut self.nodes, &query.source_string, &mut line)
                .map_err(LexError::Sqlfmt)?;
            self.line_buffer.push(line);
        }

        // if the final line(s) are jinja block end tags, they may be
        // indented too far -- they should be formatted as if they have no
        // open brackets
        for idx in (0..self.line_buffer.len()).rev() {
            let line = &self.line_buffer[idx];
            if line.is_standalone_jinja_statement(&self.nodes)
                && line.closes_jinja_block_from_previous_line(&self.nodes)
            {
                for node in &self.line_buffer[idx].nodes {
                    self.nodes.get_mut(*node).open_brackets.clear();
                }
            } else {
                break;
            }
        }

        query.lines = std::mem::take(&mut self.line_buffer);
        Ok(())
    }

    /// Initializes a parser and parses the source string, returning a
    /// structured Query.
    pub fn parse_query(&mut self, source_string: &str) -> LexResult<Query> {
        let mut query = Query::new(source_string.to_owned(), self.line_length);
        self.clear_buffers();
        self.lex(source_string)?;
        self.write_buffers_to_query(&mut query)?;
        query.nodes = std::mem::take(&mut self.nodes);
        Ok(query)
    }

    fn push_rules(&mut self, new_rules: &'static [Rule]) {
        self.rule_stack.push(self.rules);
        self.rules = new_rules;
    }

    fn pop_rules(&mut self) -> &'static [Rule] {
        let old_rules = self.rules;
        if let Some(rules) = self.rule_stack.pop() {
            self.rules = rules;
        }
        old_rules
    }

    /// Returns the rule from the active ruleset that matches `name`.
    fn get_rule(&self, rule_name: &str) -> &'static Rule {
        self.rules
            .iter()
            .find(|r| r.name == rule_name)
            .unwrap_or_else(|| panic!("No rule '{rule_name}'"))
    }

    /// Repeatedly matches rules to the source string (at the current
    /// position) and applies the matched action.
    fn lex_one(&mut self, source_string: &str) -> LexResult<()> {
        for rule in self.rules {
            if let Some(rule_match) = rule.match_at(source_string, self.pos) {
                let action = rule.action.clone();
                return self.perform(&action, source_string, &rule_match);
            }
        }
        // nothing matched. Either whitespace or an error
        Err(SqlfmtError::Parsing(format!(
            "Could not parse SQL at position {}: '{}'",
            char_pos(source_string, self.pos),
            source_string
                .get(self.pos..self.pos + 50)
                .unwrap_or_else(|| source_string.get(self.pos..).unwrap_or(""))
                .trim()
        ))
        .into())
    }

    /// Repeatedly matches rules to the source string (until the source string
    /// is exhausted) and applies the matched action.
    pub fn lex(&mut self, source_string: &str) -> LexResult<()> {
        // the end of the last non-whitespace character; trailing whitespace is
        // not lexed.  The position is the end of that character's bytes, which
        // is the same position that the original program reports in characters.
        let eof_pos = source_string
            .char_indices()
            .rev()
            .find(|(_, c)| !c.is_whitespace())
            .map(|(idx, c)| idx + c.len_utf8());

        let mut last_loop_pos = usize::MAX;
        while eof_pos.is_some_and(|eof| self.pos < eof) && self.pos != last_loop_pos {
            last_loop_pos = self.pos;
            self.lex_one(source_string)?;
        }
        Ok(())
    }

    /// Returns the ending position of the correct closing bracket that
    /// matches `start_name`.
    fn search_for_terminating_token(
        &self,
        start_name: &str,
        program: &fancy_regex::Regex,
        nesting_program: &fancy_regex::Regex,
        tail: &str,
        pos: usize,
    ) -> LexResult<usize> {
        let rule_match = search_first(program, tail)?.ok_or_else(|| {
            SqlfmtError::Bracket(format!(
                "Unterminated multiline token '{start_name}' started near position {pos}."
            ))
        })?;
        let start = rule_match.token_start;
        let end = rule_match.token_end;

        // a match of the nesting program at the start of the matched token
        // means this is a nested opening token
        let nesting_match = match_program_at(nesting_program, tail, start)?;
        if nesting_match.is_some() {
            let inner_epos = self.search_for_terminating_token(
                start_name,
                program,
                nesting_program,
                &tail[end..],
                pos + end,
            )?;
            let outer_epos = self.search_for_terminating_token(
                start_name,
                program,
                nesting_program,
                &tail[inner_epos - pos..],
                inner_epos,
            )?;
            Ok(outer_epos)
        } else {
            Ok(pos + end)
        }
    }

    // ------------------------------------------------------------------
    // actions
    // ------------------------------------------------------------------

    fn perform(&mut self, action: &Action, source: &str, m: &RuleMatch) -> LexResult<()> {
        match action {
            Action::AddNodeToBuffer(token_type) => self.add_node_to_buffer(source, m, *token_type),
            Action::SafeAddNodeToBuffer {
                token_type,
                fallback_token_type,
            } => match self.add_node_to_buffer(source, m, *token_type) {
                Err(LexError::Sqlfmt(SqlfmtError::Bracket(_))) => {
                    self.add_node_to_buffer(source, m, *fallback_token_type)
                }
                other => other,
            },
            Action::AddCommentToBuffer => self.add_comment_to_buffer(source, m),
            Action::AddJinjaCommentToBuffer => {
                self.add_comment_to_buffer(source, m)?;
                Err(ControlFlowError::StopRulesetLexing.into())
            }
            Action::RaiseSqlfmtBracketError => {
                Err(self.raise_sqlfmt_bracket_error(source, m).into())
            }
            Action::HandleNewline => self.handle_newline(source, m),
            Action::HandleSemicolon => self.handle_semicolon(source, m),
            Action::HandleNumber => self.handle_number(source, m),
            Action::HandleSetOperator => self.handle_set_operator(source, m),
            Action::HandleDdlAs => self.handle_ddl_as(source, m),
            Action::HandleClosingAngleBracket => self.handle_closing_angle_bracket(source, m),
            Action::HandleReservedKeyword(inner) => self.handle_reserved_keyword(inner, source, m),
            Action::HandleNonreservedTopLevelKeyword(inner) => {
                self.handle_nonreserved_top_level_keyword(inner, source, m)
            }
            Action::LexRuleset(ruleset_id) => {
                let ruleset = match ruleset_id {
                    RulesetId::Current => self.rules,
                    other => rules::ruleset(*other),
                };
                self.lex_ruleset(ruleset, source)
            }
            Action::HandlePotentiallyNestedTokens {
                start_name,
                end_name,
                token_type,
            } => {
                self.handle_potentially_nested_tokens(source, m, start_name, end_name, *token_type)
            }
            Action::HandleJinja {
                start_name,
                end_name,
                token_type,
            } => {
                self.handle_potentially_nested_tokens(
                    source,
                    m,
                    start_name,
                    end_name,
                    *token_type,
                )?;
                Err(ControlFlowError::StopRulesetLexing.into())
            }
            Action::HandleJinjaBlockStart => {
                self.add_node_to_buffer(source, m, T::JinjaBlockStart)?;
                Err(ControlFlowError::StopRulesetLexing.into())
            }
            Action::HandleJinjaBlockKeyword => self.handle_jinja_block_keyword(source, m),
            Action::HandleJinjaBlockEnd { reset_sql_depth } => {
                self.handle_jinja_block_end(source, m, *reset_sql_depth)
            }
            Action::HandleJinjaDataBlockStart {
                new_ruleset,
                raises,
            } => self.handle_jinja_data_block_start(source, m, *new_ruleset, *raises),
        }
    }

    /// Creates a token of the given type from the match, then creates a node
    /// from that token and appends it to the analyzer's buffer.
    pub fn add_node_to_buffer(
        &mut self,
        source: &str,
        m: &RuleMatch,
        token_type: T,
    ) -> LexResult<()> {
        let previous_node = self.previous_node();
        self.add_node_with_prev(source, m, token_type, previous_node)
    }

    fn add_node_with_prev(
        &mut self,
        source: &str,
        m: &RuleMatch,
        token_type: T,
        previous_node: Option<NodeId>,
    ) -> LexResult<()> {
        let prefix = &source[m.match_start..m.token_start];
        let token_text = &source[m.token_start..m.token_end];
        let token = Token::from_match(token_type, prefix, token_text, m.match_start, m.token_end);
        let epos = token.epos;
        let node = self
            .node_manager
            .create_node(&mut self.nodes, source, token, previous_node)
            .map_err(LexError::Sqlfmt)?;
        self.node_buffer.push(node);
        self.pos = epos;
        Ok(())
    }

    /// Creates a COMMENT token from the match, then creates a Comment from
    /// that token and appends it to the analyzer's buffer.
    fn add_comment_to_buffer(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        let prefix = &source[m.match_start..m.token_start];
        let token_text = &source[m.token_start..m.token_end];
        let token = Token::from_match(T::Comment, prefix, token_text, m.match_start, m.token_end);
        let is_standalone = self.node_buffer.is_empty() || token_text.contains('\n');
        let previous_node = self.previous_node();
        self.comment_buffer
            .push(Comment::new(token, is_standalone, previous_node));
        self.pos = m.token_end;
        Ok(())
    }

    /// When a newline is encountered in the source, we typically want to
    /// create a new line in the line buffer, flushing the node buffer and
    /// comment buffer in the process.
    ///
    /// However, if we have lexed a standalone comment, we do not want to
    /// create a line with only that comment; instead, it must be added to the
    /// next line that contains nodes.
    fn handle_newline(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        let prefix = &source[m.match_start..m.token_start];
        let token_text = &source[m.token_start..m.token_end];
        let nl_token =
            Token::from_match(T::Newline, prefix, token_text, m.match_start, m.token_end);
        let previous_node = self.previous_node();
        let nl_node = self
            .node_manager
            .create_node(&mut self.nodes, source, nl_token.clone(), previous_node)
            .map_err(LexError::Sqlfmt)?;

        let nl_formatting_disabled = !self.nodes.get(nl_node).formatting_disabled.is_empty();
        if !self.node_buffer.is_empty() || self.comment_buffer.is_empty() || nl_formatting_disabled
        {
            self.node_buffer.push(nl_node);
            let previous_line_node = self.previous_line_node();
            let nodes = std::mem::take(&mut self.node_buffer);
            let comments = std::mem::take(&mut self.comment_buffer);
            let line = Line::from_nodes(&self.nodes, previous_line_node, nodes, comments);
            self.line_buffer.push(line);
        }
        self.pos = nl_token.epos;
        Ok(())
    }

    /// When we hit a semicolon, the next token may require a different rule
    /// set, so we need to reset the analyzer's rule stack.
    fn handle_semicolon(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        if !self.rule_stack.is_empty() {
            self.rules = self.rule_stack[0];
            self.rule_stack.clear();
        }
        self.add_node_to_buffer(source, m, T::Semicolon)
    }

    /// When we hit "as" in a create function or table statement, the
    /// following syntax should be parsed using the main (select) rules,
    /// unless the next token is a quoted name.
    fn handle_ddl_as(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        self.add_node_to_buffer(source, m, T::UntermKeyword)?;

        let quoted_name_rule = self.get_rule("quoted_name");
        let comment_rule = self.get_rule("comment");

        let quoted_name_pattern = format!(
            r"({}|\s)*{}",
            comment_rule.pattern, quoted_name_rule.pattern
        );
        let program = compile_raw(&quoted_name_pattern);
        let tail = &source[self.pos..];
        let quoted_name_match = match_program_at(&program, tail, 0)?;

        if quoted_name_match.is_none() {
            if self.rule_stack.is_empty() {
                return Err(FatalError::new(format!(
                    "Internal Error! Open an issue. Could not parse DDL 'as' at pos {}. Context: \
                     {}",
                    char_pos(source, self.pos),
                    context(source, self.pos, 50)
                ))
                .into());
            }
            self.pop_rules();
        }
        Ok(())
    }

    /// When we hit ">", it could be a closing bracket, the ">" operator, or
    /// the first character of another operator, like ">>".  We need to first
    /// assume it's a closing bracket, but if that raises a lexing error, we
    /// need to try to match the source again against the operator rule, to
    /// get the whole operator token.
    fn handle_closing_angle_bracket(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        match self.add_node_to_buffer(source, m, T::BracketClose) {
            Err(LexError::Sqlfmt(SqlfmtError::Bracket(_))) => {
                let operator_rule = self.get_rule("operator");
                let operator_pattern = format!(r"\s*{}", operator_rule.pattern);
                let program = compile_raw(&operator_pattern);
                let operator_match =
                    match_program_at(&program, source, self.pos)?.ok_or_else(|| {
                        FatalError::new(format!(
                            "Internal Error! Open an issue. Could not parse closing bracket '>' \
                             at pos {}. Context: {}",
                            char_pos(source, self.pos),
                            context(source, self.pos, 10)
                        ))
                    })?;
                self.add_node_to_buffer(source, &operator_match, T::Operator)
            }
            other => other,
        }
    }

    /// Mostly, when we encounter a set operator (like union) we just want to
    /// add a token with a SET_OPERATOR type.  However, EXCEPT is an
    /// overloaded keyword in some dialects (BigQuery) that support
    /// `select * except (fields)`.  In that case, except should be a
    /// WORD_OPERATOR.
    fn handle_set_operator(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        let previous_node = self.previous_node();
        let prefix = &source[m.match_start..m.token_start];
        let token_text = &source[m.token_start..m.token_end];
        let mut token = Token::from_match(
            T::SetOperator,
            prefix,
            token_text,
            m.match_start,
            m.token_end,
        );
        let (prev_token, _) = self.nodes.get_previous_token(previous_node);
        if token_text.to_lowercase() == "except"
            && prev_token.is_some_and(|t| t.token_type == T::Star)
        {
            token.token_type = T::WordOperator;
        }
        let epos = token.epos;
        let node = self
            .node_manager
            .create_node(&mut self.nodes, source, token, previous_node)
            .map_err(LexError::Sqlfmt)?;
        self.node_buffer.push(node);
        self.pos = epos;
        Ok(())
    }

    /// We don't know if a token like "-3" or "+4" is properly a unary
    /// operator, or a poorly-spaced binary operator, so we have to check the
    /// previous node.
    fn handle_number(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        let first_char = source[m.token_start..].chars().next().unwrap_or(' ');
        if first_char == '+' || first_char == '-' {
            if let Some(previous_node) = self.previous_node() {
                let (prev_token, _) = self.nodes.get_previous_token(Some(previous_node));
                if prev_token.is_some_and(|t| {
                    matches!(
                        t.token_type,
                        T::Number | T::Name | T::QuotedName | T::StatementEnd | T::BracketClose
                    )
                }) {
                    // This is a binary operator. Create a new match for only
                    // the operator token
                    let op_prog = compile_raw(r"\s*(\+|-)");
                    let op_match =
                        match_program_at(&op_prog, source, self.pos)?.ok_or_else(|| {
                            FatalError::new(
                                "Internal error! Could not match symbol of binary operator",
                            )
                        })?;
                    self.add_node_to_buffer(source, &op_match, T::Operator)?;
                    // we don't have to handle the rest of the number; this
                    // will get called again by the lex loop
                    return Ok(());
                }
            }
        }

        // in all other cases, this is a number with/out a unary operator, and
        // we lex it as a single token
        self.add_node_to_buffer(source, m, T::Number)
    }

    /// Reserved keywords can be used in most dialects as table or column
    /// names without quoting if they are qualified.
    fn handle_reserved_keyword(
        &mut self,
        action: &Action,
        source: &str,
        m: &RuleMatch,
    ) -> LexResult<()> {
        let Some(previous_node) = self.previous_node() else {
            return self.perform(action, source, m);
        };

        let (previous_token, _) = self.nodes.get_previous_token(Some(previous_node));
        if previous_token.is_some_and(|t| t.token_type == T::Dot) {
            let prefix = &source[m.match_start..m.token_start];
            let token_text = &source[m.token_start..m.token_end];
            let token = Token::from_match(T::Name, prefix, token_text, m.match_start, m.token_end);
            if token.prefix.is_empty() {
                let epos = token.epos;
                let node = self
                    .node_manager
                    .create_node(&mut self.nodes, source, token, Some(previous_node))
                    .map_err(LexError::Sqlfmt)?;
                self.node_buffer.push(node);
                self.pos = epos;
                return Ok(());
            }
        }

        // in all other cases, this is a keyword.
        self.perform(action, source, m)
    }

    /// Checks to see if we're at depth 0 (assuming this is a name); if so,
    /// then take the passed action, otherwise lex it as a name.
    fn handle_nonreserved_top_level_keyword(
        &mut self,
        action: &Action,
        source: &str,
        m: &RuleMatch,
    ) -> LexResult<()> {
        let prefix = &source[m.match_start..m.token_start];
        let token_text = &source[m.token_start..m.token_end];
        let token = Token::from_match(T::Name, prefix, token_text, m.match_start, m.token_end);
        let previous_node = self.previous_node();
        let node = self
            .node_manager
            .create_node(&mut self.nodes, source, token.clone(), previous_node)
            .map_err(LexError::Sqlfmt)?;
        if !self.nodes.get(node).open_brackets.is_empty() {
            self.node_buffer.push(node);
            self.pos = token.epos;
            Ok(())
        } else {
            self.handle_reserved_keyword(action, source, m)
        }
    }

    /// Makes a nested call to the lex loop, with the new ruleset activated.
    fn lex_ruleset(&mut self, new_rules: &'static [Rule], source: &str) -> LexResult<()> {
        self.push_rules(new_rules);
        match self.lex(source) {
            Err(LexError::ControlFlow(ControlFlowError::StopRulesetLexing)) => {
                self.pop_rules();
                Ok(())
            }
            other => other,
        }
    }

    /// Lexes tags like {% elif ... %} and {% else %} that continue an open
    /// jinja block.
    fn handle_jinja_block_keyword(&mut self, source: &str, m: &RuleMatch) -> LexResult<()> {
        let Some(current_node) = self.previous_node() else {
            return Err(self.raise_sqlfmt_bracket_error(source, m).into());
        };
        let previous_node = match self.nodes.get(current_node).open_jinja_blocks.last() {
            Some(start_tag) => self.nodes.get(*start_tag).previous_node,
            // {% if foo %}{% else %} is allowed, but then the previous node
            // won't have any open jinja blocks yet; when creating the node,
            // we check to make sure these match
            None => Some(current_node),
        };
        self.add_node_with_prev(source, m, T::JinjaBlockKeyword, previous_node)?;
        Err(ControlFlowError::StopRulesetLexing.into())
    }

    /// Lexes tags like {% set foo %} and {% call my_macro %} that open a
    /// jinja block that can contain arbitrary data.
    ///
    /// This can get called from the jinja ruleset, in which case we need to
    /// raise an additional StopRulesetLexing after the jinja data segment is
    /// fully lexed.
    fn handle_jinja_data_block_start(
        &mut self,
        source: &str,
        m: &RuleMatch,
        new_ruleset: RulesetId,
        raises: bool,
    ) -> LexResult<()> {
        self.add_node_to_buffer(source, m, T::JinjaBlockStart)?;
        let new_rules = match new_ruleset {
            RulesetId::Current => self.rules,
            other => rules::ruleset(other),
        };
        self.lex_ruleset(new_rules, source)?;
        if raises {
            return Err(ControlFlowError::StopRulesetLexing.into());
        }
        Ok(())
    }

    /// Lexes tags like {% endif %} and {% endfor %} that close an open jinja
    /// block.
    fn handle_jinja_block_end(
        &mut self,
        source: &str,
        m: &RuleMatch,
        reset_sql_depth: bool,
    ) -> LexResult<()> {
        let Some(current_node) = self.previous_node() else {
            return Err(self.raise_sqlfmt_bracket_error(source, m).into());
        };
        let start_tag = match self.nodes.get(current_node).open_jinja_blocks.last() {
            Some(start_tag) => *start_tag,
            // {% if foo %}{% else %} is allowed, but then the previous node
            // won't have any open jinja blocks yet; when creating the node,
            // we check to make sure these match
            None => current_node,
        };

        self.add_node_to_buffer(source, m, T::JinjaBlockEnd)?;

        if reset_sql_depth {
            let open_brackets = self.nodes.get(start_tag).open_brackets.clone();
            let new_node = self.previous_node().expect("previous node");
            self.nodes.get_mut(new_node).open_brackets = open_brackets;
        }

        Err(ControlFlowError::StopRulesetLexing.into())
    }

    /// Lexes potentially nested statements, like jinja statements or c-style
    /// block comments.
    fn handle_potentially_nested_tokens(
        &mut self,
        source: &str,
        m: &RuleMatch,
        start_name: &'static str,
        end_name: &'static str,
        token_type: T,
    ) -> LexResult<()> {
        let start_rule = self.get_rule(start_name);
        let end_rule = self.get_rule(end_name);

        let pos = m.match_start;
        let spos = m.token_start;
        let mut epos = m.token_end;
        let prefix = source[pos..spos].to_owned();

        // construct a new regex that will match the first instance of either
        // the ending or nesting rules
        let program = compile_raw(&format!(
            "{}{}",
            MAYBE_WHITESPACES,
            group(&[start_rule.pattern.as_str(), end_rule.pattern.as_str()])
        ));

        loop {
            epos = self.search_for_terminating_token(
                start_name,
                &program,
                &start_rule.program,
                &source[epos..],
                epos,
            )?;
            if start_name != "jinja_expression_start" {
                break;
            }
            // jinja expressions can contain nested dictionaries whose
            // brackets might incorrectly match; e.g., {{ {'a': {'b': 1}} }}.
            // We use the jinja lexer on our match to ensure that the last
            // token is a jinja variable_end token; if it's not, we keep
            // searching.
            let final_token_type = crate::jinja_lex::lex_last_token_type(&source[spos..epos])?;
            if final_token_type == "variable_end" {
                break;
            }
        }

        let token_text = source[spos..epos].to_owned();
        let token = Token::from_match(token_type, &prefix, &token_text, pos, epos);
        let previous_node = self.previous_node();
        let node = self
            .node_manager
            .create_node(&mut self.nodes, source, token, previous_node)
            .map_err(LexError::Sqlfmt)?;
        self.node_buffer.push(node);
        self.pos = epos;
        Ok(())
    }

    /// The error for a closing bracket that appears before its opening
    /// bracket.
    fn raise_sqlfmt_bracket_error(&self, source: &str, m: &RuleMatch) -> SqlfmtError {
        let raw_token = &source[m.token_start..m.token_end];
        SqlfmtError::Bracket(format!(
            "Encountered closing bracket '{}' at position {}, before matching opening bracket. \
             Context: {}",
            raw_token,
            char_pos(source, m.token_start),
            context(source, m.token_start, 50)
        ))
    }
}

/// The number of characters before a byte position, which is how the original
/// program reports positions in its error messages.
pub fn char_pos(source: &str, byte_pos: usize) -> usize {
    source
        .get(..byte_pos)
        .map(|prefix| prefix.chars().count())
        .unwrap_or_else(|| source.chars().count())
}

/// The next `n` characters of the source starting at `byte_pos`, for use in
/// error messages.
pub fn context(source: &str, byte_pos: usize, n: usize) -> &str {
    let remaining = &source[byte_pos.min(source.len())..];
    let end = remaining
        .char_indices()
        .nth(n)
        .map(|(idx, _)| idx)
        .unwrap_or(remaining.len());
    &remaining[..end]
}
