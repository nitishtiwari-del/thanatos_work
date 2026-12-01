// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.ArrayList;
import java.util.List;

/**
 * A tree traversal which processes the children of a node before the node
 * itself, using an explicit stack so that deep trees cannot overflow the
 * call stack. This mirrors the original's {@code tree_map_reduce}.
 */
public final class TreeMapReduce {
    private TreeMapReduce() {
    }

    /** How to make a node's result from its children's results. */
    @FunctionalInterface
    public interface ResultReducer<C, R> {
        /** Combine the children's results; null means "no result". */
        R apply(C context, List<R> children) throws Html2TextError;
    }

    /** Called before processing each child node. */
    @FunctionalInterface
    public interface ChildPreFn<C, N> {
        /** Called with each child before it is processed. */
        void apply(C context, N node) throws Html2TextError;
    }

    /** Called after processing each child node. */
    @FunctionalInterface
    public interface ChildPostFn<C, R> {
        /** Called with each child's result. */
        void apply(C context, R result) throws Html2TextError;
    }

    /** The result of processing one node. */
    public static final class TreeMapResult<C, N, R> {
        /** The kinds of result. */
        public enum Kind {
            /** A completed result. */
            FINISHED,
            /** Deferred until the children have been processed. */
            PENDING_CHILDREN,
            /** Nothing to add. */
            NOTHING
        }

        /** Which kind this is. */
        public final Kind kind;
        /** The finished result, for FINISHED. */
        public final R finished;
        /** The children to process, for PENDING_CHILDREN. */
        public final List<N> children;
        /** How to make the result, for PENDING_CHILDREN. */
        public final ResultReducer<C, R> cons;
        /** Called before each child, or null. */
        public final ChildPreFn<C, N> prefn;
        /** Called after each child, or null. */
        public final ChildPostFn<C, R> postfn;

        private TreeMapResult(Kind kind, R finished, List<N> children,
                ResultReducer<C, R> cons, ChildPreFn<C, N> prefn, ChildPostFn<C, R> postfn) {
            this.kind = kind;
            this.finished = finished;
            this.children = children;
            this.cons = cons;
            this.prefn = prefn;
            this.postfn = postfn;
        }

        /** A completed result. */
        public static <C, N, R> TreeMapResult<C, N, R> finished(R result) {
            return new TreeMapResult<>(Kind.FINISHED, result, null, null, null, null);
        }

        /** A deferred result, made from the children with the given reducer. */
        public static <C, N, R> TreeMapResult<C, N, R> pending(List<N> children,
                ResultReducer<C, R> cons) {
            return new TreeMapResult<>(Kind.PENDING_CHILDREN, null, children, cons, null, null);
        }

        /** A deferred result with the given child hooks. */
        public static <C, N, R> TreeMapResult<C, N, R> pending(List<N> children,
                ResultReducer<C, R> cons, ChildPreFn<C, N> prefn,
                ChildPostFn<C, R> postfn) {
            return new TreeMapResult<>(Kind.PENDING_CHILDREN, null, children, cons, prefn, postfn);
        }

        /** No result at all. */
        public static <C, N, R> TreeMapResult<C, N, R> nothing() {
            return new TreeMapResult<>(Kind.NOTHING, null, null, null, null, null);
        }
    }

    /** A node whose processing is deferred until its children are done. */
    private static final class PendingNode<C, N, R> {
        final ResultReducer<C, R> construct;
        final ChildPreFn<C, N> prefn;
        final ChildPostFn<C, R> postfn;
        final List<R> children = new ArrayList<>();
        final List<N> toProcess;
        int next;

        PendingNode(ResultReducer<C, R> construct, ChildPreFn<C, N> prefn,
                ChildPostFn<C, R> postfn, List<N> toProcess) {
            this.construct = construct;
            this.prefn = prefn;
            this.postfn = postfn;
            this.toProcess = toProcess;
        }
    }

    /** A node processor: how to turn a node into a result. */
    @FunctionalInterface
    public interface NodeProcessor<C, N, R> {
        /** Process one node. */
        TreeMapResult<C, N, R> process(C context, N node) throws Html2TextError;
    }

    /**
     * Process a tree: each node is processed by {@code processNode}; a node
     * which waits for its children is completed once they are. Returns the
     * top-level result, or null if there is none.
     */
    public static <C, N, R> R treeMapReduce(C context, N top,
            NodeProcessor<C, N, R> processNode) throws Html2TextError {
        // We only expect one child at the top level, which we just return.
        PendingNode<C, N, R> last = new PendingNode<>(
                (ctx, children) -> children.isEmpty() ? null : children.get(children.size() - 1),
                null, null, List.of(top));
        List<PendingNode<C, N, R>> pendingStack = new ArrayList<>();
        while (true) {
            while (last.next < last.toProcess.size()) {
                N node = last.toProcess.get(last.next++);
                if (last.prefn != null) {
                    last.prefn.apply(context, node);
                }
                TreeMapResult<C, N, R> result = processNode.process(context, node);
                switch (result.kind) {
                    case FINISHED:
                        if (last.postfn != null) {
                            last.postfn.apply(context, result.finished);
                        }
                        last.children.add(result.finished);
                        break;
                    case PENDING_CHILDREN:
                        pendingStack.add(last);
                        last = new PendingNode<>(result.cons, result.prefn, result.postfn,
                                result.children);
                        break;
                    case NOTHING:
                        break;
                    default:
                        break;
                }
            }
            // No more children: construct this node.
            PendingNode<C, N, R> parent = pendingStack.isEmpty()
                    ? null : pendingStack.remove(pendingStack.size() - 1);
            if (parent != null) {
                R node = last.construct.apply(context, last.children);
                if (node != null) {
                    if (parent.postfn != null) {
                        parent.postfn.apply(context, node);
                    }
                    parent.children.add(node);
                }
                last = parent;
                continue;
            }
            // Finished the whole stack.
            return last.construct.apply(context, last.children);
        }
    }
}
