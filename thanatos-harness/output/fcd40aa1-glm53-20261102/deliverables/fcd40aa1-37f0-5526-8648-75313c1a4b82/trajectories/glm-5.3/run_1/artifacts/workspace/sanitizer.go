// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

// Consumes an HTML stream, and dispatches events to a policy object which
// decides which elements and attributes to allow.

// policy receives events based on the HTML stream, and applies a policy to
// decide what HTML constructs to allow.  Typically, implementations use an
// htmlStreamRenderer to produce the sanitized output.
type policy interface {
	htmlStreamEventReceiver
}

// htmlStreamEventProcessor wraps an event receiver to reinterpret parse
// events.
type htmlStreamEventProcessor interface {
	// wrap returns the receiver that will receive the events instead.
	wrap(sink htmlStreamEventReceiver) htmlStreamEventReceiver
}

// identityProcessor passes events through unchanged.
type identityProcessor struct{}

func (identityProcessor) wrap(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
	return sink
}

// sanitize sanitizes the given HTML by applying the given policy to it.
func sanitize(html string, p policy) {
	sanitizeWithPreprocessor(html, p, identityProcessor{})
}

// sanitizeWithPreprocessor sanitizes the given HTML by applying the given
// policy to it, letting preprocessor wrap the policy to reinterpret parse
// events.
// composeProcessors returns the processor that applies a then b, so that a
// sees the events first.
func composeProcessors(a, b htmlStreamEventProcessor) htmlStreamEventProcessor {
	if a == nil || isIdentityProcessor(a) {
		return b
	}
	if b == nil || isIdentityProcessor(b) {
		return a
	}
	return composedProcessors{a: a, b: b}
}

// isIdentityProcessor reports whether p is the identity processor.
func isIdentityProcessor(p htmlStreamEventProcessor) bool {
	_, ok := p.(identityProcessor)
	return ok
}

// composedProcessors applies two processors in order.
type composedProcessors struct {
	a htmlStreamEventProcessor
	b htmlStreamEventProcessor
}

func (c composedProcessors) wrap(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
	return c.b.wrap(c.a.wrap(sink))
}

func sanitizeWithPreprocessor(html string, p policy, preprocessor htmlStreamEventProcessor) {
	receiver := initializePolicy(p, preprocessor)

	receiver.openDocument()

	lexer := newHtmlLexer(html)
	attrs := make([]string, 0, 8)
	foreignContent := newForeignContentContext()
	for lexer.hasNext() {
		token, _ := lexer.next()
		switch token.typ {
		case textToken:
			receiver.text(decodeHtml(html[token.start:token.end], false))
		case unescapedToken:
			receiver.text(stripBannedCodeunits(html[token.start:token.end]))
		case tagBeginToken:
			if html[token.start+1] == '/' { // A close tag.
				elementName := canonicalElementName(html[token.start+2 : token.end])
				ended := false
				for lexer.hasNext() {
					// skip tokens until we see a ">"
					if tok, _ := lexer.next(); tok.typ == tagEndToken {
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
				selfClosing := false
				ended := false
			tagBody:
				for lexer.hasNext() {
					tagBodyToken, _ := lexer.next()
					switch tagBodyToken.typ {
					case attrNameToken:
						if !attrsReadyForName {
							// Last attribute added was valueless.
							attrs = append(attrs, attrs[len(attrs)-1])
						} else {
							attrsReadyForName = false
						}
						attrs = append(attrs, canonicalAttributeName(
							html[tagBodyToken.start:tagBodyToken.end]))
					case attrValueToken:
						attributeContentRaw := stripQuotes(
							html[tagBodyToken.start:tagBodyToken.end])
						attrs = append(attrs, decodeHtml(attributeContentRaw, true))
						attrsReadyForName = true
					case tagEndToken:
						// htmlInputSplitter only combines the solidus with the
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
				elementName := canonicalElementName(
					html[token.start+1 : token.end])
				// Decided before the policy sees the attributes, since it may
				// edit them.
				closesItself := foreignContent.processStartTag(
					elementName, attrs, selfClosing)
				if closesItself && isTagFollowedByLiteralContent(elementName) {
					// The splitter tentatively chose an HTML raw-text or RCDATA
					// mode from the name alone.  Foreign elements stay in the
					// data state, and this one has already closed.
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

// stripQuotes strips a balanced quote pair from an encoded attribute value.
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
				// but generally do not deal with missing right : <img src="foo.png>
			}
			return encodedAttributeValue[start : n-1]
		}
	}
	return encodedAttributeValue
}

// initializePolicy wires the balancer between the policy and the
// preprocessor.
func initializePolicy(p policy, preprocessor htmlStreamEventProcessor) htmlStreamEventReceiver {
	balancer := newTagBalancingHtmlStreamEventReceiver(p)

	// According to Opera the maximum table nesting depth seen in the wild is
	// 795, but 99.99% of documents have a table nesting depth of less than 22.
	// Since each table has a nesting depth of 4 (incl. TBODY), this leads to a
	// document depth of 90 (incl. HTML & BODY).
	// Obviously table nesting depth is not the same as whole document depth,
	// but it is the best proxy I have available.
	// See http://devfiles.myopera.com/articles/590/maxtabledepth-url.htm for
	// the original data.

	// Webkit defines the maximum HTML parser tree depth as 512.
	// http://trac.webkit.org/browser/trunk/Source/WebCore/page/Settings.h#L408
	// static const unsigned defaultMaximumHTMLParserDOMTreeDepth = 512;

	// The first number gives us a lower bound on the nesting depth we allow,
	// 90, and the second gives us an upper bound: 512.
	// We do not want to bump right up against that limit.
	// 256 is substantially larger than the lower bound and well clear of the
	// upper bound.
	balancer.setNestingLimit(256)
	return preprocessor.wrap(balancer)
}
