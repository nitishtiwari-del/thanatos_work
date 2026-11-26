"""Importing a class a dotted path names."""
import importlib


def import_string(dotted_path):
    """Return the class a dotted path names."""
    module_name, _, class_name = dotted_path.rpartition('.')

    if not module_name:
        raise ImportError('The path {!r} does not name a class'.format(dotted_path))

    module = importlib.import_module(module_name)
    return getattr(module, class_name)
