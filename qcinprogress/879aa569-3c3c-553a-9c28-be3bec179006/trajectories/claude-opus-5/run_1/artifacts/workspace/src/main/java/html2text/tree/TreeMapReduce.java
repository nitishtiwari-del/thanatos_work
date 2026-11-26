// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;

import html2text.Html2TextException;

/**
 * A walk over a tree which maps each node to a result and combines the results of the children
 * into the result of their parent.
 *
 * <p>The walk keeps its own stack rather than recursing, so that deeply nested documents do not
 * exhaust the stack.
 */
public final class TreeMapReduce {

    private TreeMapReduce() {
    }

    /**
     * Combines the results of the children of a node into the result for that node.
     *
     * @param <R> the type of the results
     */
    @FunctionalInterface
    public interface Reducer<R> {
        /**
         * Returns the result for a node, or null for no result at all.
         *
         * @param children the results of the children
         * @return the result, or null
         * @throws Html2TextException if the node cannot be processed
         */
        R reduce(List<R> children) throws Html2TextException;
    }

    /**
     * Called before each child of a node is processed.
     *
     * @param <N> the type of the nodes
     */
    @FunctionalInterface
    public interface PreFn<N> {
        /**
         * Runs before a child is processed.
         *
         * @param child the child about to be processed
         * @throws Html2TextException if the child cannot be processed
         */
        void before(N child) throws Html2TextException;
    }

    /**
     * Called after each child of a node is processed, before its result is collected.
     *
     * @param <R> the type of the results
     */
    @FunctionalInterface
    public interface PostFn<R> {
        /**
         * Runs after a child has been processed.
         *
         * @param result the result of the child
         * @throws Html2TextException if the result cannot be used
         */
        void after(R result) throws Html2TextException;
    }

    /**
     * The result of trying to process one node.
     *
     * @param <N> the type of the nodes
     * @param <R> the type of the results
     */
    public sealed interface Step<N, R> {

        /**
         * A completed result.
         *
         * @param <N> the type of the nodes
         * @param <R> the type of the results
         * @param value the result
         */
        record Finished<N, R>(R value) implements Step<N, R> {
        }

        /**
         * A result which can be built once the children have been processed.
         *
         * @param <N> the type of the nodes
         * @param <R> the type of the results
         * @param children the children to process
         * @param reducer how to build the result
         * @param before what to do before each child, or null
         * @param after what to do after each child, or null
         */
        record Pending<N, R>(List<N> children, Reducer<R> reducer, PreFn<N> before,
                PostFn<R> after) implements Step<N, R> {
        }

        /** Nothing at all, for example a comment or other ignored element.
         *
         * @param <N> the type of the nodes
         * @param <R> the type of the results
         */
        record Nothing<N, R>() implements Step<N, R> {
        }
    }

    /**
     * Returns a step with no result.
     *
     * @param <N> the type of the nodes
     * @param <R> the type of the results
     * @return the step
     */
    public static <N, R> Step<N, R> nothing() {
        return new Step.Nothing<>();
    }

    /**
     * Processes one node, returning what to do next.
     *
     * @param <N> the type of the nodes
     * @param <R> the type of the results
     */
    @FunctionalInterface
    public interface Processor<N, R> {
        /**
         * Processes a node.
         *
         * @param node the node to process
         * @return what to do next
         * @throws Html2TextException if the node cannot be processed
         */
        Step<N, R> process(N node) throws Html2TextException;
    }

    /** A node partially processed, waiting for its children. */
    private static final class PendingNode<N, R> {
        private final Reducer<R> reducer;
        private final PreFn<N> before;
        private final PostFn<R> after;
        private final List<R> children = new ArrayList<>();
        private final Iterator<N> toProcess;

        PendingNode(Reducer<R> reducer, PreFn<N> before, PostFn<R> after, Iterator<N> toProcess) {
            this.reducer = reducer;
            this.before = before;
            this.after = after;
            this.toProcess = toProcess;
        }
    }

    /**
     * Walks a tree, mapping each node and reducing the results.
     *
     * @param <N> the type of the nodes
     * @param <R> the type of the results
     * @param top the root of the tree
     * @param processor how to process one node
     * @return the result for the root, or null if there is none
     * @throws Html2TextException if the tree cannot be processed
     */
    public static <N, R> R run(N top, Processor<N, R> processor) throws Html2TextException {
        List<N> roots = new ArrayList<>();
        roots.add(top);
        PendingNode<N, R> last = new PendingNode<>(
                // Only one child is expected, which is just returned.
                children -> children.isEmpty() ? null : children.get(children.size() - 1),
                null, null, roots.iterator());
        List<PendingNode<N, R>> stack = new ArrayList<>();
        while (true) {
            // Get the next child node to process.
            while (last.toProcess.hasNext()) {
                N node = last.toProcess.next();
                if (last.before != null) {
                    last.before.before(node);
                }
                Step<N, R> step = processor.process(node);
                if (step instanceof Step.Finished<N, R> finished) {
                    if (last.after != null) {
                        last.after.after(finished.value());
                    }
                    last.children.add(finished.value());
                } else if (step instanceof Step.Pending<N, R> pending) {
                    stack.add(last);
                    last = new PendingNode<>(pending.reducer(), pending.before(), pending.after(),
                            pending.children().iterator());
                }
            }
            // No more children, so finally construct the parent.
            if (!stack.isEmpty()) {
                PendingNode<N, R> parent = stack.remove(stack.size() - 1);
                R node = last.reducer.reduce(last.children);
                if (node != null) {
                    if (parent.after != null) {
                        parent.after.after(node);
                    }
                    parent.children.add(node);
                }
                last = parent;
                continue;
            }
            // Finished the whole stack.
            return last.reducer.reduce(last.children);
        }
    }
}
