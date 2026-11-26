// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.regex;

import java.util.ArrayList;
import java.util.List;

/** The abstract syntax tree of a parsed regular expression, with its matcher. */
public abstract class RegexNodes {

  /** A step the matcher runs after a node matched, to try the rest of the pattern. */
  @FunctionalInterface
  public interface Step {
    public boolean run(RegexContext context, int position);
  }

  /** The base of every pattern node. */
  public abstract static class Node {
    /** Tries to match this node at the position, continuing with the next step. */
    public abstract boolean match(RegexContext context, int position, Step next);
  }

  /** A concatenation of nodes, all of which must match in order. */
  static final class Concat extends Node {
    private final List<Node> children;

    Concat(List<Node> children) {
      this.children = children;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      return matchFrom(context, position, 0, next);
    }

    private boolean matchFrom(RegexContext context, int position, int index, Step next) {
      if (index == children.size()) {
        return next.run(context, position);
      }
      int i = index;
      Node child = children.get(i);
      return child.match(context, position, (c, p) -> matchFrom(c, p, i + 1, next));
    }
  }

  /** A disjunction: any of the alternatives must match. */
  static final class Disjunction extends Node {
    private final List<Node> alternatives;

    Disjunction(List<Node> alternatives) {
      this.alternatives = alternatives;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      for (Node alternative : alternatives) {
        if (alternative.match(context, position, next)) {
          return true;
        }
      }
      return false;
    }
  }

  /** A single character, possibly matched case insensitively. */
  static final class CharacterNode extends Node {
    private final int codeUnit;
    private final boolean ignoreCase;

    CharacterNode(int codeUnit, boolean ignoreCase) {
      this.codeUnit = codeUnit;
      this.ignoreCase = ignoreCase;
    }

    /** Returns the code unit the node matches. */
    int codeUnit() {
      return codeUnit;
    }

    /** Returns whether the node matches both cases of the unit. */
    boolean ignoreCase() {
      return ignoreCase;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      if (position < context.inputLength()
          && context.matchesUnit(position, codeUnit, ignoreCase)) {
        return next.run(context, position + 1);
      }
      return false;
    }
  }

  /** A character class: a set of ranges, possibly negated. */
  static final class ClassNode extends Node {
    private final List<int[]> ranges;
    private final List<Node> classes;
    private final boolean negated;
    private final boolean ignoreCase;

    ClassNode(List<int[]> ranges, List<Node> classes, boolean negated, boolean ignoreCase) {
      this.ranges = ranges;
      this.classes = classes;
      this.negated = negated;
      this.ignoreCase = ignoreCase;
    }

    /** Returns the code unit ranges the class matches. */
    List<int[]> ranges() {
      return ranges;
    }

    /** Returns the character classes the class contains. */
    List<Node> classes() {
      return classes;
    }

    /** Returns whether the class matches both cases of a letter. */
    boolean ignoreCase() {
      return ignoreCase;
    }

    /** Returns whether the class matches every unit but the ones it lists. */
    boolean negated() {
      return negated;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      if (position >= context.inputLength()) {
        return false;
      }
      boolean contained = context.classContains(this, position);
      if (contained == negated) {
        return false;
      }
      return next.run(context, position + 1);
    }
  }

  /** A dot, matching any character except line terminators unless the s flag is set. */
  static final class DotNode extends Node {
    private final boolean dotAll;

    DotNode(boolean dotAll) {
      this.dotAll = dotAll;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      if (position >= context.inputLength()) {
        return false;
      }
      if (!dotAll && context.isLineTerminator(position)) {
        return false;
      }
      return next.run(context, position + 1);
    }
  }

  /** The ^ assertion, matching at the start of the input or of a line with the m flag. */
  static final class StartNode extends Node {
    private final boolean multiline;

    StartNode(boolean multiline) {
      this.multiline = multiline;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      if (position != 0) {
        if (!multiline || position > context.inputLength()
            || !context.isLineFeed(position - 1)) {
          return false;
        }
      }
      return next.run(context, position);
    }
  }

  /** The $ assertion, matching at the end of the input or before a line terminator. */
  static final class EndNode extends Node {
    private final boolean multiline;

    EndNode(boolean multiline) {
      this.multiline = multiline;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      if (position != context.inputLength()) {
        if (!multiline || !context.isLineFeed(position)) {
          return false;
        }
      }
      return next.run(context, position);
    }
  }

  /** The \b and \B word boundary assertions. */
  static final class BoundaryNode extends Node {
    private final boolean negated;

    BoundaryNode(boolean negated) {
      this.negated = negated;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      boolean before = position > 0 && context.isWordChar(position - 1);
      boolean after = position < context.inputLength() && context.isWordChar(position);
      boolean boundary = before != after;
      if (boundary == negated) {
        return false;
      }
      return next.run(context, position);
    }
  }

  /** A look ahead assertion, positive or negative. */
  static final class LookaheadNode extends Node {
    private final Node child;
    private final boolean negated;

    LookaheadNode(Node child, boolean negated) {
      this.child = child;
      this.negated = negated;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      boolean matched = child.match(context, position, (c, p) -> true);
      if (matched == negated) {
        return false;
      }
      return next.run(context, position);
    }
  }

  /** A look behind assertion, positive or negative. */
  static final class LookbehindNode extends Node {
    private final Node child;
    private final boolean negated;

    LookbehindNode(Node child, boolean negated) {
      this.child = child;
      this.negated = negated;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      int[] marks = context.captures();
      boolean matched = context.matchBackwards(child, position);
      boolean result = matched != negated;
      if (!result) {
        System.arraycopy(marks, 0, context.captures(), 0, marks.length);
      }
      if (!result) {
        return false;
      }
      return next.run(context, position);
    }
  }

  /** A capture group, a non capturing group, or a named capture group. */
  static final class GroupNode extends Node {
    final int index;
    final String name;
    private final Node child;

    GroupNode(int index, String name, Node child) {
      this.index = index;
      this.name = name;
      this.child = child;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      if (index < 0) {
        return child.match(context, position, next);
      }
      int[] marks = context.captures();
      int savedStart = marks[index * 2];
      int savedEnd = marks[index * 2 + 1];
      marks[index * 2] = position;
      boolean matched = child.match(context, position, (c, p) -> {
        int[] inner = c.captures();
        int previousEnd = inner[index * 2 + 1];
        inner[index * 2 + 1] = p;
        if (next.run(c, p)) {
          return true;
        }
        inner[index * 2 + 1] = previousEnd;
        return false;
      });
      if (!matched) {
        marks[index * 2] = savedStart;
        marks[index * 2 + 1] = savedEnd;
      }
      return matched;
    }
  }

  /** A back reference to a numbered or named capture group. */
  static final class BackreferenceNode extends Node {
    private final int index;
    private final boolean ignoreCase;

    BackreferenceNode(int index, boolean ignoreCase) {
      this.index = index;
      this.ignoreCase = ignoreCase;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      int[] marks = context.captures();
      int start = marks[index * 2];
      int end = marks[index * 2 + 1];
      if (start < 0 || end < 0) {
        return next.run(context, position);
      }
      int length = end - start;
      if (position + length > context.inputLength()) {
        return false;
      }
      for (int i = 0; i < length; i++) {
        if (!context.unitsEqual(context.charAt(start + i), context.charAt(position + i),
            ignoreCase)) {
          return false;
        }
      }
      return next.run(context, position + length);
    }
  }

  /** A repeated node, greedy or lazy, at least min and at most max times. */
  static final class RepeatNode extends Node {
    private final Node child;
    private final int min;
    private final int max;
    private final boolean greedy;

    RepeatNode(Node child, int min, int max, boolean greedy) {
      this.child = child;
      this.min = min;
      this.max = max;
      this.greedy = greedy;
    }

    @Override
    public boolean match(RegexContext context, int position, Step next) {
      if (isSimple(child)) {
        return matchSimple(context, position, next);
      }
      return matchRecursively(context, position, 0, next);
    }

    /** Returns true when the repeated node matches exactly one character or nothing. */
    private static boolean isSimple(Node node) {
      return node instanceof CharacterNode || node instanceof ClassNode
          || node instanceof DotNode;
    }

    /** Matches a repeated single character node without recursion. */
    private boolean matchSimple(RegexContext context, int position, Step next) {
      int limit = context.inputLength();
      if (greedy) {
        int maxCount = 0;
        while (maxCount < max && position + maxCount < limit
            && matchesAt(context, position + maxCount)) {
          maxCount++;
        }
        if (maxCount < min) {
          return false;
        }
        for (int count = maxCount; count >= min; count--) {
          if (next.run(context, position + count)) {
            return true;
          }
        }
        return false;
      }
      // A lazy repetition extends one unit at a time, and stops as soon as the rest matches.
      int count = 0;
      while (count < min) {
        if (position + count >= limit || !matchesAt(context, position + count)) {
          return false;
        }
        count++;
      }
      while (true) {
        if (next.run(context, position + count)) {
          return true;
        }
        if (count >= max || position + count >= limit
            || !matchesAt(context, position + count)) {
          return false;
        }
        count++;
      }
    }

    /** Returns whether the repeated child matches the single unit at the position. */
    private boolean matchesAt(RegexContext context, int position) {
      if (position >= context.inputLength()) {
        return false;
      }
      if (child instanceof CharacterNode unit) {
        return context.matchesUnit(position, unit.codeUnit(), unit.ignoreCase());
      }
      if (child instanceof ClassNode set) {
        return context.classContains(set, position) != set.negated();
      }
      if (child instanceof DotNode dot) {
        return dot.match(context, position, (c, p) -> true);
      }
      boolean[] matched = new boolean[1];
      child.match(context, position, (c, p) -> {
        matched[0] = true;
        return true;
      });
      return matched[0];
    }

    /** Matches a repeated complex node by recursion over the repetition count. */
    private boolean matchRecursively(RegexContext context, int position, int count, Step next) {
      if (count < min) {
        return repeatMore(context, position, count, next);
      }
      if (greedy) {
        if (count < max && repeatOnce(context, position, count, next)) {
          return true;
        }
        return next.run(context, position);
      }
      if (next.run(context, position)) {
        return true;
      }
      return count < max && repeatOnce(context, position, count, next);
    }

    /** Repeats the child once, then continues the repetition, stopping on empty matches. */
    private boolean repeatOnce(RegexContext context, int position, int count, Step next) {
      int[] marks = context.captures();
      int[] saved = marks.clone();
      boolean matched = child.match(context, position, (c, p) -> {
        if (p == position && count >= min) {
          // An empty repetition cannot make progress; stop the repetition here.
          return next.run(c, p);
        }
        return matchRecursively(c, p, count + 1, next);
      });
      if (!matched) {
        System.arraycopy(saved, 0, marks, 0, saved.length);
      }
      return matched;
    }

    /** Repeats the child until the minimum count is reached. */
    private boolean repeatMore(RegexContext context, int position, int count, Step next) {
      if (position >= context.inputLength() && count < min) {
        return false;
      }
      int[] marks = context.captures();
      int[] saved = marks.clone();
      boolean matched = child.match(context, position, (c, p) -> {
        if (p == position) {
          return false;
        }
        return matchRecursively(c, p, count + 1, next);
      });
      if (!matched) {
        System.arraycopy(saved, 0, marks, 0, saved.length);
      }
      return matched;
    }

    /** Returns whether the repeated child can match the empty string. */
    static boolean canMatchEmpty(Node node) {
      if (node instanceof CharacterNode || node instanceof ClassNode || node instanceof DotNode) {
        return false;
      }
      if (node instanceof RepeatNode repeat) {
        return repeat.min == 0 || canMatchEmpty(repeat.child);
      }
      if (node instanceof GroupNode group) {
        return canMatchEmpty(group.child);
      }
      if (node instanceof Concat concat) {
        for (Node child : concat.children) {
          if (canMatchEmpty(child)) {
            return true;
          }
        }
        return false;
      }
      if (node instanceof Disjunction disjunction) {
        for (Node child : disjunction.alternatives) {
          if (canMatchEmpty(child)) {
            return true;
          }
        }
        return false;
      }
      if (node instanceof LookaheadNode || node instanceof LookbehindNode) {
        return true;
      }
      return false;
    }

    /** Collects the node's children, for the empty match analysis. */
    static List<Node> childrenOf(Node node) {
      List<Node> children = new ArrayList<>();
      if (node instanceof Concat concat) {
        children.addAll(concat.children);
      }
      return children;
    }
  }
}
