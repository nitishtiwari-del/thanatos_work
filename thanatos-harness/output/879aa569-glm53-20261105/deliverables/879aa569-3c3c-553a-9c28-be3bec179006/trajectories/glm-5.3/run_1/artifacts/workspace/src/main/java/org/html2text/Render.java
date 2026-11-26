package org.html2text;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.Iterator;
import java.util.List;

/**
 * The machinery for turning a tree into a result while walking over it: a
 * node gives either a finished result, nothing, or a deferred result which
 * needs its children processed first.
 *
 * <p>The walk is iterative, so that the tree depth does not add to the stack
 * depth.
 */
final class Render {
    private Render() {
    }

    /** Process one node, giving what to do with it. */
    @FunctionalInterface
    interface ProcessNode<C, N, R> {
        /** Handle one node. */
        TreeMapResult<C, N, R> apply(C context, N node) throws HtmlError;
    }

    /** Combine the results of a node's children into the node's result. */
    @FunctionalInterface
    interface Reducer<C, N, R> {
        /** Combine the children, or return null for no result. */
        R apply(C context, List<R> children) throws HtmlError;
    }

    /** Called before each child of a node is processed. */
    @FunctionalInterface
    interface PreFn<C, N> {
        /** Handle a child before it is processed. */
        void apply(C context, N child) throws HtmlError;
    }

    /** Called after each child of a node is processed. */
    @FunctionalInterface
    interface PostFn<C, R> {
        /** Handle a child's result. */
        void apply(C context, R result) throws HtmlError;
    }

    /** What to do with one node. */
    sealed interface TreeMapResult<C, N, R> {
        /** A completed result. */
        record Finished<C, N, R>(R result) implements TreeMapResult<C, N, R> {
        }

        /** Nothing (for example an ignored element). */
        record Nothing<C, N, R>() implements TreeMapResult<C, N, R> {
        }

        /** A result which needs the children processed first. */
        record PendingChildren<C, N, R>(List<N> children, Reducer<C, N, R> cons,
                PreFn<C, N> prefn, PostFn<C, R> postfn) implements TreeMapResult<C, N, R> {
        }
    }

    /** A node being processed, waiting for its children. */
    private static final class PendingNode<C, N, R> {
        private final Reducer<C, N, R> construct;
        private final PreFn<C, N> prefn;
        private final PostFn<C, R> postfn;
        private final List<R> children = new ArrayList<>();
        private final Iterator<N> toProcess;

        PendingNode(Reducer<C, N, R> construct, PreFn<C, N> prefn, PostFn<C, R> postfn,
                Iterator<N> toProcess) {
            this.construct = construct;
            this.prefn = prefn;
            this.postfn = postfn;
            this.toProcess = toProcess;
        }
    }

    /**
     * Walk the tree from the top, processing each node and combining the
     * children's results into the parent's.  Returns the top's result, or
     * null if there was none.
     */
    static <C, N, R> R treeMapReduce(C context, N top, ProcessNode<C, N, R> processNode)
            throws HtmlError {
        PendingNode<C, N, R> last = new PendingNode<>((ctx, cs) -> cs.isEmpty() ? null
                : cs.get(cs.size() - 1), null, null, List.of(top).iterator());
        Deque<PendingNode<C, N, R>> pendingStack = new ArrayDeque<>();
        while (true) {
            while (last.toProcess.hasNext()) {
                N h = last.toProcess.next();
                if (last.prefn != null) {
                    last.prefn.apply(context, h);
                }
                TreeMapResult<C, N, R> result = processNode.apply(context, h);
                if (result instanceof TreeMapResult.Finished<C, N, R> finished) {
                    if (last.postfn != null) {
                        last.postfn.apply(context, finished.result());
                    }
                    last.children.add(finished.result());
                } else if (result instanceof TreeMapResult.PendingChildren<C, N, R> pending) {
                    pendingStack.push(last);
                    last = new PendingNode<>(pending.cons(), pending.prefn(), pending.postfn(),
                            pending.children().iterator());
                }
                // Nothing: ignore the node.
            }
            // No more children, so finally construct the parent.
            if (!pendingStack.isEmpty()) {
                PendingNode<C, N, R> parent = pendingStack.pop();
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
            // Finished the whole stack!
            return last.construct.apply(context, last.children);
        }
    }
}
