// The string interpolation engine (${...} and $name substitution).
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import "strings"

// interpolator is compiler.Interpolator: finds ${...} and $name expressions
// and assigns their substituted value to the target.
type interpolator struct {
	expression *Token
	bracesReq  bool
	translate  bool
	decodeHTML bool
}

// interpSearch finds the next $ substitution, mirroring the braces
// optional/required regexes with greedy .*
func interpSearch(s string, bracesRequired bool) (dollar int, braces bool, exprStart, exprEnd int, varStart, varEnd int, ok bool) {
	for i := 0; i < len(s); i++ {
		if s[i] != '$' {
			continue
		}
		rest := s[i:]
		if strings.HasPrefix(rest, "${") {
			// Greedy: find the LAST closing brace.
			last := strings.LastIndexByte(rest, '}')
			if last > 1 {
				return i, true, i + 2, i + last, 0, 0, true
			}
		}
		if !bracesRequired {
			// $name with an identifier
			j := i + 1
			for j < len(rest) {
				c := rest[j]
				if c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
					(j > i+1 && c >= '0' && c <= '9') {
					j++
					continue
				}
				break
			}
			if j > i+1 {
				return i, false, 0, 0, i + 1, j, true
			}
		}
	}
	return 0, false, 0, 0, 0, 0, false
}

// compile mirrors Interpolator.__call__.
func (in *interpolator) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	var body []stmt
	var nodes []interpNode
	text := in.expression
	_ = in.translate

	for text != nil && text.s != "" {
		matched := text
		dollar, braces, exprStart, exprEnd, varStart, varEnd, ok := interpSearch(matched.s, in.bracesReq)
		if !ok {
			nodes = append(nodes, interpNode{constant: strings.ReplaceAll(text.s, "$$", "$")})
			break
		}
		matchStart := dollar
		part := text.slice(0, matchStart)
		text = text.slice(matchStart, len(text.s))
		if part.s != "" {
			// Count trailing $ characters.
			i := 0
			p := part.s
			for i < len(p) && p[len(p)-i-1] == '$' {
				i++
			}
			skip := i & 1
			nodes = append(nodes, interpNode{constant: strings.ReplaceAll(p, "$$", "$")})
			if skip != 0 {
				text = text.slice(1, len(text.s))
				continue
			}
		}
		var tgt *nameExpr
		if len(body) == 0 {
			tgt = target
		} else {
			tgt = &nameExpr{id: target.id + "_" + itoa(text.pos), kind: 1}
		}
		// The retry loop: shrink the matched expression on failure.
		matchedExprEnd := exprEnd
		if braces {
			matchedExprEnd = len(text.s)
		} else {
			matchedExprEnd = varEnd
		}
		var matchLen int
		if braces {
			matchLen = exprEnd - matchStart
		} else {
			matchLen = varEnd - matchStart
		}
		var stringTok *Token
		for {
			if braces {
				stringTok = text.slice(exprStart, matchedExprEnd)
			} else {
				stringTok = text.slice(varStart, varEnd)
			}
			if in.decodeHTML {
				stringTok = decodeHTMLToken(stringTok)
			}
			if stringTok.s != "" {
				compiler, err := ep(stringTok, true)
				if err != nil {
					// Retry with a shorter match.
					newEnd := matchedExprEnd - 1
					if newEnd <= exprStart {
						return nil, err
					}
					nd, nb, nes, nee, nvs, nve, nok := interpSearch(text.s[:matchedExprEnd-1], in.bracesReq)
					if !nok {
						return nil, err
					}
					_, nb2 := nd, nb
					_, _ = nb2, nes
					_ = nee
					_ = nvs
					_ = nve
					// Re-enter the loop with the smaller window.
					matchedExprEnd = newEnd
					continue
				}
				stmts, err := compiler.assignText(tgt)
				if err != nil {
					newEnd := matchedExprEnd - 1
					if newEnd <= exprStart {
						return nil, err
					}
					if _, _, _, _, _, _, nok := interpSearch(text.s[:newEnd], in.bracesReq); !nok {
						return nil, err
					}
					matchedExprEnd = newEnd
					continue
				}
				body = append(body, stmts...)
			} else {
				s := text.s[:matchLen]
				body = append(body, &assignStmt{
					targets: []expr{tgt, &constExpr{val: strVal(s)}},
				})
			}
			break
		}

		nodes = append(nodes, interpNode{name: tgt.id, exprStr: stringTok.s})
		text = text.slice(matchLen, len(text.s))
	}

	// Build the final assignment.
	var value expr
	if len(nodes) == 1 {
		if nodes[0].name == "" {
			value = &constExpr{val: strVal(nodes[0].constant)}
		} else {
			value = &nameExpr{id: nodes[0].name, kind: 0}
		}
	} else {
		items := make([]expr, 0, len(nodes))
		for _, n := range nodes {
			if n.name == "" {
				items = append(items, &constExpr{val: strVal(n.constant)})
			} else {
				items = append(items, &ifExpExpr{
					test: &compareExpr{
						left:  &nameExpr{id: n.name, kind: 0},
						ops:   []string{"is not"},
						right: []expr{&constExpr{val: NoneVal}},
					},
					body:   &nameExpr{id: n.name, kind: 0},
					orelse: &constExpr{val: strVal("")},
				})
			}
		}
		value = &binExpr{
			left:  &constExpr{val: strVal(strings.Repeat("%s", len(nodes)))},
			op:    "%",
			right: &tupleExpr{items: items},
		}
	}
	body = append(body, &assignStmt{targets: []expr{&nameExpr{id: target.id, kind: 1}, value}})
	return body, nil
}

// interpNode is one node of an interpolated string.
type interpNode struct {
	constant string
	name     string
	exprStr  string
}

// decodeHTMLToken decodes HTML entities in a token.
func decodeHTMLToken(t *Token) *Token {
	decoded := decodeHTMLEntities(t.s)
	return newToken(decoded, t.pos, t.source, t.filename)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
