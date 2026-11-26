"""Files uploaded with a request."""

import os
from typing import Any, Callable

from app import settings


class UploadedFile:
    """A file handed to the application inside a request body."""

    def __init__(self, name: str, content: bytes):
        self.name = name
        self.content = content

    def read(self) -> bytes:
        return self.content


def save_uploaded_file(upload: Any,
                       upload_to: Callable[[Any, str], str] | None,
                       instance: Any) -> str:
    """Store an uploaded file and return the path it was stored under."""
    name = getattr(upload, 'filename', None) or upload.name
    if upload_to is None:
        raise ValueError('an uploaded file needs a path to be stored under')
    path = upload_to(instance, name)
    destination = os.path.join(settings.BASE_DIR, path)
    os.makedirs(os.path.dirname(destination), exist_ok=True)
    content = upload.file.read() if hasattr(upload, 'file') else upload.read()
    with open(destination, 'wb') as stored:
        stored.write(content)
    return path
