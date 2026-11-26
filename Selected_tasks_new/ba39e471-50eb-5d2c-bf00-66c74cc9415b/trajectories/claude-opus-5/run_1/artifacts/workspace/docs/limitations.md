---
search:
  exclude: true
---

# Known limitations

These notes have moved into the guides, beside the examples they apply to.

## Type Inference

See [Type checkers](type-checkers.md) for recommendations and typing limitations.

## In-place mutation

See [Lists and dictionaries](usage.md#collections-and-item-assignment) for
replacement, item assignment, and notifying after a change to the raw object.

## Scheduling and snapshots

See [How updates work](compute-contract.md#batching-and-effect-lifetime) for
batching and thread restrictions, and [Nested values](resolution.md#supported-values)
for the limits of copying and serialization.

## Plugin Hooks

See [Enable plugins](plugins.md#enable-plugins) for setup.

## Subclassing and copying

The engine reads values and sends notifications natively, so a subclass of
`Signal`, `Computed`, or `Binding` cannot replace `value`, `update`, or
`notify` (nor can a subclass of `Effect` replace `update`); such a class raises
`TypeError` when it is created. Reactive values are nodes in a shared graph and
cannot be copied: `copy.copy` and `copy.deepcopy` raise `TypeError`. Wrap or
subscribe to a reactive value instead.
