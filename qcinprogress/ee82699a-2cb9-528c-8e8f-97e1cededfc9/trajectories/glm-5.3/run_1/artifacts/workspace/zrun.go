// Macro program construction from the parsed element tree and program
// execution.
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

// macroProgram is the compiled template program.
type macroProgram struct {
	macroNames []string
	items      []*elemItem
	body       string
}

// buildMacroProgram parses the template body into the element program and
// collects macro names.
func buildMacroProgram(t *Template) (*macroProgram, error) {
	namespaces := map[string]string{
		"xmlns": XMLNS_NS,
		"xml":   XML_NS,
		"tal":   TAL_NS,
		"metal": METAL_NS,
		"i18n":  I18N_NS,
		"meta":  META_NS,
	}
	restricted := !t.opts.UnrestrictedNamespace
	var toks []*Token
	if t.mode == "text" {
		toks = []*Token{newToken(t.body, 0, t.body, t.filename)}
	} else {
		toks = iterXML(t.body, t.filename)
	}
	items, err := parseElementProgram(toks, namespaces, restricted)
	if err != nil {
		return nil, err
	}
	prog := &macroProgram{items: items, body: t.body}
	for _, item := range items {
		if item.kind == "element" {
			for _, k := range item.start.nsOrder {
				if k.ns == METAL_NS && k.name == "define-macro" {
					prog.macroNames = append(prog.macroNames, mangleName(item.start.nsAttrs[k]))
				}
			}
		}
	}
	return prog, nil
}

// runMacroProgram executes the compiled program.
func runMacroProgram(t *Template, vars []Var) (string, error) {
	prog, err := buildMacroProgram(t)
	if err != nil {
		return "", err
	}
	scope := newScope()
	for _, v := range vars {
		scope.setLocal(v.Name, v.Value)
	}
	repeat := &repeatDictT{d: newDict()}
	scope.setLocal("repeat", repeat)
	scope.setLocal("nothing", NoneVal)
	scope.setLocal("template", &pyTemplateT{t: t})
	var out strings.Builder
	for _, item := range prog.items {
		s, err := renderStaticItem(item, scope)
		if err != nil {
			return "", err
		}
		out.WriteString(s)
	}
	return out.String(), nil
}

// renderStaticItem renders an item that contains no dynamic markup.
func renderStaticItem(item *elemItem, scope *pyScopeT) (string, error) {
	switch item.kind {
	case "text":
		return item.token.s, nil
	case "comment", "cdata", "declaration", "default":
		return item.token.s, nil
	case "processing_instruction", "xml_declaration":
		return item.token.s, nil
	case "element":
		var b strings.Builder
		start, err := renderStaticStart(item.start)
		if err != nil {
			return "", err
		}
		b.WriteString(start)
		for _, child := range item.children {
			s, err := renderStaticItem(child, scope)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		}
		if item.end != nil {
			b.WriteString(renderStaticEnd(item.end))
		}
		return b.String(), nil
	}
	return item.token.s, nil
}

func renderStaticStart(node *parseNode) (string, error) {
	var b strings.Builder
	b.WriteString(node.prefix)
	b.WriteString(node.name)
	for _, a := range node.attrs {
		b.WriteString(a.space)
		b.WriteString(a.name)
		if a.eq != "" {
			b.WriteString(a.eq)
			if a.quote != "" {
				b.WriteString(a.quote)
				b.WriteString(a.value)
				b.WriteString(a.quote)
			} else {
				b.WriteString(a.value)
			}
		}
	}
	b.WriteString(node.suffix)
	return b.String(), nil
}

func renderStaticEnd(node *parseNode) string {
	return node.prefix + node.name + node.suffix
}
