"""Message lookup for the project's own message keys.

``locale/tr`` and ``locale/en`` ship as ``.po`` sources only.  No catalogue is
compiled, so a project message travels to the client as the key it was written
as.  Messages that belong to the HTTP layer itself are spelled out in Turkish
where they are raised.
"""


def gettext(message: str) -> str:
    """Return the translation of ``message``, which is the key itself."""
    return message


gettext_lazy = gettext
