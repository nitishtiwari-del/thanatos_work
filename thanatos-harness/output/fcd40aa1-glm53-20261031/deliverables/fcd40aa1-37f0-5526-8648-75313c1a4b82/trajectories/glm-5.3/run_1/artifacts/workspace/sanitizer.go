package sanitizer

// Sanitize sanitizes the given HTML by applying the given policy to it.
//
// A policy renders the things it accepts and does nothing on the things it
// rejects; use a stream renderer to render content to an output buffer.
//
// html may be empty.  The policy may keep state from one call to the next, so
// confine one to the sanitization it is applied to.
func Sanitize(html string, policy Policy) {
	SanitizeWithPreprocessor(html, policy, identityProcessor{})
}

// SanitizeWithPreprocessor sanitizes the given HTML by applying the given policy
// to it, wrapping the policy with the preprocessor first.
//
// A preprocessor receives HTML events before the policy, so the policy is applied
// to anything it adds.  Preprocessors are not in the trusted computing base,
// since they cannot bypass the policy.
func SanitizeWithPreprocessor(html string, policy Policy, preprocessor eventProcessor) {
	sanitizeDriven(html, initializePolicy(policy, preprocessor))
}

// sanitizeDriven runs the lexer over html, handing its events to receiver: text,
// start tags with their attributes and end tags.  Comments, XML prologues and
// processing instructions are dropped.
func sanitizeDriven(html string, receiver streamEventReceiver) {
	receiver.openDocument()

	lexer := newHTMLLexer(html)
	// A policy may remove attributes from the list as it goes, so each tag gets
	// a fresh one.
	var attrs []string
	foreignContent := newForeignContentContext()
	for lexer.hasNext() {
		token := lexer.next()
		switch token.kind {
		case text:
			receiver.text(decodeHTML(html[token.start:token.end], false))
		case unescaped:
			receiver.text(stripBannedCodeUnits(html[token.start:token.end]))
		case tagBegin:
			if html[token.start+1] == '/' { // A close tag.
				elementName := canonicalElementName(html[token.start+2 : token.end])
				ended := false
				for lexer.hasNext() {
					// skip tokens until we see a ">"
					if lexer.next().kind == tagEnd {
						ended = true
						break
					}
				}
				if !ended {
					// The input ended inside the tag.  A browser drops the tag
					// whole, so there is nothing to close.
					break
				}
				receiver.closeTag(elementName)
				foreignContent.processEndTag(elementName)
			} else {
				attrs = attrs[:0]
				attrsReadyForName := true
				var selfClosing, ended bool
			tagBody:
				for lexer.hasNext() {
					tagBodyToken := lexer.next()
					switch tagBodyToken.kind {
					case attrName:
						if !attrsReadyForName {
							// Last attribute added was valueless.
							attrs = append(attrs, attrs[len(attrs)-1])
						} else {
							attrsReadyForName = false
						}
						attrs = append(attrs,
							canonicalAttributeName(html[tagBodyToken.start:tagBodyToken.end]))
					case attrValue:
						attributeContentRaw :=
							stripQuotes(html[tagBodyToken.start:tagBodyToken.end])
						attrs = append(attrs, decodeHTML(attributeContentRaw, true))
						attrsReadyForName = true
					case tagEnd:
						// The splitter only combines the solidus with the
						// greater-than sign when the tokenizer is in a state where
						// the solidus sets the self-closing flag.
						selfClosing = html[tagBodyToken.start] == '/'
						ended = true
						break tagBody
					default:
						// Just drop anything not recognized
					}
				}
				if !ended {
					// The input ended inside the tag.  A browser drops the tag
					// whole, attributes and all; the text before it stands.
					break
				}
				if !attrsReadyForName {
					attrs = append(attrs, attrs[len(attrs)-1])
				}
				elementName := canonicalElementName(html[token.start+1 : token.end])
				// Decided before the policy sees the attributes, since it may edit
				// them.
				closesItself := foreignContent.processStartTag(elementName, attrs, selfClosing)
				if closesItself && isTagFollowedByLiteralContent(elementName) {
					// The splitter tentatively chose an HTML raw-text or RCDATA
					// mode from the name alone.  Foreign elements stay in the data
					// state, and this one has already closed.
					lexer.cancelPendingLiteralContent()
				}
				receiver.openTag(elementName, attrs)
				if closesItself {
					receiver.closeTag(elementName)
				}
			}
		default:
			// Ignore comments, XML prologues, processing instructions, and other
			// stuff that shouldn't show up in the output.
		}
	}

	receiver.closeDocument()
}

// A Policy receives events based on the HTML stream, and applies a policy to
// decide what HTML constructs to allow.  Typically, implementations use a
// stream renderer to produce the sanitized output.
//
// Implementations of this interface are in the trusted computing base.
type Policy interface {
	streamEventReceiver
	// openTag is called when an HTML tag like <foo bar=baz> is seen in the input.
	//
	// elementName is a normalized, lower-case for non-namespaced names, element
	// name.  attrs is a list of alternating attribute name and value pairs.  For
	// efficiency, this list may be mutated by this during this method call, but
	// ownership reverts to the caller on method exit.  The values are raw -- HTML
	// entities have been decoded.
	//
	// Implementations are allowed to remove all disallowed attributes, add
	// necessary attributes, and then pass the list to a stream renderer.
	openTag(elementName string, attrs []string)
	// closeTag is called when an HTML tag like </foo> is seen in the input, and
	// right after openTag for a self-closing tag like <path/> where browsers
	// honor the self-closing flag: on <svg/> and <math/>, and on most tags inside
	// them.
	closeTag(elementName string)
	// text is called when textual content is seen.  textChunk is raw content --
	// HTML entities have been decoded.
	text(textChunk string)
}

// nestingLimit is the depth the balancer bounds the output to.
//
// According to Opera the maximum table nesting depth seen in the wild is 795,
// but 99.99% of documents have a table nesting depth of less than 22.  Since each
// table has a nesting depth of 4 (incl. TBODY), this leads to a document depth
// of 90 (incl. HTML & BODY).  Obviously table nesting depth is not the same as
// whole document depth, but it is the best proxy available.
//
// Webkit defines the maximum HTML parser tree depth as 512.
//
// The first number gives a lower bound on the nesting depth we allow, 90, and
// the second gives an upper bound: 512.  We do not want to bump right up against
// that limit.  256 is substantially larger than the lower bound and well clear
// of the upper bound.
const nestingLimit = 256

// initializePolicy wires the policy to the tag balancer and the preprocessor,
// so that the receiver the sanitizer drives sees balanced events.
func initializePolicy(policy Policy, preprocessor eventProcessor) streamEventReceiver {
	balancer := newTagBalancer(policy)
	balancer.setNestingLimit(nestingLimit)
	return preprocessor.wrap(balancer)
}

// stripQuotes strips the quotes off an attribute value the lexer handed over,
// dealing with the missing left quote a browser tolerates in <img src=foo.png">.
func stripQuotes(encodedAttributeValue string) string {
	n := len(encodedAttributeValue)
	if n > 0 {
		last := encodedAttributeValue[n-1]
		if last == '"' || last == '\'' {
			start := 0
			if n != 1 && last == encodedAttributeValue[0] {
				start = 1
			} else {
				// Browsers deal with missing left quotes : <img src=foo.png">
				// but generally do not deal with missing right :
				// <img src="foo.png>
			}
			return encodedAttributeValue[start : n-1]
		}
	}
	return encodedAttributeValue
}
