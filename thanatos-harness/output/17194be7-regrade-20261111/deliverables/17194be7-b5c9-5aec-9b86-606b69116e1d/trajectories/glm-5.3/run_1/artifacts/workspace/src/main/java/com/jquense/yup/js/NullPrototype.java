// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * An object without a prototype, as {@code Object.create(null)} makes: it has no inherited members at all,
 * so reading one of the object prototype's members of it answers undefined, and assigning to a section that is
 * not one of its own fails on that undefined. The library's locale is such an object.
 */
public interface NullPrototype extends HasOwnKeys {}
