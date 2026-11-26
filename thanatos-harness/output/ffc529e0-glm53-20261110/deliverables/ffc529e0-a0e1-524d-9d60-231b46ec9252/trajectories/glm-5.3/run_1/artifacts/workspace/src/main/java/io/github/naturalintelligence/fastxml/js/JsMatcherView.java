// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import io.github.naturalintelligence.fastxml.pathmatcher.MatcherView;

/** A path-expression-matcher view, as the parser passes it to callbacks and options. */
public final class JsMatcherView extends JsHost {

  private final MatcherView view;

  private JsMatcherView(MatcherView view) {
    this.view = view;
  }

  /** Creates the value holding the given view. */
  public static JsMatcherView of(MatcherView view) {
    return new JsMatcherView(view);
  }

  /** Returns the wrapped view. */
  public MatcherView view() {
    return view;
  }

  /** Returns the path string the view reports, as it converts to a string. */
  public String getPathString() {
    return view.toString();
  }

  @Override
  public String toDisplayString() {
    return view.toString();
  }
}
