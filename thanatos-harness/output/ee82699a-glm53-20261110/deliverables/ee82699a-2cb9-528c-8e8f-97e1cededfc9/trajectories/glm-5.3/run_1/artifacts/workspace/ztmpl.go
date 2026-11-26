// Template compilation and rendering driver.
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

import "os"

// compile reads (for file templates) and compiles the template.
func (t *Template) compile() error {
	if t.compiled {
		return nil
	}
	if t.filename != "" && t.filename != "<string>" && t.body == "" {
		data, err := os.ReadFile(t.filename)
		if err != nil {
			return wrapChameleonError(raiseErr(newExc("OSError", strVal(
				"[Errno 2] No such file or directory: '"+t.filename+"'"))))
		}
		doc, enc, ct, derr := readBytesBody(data, "utf-8")
		if derr != nil {
			return wrapChameleonError(derr)
		}
		t.body = doc
		t.contentEncoding = enc
		if ct != "" {
			t.contentType = ct
		}
	}
	if t.filename == "" {
		t.filename = "<string>"
	}
	prog, err := buildMacroProgram(t)
	if err != nil {
		return wrapChameleonError(err)
	}
	t.macros = prog.macroNames
	t.compiled = true
	return nil
}

// renderToStream renders the compiled program to a string.
func (t *Template) renderToStream(vars []Var) (string, error) {
	out, err := runMacroProgram(t, vars)
	if err != nil {
		return "", wrapChameleonError(err)
	}
	return out, nil
}
