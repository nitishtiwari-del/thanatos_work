"""Storing the files a serializer is written with."""


def store(instance, value, upload_to):
    """Store an uploaded file, returning the name it was stored under.

    ``None`` and the plain names of already stored files are returned as they
    are, since the column of the model already holds them.
    """
    from core import storage

    return storage.persist(instance, value, upload_to)
