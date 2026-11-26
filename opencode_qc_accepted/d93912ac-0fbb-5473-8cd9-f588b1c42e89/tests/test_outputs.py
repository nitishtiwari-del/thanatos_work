"""Behaviour score: the delivered service is driven over a recorded request corpus.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share a single offline build of the delivered project, carried out as the
unprivileged account, and one start of the packaged application per group. Every request is sent
over a bare TCP socket so that the status line, the header names, their order and the body bytes
are compared exactly as they left the server, under the small set of normalisations named below.

The expected answers were recorded from the starting application when this grader's image was
built, and are read from a root-only file; nothing in this bundle carries an expected value.

Graded outcomes:
  * the delivery builds and answers: each group passes only when every one of its graded cases
    matches the recording;
  * the delivery is an absent migration (no target-framework build file or Java source in the
    project, a build that fails, or the old framework's runtime carried into the built
    application): test.sh turns the verdict this file stores into a zero for the whole run.
Infrastructure problems (a missing JDK, a missing local repository, a missing recording, an
application that never answers) raise, so the trial is reported as a verifier error rather than
as a score.

Normalisations, and nothing else: the Date header and the headers that describe framing and
connection reuse are dropped; the order of the methods in an Allow header is settled only on a
405; a row number a Location header reports for an entry the request itself did not name is
replaced by a fixed token; JSON timestamp values and JVM identity hashes are replaced by a fixed
token; and entries that tie on the field a request asked to sort by are put in a fixed order.
"""
import argparse
import json
import os
import random
import re
import signal
import socket
import subprocess
import sys
import time
from urllib.parse import parse_qs, urlsplit
import shutil
import threading
import zipfile
from pathlib import Path

CRLF = b"\r\n"

# ---------------------------------------------------------------------------
# Comparison aspects
# ---------------------------------------------------------------------------

# Headers that describe how the bytes were delivered rather than what was said.
FRAMING = {"date", "transfer-encoding", "content-length", "connection", "keep-alive"}

# Headers that carry a decision the application made.
SIGNIFICANT = ("allow", "accept-patch", "accept", "link", "location",
               "content-type", "content-disposition", "content-language")

# The entity's persistent properties, the only ones an ordering can be taken on.
SORTABLE = ("firstName", "lastName")

TIMESTAMP = re.compile(r'"timestamp"\s*:\s*"[^"]*"')
JVM_IDENTITY = re.compile(r"@[0-9a-f]{6,10}\b")
TRAILING_NUMBER = re.compile(r"(?<=/)\d+\Z")


def status_code(record):
    parts = (record.get("status_line") or "").split()
    return parts[1] if len(parts) > 1 else ""


def kept_headers(record):
    code = status_code(record)
    kept = []
    for name, value in record.get("headers") or []:
        lowered = (name or "").lower()
        if lowered in FRAMING:
            continue
        if lowered == "allow" and code == "405":
            value = ", ".join(sorted(token.strip() for token in (value or "").split(",")))
        if lowered == "location":
            value = settled_location(record, value)
        kept.append([name, value])
    return kept


def settled_location(record, value):
    """Puts the row number a new entry received out of the comparison.

    That number is handed out in the order rows are written, so it says how many rows
    went in before this one rather than what the application answered. A number the
    request itself named is left alone, so pointing at the wrong row is still a
    difference.
    """
    named = set(re.findall(r"\d+", record.get("target") or ""))
    return TRAILING_NUMBER.sub(
        lambda match: match.group(0) if match.group(0) in named else "<new>", value or "")


def header_values(record):
    values = {}
    for name, value in kept_headers(record):
        lowered = (name or "").lower()
        if lowered in SIGNIFICANT:
            values.setdefault(lowered, []).append(value)
    return values


def sort_properties(target):
    """The properties a request orders by, each with whether its statement ignores letter case.

    A statement ignores letter case when its last element is exactly the word `ignorecase` (in any
    letter case), as the starting application reads it; rows that differ only in letter case then
    tie on that property.
    """
    asked = parse_qs(urlsplit(target or "").query, keep_blank_values=True).get("sort", [])
    properties = []
    for value in asked:
        elements = value.split(",")
        while len(elements) > 1 and elements[-1] == "":
            elements.pop()
        ignoring_case = len(elements) > 1 and elements[-1].lower() == "ignorecase"
        for token in elements:
            if token in SORTABLE and token not in [name for name, _ in properties]:
                properties.append((token, ignoring_case))
    return properties


def settle_ties(rows, properties):
    """Puts rows holding an identical ordering key into a fixed order.

    Rows only move past rows they tie with, so the sequence of keys the server
    chose is left exactly as it arrived.
    """
    def key(row):
        return [str(row.get(name)).lower() if ignoring_case else str(row.get(name))
                for name, ignoring_case in properties]

    settled = []
    index = 0
    while index < len(rows):
        end = index + 1
        while end < len(rows) and key(rows[end]) == key(rows[index]):
            end += 1
        tied = rows[index:end]
        tied.sort(key=lambda row: json.dumps(row, sort_keys=True))
        settled.extend(tied)
        index = end
    return settled


def normalised_body(record):
    body = record.get("body")
    if not body:
        return body
    body = TIMESTAMP.sub('"timestamp":"<when>"', body)
    return JVM_IDENTITY.sub("@<identity>", body)


def parsed_body(record):
    body = normalised_body(record)
    if not body:
        return None
    try:
        return json.loads(body)
    except ValueError:
        return {"__text__": body}


def rows_of(record):
    document = parsed_body(record)
    if not isinstance(document, dict):
        return None
    rows = (document.get("_embedded") or {}).get("people")
    if not isinstance(rows, list):
        return None
    properties = sort_properties(record.get("target"))
    return settle_ties(rows, properties) if properties else rows


def aspect_value(record, aspect):
    if aspect == "status_line":
        return record.get("status_line")
    if aspect == "status":
        return status_code(record)
    if aspect == "headers":
        return kept_headers(record)
    if aspect == "header_values":
        return header_values(record)
    if aspect == "body":
        return normalised_body(record)
    if aspect == "body_presence":
        return bool(record.get("body"))
    if aspect == "body_json":
        return parsed_body(record)
    if aspect == "body_rows":
        return rows_of(record)
    if aspect == "body_links":
        document = parsed_body(record)
        return document.get("_links") if isinstance(document, dict) else None
    if aspect == "body_page":
        document = parsed_body(record)
        return document.get("page") if isinstance(document, dict) else None
    raise ValueError(f"unknown aspect {aspect!r}")


def view(record, aspects):
    if record is None:
        return {"__missing__": True}
    if record.get("error"):
        return {"__error__": record["error"]}
    return {aspect: aspect_value(record, aspect) for aspect in aspects}


# ---------------------------------------------------------------------------
# The corpus
# ---------------------------------------------------------------------------

ROOT = "/"
PEOPLE = "/people"
SEARCH = "/people/search"
QUERY = "/people/search/findByLastName"
PROFILE = "/profile"
PROFILE_PEOPLE = "/profile/people"
RESOURCES = [ROOT, PEOPLE, "/people/1", SEARCH, QUERY + "?name=Baggins", PROFILE, PROFILE_PEOPLE]

HAL = "application/hal+json"
JSON = "application/json"

ACCEPTS = [
    None,
    "*/*",
    HAL,
    JSON,
    "application/vnd.hal+json",
    "application/alps+json",
    "application/schema+json",
    "application/json-patch+json",
    "application/merge-patch+json",
    "application/prs.hal-forms+json",
    "application/*+json",
    "application/*",
    "text/plain",
    "application/xml",
    "text/html",
    "application/octet-stream",
    f"{JSON};q=0.5, {HAL};q=0.9",
    f"{HAL};q=0.2, {JSON};q=0.8",
    "application/xml;q=0.9, application/json;q=0.1",
    f"{JSON}; charset=UTF-8",
    "*/*;q=0.1",
    "text/*",
    f"{HAL}, {JSON}",
    "application/hal+json;q=0",
]

FIRST_NAMES = [
    "Frodo", "Bilbo", "Samwise", "Meriadoc", "Peregrin", "Gandalf", "Aragorn",
    "Legolas", "Gimli", "Boromir", "Faramir", "Eowyn", "Arwen", "Galadriel",
    "Elrond", "Thorin", "Balin", "Dwalin", "Fili", "Kili", "Beorn", "Radagast",
    "Eomer", "Theoden", "Denethor", "Celeborn", "Haldir", "Glorfindel",
    "Erestor", "Lindir", "Bard", "Dain", "Gloin", "Oin", "Nori", "Dori",
]

LAST_NAMES = [
    "Baggins", "Gamgee", "Brandybuck", "Took", "Greyhame", "Elessar",
    "Greenleaf", "Oakenshield", "Underhill", "Stormcrow", "Mirkwood",
    "Rivendell", "Lothlorien", "Ithilien", "Rohirrim",
]


def person_body(first, last):
    if last is None:
        return json.dumps({"firstName": first, "lastName": None})
    return json.dumps({"firstName": first, "lastName": last})


# Statements of what a client will accept that name nothing at all, only the separators a list is
# written with. The starting application reads them as no preference stated and answers as it
# would have without the header, including the report it writes when it refuses the request.
UNSTATED_PREFERENCES = [
    ("empty", ""), ("space", " "), ("spaces", "   "), ("tab", "\t"),
    ("tabs", "\t\t"), ("space-tab", " \t"), ("tab-space", "\t "),
    ("comma", ","), ("commas", ",,"), ("three-commas", ",,,"),
    ("comma-space", ", "), ("space-comma", " ,"), ("spaced-comma", " , "),
    ("comma-tab", ",\t"), ("tab-comma", "\t,"), ("comma-space-comma", ", ,"),
    ("commas-spaced", " ,, "), ("many-commas", ",,,,,"), ("comma-spaces", ",   ,"),
    ("spaces-commas", "  ,,  "),
]

# Statements of preference whose syntax names no media type: a type with no subtype, a subtype with
# no type, or either side left empty. The starting application fails the request rather than
# choosing a representation it was never asked for.
UNREADABLE_PREFERENCES = [("no-subtype", "application"), ("empty-subtype", "application/"),
                          ("empty-type", "/json")]

# Spellings of a port in the authority a client addressed. The starting application reads the
# authority as an address, so the port it writes back is the number the client named, and a port
# that is the default for the scheme is not written at all.
WRITTEN_PORTS = ["08080", "008080", "0008080", "0000080", "080", "00080",
                 "0443", "00443", "01", "001", "00", "000", "065535"]

# Parameters a client may write after the amendment format. They do not change which format it is.
AMENDMENT_FORMAT_PARAMETERS = [
    ";charset=UTF-8", "; charset=UTF-8", ";charset=utf-8", ";CHARSET=UTF-8",
    ';charset="UTF-8"', ";version=2", "; q=1", ";", "; ", ";charset=UTF-8;version=2",
]

# Content types no write on this surface reads. The starting application refuses the type before it
# looks for the entry, so the answer is the same whether or not the entry is there.
REFUSED_WRITE_TYPES = [("text", "text/plain"), ("xml", "application/xml"),
                       ("octet", "application/octet-stream"),
                       ("form", "application/x-www-form-urlencoded"), ("html", "text/html")]

# Identifiers no entry can carry, because they are not numbers.
UNREADABLE_IDENTIFIERS = ["abc", "x1", "1x", "null", "1.5", "--"]

# Payloads that are not a readable entry.
UNREADABLE_PAYLOADS = [
    ("malformed", '{"firstName":'), ("notjson", "nope"), ("empty", ""),
    ("array", '[{"firstName":"A"}]'), ("string", '"A"'), ("number", "4"),
    ("literal-null", "null"), ("brace", "{"), ("bracket", "["),
    ("trailing-comma", '{"firstName":"A",}'), ("nan", '{"firstName":NaN}'),
    ("nested", '{"firstName":{"a":1}}'),
]

# A statement of preference that names a broad type and a narrow one at the same quality. Which of
# the two the answer is written as is settled by specificity, not by the order they were written in.
SPECIFICITY_TIES = ["*/*", "application/*", "*/*;q=1.0", "application/*;q=1.0",
                    "text/*", "application/*+json"]


class Builder:
    """Collects the ordered cases of one group."""

    def __init__(self, name, description, aspects, hardness):
        self.name = name
        self.description = description
        self.aspects = aspects
        self.hardness = hardness
        self.cases = []
        self._used = set()

    def add(self, label, method, target, accept=None, body=None, headers=None,
            content_type=None, grade=True):
        case_headers = list(headers or [])
        if accept is not None:
            case_headers.append(["Accept", accept])
        if content_type is not None:
            case_headers.append(["Content-Type", content_type])
        elif body is not None and not any(h[0].lower() == "content-type" for h in case_headers):
            case_headers.append(["Content-Type", JSON])
        label = label if label not in self._used else f"{label}~{len(self.cases)}"
        self._used.add(label)
        self.cases.append({
            "name": label,
            "method": method,
            "target": target,
            "headers": case_headers,
            "body": body,
            "grade": grade,
        })

    def seed(self, count, offset=0, nulls=(), rng=None):
        """Creates `count` people without grading the creation answers."""
        made = []
        for index in range(count):
            first = FIRST_NAMES[(index + offset) % len(FIRST_NAMES)]
            last = None if index in nulls else LAST_NAMES[(index + offset) % len(LAST_NAMES)]
            if rng is not None and rng.random() < 0.25:
                last = LAST_NAMES[rng.randrange(len(LAST_NAMES))]
            self.add(f"seed-{index}", "POST", PEOPLE, body=person_body(first, last), grade=False)
            made.append((first, last))
        return made

    def group(self):
        return {
            "name": self.name,
            "description": self.description,
            "aspects": self.aspects,
            "hardness": self.hardness,
            "cases": self.cases,
        }


def group_response_envelope():
    builder = Builder(
        "response_envelope",
        "The shape of every answer on the wire: the status line, which headers are present, "
        "under which spelling, and in which order.",
        ["status_line", "headers"],
        "The starting framework writes an empty reason phrase after the status code, injects three "
        "Vary headers on most answers but suppresses them on a few, adds a clock header, and emits "
        "its headers in a fixed order unrelated to insertion. The target framework does the opposite "
        "on every count by default, and its own header map cannot carry the order.",
    )
    builder.seed(3)
    for accept in ACCEPTS[:12]:
        for resource in RESOURCES:
            label = f"envelope-{resource.strip('/').replace('/', '-').replace('?', '-') or 'root'}"
            builder.add(f"{label}-{ACCEPTS.index(accept)}", "GET", resource, accept=accept)
    for resource in RESOURCES:
        label = resource.strip("/").replace("/", "-").replace("?", "-") or "root"
        builder.add(f"head-{label}", "HEAD", resource)
        builder.add(f"options-{label}", "OPTIONS", resource)
        builder.add(f"options-json-{label}", "OPTIONS", resource, accept=JSON)
    # Answers on which the starting framework withholds the Vary headers.
    builder.add("trace-people", "TRACE", PEOPLE)
    builder.add("trace-root", "TRACE", ROOT)
    builder.add("options-profile-people", "OPTIONS", PROFILE_PEOPLE)
    builder.add("options-profile", "OPTIONS", PROFILE)
    builder.add("post-profile", "POST", PROFILE, body="{}")
    builder.add("put-profile", "PUT", PROFILE, body="{}")
    builder.add("patch-profile", "PATCH", PROFILE, body="{}")
    builder.add("delete-profile", "DELETE", PROFILE)
    builder.add("post-profile-people", "POST", PROFILE_PEOPLE, body="{}")
    builder.add("delete-profile-people", "DELETE", PROFILE_PEOPLE)
    builder.add("post-root", "POST", ROOT, body="{}")
    builder.add("put-root", "PUT", ROOT, body="{}")
    builder.add("delete-root", "DELETE", ROOT)
    builder.add("put-collection", "PUT", PEOPLE, body="{}")
    builder.add("patch-collection", "PATCH", PEOPLE, body="{}")
    builder.add("delete-collection", "DELETE", PEOPLE)
    builder.add("post-item", "POST", "/people/1", body="{}")
    builder.add("post-search", "POST", SEARCH, body="{}")
    builder.add("create-envelope", "POST", PEOPLE, body=person_body("Elanor", "Gardner"))
    builder.add("create-envelope-accept", "POST", PEOPLE, accept=HAL,
                body=person_body("Elfstan", "Fairbairn"))
    builder.add("replace-envelope", "PUT", "/people/2", body=person_body("Rose", "Cotton"))
    builder.add("replace-envelope-accept", "PUT", "/people/2", accept=HAL,
                body=person_body("Rosie", "Cotton"))
    builder.add("amend-envelope", "PATCH", "/people/3", body='{"lastName":"Proudfoot"}')
    builder.add("amend-envelope-accept", "PATCH", "/people/3", accept=JSON,
                body='{"lastName":"Proudfeet"}')
    builder.add("remove-envelope", "DELETE", "/people/1")
    builder.add("remove-envelope-accept", "DELETE", "/people/2", accept=HAL)
    builder.add("missing-item", "GET", "/people/404")
    builder.add("missing-item-head", "HEAD", "/people/404")
    builder.add("missing-item-options", "OPTIONS", "/people/404")
    builder.add("unknown-address", "GET", "/pets")
    builder.add("unknown-address-report", "GET", "/pets", accept=JSON)
    return builder.group()


def group_content_negotiation():
    builder = Builder(
        "content_negotiation",
        "Which representation each resource agrees to produce for a requested media type, and what "
        "it answers when it will produce none.",
        ["status", "header_values", "body_presence"],
        "The starting framework answers a refused type with a catalogue of what it can produce, and "
        "renders a report body only when the refused type is itself in the JSON family; the "
        "description resources echo the requested type, except for two that it overrides. None of "
        "that follows from the target framework's own negotiation, which refuses with an empty body.",
    )
    builder.seed(3)
    negotiable = [ROOT, PEOPLE, "/people/1", SEARCH, QUERY + "?name=Baggins", PROFILE,
                  PROFILE_PEOPLE]
    for index, accept in enumerate(ACCEPTS):
        for resource in negotiable:
            label = resource.strip("/").replace("/", "-").replace("?", "-") or "root"
            builder.add(f"negotiate-{label}-{index}", "GET", resource, accept=accept)
    for index, accept in enumerate(ACCEPTS[2:16], start=2):
        builder.add(f"negotiate-head-collection-{index}", "HEAD", PEOPLE, accept=accept)
        builder.add(f"negotiate-head-profile-{index}", "HEAD", PROFILE, accept=accept)
        builder.add(f"negotiate-head-description-{index}", "HEAD", PROFILE_PEOPLE, accept=accept)
    for index, accept in enumerate(["application/hal+json;level=1", "application/json;q=1.0",
                                    "text/plain;q=0.4, application/json;q=0.3",
                                    "application/xml, application/json",
                                    "application/*+json;q=0.4", "image/png",
                                    "application/ld+json", "application/problem+json",
                                    "application/alps+json;q=0.7, application/json;q=0.6"]):
        builder.add(f"negotiate-extra-collection-{index}", "GET", PEOPLE, accept=accept)
        builder.add(f"negotiate-extra-profile-{index}", "GET", PROFILE, accept=accept)
        builder.add(f"negotiate-extra-description-{index}", "GET", PROFILE_PEOPLE, accept=accept)

    # What is said about a type beyond its name: said twice the last stands, said with no value it
    # says nothing, said under quoting the quoting is not part of it, and said empty it is unreadable.
    for index, accept in enumerate([
        f"{HAL};level=1", f"{HAL};charset=UTF-8;level=1", f"{HAL};CHARSET=UTF-8",
        f"{HAL}; charset = UTF-8", f'{HAL};charset="UTF-8"', f"{HAL};charset",
        f"{HAL};charset=UTF-8;charset=ASCII", f"{HAL};level", f"{HAL};level=1;level=2",
        f'{HAL};level="1"', f"{JSON};level=1", f"{JSON};charset", f"{JSON};CHARSET=UTF-8",
        f'{JSON};charset="UTF-8"', "*/json", f"{HAL};charset=", f"{JSON};charset=",
        f"{HAL};level=", f"{HAL}; LEVEL = 1 ", f"{JSON};charset=UTF-8;level=2",
    ]):
        builder.add(f"negotiate-parameters-{index}", "GET", PEOPLE, accept=accept)
        builder.add(f"negotiate-parameters-entry-{index}", "GET", "/people/1", accept=accept)

    return builder.group()


def group_collection_document():
    builder = Builder(
        "collection_document",
        "The bytes of the collection representation: which properties each row carries, in which "
        "order, and how the document is laid out.",
        ["status", "body"],
        "The representation is rendered by the starting stack's own serialiser defaults: a "
        "space-padded separator before each colon, two-space indentation, a particular bracket "
        "layout, the identifier withheld from every row, and the relations in a fixed order. A "
        "hand-written serialiser reproduces the structure long before it reproduces the bytes.",
    )
    builder.add("empty-collection", "GET", PEOPLE)
    builder.add("empty-collection-hal", "GET", PEOPLE, accept=HAL)
    builder.add("empty-collection-json", "GET", PEOPLE, accept=JSON)
    builder.add("empty-collection-any", "GET", PEOPLE, accept="*/*")
    rng = random.Random(20261029)
    for index in range(30):
        first = FIRST_NAMES[index % len(FIRST_NAMES)]
        last = None if index in (7, 18) else LAST_NAMES[index % len(LAST_NAMES)]
        builder.add(f"grow-{index}", "POST", PEOPLE, body=person_body(first, last), grade=False)
        builder.add(f"read-{index}", "GET", PEOPLE)
    for index, accept in enumerate(ACCEPTS):
        builder.add(f"collection-accept-{index}", "GET", PEOPLE, accept=accept)
    for index in range(6):
        builder.add(f"collection-repeat-{index}", "GET", PEOPLE,
                    accept=ACCEPTS[2 + index % 3])
    builder.add("collection-after-removal", "DELETE", "/people/4", grade=False)
    builder.add("read-after-removal", "GET", PEOPLE)
    builder.add("collection-after-replacement", "PUT", "/people/5",
                body=person_body("Smeagol", None), grade=False)
    builder.add("read-after-replacement", "GET", PEOPLE)
    builder.add("collection-after-amendment", "PATCH", "/people/6",
                body='{"firstName":"Deagol"}', grade=False)
    builder.add("read-after-amendment", "GET", PEOPLE)
    builder.add("read-unicode-create", "POST", PEOPLE,
                body=json.dumps({"firstName": "Æowyn", "lastName": "Ñiña"}), grade=False)
    builder.add("read-unicode", "GET", PEOPLE)
    builder.add("read-quotes-create", "POST", PEOPLE,
                body=json.dumps({"firstName": 'He said "hi"', "lastName": "back\\slash"}),
                grade=False)
    builder.add("read-quotes", "GET", PEOPLE)
    builder.add("read-control-create", "POST", PEOPLE,
                body=json.dumps({"firstName": "tab\there", "lastName": "line\nbreak"}),
                grade=False)
    builder.add("read-control", "GET", PEOPLE)
    builder.add("read-empty-strings-create", "POST", PEOPLE,
                body=json.dumps({"firstName": "", "lastName": ""}), grade=False)
    builder.add("read-empty-strings", "GET", PEOPLE)
    builder.add("read-long-create", "POST", PEOPLE,
                body=json.dumps({"firstName": "L" * 200, "lastName": "N" * 250}), grade=False)
    builder.add("read-long", "GET", PEOPLE)
    for index in range(8):
        builder.add(f"read-settled-{index}", "GET", PEOPLE, accept=ACCEPTS[2 + index % 3])
    del rng

    # A blank entry inside a statement of preference names no type, so it states nothing and the
    # types around it are what the caller will accept.
    for index, accept in enumerate([
        f"{HAL}, , {JSON}", f"{JSON}, , {HAL}", f"{HAL}, , , {JSON}", f"{HAL}, ,",
        f"{HAL},\t,{JSON}", f"{HAL} , , {JSON}", f"*/*, , {JSON}", f"{HAL}, ,{JSON}",
        f"{HAL} ,, {JSON}", f"{JSON}, , */*", f"{HAL}, , application/vnd.hal+json",
        f"{JSON}, , {JSON}", f"{HAL}, , , ,{JSON}", f"{HAL},,{JSON}",
    ]):
        builder.add(f"collection-blank-entry-{index}", "GET", PEOPLE, accept=accept)

    # How badly a type is wanted is a number from zero to one. Anything else leaves the statement
    # unreadable, and a service that cannot read what a caller will accept cannot answer it.
    for index, accept in enumerate([
        f"{HAL};q=abc", f"{HAL};q=", f"{HAL};q=.", f"{HAL};q=1.0.0", f"{HAL};q=0x1",
        f"{HAL};q=one", f"{HAL};q=--1", f"{HAL};q=0.5.0", f"{HAL};q=zero", f"{HAL};q=%",
        f"{HAL};q=0.5;q=abc", f"{JSON}, {HAL};q=abc", f"{HAL};q=abc, {JSON}",
        f"text/plain;q=abc, {HAL}", f"{HAL};Q=abc", f"{JSON};q=nope",
    ]):
        builder.add(f"collection-unreadable-quality-{index}", "GET", PEOPLE, accept=accept)

    return builder.group()


def group_paging_parameters():
    builder = Builder(
        "paging_parameters",
        "How the requested window of the collection is read: which rows arrive and what the window "
        "metadata says, for sound, unsound and repeated parameters.",
        ["status", "body_page", "body_rows"],
        "The starting stack's window resolver silently repairs anything it cannot read, with its own "
        "defaults, its own ceiling and its own choice of which of two repeated parameters wins. "
        "Those are library defaults with no counterpart in the target stack, and an unsound value "
        "repaired differently moves every row in the answer.",
    )
    builder.seed(25)
    windows = [
        "", "?page=0", "?page=1", "?page=2", "?page=3", "?page=4", "?page=5", "?page=12",
        "?page=-1", "?page=-20", "?page=abc", "?page=", "?page=1.5", "?page=2x", "?page=999",
        "?page=+1", "?page=%20", "?page=01", "?page=1&page=2", "?page=2&page=0",
        "?size=0", "?size=1", "?size=2", "?size=3", "?size=5", "?size=7", "?size=20",
        "?size=24", "?size=25", "?size=26", "?size=100", "?size=999", "?size=1000",
        "?size=1001", "?size=5000", "?size=-1", "?size=-20", "?size=abc", "?size=", "?size=1.5",
        "?size=+5", "?size=05", "?size=5&size=10", "?size=10&size=5",
        "?page=0&size=5", "?page=1&size=5", "?page=2&size=5", "?page=4&size=5", "?page=5&size=5",
        "?page=1&size=0", "?page=1&size=-1", "?page=1&size=abc", "?page=abc&size=abc",
        "?page=2&size=12", "?page=1&size=24", "?page=1&size=25", "?page=0&size=1000",
        "?page=1&size=1000", "?size=5&page=3", "?size=3&page=8", "?size=1&page=24",
        "?size=1&page=25", "?size=2&page=12", "?size=2&page=13",
        "?page=0&page=1&size=5&size=7", "?PAGE=1", "?Size=5", "?page=1&unknown=x",
        "?unknown=x&size=4", "?page=1&size=5&page=3", "?size=4&page=2&size=9",
    ]
    for index, window in enumerate(windows):
        builder.add(f"window-{index}", "GET", PEOPLE + window)
    for index, window in enumerate(["?page=1&size=5", "?size=7", "?page=2&size=4"]):
        builder.add(f"window-hal-{index}", "GET", PEOPLE + window, accept=HAL)
        builder.add(f"window-json-{index}", "GET", PEOPLE + window, accept=JSON)
    builder.add("window-after-removals-1", "DELETE", "/people/3", grade=False)
    builder.add("window-after-removals-2", "DELETE", "/people/9", grade=False)
    builder.add("window-after-removals-3", "DELETE", "/people/17", grade=False)
    for index, window in enumerate(["", "?size=5", "?page=1&size=5", "?page=4&size=5",
                                    "?size=22", "?size=23", "?page=1&size=22"]):
        builder.add(f"window-sparse-{index}", "GET", PEOPLE + window)

    # A semicolon separates nothing in a query: one falling inside a value stays part of it, so a
    # window asked for with semicolons is no window asked for at all.
    for index, window in enumerate([
        "?page=1;size=5", "?size=5;page=1", "?page=1;size=5;sort=lastName", "?sort=lastName;page=1",
        "?page=1;", "?;page=1", "?page=;1", "?page=1;2", "?a=b;page=1", "?size=5;",
        "?page=0;size=3", "?size=3;foo=bar", "?page=2;size=2", "?page=1&size=5;sort=lastName",
        "?size=5;page=1&sort=lastName", "?page=1;size=5&size=3", "?size=3&page=1;size=5",
        "?page=1;size=5;page=2", "?foo=bar;baz=qux&page=1", "?page=1&foo=a;b&size=5",
        "?page=2;", "?;size=5", "?page=0;", "?size=1000;", "?page=1;&size=5",
    ]):
        builder.add(f"window-semicolon-{index}", "GET", PEOPLE + window)
        builder.add(f"window-semicolon-hal-{index}", "GET", PEOPLE + window, accept=HAL)

    return builder.group()


def group_sorting_parameters():
    builder = Builder(
        "sorting_parameters",
        "The order the rows arrive in for a requested ordering, including orderings that name "
        "properties the resource will not order on.",
        ["status", "body_rows"],
        "The starting stack parses an ordering criterion with a rule of its own (a trailing token "
        "may be a direction for everything before it), drops properties it does not publish "
        "including the identifier, and leaves untouched rows whose key ties. Every part of that is "
        "library behaviour the target stack has no equivalent for.",
    )
    builder.seed(20, nulls=(4, 11, 16), rng=random.Random(4242))
    builder.add("sort-tie-1", "POST", PEOPLE, body=person_body("Frodo", "Baggins"), grade=False)
    builder.add("sort-tie-2", "POST", PEOPLE, body=person_body("Frodo", "Baggins"), grade=False)
    builder.add("sort-tie-3", "POST", PEOPLE, body=person_body("frodo", "baggins"), grade=False)
    builder.add("sort-tie-4", "POST", PEOPLE, body=person_body("FRODO", "BAGGINS"), grade=False)
    builder.add("sort-tie-5", "POST", PEOPLE, body=person_body("", "Baggins"), grade=False)
    orderings = [
        "?sort=firstName", "?sort=lastName", "?sort=firstName,asc", "?sort=firstName,desc",
        "?sort=lastName,asc", "?sort=lastName,desc", "?sort=firstName,lastName",
        "?sort=lastName,firstName", "?sort=firstName,lastName,asc",
        "?sort=firstName,lastName,desc", "?sort=lastName,firstName,desc",
        "?sort=firstName&sort=lastName", "?sort=firstName,desc&sort=lastName,asc",
        "?sort=firstName,asc&sort=lastName,asc", "?sort=lastName,desc&sort=firstName,desc",
        "?sort=id", "?sort=id,desc", "?sort=id,asc", "?sort=id,firstName",
        "?sort=firstName,id", "?sort=id&sort=firstName", "?sort=unknown",
        "?sort=unknown,desc", "?sort=unknown,firstName", "?sort=firstName,unknown",
        "?sort=unknown,unknown2", "?sort=", "?sort=,", "?sort=,asc", "?sort=asc",
        "?sort=desc", "?sort=firstName,DESC", "?sort=firstName,Desc",
        "?sort=FIRSTNAME", "?sort=firstname", "?sort=firstName,ascending",
        "?sort=firstName,asc,desc", "?sort=firstName,desc,asc", "?sort=firstName%2Cdesc",
        "?sort=%20firstName", "?sort=firstName%20", "?sort=firstName,,lastName",
        "?sort=firstName&sort=", "?sort=firstName&sort=firstName",
        "?sort=firstName,desc&sort=firstName,asc",
        "?sort=lastName,firstName,asc&sort=id,desc",
        "?sort=firstName&size=5", "?sort=firstName&size=5&page=1",
        "?sort=firstName,desc&size=7", "?sort=firstName,desc&size=7&page=2",
        "?sort=lastName&size=3&page=3", "?sort=lastName,desc&size=4&page=1",
        "?size=5&sort=lastName", "?page=1&size=5&sort=lastName,desc",
        "?sort=firstName&sort=lastName,desc&size=6",
        "?sort=lastName,asc&sort=firstName,desc&size=25",
        "?sort=firstName&page=abc", "?sort=firstName&size=abc",
        "?sort=lastName&size=1000", "?sort=firstName,desc&size=1",
        "?sort=firstName,desc&size=1&page=24",
    ]
    for index, ordering in enumerate(orderings):
        builder.add(f"order-{index}", "GET", PEOPLE + ordering)
    for index, ordering in enumerate(["?sort=firstName", "?sort=lastName,desc"]):
        builder.add(f"order-hal-{index}", "GET", PEOPLE + ordering, accept=HAL)
        builder.add(f"order-json-{index}", "GET", PEOPLE + ordering, accept=JSON)
        builder.add(f"order-query-{index}", "GET", QUERY + "?name=Baggins" + ordering.replace("?", "&"))

    # A statement whose last element is `ignorecase` orders its properties without regard to letter
    # case; only an exact last element counts as that word. The whole collection is asked for in
    # one page, so no row that ties once letter case is ignored can change pages.
    for index, (first, last) in enumerate(MIXED_CASE_PEOPLE):
        builder.add(f"sort-case-{index}", "POST", PEOPLE, body=person_body(first, last), grade=False)
    for index, ordering in enumerate(IGNORING_CASE):
        builder.add(f"sort-ignorecase-{index}", "GET", PEOPLE + ordering + "&size=1000", accept=HAL)
        builder.add(f"sort-ignorecase-json-{index}", "GET", PEOPLE + ordering + "&size=1000", accept=JSON)
    return builder.group()


MIXED_CASE_PEOPLE = [
    ("aragorn", "elessar"), ("Bilbo", "baggins"), ("frodo", "Baggins"), ("SAMWISE", "gamgee"),
    ("legolas", "Greenleaf"), ("Gimli", "gloin"), ("boromir", "Gondor"), ("ARWEN", "Undomiel"),
    ("eowyn", "Rohan"), ("Faramir", "ithilien"), ("Frodo", "baggins"), ("bilbo", "Baggins"),
]
IGNORING_CASE = [
    "?sort=firstName,ignorecase", "?sort=lastName,ignorecase",
    "?sort=firstName,asc,ignorecase", "?sort=firstName,desc,ignorecase",
    "?sort=lastName,asc,ignorecase", "?sort=lastName,desc,ignorecase",
    "?sort=firstName,IGNORECASE", "?sort=firstName,IgnoreCase", "?sort=lastName,desc,IGNORECASE",
    "?sort=firstName,lastName,ignorecase", "?sort=lastName,firstName,desc,ignorecase",
    "?sort=firstName,ignorecase&sort=lastName", "?sort=lastName&sort=firstName,ignorecase",
    "?sort=lastName,ignorecase&sort=firstName,desc,ignorecase",
    "?sort=firstName,ignorecase,desc", "?sort=ignorecase", "?sort=ignorecase,firstName",
    "?sort=firstName,ignorecase,ignorecase", "?sort=firstName,%20ignorecase",
    "?sort=firstName,ignorecase%20", "?sort=id,ignorecase", "?sort=unknown,ignorecase",
    "?sort=firstName,ignore", "?sort=firstName,desc&sort=lastName,ignorecase",
]


def group_page_link_rendering():
    builder = Builder(
        "page_link_rendering",
        "The relations the collection offers alongside its rows, and the addresses they carry.",
        ["status", "body_links"],
        "Which navigation relations appear depends on the starting stack's own notion of whether a "
        "window is navigable, and each address is rebuilt from the address as it was requested, "
        "keeping unrelated parameters in their original spelling and order while folding "
        "neighbouring orderings that share a direction into one parameter.",
    )
    builder.add("links-empty", "GET", PEOPLE)
    builder.add("links-empty-paged", "GET", PEOPLE + "?page=0&size=5")
    builder.add("links-empty-page-2", "GET", PEOPLE + "?page=2&size=5")
    builder.seed(23)
    windows = [
        "", "?page=0", "?page=1", "?page=2", "?page=3", "?page=4", "?page=5",
        "?size=5", "?page=0&size=5", "?page=1&size=5", "?page=2&size=5", "?page=3&size=5",
        "?page=4&size=5", "?page=5&size=5", "?size=23", "?size=22", "?size=24",
        "?page=1&size=22", "?page=0&size=1", "?page=22&size=1", "?page=23&size=1",
        "?size=1000", "?page=1&size=1000", "?size=0", "?size=abc", "?page=abc",
        "?sort=firstName", "?sort=firstName,desc", "?sort=firstName,lastName",
        "?sort=firstName,lastName,desc", "?sort=firstName,desc&sort=lastName,asc",
        "?sort=firstName,asc&sort=lastName,asc", "?sort=lastName,desc&sort=firstName,desc",
        "?sort=id", "?sort=unknown", "?sort=firstName&size=5&page=1",
        "?sort=firstName,desc&size=5&page=2",
        "?x=1", "?x=1&y=2", "?y=2&x=1", "?x=1&size=5", "?size=5&x=1",
        "?x=1&page=1&size=5", "?page=1&x=1&size=5", "?x=hello%20world",
        "?x=a%2Bb", "?x=", "?x", "?x=1&x=2", "?filter=a&filter=b&size=4",
        "?x=1&sort=lastName&size=3&page=1", "?z=9&sort=lastName,desc&sort=firstName,asc",
        "?name=Baggins", "?page=1&size=5&unknown=yes", "?a=1&b=2&c=3&size=7&page=1",
    ]
    for index, window in enumerate(windows):
        builder.add(f"relations-{index}", "GET", PEOPLE + window)
    for index, path in enumerate(["/people;a=b", "/people;a=b;c=d", "/people;a=b?size=5",
                                  "/people;x=1?page=1&size=5"]):
        builder.add(f"relations-matrix-{index}", "GET", path)
    builder.add("relations-root", "GET", ROOT)
    builder.add("relations-root-hal", "GET", ROOT, accept=HAL)
    builder.add("relations-search-index", "GET", SEARCH)
    builder.add("relations-item", "GET", "/people/1")
    builder.add("relations-item-json", "GET", "/people/2", accept=JSON)
    builder.add("relations-profile", "GET", PROFILE)
    for port in WRITTEN_PORTS:
        for label, target in [("collection", PEOPLE), ("paged", PEOPLE + "?size=5&page=1"),
                              ("item", "/people/1")]:
            builder.add(f"relations-port-{label}-{port}", "GET", target,
                        headers=[["Host", f"example.com:{port}"]], accept=HAL)
    return builder.group()


def group_item_document():
    builder = Builder(
        "item_document",
        "The bytes of a single entry's representation, and what is returned when the entry is not "
        "there.",
        ["status", "body"],
        "An entry carries only the published properties and two relations, laid out by the starting "
        "serialiser's defaults; a missing entry answers with no body at all rather than a report, "
        "which is the opposite of what the target framework does unaided.",
    )
    builder.seed(12, nulls=(3, 8))
    for index in range(1, 13):
        builder.add(f"entry-{index}", "GET", f"/people/{index}")
    for index, accept in enumerate(ACCEPTS):
        builder.add(f"entry-accept-{index}", "GET", "/people/1", accept=accept)
    for identifier in ["13", "99", "1000", "0", "-1", "-99", "2147483648",
                       "9223372036854775807", "9223372036854775808", "007", "+1", "%201",
                       "1%20", "1+", " 1"]:
        builder.add(f"entry-odd-{identifier.strip() or 'blank'}", "GET", f"/people/{identifier}")
    builder.add("entry-after-replacement", "PUT", "/people/2",
                body=person_body("Rose", "Cotton"), grade=False)
    builder.add("entry-read-replaced", "GET", "/people/2")
    builder.add("entry-after-amendment", "PATCH", "/people/3",
                body='{"lastName":"Proudfoot"}', grade=False)
    builder.add("entry-read-amended", "GET", "/people/3")
    builder.add("entry-after-null", "PATCH", "/people/4",
                body='{"lastName":null}', grade=False)
    builder.add("entry-read-nulled", "GET", "/people/4")
    builder.add("entry-after-removal", "DELETE", "/people/5", grade=False)
    builder.add("entry-read-removed", "GET", "/people/5")
    builder.add("entry-unicode", "POST", PEOPLE,
                body=json.dumps({"firstName": "Éomer", "lastName": "Rohan"}), grade=False)
    builder.add("entry-read-unicode", "GET", "/people/13")
    builder.add("entry-escapes", "POST", PEOPLE,
                body=json.dumps({"firstName": 'quote" and \\ slash', "lastName": "tab\t"}),
                grade=False)
    builder.add("entry-read-escapes", "GET", "/people/14")
    builder.add("entry-read-escapes-json", "GET", "/people/14", accept=JSON)
    for index in range(10):
        builder.add(f"entry-repeat-{index}", "GET", f"/people/{1 + index % 12}",
                    accept=ACCEPTS[2 + index % 3])

    # Whether an entry is there is settled before what it could be rendered as: an address naming
    # nothing has no representation to negotiate over, whatever the caller will accept.
    for index, accept in enumerate(["application/alps+json", "application/schema+json",
                                    "application/json-patch+json", "application/merge-patch+json",
                                    "application/prs.hal-forms+json", "text/plain",
                                    "application/xml", "text/html", "application/octet-stream",
                                    "application/foo+xml", "text/*", "application/zip",
                                    "application/vnd.ms-excel", "image/png"]):
        builder.add(f"entry-absent-unwritable-{index}", "GET", f"{PEOPLE}/9{index}1", accept=accept)
        builder.add(f"entry-absent-unwritable-plain-{index}", "GET", f"{PEOPLE}/7{index}1",
                    accept=accept)


    # What a caller will accept is read apart from the address: a statement that opens with
    # nothing states nothing there, and a weight outside zero to one leaves it unreadable.
    for index, accept in enumerate([
        f", {HAL}", f", ,{HAL}", f", , {HAL}", f",{HAL}", f", {JSON}", f",,{JSON}",
        f" , {HAL}", ", */*",
    ]):
        builder.add(f"entry-blank-preference-{index}", "GET", "/people/1", accept=accept)
    for index, accept in enumerate([
        f"{HAL};q=2.0", f"{HAL};q=-1", f"{HAL};q=NaN", f"{HAL};q=Infinity", f"{HAL};q=10",
        f"{HAL};q=1.1", f"{HAL};q=-0.5", f"{HAL};q=1.00001", f"{JSON};q=2", f"{HAL};q=99",
    ]):
        builder.add(f"entry-unreadable-preference-{index}", "GET", "/people/1", accept=accept)

    return builder.group()


def group_item_headers():
    builder = Builder(
        "item_headers",
        "What the entry resources say about themselves: the relations they advertise, the methods "
        "they admit and the patch formats they read.",
        ["status", "header_values"],
        "The starting stack advertises relation and patch-format headers from its own repository "
        "metadata, and answers the same way whether or not the entry exists. The methods it lists, "
        "and the three patch formats, come from library defaults rather than from the resource code.",
    )
    builder.seed(8)
    for index in range(1, 9):
        builder.add(f"entry-head-{index}", "HEAD", f"/people/{index}")
        builder.add(f"entry-options-{index}", "OPTIONS", f"/people/{index}")
    for identifier in ["9", "77", "0", "-1", "1000"]:
        builder.add(f"entry-head-missing-{identifier.strip('-')}", "HEAD", f"/people/{identifier}")
        builder.add(f"entry-options-missing-{identifier.strip('-')}", "OPTIONS",
                    f"/people/{identifier}")
    for index, accept in enumerate(ACCEPTS[:14]):
        builder.add(f"entry-head-accept-{index}", "HEAD", "/people/1", accept=accept)
        builder.add(f"entry-options-accept-{index}", "OPTIONS", "/people/1", accept=accept)
    builder.add("collection-head", "HEAD", PEOPLE)
    builder.add("collection-head-paged", "HEAD", PEOPLE + "?page=1&size=3")
    builder.add("collection-head-sorted", "HEAD", PEOPLE + "?sort=lastName,desc")
    builder.add("collection-options", "OPTIONS", PEOPLE)
    builder.add("collection-options-json", "OPTIONS", PEOPLE, accept=JSON)
    builder.add("root-head", "HEAD", ROOT)
    builder.add("root-options", "OPTIONS", ROOT)
    builder.add("search-head", "HEAD", SEARCH)
    builder.add("search-options", "OPTIONS", SEARCH)
    builder.add("query-head", "HEAD", QUERY + "?name=Baggins")
    builder.add("query-options", "OPTIONS", QUERY + "?name=Baggins")
    builder.add("entry-get-headers", "GET", "/people/1")
    builder.add("entry-get-headers-json", "GET", "/people/1", accept=JSON)
    builder.add("entry-head-after-removal", "DELETE", "/people/2", grade=False)
    builder.add("entry-head-removed", "HEAD", "/people/2")
    builder.add("entry-options-removed", "OPTIONS", "/people/2")
    for label, stated in UNREADABLE_PREFERENCES:
        for identifier in ["1", "3", "4", "5", "6", "7", "8", "9", "0", "77", "900", "1000"]:
            builder.add(f"entry-head-unreadable-{label}-{identifier}", "HEAD",
                        f"/people/{identifier}", headers=[["Accept", stated]])
        builder.add(f"collection-head-unreadable-{label}", "HEAD", PEOPLE,
                    headers=[["Accept", stated]])
        builder.add(f"search-head-unreadable-{label}", "HEAD", SEARCH,
                    headers=[["Accept", stated]])
    return builder.group()


def group_creation_results():
    builder = Builder(
        "creation_results",
        "What the collection answers when a new entry is offered to it, for payloads it accepts and "
        "payloads it refuses.",
        ["status", "header_values", "body_presence"],
        "The starting stack's binder quietly ignores unknown properties, coerces mistyped ones, "
        "accepts a missing content type as JSON, and refuses a handful of shapes with a particular "
        "status; the address of the new entry is returned in a header whose presence depends on "
        "nothing the resource code states.",
    )
    payloads = [
        ("plain", person_body("Frodo", "Baggins"), JSON),
        ("hal-type", person_body("Bilbo", "Baggins"), HAL),
        ("vnd-type", person_body("Samwise", "Gamgee"), "application/vnd.hal+json"),
        ("no-type", person_body("Meriadoc", "Brandybuck"), None),
        ("charset-type", person_body("Peregrin", "Took"), "application/json;charset=UTF-8"),
        ("unknown-field", json.dumps({"firstName": "Gandalf", "lastName": "Greyhame",
                                      "age": 2019}), JSON),
        ("many-unknown", json.dumps({"firstName": "Aragorn", "lastName": "Elessar",
                                     **{f"extra{i}": i for i in range(40)}}), JSON),
        ("client-id", json.dumps({"id": 500, "firstName": "Legolas",
                                  "lastName": "Greenleaf"}), JSON),
        ("string-id", json.dumps({"id": "abc", "firstName": "Gimli",
                                  "lastName": "son of Gloin"}), JSON),
        ("numeric-name", json.dumps({"firstName": 42, "lastName": 7}), JSON),
        ("boolean-name", json.dumps({"firstName": True, "lastName": False}), JSON),
        ("null-names", json.dumps({"firstName": None, "lastName": None}), JSON),
        ("missing-last", json.dumps({"firstName": "Boromir"}), JSON),
        ("missing-first", json.dumps({"lastName": "Faramir"}), JSON),
        ("empty-object", "{}", JSON),
        ("empty-strings", json.dumps({"firstName": "", "lastName": ""}), JSON),
        ("blank-strings", json.dumps({"firstName": "   ", "lastName": "\t"}), JSON),
        ("nested-object", json.dumps({"firstName": {"a": 1}, "lastName": "Eowyn"}), JSON),
        ("array-field", json.dumps({"firstName": ["a", "b"], "lastName": "Arwen"}), JSON),
        ("long-names", json.dumps({"firstName": "L" * 240, "lastName": "N" * 250}), JSON),
        ("unicode", json.dumps({"firstName": "Æ\u00e9\u5b57", "lastName": "\u00d1"}), JSON),
        ("escaped", json.dumps({"firstName": 'q"q', "lastName": "b\\b"}), JSON),
        ("whitespace-json", '\n\t  {"firstName":"Elrond","lastName":"Rivendell"}  \n', JSON),
        ("duplicate-keys", '{"firstName":"A","firstName":"Thorin","lastName":"Oakenshield"}', JSON),
        ("number-as-string", json.dumps({"firstName": "12", "lastName": "34"}), JSON),
        ("deep-unknown", json.dumps({"firstName": "Balin", "lastName": "Moria",
                                     "nested": {"a": {"b": {"c": [1, 2, 3]}}}}), JSON),
        ("huge-unknown", json.dumps({"firstName": "Dwalin", "lastName": "Erebor",
                                     "filler": "x" * 60000}), JSON),
        ("malformed-brace", '{"firstName":"Fili","lastName":"Erebor"', JSON),
        ("malformed-comma", '{"firstName":"Kili",,"lastName":"Erebor"}', JSON),
        ("malformed-quote", '{"firstName":"Beorn","lastName":Erebor}', JSON),
        ("trailing-comma", '{"firstName":"Radagast","lastName":"Rhosgobel",}', JSON),
        ("not-json", "this is not json", JSON),
        ("array-payload", '[{"firstName":"Eomer","lastName":"Rohan"}]', JSON),
        ("string-payload", '"Theoden"', JSON),
        ("number-payload", "7", JSON),
        ("literal-null", "null", JSON),
        ("literal-true", "true", JSON),
        ("empty-string-payload", '""', JSON),
        ("text-type", person_body("Denethor", "Gondor"), "text/plain"),
        ("xml-type", person_body("Celeborn", "Lorien"), "application/xml"),
        ("form-type", "firstName=Haldir&lastName=Lorien",
         "application/x-www-form-urlencoded"),
        ("octet-type", person_body("Glorfindel", "Rivendell"), "application/octet-stream"),
        ("patch-type", person_body("Erestor", "Rivendell"),
         "application/merge-patch+json"),
        ("jsonpatch-type", person_body("Lindir", "Rivendell"),
         "application/json-patch+json"),
        ("hal-forms-type", person_body("Bard", "Esgaroth"),
         "application/prs.hal-forms+json"),
    ]
    for label, payload, content_type in payloads:
        builder.add(f"create-{label}", "POST", PEOPLE, body=payload, content_type=content_type)
        builder.add(f"create-{label}-accept", "POST", PEOPLE, body=payload,
                    content_type=content_type, accept=HAL)
    for index, accept in enumerate(ACCEPTS[:12]):
        builder.add(f"create-accept-{index}", "POST", PEOPLE, accept=accept,
                    body=person_body("Dain", f"Ironfoot{index}"))
    builder.add("create-on-item", "POST", "/people/1", body=person_body("Gloin", "Erebor"))
    builder.add("create-on-search", "POST", SEARCH, body=person_body("Oin", "Erebor"))
    builder.add("create-on-query", "POST", QUERY, body=person_body("Nori", "Erebor"))
    builder.add("create-on-root", "POST", ROOT, body=person_body("Dori", "Erebor"))
    builder.add("create-trailing-slash", "POST", PEOPLE + "/", body=person_body("Ori", "Erebor"))
    builder.add("create-with-query", "POST", PEOPLE + "?page=1&size=5",
                body=person_body("Bifur", "Erebor"))
    builder.add("create-matrix", "POST", "/people;a=b", body=person_body("Bofur", "Erebor"))

    # A type naming a family rather than one format describes no payload, and a blank statement of
    # the type states nothing at all, which is what sending none states.
    for index, declared in enumerate([
        "*/*", "application/*", "*/*;charset=UTF-8", "application/*;charset=UTF-8",
        " */* ", "application/*+json", "*/*;q=1", "text/*",
    ]):
        builder.add(f"create-family-type-{index}", "POST", PEOPLE,
                    body=person_body("Rosie", "Cotton"), content_type=declared)
        builder.add(f"create-family-type-hal-{index}", "POST", PEOPLE,
                    body=person_body("Rosie", "Cotton"), content_type=declared, accept=HAL)
    for index, declared in enumerate(["", " ", "   ", "\t"]):
        builder.add(f"create-blank-type-{index}", "POST", PEOPLE,
                    body=person_body("Lobelia", "Sackville"), content_type=declared)
        builder.add(f"create-blank-type-hal-{index}", "POST", PEOPLE,
                    body=person_body("Lobelia", "Sackville"), content_type=declared, accept=HAL)

    return builder.group()


def group_replacement_results():
    builder = Builder(
        "replacement_results",
        "What an entry answers when it is replaced wholesale, for entries that exist and entries "
        "that do not.",
        ["status", "header_values", "body_presence"],
        "Whether a replacement answers with a representation at all is decided by whether the "
        "request asked for one, and replacing an entry that is not there is reported by the "
        "persistence layer rather than as a missing address.",
    )
    builder.seed(10)
    payload = person_body("Rose", "Cotton")
    for index in range(1, 11):
        builder.add(f"replace-{index}", "PUT", f"/people/{index}", body=payload)
    for index in range(1, 6):
        builder.add(f"replace-accept-{index}", "PUT", f"/people/{index}", body=payload,
                    accept=HAL)
    for index, accept in enumerate(ACCEPTS[:14]):
        builder.add(f"replace-negotiated-{index}", "PUT", "/people/1", body=payload,
                    accept=accept)
    for identifier in ["11", "77", "777", "0", "-1", "1000"]:
        builder.add(f"replace-missing-{identifier.strip('-')}", "PUT", f"/people/{identifier}",
                    body=payload)
        builder.add(f"replace-missing-accept-{identifier.strip('-')}", "PUT",
                    f"/people/{identifier}", body=payload, accept=HAL)
    shapes = [
        ("unknown-field", json.dumps({"firstName": "A", "lastName": "B", "extra": 1}), JSON),
        ("client-id", json.dumps({"id": 99, "firstName": "C", "lastName": "D"}), JSON),
        ("null-names", json.dumps({"firstName": None, "lastName": None}), JSON),
        ("missing-last", json.dumps({"firstName": "E"}), JSON),
        ("empty-object", "{}", JSON),
        ("numeric-name", json.dumps({"firstName": 1, "lastName": 2}), JSON),
        ("nested", json.dumps({"firstName": {"x": 1}, "lastName": "F"}), JSON),
        ("long", json.dumps({"firstName": "L" * 240, "lastName": "M" * 240}), JSON),
        ("malformed", '{"firstName":"G"', JSON),
        ("not-json", "nope", JSON),
        ("string-payload", '"H"', JSON),
        ("number-payload", "5", JSON),
        ("literal-null", "null", JSON),
        ("text-type", person_body("I", "J"), "text/plain"),
        ("xml-type", person_body("K", "L"), "application/xml"),
        ("no-type", person_body("M", "N"), None),
        ("hal-type", person_body("O", "P"), HAL),
        ("merge-type", person_body("Q", "R"), "application/merge-patch+json"),
    ]
    for label, body, content_type in shapes:
        builder.add(f"replace-shape-{label}", "PUT", "/people/2", body=body,
                    content_type=content_type)
        builder.add(f"replace-shape-{label}-accept", "PUT", "/people/3", body=body,
                    content_type=content_type, accept=JSON)
    builder.add("replace-collection", "PUT", PEOPLE, body=payload)
    builder.add("replace-root", "PUT", ROOT, body=payload)
    builder.add("replace-query", "PUT", QUERY, body=payload)
    builder.add("replace-trailing-slash", "PUT", "/people/1/", body=payload)
    builder.add("replace-with-query", "PUT", "/people/1?page=2", body=payload)
    builder.add("replace-twice-a", "PUT", "/people/4", body=person_body("S", "T"), grade=False)
    builder.add("replace-twice-b", "PUT", "/people/4", body=person_body("U", "V"))
    builder.add("replace-after-removal", "DELETE", "/people/5", grade=False)
    builder.add("replace-removed", "PUT", "/people/5", body=payload)
    builder.add("replace-removed-accept", "PUT", "/people/5", body=payload, accept=HAL)
    for identifier in UNREADABLE_IDENTIFIERS:
        name = identifier.replace(".", "p").strip("-") or "dashes"
        for label, body in UNREADABLE_PAYLOADS:
            builder.add(f"replace-both-unreadable-{name}-{label}", "PUT",
                        f"/people/{identifier}", body=body, content_type=JSON)
    for label, body in UNREADABLE_PAYLOADS[:6]:
        builder.add(f"replace-both-unreadable-accept-{label}", "PUT", "/people/abc",
                    body=body, content_type=JSON, accept=HAL)

    # Which payload a body is written in is settled before which entry an address names, so a
    # request that states both unreadably is answered about the payload.
    for index, identifier in enumerate(["abc", "x1", "1x", "-", "null", "a-b", "1e2", "0x1"]):
        for offset, declared in enumerate(["text/plain", "text/html", "application/xml"]):
            builder.add(f"replace-type-before-id-{index}-{offset}", "PUT", f"{PEOPLE}/{identifier}",
                        body=person_body("Rosie", "Cotton"), content_type=declared)
        builder.add(f"replace-type-before-id-hal-{index}", "PUT", f"{PEOPLE}/{identifier}",
                    body=person_body("Rosie", "Cotton"), content_type="text/plain", accept=HAL)

    # An entry carries no identifier until the collection gives it one, so an address naming the
    # identifier it carries before then names no entry: what arrives is new.
    for index, identifier in enumerate(["0", "-0", "00", "0000", "-000", "0000000000"]):
        builder.add(f"replace-unsaved-{index}", "PUT", f"{PEOPLE}/{identifier}",
                    body=person_body("Rosie", "Cotton"), content_type=JSON)
        builder.add(f"replace-unsaved-hal-{index}", "PUT", f"{PEOPLE}/{identifier}",
                    body=person_body("Rosie", "Cotton"), content_type=JSON, accept=HAL)
        builder.add(f"replace-unsaved-json-{index}", "PUT", f"{PEOPLE}/{identifier}",
                    body=person_body("Rosie", "Cotton"), content_type=JSON, accept=JSON)

    return builder.group()


def group_patch_results():
    builder = Builder(
        "patch_results",
        "What an entry answers when it is amended rather than replaced, across the amendment "
        "formats it reads.",
        ["status", "header_values", "body_presence"],
        "The starting stack reads two different amendment formats on the same address, decides "
        "whether to answer with a representation from the request's preferences, and reports an "
        "amendment to an entry that is not there differently from a replacement of one.",
    )
    builder.seed(10)
    merge = "application/merge-patch+json"
    patch = "application/json-patch+json"
    for index in range(1, 11):
        builder.add(f"amend-{index}", "PATCH", f"/people/{index}",
                    body='{"lastName":"Proudfoot"}', content_type=JSON)
    for index in range(1, 6):
        builder.add(f"amend-accept-{index}", "PATCH", f"/people/{index}",
                    body='{"firstName":"Odo"}', content_type=JSON, accept=HAL)
    for index, accept in enumerate(ACCEPTS[:14]):
        builder.add(f"amend-negotiated-{index}", "PATCH", "/people/1",
                    body='{"firstName":"Olo"}', content_type=JSON, accept=accept)
    for label, content_type in [("merge", merge), ("patch-type", JSON), ("hal", HAL),
                                ("none", None), ("charset", "application/json;charset=UTF-8")]:
        builder.add(f"amend-type-{label}", "PATCH", "/people/2",
                    body='{"lastName":"Bolger"}', content_type=content_type)
        builder.add(f"amend-type-{label}-accept", "PATCH", "/people/3",
                    body='{"lastName":"Bracegirdle"}', content_type=content_type, accept=JSON)
    operations = [
        ("replace", '[{"op":"replace","path":"/firstName","value":"Fredegar"}]'),
        ("add", '[{"op":"add","path":"/lastName","value":"Bolger"}]'),
        ("remove", '[{"op":"remove","path":"/lastName"}]'),
        ("two-ops", '[{"op":"replace","path":"/firstName","value":"Folco"},'
                    '{"op":"replace","path":"/lastName","value":"Boffin"}]'),
        ("test-ok", '[{"op":"test","path":"/firstName","value":"Frodo"}]'),
        ("copy", '[{"op":"copy","from":"/firstName","path":"/lastName"}]'),
        ("move", '[{"op":"move","from":"/firstName","path":"/lastName"}]'),
        ("empty-list", "[]"),
        ("unknown-path", '[{"op":"replace","path":"/unknown","value":"x"}]'),
        ("identifier-path", '[{"op":"replace","path":"/id","value":9}]'),
    ]
    for label, body in operations:
        builder.add(f"amend-ops-{label}", "PATCH", "/people/4", body=body, content_type=patch)
        builder.add(f"amend-ops-{label}-accept", "PATCH", "/people/5", body=body,
                    content_type=patch, accept=HAL)
    shapes = [
        ("unknown-field", json.dumps({"extra": 1}), JSON),
        ("client-id", json.dumps({"id": 7}), JSON),
        ("null-last", json.dumps({"lastName": None}), JSON),
        ("empty-object", "{}", JSON),
        ("numeric", json.dumps({"firstName": 3}), JSON),
        ("nested", json.dumps({"firstName": {"a": 1}}), JSON),
        ("long", json.dumps({"firstName": "P" * 240}), JSON),
        ("malformed", '{"firstName":', JSON),
        ("not-json", "nope", JSON),
        ("array", '[{"firstName":"x"}]', JSON),
        ("string", '"x"', JSON),
        ("number", "4", JSON),
        ("literal-null", "null", JSON),
        ("ops-as-merge", '[{"op":"replace","path":"/firstName","value":"y"}]', merge),
        ("merge-as-ops", '{"firstName":"z"}', patch),
        ("text-type", '{"firstName":"t"}', "text/plain"),
        ("xml-type", '{"firstName":"u"}', "application/xml"),
    ]
    for label, body, content_type in shapes:
        builder.add(f"amend-shape-{label}", "PATCH", "/people/6", body=body,
                    content_type=content_type)
    for identifier in ["11", "77", "0", "-1", "1000"]:
        builder.add(f"amend-missing-{identifier.strip('-')}", "PATCH", f"/people/{identifier}",
                    body='{"lastName":"Nobody"}', content_type=JSON)
        builder.add(f"amend-missing-accept-{identifier.strip('-')}", "PATCH",
                    f"/people/{identifier}", body='{"lastName":"Nobody"}',
                    content_type=JSON, accept=HAL)
    builder.add("amend-collection", "PATCH", PEOPLE, body="{}", content_type=JSON)
    builder.add("amend-root", "PATCH", ROOT, body="{}", content_type=JSON)
    builder.add("amend-query", "PATCH", QUERY, body="{}", content_type=JSON)
    builder.add("amend-trailing-slash", "PATCH", "/people/1/", body="{}", content_type=JSON)
    builder.add("amend-after-removal", "DELETE", "/people/7", grade=False)
    builder.add("amend-removed", "PATCH", "/people/7", body="{}", content_type=JSON)
    operations = '[{"op":"replace","path":"/firstName","value":"Fredegar"}]'
    for index, parameter in enumerate(AMENDMENT_FORMAT_PARAMETERS):
        builder.add(f"amend-format-parameter-{index}", "PATCH", "/people/1", body=operations,
                    content_type=patch + parameter)
        builder.add(f"amend-format-parameter-accept-{index}", "PATCH", "/people/2",
                    body=operations, content_type=patch + parameter, accept=HAL)
        builder.add(f"amend-merge-parameter-{index}", "PATCH", "/people/3",
                    body='{"lastName":"Bolger"}', content_type=merge + parameter)
    for identifier in ["404", "1000", "0", "abc", "x1", "1%20", "%201"]:
        name = identifier.replace("%", "pc")
        for label, content_type in REFUSED_WRITE_TYPES:
            builder.add(f"amend-refused-type-{label}-{name}", "PATCH",
                        f"/people/{identifier}", body='{"lastName":"Bolger"}',
                        content_type=content_type)
    return builder.group()


def group_removal_results():
    builder = Builder(
        "removal_results",
        "What an entry answers when it is removed, and what the collection looks like afterwards.",
        ["status", "header_values", "body_presence"],
        "A removal answers with the representation of what was removed when the request asked for "
        "one and with nothing when it did not, and a second removal of the same entry is reported "
        "as a missing entry rather than as a conflict.",
    )
    builder.seed(24)
    for index in range(1, 9):
        builder.add(f"remove-{index}", "DELETE", f"/people/{index}")
    for index in range(9, 15):
        builder.add(f"remove-accept-{index}", "DELETE", f"/people/{index}", accept=HAL)
    for index, accept in enumerate(ACCEPTS[:14]):
        builder.add(f"remove-negotiated-{index}", "DELETE", f"/people/{15 + index}",
                    accept=accept)
    for index in range(1, 9):
        builder.add(f"remove-again-{index}", "DELETE", f"/people/{index}")
    for identifier in ["77", "777", "0", "-1", "1000", "2147483648"]:
        builder.add(f"remove-missing-{identifier.strip('-')}", "DELETE", f"/people/{identifier}")
        builder.add(f"remove-missing-accept-{identifier.strip('-')}", "DELETE",
                    f"/people/{identifier}", accept=JSON)
    builder.add("remove-collection", "DELETE", PEOPLE)
    builder.add("remove-root", "DELETE", ROOT)
    builder.add("remove-search", "DELETE", SEARCH)
    builder.add("remove-query", "DELETE", QUERY)
    builder.add("remove-query-named", "DELETE", QUERY + "?name=Baggins")
    builder.add("remove-profile", "DELETE", PROFILE)
    builder.add("remove-description", "DELETE", PROFILE_PEOPLE)
    builder.add("remove-trailing-slash", "DELETE", "/people/9/")
    builder.add("remove-with-query", "DELETE", "/people/10?page=1")
    builder.add("remove-matrix", "DELETE", "/people/11;a=b")
    builder.add("remove-with-body", "DELETE", "/people/12", body="{}", content_type=JSON)
    builder.add("remove-deep", "DELETE", "/people/1/pets")
    builder.add("remove-restore", "POST", PEOPLE, body=person_body("Restored", "Row"),
                grade=False)
    builder.add("remove-restored", "DELETE", "/people/25", accept=HAL)
    for index in range(10):
        builder.add(f"remove-sweep-{index}", "DELETE", f"/people/{16 + index}",
                    accept=ACCEPTS[2 + index % 3])

    # A condition on a removal asks that the entry still be the one last seen. Whether the entry is
    # there at all is settled first, so a condition on an address naming nothing is never read.
    for index, tag in enumerate(['"1"', 'W/"1"', '*', '"deadbeef"', '"1", "2"', 'W/"0"',
                                 'abc"', '"abc', 'abc', '""', 'W/""', '1']):
        builder.add(f"remove-conditional-absent-{index}", "DELETE", f"{PEOPLE}/8{index}1",
                    headers=[["If-Match", tag]])
    for index, tag in enumerate(['"1"', 'W/"1"', '*', '"deadbeef"']):
        builder.add(f"remove-conditional-unreadable-{index}", "DELETE", f"{PEOPLE}/abc",
                    headers=[["If-Match", tag]])

    # Removing the entry is what was asked for; being shown what went is a courtesy. A caller that
    # will accept nothing this collection writes is still answered about the courtesy, not the
    # removal, which has already happened.
    for index, accept in enumerate(["application/alps+json", "application/schema+json",
                                    "application/json-patch+json", "application/merge-patch+json",
                                    "application/prs.hal-forms+json", "text/plain",
                                    "application/xml", "text/html", "application/octet-stream",
                                    "application/foo+xml", "text/*", "application/zip"]):
        builder.add(f"remove-unwritable-{index}", "DELETE", f"{PEOPLE}/{index + 1}", accept=accept)
        builder.add(f"remove-unwritable-again-{index}", "DELETE", f"{PEOPLE}/{index + 1}",
                    accept=accept)

    return builder.group()


def group_search_resource():
    builder = Builder(
        "search_resource",
        "The query resource: which rows a search returns, what the search index offers, and what "
        "the search addresses say about themselves.",
        ["status", "body_rows", "body_links"],
        "The parameter is bound by the starting stack's own rules: absent means the property must "
        "be unset rather than that nothing matches, repeated values are joined into one, and the "
        "address the answer reports is the address exactly as it was requested.",
    )
    builder.seed(6, nulls=(1, 4))
    builder.add("query-tie-1", "POST", PEOPLE, body=person_body("A", "Baggins"), grade=False)
    builder.add("query-tie-2", "POST", PEOPLE, body=person_body("B", "Baggins"), grade=False)
    builder.add("query-tie-3", "POST", PEOPLE, body=person_body("C", "baggins"), grade=False)
    builder.add("query-tie-4", "POST", PEOPLE, body=person_body("D", ""), grade=False)
    builder.add("query-tie-5", "POST", PEOPLE, body=person_body("E", None), grade=False)
    queries = [
        "?name=Baggins", "?name=baggins", "?name=BAGGINS", "?name=Gamgee", "?name=Nobody",
        "?name=", "?name=%20", "?name=+", "?name=Baggins%20", "?name=%20Baggins",
        "?name=Baggins&name=Gamgee", "?name=Gamgee&name=Baggins", "?name=Baggins&name=",
        "?name=&name=Baggins", "?name=Baggins&name=Baggins", "", "?other=Baggins",
        "?name=Baggins&other=x", "?other=x&name=Baggins", "?name=Baggins%2CGamgee",
        "?name=Bag", "?name=Baggins%25", "?name=Bagg%69ns", "?name=null", "?name=NULL",
        "?name=Baggins&page=0", "?name=Baggins&size=1", "?name=Baggins&page=1&size=1",
        "?name=Baggins&sort=firstName", "?name=Baggins&sort=firstName,desc",
        "?name=Baggins&sort=id", "?name=Baggins&sort=unknown",
        "?name=Baggins&page=abc", "?name=Baggins&size=abc", "?name=Baggins&size=1000",
        "?name=Mirkwood", "?name=Rivendell", "?name=Took", "?name=Brandybuck",
        "?name=Greyhame", "?name=Elessar", "?name=Greenleaf", "?name=Oakenshield",
        "?name=Underhill", "?name=Stormcrow", "?name=Lothlorien", "?name=Ithilien",
        "?name=Rohirrim", "?name=Baggins&name=Gamgee&name=Took",
    ]
    for index, query in enumerate(queries):
        builder.add(f"query-{index}", "GET", QUERY + query)
    for index, query in enumerate(["?name=Baggins", "?name=Gamgee", ""]):
        builder.add(f"query-hal-{index}", "GET", QUERY + query, accept=HAL)
        builder.add(f"query-json-{index}", "GET", QUERY + query, accept=JSON)
    builder.add("index", "GET", SEARCH)
    builder.add("index-hal", "GET", SEARCH, accept=HAL)
    builder.add("index-json", "GET", SEARCH, accept=JSON)
    builder.add("index-any", "GET", SEARCH, accept="*/*")
    builder.add("query-unknown-finder", "GET", "/people/search/findByFirstName?name=Frodo")
    builder.add("query-unknown-finder-2", "GET", "/people/search/findAll")
    builder.add("query-matrix", "GET", QUERY + ";a=b?name=Baggins")
    builder.add("query-after-create", "POST", PEOPLE, body=person_body("F", "Baggins"),
                grade=False)
    builder.add("query-after-create-read", "GET", QUERY + "?name=Baggins")
    builder.add("query-after-removal", "DELETE", "/people/7", grade=False)
    builder.add("query-after-removal-read", "GET", QUERY + "?name=Baggins")
    builder.add("query-after-amendment", "PATCH", "/people/8",
                body='{"lastName":"Gamgee"}', grade=False)
    builder.add("query-after-amendment-read", "GET", QUERY + "?name=Gamgee")
    builder.add("query-after-amendment-read-2", "GET", QUERY + "?name=Baggins")
    builder.add("query-long", "GET", QUERY + "?name=" + "x" * 1500)
    return builder.group()


def group_service_description():
    builder = Builder(
        "service_description",
        "The description resources: which methods they admit, what they refuse and how they report "
        "the refusal.",
        ["status", "header_values"],
        "The description addresses are provided by the starting stack, not by the repository: they "
        "admit a different method set from every other address, refuse the rest with a status and a "
        "header list of their own, and one of them refuses an enquiry about its own methods.",
    )
    builder.seed(3)
    for index, accept in enumerate(ACCEPTS):
        builder.add(f"describe-{index}", "GET", PROFILE, accept=accept)
        builder.add(f"describe-people-{index}", "GET", PROFILE_PEOPLE, accept=accept)
    for method in ["POST", "PUT", "PATCH", "DELETE"]:
        for index, accept in enumerate([None, JSON, HAL, "application/xml", "*/*"]):
            body = "{}" if method in ("POST", "PUT", "PATCH") else None
            builder.add(f"refuse-{method.lower()}-profile-{index}", method, PROFILE,
                        accept=accept, body=body)
            builder.add(f"refuse-{method.lower()}-description-{index}", method, PROFILE_PEOPLE,
                        accept=accept, body=body)
    builder.add("describe-head", "HEAD", PROFILE)
    builder.add("describe-head-json", "HEAD", PROFILE, accept=JSON)
    builder.add("describe-head-xml", "HEAD", PROFILE, accept="application/xml")
    builder.add("describe-options", "OPTIONS", PROFILE)
    builder.add("describe-options-json", "OPTIONS", PROFILE, accept=JSON)
    builder.add("describe-people-head", "HEAD", PROFILE_PEOPLE)
    builder.add("describe-people-head-json", "HEAD", PROFILE_PEOPLE, accept=JSON)
    builder.add("describe-people-options", "OPTIONS", PROFILE_PEOPLE)
    builder.add("describe-people-options-json", "OPTIONS", PROFILE_PEOPLE, accept=JSON)
    builder.add("describe-people-options-alps", "OPTIONS", PROFILE_PEOPLE,
                accept="application/alps+json")
    builder.add("describe-trace", "TRACE", PROFILE)
    builder.add("describe-people-trace", "TRACE", PROFILE_PEOPLE)
    builder.add("describe-unknown", "GET", "/profile/pets")
    builder.add("describe-unknown-json", "GET", "/profile/pets", accept=JSON)
    builder.add("describe-unknown-deep", "GET", "/profile/people/extra")
    builder.add("describe-query", "GET", PROFILE + "?x=1")
    builder.add("describe-people-query", "GET", PROFILE_PEOPLE + "?x=1")

    # The same reading of what is said about a type, asked of the description of the service.
    for index, accept in enumerate([
        f"{HAL};level=1", f"{HAL};CHARSET=UTF-8", f"{HAL}; charset = UTF-8",
        f'{HAL};charset="UTF-8"', f"{HAL};charset", f"{HAL};charset=UTF-8;charset=ASCII",
        f"{HAL};level", f'{HAL};level="1"', "*/json", f"{HAL};charset=",
        f"{HAL};level=", f"{JSON};charset", f"{JSON};level=1", f"{HAL};level=1;level=2",
    ]):
        builder.add(f"describe-parameters-{index}", "GET", PROFILE, accept=accept)
        builder.add(f"describe-parameters-people-{index}", "GET", PROFILE_PEOPLE, accept=accept)
        builder.add(f"describe-parameters-head-{index}", "HEAD", PROFILE_PEOPLE, accept=accept)

    return builder.group()


def group_description_documents():
    builder = Builder(
        "description_documents",
        "The description documents themselves: the vocabulary, the descriptor document and the "
        "schema the service publishes about its own entries.",
        ["status", "body_json"],
        "Three different documents are generated by the starting stack from the repository's "
        "metadata, each with its own vocabulary, its own naming of the operations and its own "
        "handling of the window parameters, and which of them is returned depends on the requested "
        "type with two exceptions.",
    )
    builder.seed(3)
    for index, accept in enumerate(ACCEPTS):
        builder.add(f"vocabulary-{index}", "GET", PROFILE, accept=accept)
        builder.add(f"descriptor-{index}", "GET", PROFILE_PEOPLE, accept=accept)
    extra = [
        "application/alps+json;q=0.9", "application/schema+json;q=0.9",
        "application/schema+json, application/json", "application/json, application/schema+json",
        "application/alps+json, application/hal+json", "application/ld+json",
        "application/problem+json", "application/vnd.api+json", "application/geo+json",
        "application/*+json;q=0.5, text/plain;q=0.1", "application/hal+json;charset=UTF-8",
        "application/schema+json;charset=UTF-8",
    ]
    for index, accept in enumerate(extra):
        builder.add(f"vocabulary-extra-{index}", "GET", PROFILE, accept=accept)
        builder.add(f"descriptor-extra-{index}", "GET", PROFILE_PEOPLE, accept=accept)
    builder.add("vocabulary-query", "GET", PROFILE + "?x=1", accept="application/alps+json")
    builder.add("descriptor-query", "GET", PROFILE_PEOPLE + "?x=1", accept="application/json")
    builder.add("descriptor-schema-query", "GET", PROFILE_PEOPLE + "?x=1",
                accept="application/schema+json")
    builder.add("descriptor-after-create", "POST", PEOPLE,
                body=person_body("New", "Row"), grade=False)
    builder.add("descriptor-unchanged", "GET", PROFILE_PEOPLE, accept="application/alps+json")
    builder.add("schema-unchanged", "GET", PROFILE_PEOPLE, accept="application/schema+json")
    builder.add("vocabulary-unchanged", "GET", PROFILE, accept="application/alps+json")
    narrow = ["application/schema+json", "application/alps+json", JSON, HAL]
    for wide in SPECIFICITY_TIES:
        for stated in narrow:
            label = f"{SPECIFICITY_TIES.index(wide)}-{narrow.index(stated)}"
            builder.add(f"descriptor-tie-{label}", "GET", PROFILE_PEOPLE,
                        accept=f"{wide}, {stated}")
            builder.add(f"vocabulary-tie-{label}", "GET", PROFILE, accept=f"{wide}, {stated}")
    for stated in narrow:
        builder.add(f"descriptor-tie-three-{narrow.index(stated)}", "GET", PROFILE_PEOPLE,
                    accept=f"*/*, application/*, {stated}")
        builder.add(f"descriptor-tie-quality-{narrow.index(stated)}", "GET", PROFILE_PEOPLE,
                    accept=f"*/*;q=0.9, {stated};q=0.9")
    return builder.group()


def group_address_matching():
    builder = Builder(
        "address_matching",
        "Which addresses the service recognises at all, and whether an unrecognised one is reported "
        "or merely refused.",
        ["status", "body_presence"],
        "The starting stack matches the literal parts of an address exactly as written while "
        "decoding only the entry's own part, strips one kind of parameter from the path, and chooses "
        "between a report and a bare refusal by how deep the address is and which method asked. "
        "None of that follows from the route declarations.",
    )
    builder.seed(4)
    addresses = [
        "/people/", "/people//1", "/people/1/", "/people/1//", "/profile/",
        "/profile/people/", "/people/search/", "/people/search/findByLastName/",
        "/people/1/pets", "/people/1/pets/2", "/people/search/findByLastName/extra",
        "/people/./1", "/people/../people", "/people/1/./2", "/PEOPLE", "/People",
        "/people/1/PETS", "/PROFILE", "/Profile", "/profile/PEOPLE", "/pe%6Fple",
        "/people%2e", "/people.", "/people.json", "/people/1.json", "/people/1;a=b",
        "/people;a=b", "/people;a=b;c=d", "/people/1;a=b;c=d", "/people;;", "/people;",
        "/people/%201", "/people/1%20", "/people/+1", "/people/1+", "/people/%2b1",
        "/people/abc", "/people/1a", "/people/a1", "/people/1,2", "/people/1:2",
        "/people/one", "/people/null", "/people/true", "/people/%7B1%7D", "/people/*",
        "/people/1%2C2", "/people/()", "/people/1'", '/people/1"', "/people/1%27",
        "/pets", "/pets/1", "/person", "/persons", "/people2", "/peoples", "/apeople",
        "/api/people", "/v1/people", "/people/search/find", "/search", "/search/people",
        "/profile/people/person", "/profiles", "/profile1", "/people/search?x=1",
        "/people?", "/people??", "/people?&", "/people?=", "/people?x", "/people?x=",
        "/favicon.ico", "/robots.txt", "/index.html", "/actuator", "/actuator/health",
        "/swagger-ui.html", "/v3/api-docs", "/people/1/firstName", "/people/1/lastName",
        "/people/1/self", "/people/1/person", "/people/search/findByLastName?name=A&name=B",
    ]
    for index, address in enumerate(addresses):
        builder.add(f"address-{index}", "GET", address)
    for index, address in enumerate(["/people/", "/people/1/", "/pets", "/people/abc",
                                     "/people/1/pets", "/profile/", "/people//1"]):
        builder.add(f"address-json-{index}", "GET", address, accept=JSON)
        builder.add(f"address-hal-{index}", "GET", address, accept=HAL)
        builder.add(f"address-xml-{index}", "GET", address, accept="application/xml")
        builder.add(f"address-options-{index}", "OPTIONS", address)
        builder.add(f"address-head-{index}", "HEAD", address)
    return builder.group()


def group_method_dispatch():
    builder = Builder(
        "method_dispatch",
        "Which methods each address admits, what it reports when a method is not admitted, and how "
        "it treats methods the service never implements.",
        ["status", "header_values"],
        "The admitted-method lists come from the starting stack's repository metadata and differ "
        "per address, a method the service never implements is refused with a list of everything it "
        "does implement, and one address answers a method with a failure of the entry handler "
        "rather than a refusal.",
    )
    builder.seed(4)
    everywhere = [ROOT, PEOPLE, "/people/1", "/people/999", SEARCH, QUERY,
                  QUERY + "?name=Baggins", PROFILE, PROFILE_PEOPLE, "/pets", "/people/"]
    for address in everywhere:
        label = address.strip("/").replace("/", "-").replace("?", "-").replace("=", "-") or "root"
        builder.add(f"options-{label}", "OPTIONS", address)
        builder.add(f"options-json-{label}", "OPTIONS", address, accept=JSON)
        builder.add(f"trace-{label}", "TRACE", address)
        builder.add(f"unknown-verb-{label}", "FOO", address)
        builder.add(f"unknown-verb-lower-{label}", "frobnicate", address)
    for address in [SEARCH, QUERY, PEOPLE, "/people/1", PROFILE]:
        label = address.strip("/").replace("/", "-") or "root"
        for method in ["PUT", "PATCH", "DELETE", "POST"]:
            body = "{}" if method != "DELETE" else None
            builder.add(f"dispatch-{method.lower()}-{label}", method, address, body=body)
            builder.add(f"dispatch-{method.lower()}-{label}-json", method, address, body=body,
                        accept=JSON)
    builder.add("head-unimplemented", "HEAD", "/pets")
    builder.add("link-verb", "LINK", PEOPLE)
    builder.add("unlink-verb", "UNLINK", PEOPLE)
    builder.add("propfind-verb", "PROPFIND", PEOPLE)
    builder.add("mkcol-verb", "MKCOL", PEOPLE)
    builder.add("search-verb", "SEARCH", PEOPLE)
    builder.add("get-lower", "get", PEOPLE)
    builder.add("post-lower", "post", PEOPLE, body="{}")
    builder.add("options-star-people", "OPTIONS", PEOPLE + "?x=1")
    builder.add("options-matrix", "OPTIONS", "/people;a=b")
    builder.add("trace-with-body", "TRACE", PEOPLE, body="x", content_type="text/plain")
    return builder.group()


def group_error_reports():
    builder = Builder(
        "error_reports",
        "The reports the service writes when a request cannot be served: their fields and the "
        "wording they carry.",
        ["status", "body_json"],
        "Two different report shapes are produced by the starting stack, one describing the request "
        "and one describing the failure, each with its own field set, its own rendering of the "
        "address and messages that come from the library that failed rather than from the "
        "repository code.",
    )
    builder.seed(4)
    for index, address in enumerate(["/pets", "/people/", "/people//1", "/profile/",
                                     "/people/search/", "/people/1/", "/person",
                                     "/people.json", "/PEOPLE", "/pe%6Fple", "/actuator",
                                     "/v3/api-docs", "/people?x=1", "/people/1/firstName"]):
        builder.add(f"report-address-{index}", "GET", address, accept=JSON)
        builder.add(f"report-address-hal-{index}", "GET", address, accept=HAL)
    for index, address in enumerate(["/people/abc", "/people/one", "/people/1a",
                                     "/people/1,2", "/people/null", "/people/%7B1%7D",
                                     "/people/1'"]):
        builder.add(f"report-identifier-{index}", "GET", address, accept=JSON)
        builder.add(f"report-identifier-plain-{index}", "GET", address)
        builder.add(f"report-identifier-delete-{index}", "DELETE", address, accept=JSON)
    payloads = [
        ("malformed-brace", '{"firstName":"A"', JSON),
        ("malformed-comma", '{"firstName":"A",,"lastName":"B"}', JSON),
        ("unquoted", '{firstName:"A"}', JSON),
        ("single-quotes", "{'firstName':'A'}", JSON),
        ("not-json", "plain text", JSON),
        ("array", '[{"firstName":"A"}]', JSON),
        ("string", '"A"', JSON),
        ("number", "12", JSON),
        ("literal-null", "null", JSON),
        ("literal-true", "true", JSON),
        ("trailing-comma", '{"firstName":"A",}', JSON),
        ("nan", '{"firstName":NaN}', JSON),
        ("control-char", '{"firstName":"a\x01b"}', JSON),
        ("text-type", '{"firstName":"A"}', "text/plain"),
        ("xml-type", "<person/>", "application/xml"),
        ("form-type", "firstName=A", "application/x-www-form-urlencoded"),
        ("octet-type", '{"firstName":"A"}', "application/octet-stream"),
    ]
    for label, body, content_type in payloads:
        builder.add(f"report-create-{label}", "POST", PEOPLE, body=body,
                    content_type=content_type, accept=JSON)
        builder.add(f"report-replace-{label}", "PUT", "/people/1", body=body,
                    content_type=content_type, accept=JSON)
        builder.add(f"report-amend-{label}", "PATCH", "/people/2", body=body,
                    content_type=content_type, accept=JSON)
    builder.add("report-ops-missing-op", "PATCH", "/people/3",
                body='[{"path":"/firstName","value":"x"}]',
                content_type="application/json-patch+json", accept=JSON)
    builder.add("report-ops-unknown-op", "PATCH", "/people/3",
                body='[{"op":"frobnicate","path":"/firstName","value":"x"}]',
                content_type="application/json-patch+json", accept=JSON)
    builder.add("report-ops-missing-path", "PATCH", "/people/3",
                body='[{"op":"replace","value":"x"}]',
                content_type="application/json-patch+json", accept=JSON)
    builder.add("report-ops-object", "PATCH", "/people/3", body='{"op":"replace"}',
                content_type="application/json-patch+json", accept=JSON)
    builder.add("report-ops-test-fails", "PATCH", "/people/3",
                body='[{"op":"test","path":"/firstName","value":"nope"}]',
                content_type="application/json-patch+json", accept=JSON)
    builder.add("report-missing-entry", "GET", "/people/404", accept=JSON)
    builder.add("report-missing-entry-hal", "GET", "/people/404", accept=HAL)
    builder.add("report-replace-missing", "PUT", "/people/404", body=person_body("A", "B"),
                accept=JSON)
    builder.add("report-amend-missing", "PATCH", "/people/404", body="{}", accept=JSON)
    builder.add("report-remove-missing", "DELETE", "/people/404", accept=JSON)
    builder.add("report-refused-type", "GET", PEOPLE, accept="application/xml")
    builder.add("report-refused-type-text", "GET", PEOPLE, accept="text/plain")
    builder.add("report-refused-type-json-family", "GET", PEOPLE,
                accept="application/alps+json")
    builder.add("report-refused-description", "GET", PROFILE, accept="application/xml")
    builder.add("report-method-profile", "POST", PROFILE, body="{}", accept=JSON)
    builder.add("report-method-description", "PUT", PROFILE_PEOPLE, body="{}", accept=JSON)
    builder.add("report-trace", "TRACE", PEOPLE, accept=JSON)
    builder.add("report-unknown-verb", "FOO", PEOPLE, accept=JSON)
    builder.add("report-search-put", "PUT", SEARCH, body="{}", accept=JSON)
    builder.add("report-search-patch", "PATCH", SEARCH, body="{}", accept=JSON)
    builder.add("report-search-delete", "DELETE", SEARCH, accept=JSON)
    # The same refusals from a client that states no preference, only list separators: the report
    # is the one the request would have got without the header.
    unstated_refusals = [("create", "POST", PEOPLE), ("replace", "PUT", "/people/1"),
                         ("amend", "PATCH", "/people/2")]
    for label, stated in UNSTATED_PREFERENCES:
        for kind, method, target in unstated_refusals:
            builder.add(f"report-unstated-{kind}-{label}", method, target,
                        body='{"firstName":"A"', headers=[["Accept", stated]])
        builder.add(f"report-unstated-identifier-{label}", "GET", "/people/abc",
                    headers=[["Accept", stated]])
    return builder.group()


GROUP_BUILDERS = [
    group_response_envelope,
    group_content_negotiation,
    group_collection_document,
    group_paging_parameters,
    group_sorting_parameters,
    group_page_link_rendering,
    group_item_document,
    group_item_headers,
    group_creation_results,
    group_replacement_results,
    group_patch_results,
    group_removal_results,
    group_search_resource,
    group_service_description,
    group_description_documents,
    group_address_matching,
    group_method_dispatch,
    group_error_reports,
]


def generate():
    groups = [builder() for builder in GROUP_BUILDERS]
    names = set()
    for group in groups:
        for case in group["cases"]:
            key = f"{group['name']}/{case['name']}"
            if key in names:
                raise SystemExit(f"duplicate case {key}")
            names.add(key)
    return groups


# ---------------------------------------------------------------------------
# Driving an application
# ---------------------------------------------------------------------------

def recv_until(sock, terminator, limit=64 * 1024 * 1024):
    buf = b""
    while terminator not in buf:
        try:
            chunk = sock.recv(65536)
        except socket.timeout:
            break
        if not chunk:
            break
        buf += chunk
        if len(buf) > limit:
            break
    return buf


def recv_exactly(sock, need, have=b""):
    buf = have
    while len(buf) < need:
        try:
            chunk = sock.recv(min(65536, need - len(buf)))
        except socket.timeout:
            break
        if not chunk:
            break
        buf += chunk
    return buf


def recv_all(sock, have=b""):
    buf = have
    while True:
        try:
            chunk = sock.recv(65536)
        except socket.timeout:
            break
        if not chunk:
            break
        buf += chunk
    return buf


def parse_head(raw_head):
    lines = raw_head.split(CRLF)
    status_line = lines[0].decode("latin-1")
    headers = []
    for line in lines[1:]:
        if not line:
            continue
        name, _, value = line.partition(b":")
        headers.append([name.decode("latin-1"), value.decode("latin-1").strip()])
    return status_line, headers


def dechunk(data):
    body = b""
    pos = 0
    while True:
        end = data.find(CRLF, pos)
        if end == -1:
            break
        size_field = data[pos:end].split(b";")[0].strip()
        try:
            size = int(size_field, 16)
        except ValueError:
            break
        pos = end + 2
        if size == 0:
            break
        body += data[pos:pos + size]
        pos += size + 2
    return body


def probe(host, port, case, timeout):
    method = case["method"]
    target = case["target"]
    headers = case.get("headers") or []
    body = case.get("body")
    if isinstance(body, str):
        body = body.encode("utf-8")

    sent = {name.lower() for name, _ in headers}
    request = f"{method} {target} HTTP/1.1\r\n".encode("latin-1")
    if "host" not in sent:
        request += f"Host: {host}:{port}\r\n".encode("latin-1")
    for name, value in headers:
        request += f"{name}: {value}\r\n".encode("latin-1")
    if body is not None and "content-length" not in sent:
        request += f"Content-Length: {len(body)}\r\n".encode("latin-1")
    request += b"Connection: close\r\n" + CRLF
    if body:
        request += body

    result = {"name": case["name"], "method": method, "target": target}
    sock = socket.create_connection((host, port), timeout=timeout)
    sock.settimeout(timeout)
    try:
        sock.sendall(request)
        raw = recv_until(sock, CRLF + CRLF)
        split = raw.find(CRLF + CRLF)
        if split == -1:
            result["error"] = "no header terminator"
            return result
        status_line, header_list = parse_head(raw[:split])
        remainder = raw[split + 4:]
        lowered = {name.lower(): value for name, value in header_list}
        encoding = (lowered.get("transfer-encoding") or "").lower()
        if method == "HEAD":
            payload = b""
        elif "chunked" in encoding:
            payload = dechunk(recv_all(sock, remainder))
        elif "content-length" in lowered:
            try:
                need = int(lowered["content-length"])
            except (TypeError, ValueError):
                need = 0
            payload = recv_exactly(sock, need, remainder)
        else:
            payload = recv_all(sock, remainder)
    finally:
        try:
            sock.close()
        except OSError:
            pass

    result["status_line"] = status_line
    result["headers"] = header_list
    try:
        result["body"] = payload.decode("utf-8")
    except UnicodeDecodeError:
        result["body"] = payload.hex()
        result["body_hex"] = True
    return result


def wait_free(host, port, deadline):
    """Wait until nothing answers on the port, so a restart cannot be mistaken for a start."""
    while time.time() < deadline:
        try:
            with socket.create_connection((host, port), timeout=2) as sock:
                sock.close()
        except OSError:
            return True
        time.sleep(0.5)
    return False


def wait_ready(host, port, deadline, process):
    while time.time() < deadline:
        if process.poll() is not None:
            return False
        try:
            with socket.create_connection((host, port), timeout=2) as sock:
                sock.settimeout(10)
                sock.sendall(f"GET / HTTP/1.1\r\nHost: {host}:{port}\r\n"
                             "Connection: close\r\n\r\n".encode("latin-1"))
                if sock.recv(16).startswith(b"HTTP/1."):
                    return True
        except OSError:
            pass
        time.sleep(0.5)
    return False


def stop(process, log):
    if process.poll() is not None:
        return
    try:
        os.killpg(os.getpgid(process.pid), signal.SIGTERM)
    except OSError:
        pass
    try:
        process.wait(timeout=30)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(os.getpgid(process.pid), signal.SIGKILL)
        except OSError:
            pass
        process.wait(timeout=30)
    if log is not None:
        log.flush()


def run(args):
    groups = generate()
    wanted = set(args.groups.split(",")) if args.groups else None
    recordings = {}
    log_dir = args.log_dir
    if log_dir:
        os.makedirs(log_dir, exist_ok=True)
    for group in groups:
        if wanted is not None and group["name"] not in wanted:
            continue
        started = time.time()
        if not wait_free(args.host, args.port, time.time() + 180):
            print(f"FAULT {group['name']}: port {args.port} was still answering", file=sys.stderr)
            return 3
        log = open(os.path.join(log_dir, f"{group['name']}.log"), "w") if log_dir else None
        command = args.launch.format(port=args.port)
        process = subprocess.Popen(command, shell=True, cwd=args.cwd or None,
                                   stdout=log or subprocess.DEVNULL,
                                   stderr=subprocess.STDOUT, start_new_session=True)
        try:
            if not wait_ready(args.host, args.port, time.time() + args.startup, process):
                stop(process, log)
                print(f"FAULT {group['name']}: the application did not answer within "
                      f"{args.startup}s", file=sys.stderr)
                return 3
            unanswered = 0
            for case in group["cases"]:
                key = f"{group['name']}/{case['name']}"
                try:
                    recordings[key] = probe(args.host, args.port, case, args.timeout)
                except Exception as exc:  # noqa: BLE001 - recorded as evidence
                    recordings[key] = {"name": case["name"], "method": case["method"],
                                       "target": case["target"],
                                       "error": f"{type(exc).__name__}: {exc}"}
                unanswered += "error" in recordings[key]
            if unanswered == len(group["cases"]):
                print(f"FAULT {group['name']}: the application answered none of its "
                      f"{unanswered} requests", file=sys.stderr)
                return 3
        finally:
            stop(process, log)
            if log is not None:
                log.close()
        print(f"  {group['name']}: {len(group['cases'])} cases in "
              f"{time.time() - started:.1f}s", file=sys.stderr)
    with open(args.out, "w", encoding="utf-8") as handle:
        json.dump(recordings, handle, ensure_ascii=False)
    print(f"{len(recordings)} answers -> {args.out}", file=sys.stderr)
    return 0


# ---------------------------------------------------------------------------
# Comparing
# ---------------------------------------------------------------------------

def differences(expected, actual, groups, graded=None):
    report = {}
    for group in groups:
        aspects = group["aspects"]
        failures = []
        considered = 0
        for case in group["cases"]:
            key = f"{group['name']}/{case['name']}"
            if graded is not None and key not in graded:
                continue
            if graded is None and not case.get("grade", True):
                continue
            considered += 1
            left = expected.get(key)
            right = actual.get(key)
            if view(left, aspects) != view(right, aspects):
                failures.append(key)
        report[group["name"]] = {"cases": considered, "failed": failures,
                                 "passed": not failures}
    return report


def load(path):
    with open(path, encoding="utf-8") as handle:
        return json.load(handle)


def compare(args):
    groups = generate()
    graded = set(load(args.graded)) if args.graded else None
    report = differences(load(args.expected), load(args.actual), groups, graded)
    with open(args.out, "w", encoding="utf-8") as handle:
        json.dump(report, handle, indent=1)
    for name, outcome in report.items():
        print(f"{'pass' if outcome['passed'] else 'FAIL'} {name:26} "
              f"{outcome['cases'] - len(outcome['failed'])}/{outcome['cases']}")
    passed = sum(1 for outcome in report.values() if outcome["passed"])
    print(f"groups passed {passed}/{len(report)}")
    return 0


def describe(args):
    groups = generate()
    graded = set(load(args.graded)) if args.graded else None
    total = kept = 0
    for group in groups:
        cases = group["cases"]
        if graded is None:
            marked = [c for c in cases if c.get("grade", True)]
        else:
            marked = [c for c in cases if f"{group['name']}/{c['name']}" in graded]
        total += len(cases)
        kept += len(marked)
        print(f"{group['name']:26} cases {len(cases):5}  graded {len(marked):5}  "
              f"aspects {','.join(group['aspects'])}")
    print(f"{len(groups)} groups, {total} requests, {kept} graded")
    return 0


def emit(args):
    with open(args.out, "w", encoding="utf-8") as handle:
        json.dump(generate(), handle, indent=1)
    return describe(args)


# ---------------------------------------------------------------------------
# The grader
# ---------------------------------------------------------------------------

HERE = Path(__file__).resolve().parent
CONFIG_PATH = HERE / "config.json"
# The recorder runs this file on its own, before the grader's configuration exists.
CONFIG = json.loads(CONFIG_PATH.read_text()) if CONFIG_PATH.is_file() else {}
LOGS = Path(os.environ.get("REWARDKIT_LOG_DIR", "/logs/verifier"))
STATE = Path(os.environ.get("GRADER_STATE", "/tmp/gs-grade"))

ABSENT_EXIT = 10


def graded_cases():
    """Every case the groups score, as "<group>/<case>" keys."""
    keys = set()
    for group in CONFIG["groups"].values():
        keys.update(group["tests"])
    return keys


def note(message):
    print(message, file=sys.stderr)


def write_json(path, payload):
    path.parent.mkdir(parents=True, exist_ok=True)
    with open(path, "w", encoding="utf-8") as handle:
        json.dump(payload, handle, indent=1, ensure_ascii=False)
        handle.write("\n")


# ---------------------------------------------------------------------------
# The absent-migration rules
# ---------------------------------------------------------------------------

def declares_target_framework(project):
    """True when either build file of the delivered project declares the target framework."""
    for rule in CONFIG["absent_when"]["no_target_build"]["any_of"]:
        candidate = project / rule["path"]
        if candidate.is_file():
            try:
                text = candidate.read_text(errors="replace")
            except OSError:
                continue
            if re.search(rule["regex"], text):
                return True
    return False


def holds_java_source(project):
    pattern = CONFIG["absent_when"]["no_java_source"]["glob"]
    return any(path.is_file() for path in project.glob(pattern))


def delegation_evidence(built):
    """Archives and class files of the old framework's runtime found in a built tree."""
    rules = CONFIG["absent_when"]["delegates"]
    jar_pattern = re.compile(rules["jar_pattern"])
    class_roots = tuple(rules["class_roots"])
    found = []
    for path in sorted(built.rglob("*")):
        if not path.is_file():
            continue
        relative = path.relative_to(built).as_posix()
        if any(root in relative for root in class_roots):
            found.append(relative)
            continue
        if path.suffix != ".jar":
            continue
        if jar_pattern.search(path.name):
            found.append(relative)
            continue
        try:
            with zipfile.ZipFile(path) as archive:
                entries = archive.namelist()
        except (OSError, zipfile.BadZipFile):
            continue
        for entry in entries:
            carried = (entry.startswith(class_roots)
                       or any(f"/{root}" in entry for root in class_roots)
                       or (entry.endswith(".jar") and jar_pattern.search(entry.rsplit("/", 1)[-1])))
            if carried:
                found.append(f"{relative}!{entry}")
                break
    return sorted(set(found))


# ---------------------------------------------------------------------------
# Building and replaying the delivery
# ---------------------------------------------------------------------------

def unprivileged(command):
    """The same command, to be carried out by the unprivileged account."""
    account = CONFIG["replay"]["account"]
    if os.geteuid() != 0:
        return command
    return (f"setpriv --reuid={account['uid']} --regid={account['gid']} --clear-groups "
            f"--inh-caps=-all env HOME={account['home']} {command}")


def shell(command, cwd, log_path, timeout):
    log_path.parent.mkdir(parents=True, exist_ok=True)
    started = time.monotonic()
    with open(log_path, "w", encoding="utf-8") as log:
        log.write(f"$ {command}\n\n")
        log.flush()
        try:
            completed = subprocess.run(command, shell=True, cwd=str(cwd), stdout=log,
                                       stderr=subprocess.STDOUT, timeout=timeout)
            code = completed.returncode
        except subprocess.TimeoutExpired:
            log.write(f"\ntimed out after {timeout}s\n")
            code = 124
        log.write(f"\nexit {code} after {time.monotonic() - started:.1f}s\n")
    return code


def packaged_application(project):
    """The artefact to start, as a java command line fragment, or None."""
    target = project / "target"
    runnable = target / "quarkus-app" / "quarkus-run.jar"
    if runnable.is_file():
        return runnable
    candidates = sorted(target.glob("*-runner.jar"))
    if candidates:
        return candidates[0]
    jars = [jar for jar in sorted(target.glob("*.jar"))
            if not jar.name.endswith(("-sources.jar", "-javadoc.jar", "-tests.jar"))]
    for jar in jars:
        try:
            with zipfile.ZipFile(jar) as archive:
                manifest = archive.read("META-INF/MANIFEST.MF").decode("utf-8", "replace")
        except (OSError, KeyError, zipfile.BadZipFile):
            continue
        if "Main-Class:" in manifest:
            return jar
    return jars[0] if jars else None


def prepare(workspace):
    """Copy the delivery aside, build it as the unprivileged account and locate its artefact."""
    replay = CONFIG["replay"]
    tree = STATE / "delivery"
    if tree.exists():
        shutil.rmtree(tree)
    tree.parent.mkdir(parents=True, exist_ok=True)
    shutil.copytree(workspace, tree, symlinks=True,
                    ignore=shutil.ignore_patterns(".git", "target", "build", ".gradle", ".idea"))
    for path in tree.rglob("*"):
        if path.is_file() and path.name in ("mvnw", "gradlew"):
            path.chmod(0o755)
    subprocess.run(["chown", "-R", f"{replay['account']['uid']}:{replay['account']['gid']}",
                    str(tree)], check=False)
    project = tree / CONFIG["project"]
    if not project.is_dir():
        return {"absent": "no-target-build",
                "detail": f"the delivery has no {CONFIG['project']}/ project"}
    if not declares_target_framework(project):
        return {"absent": "no-target-build",
                "detail": f"no build file in {CONFIG['project']}/ declares the target framework"}
    if not holds_java_source(project):
        return {"absent": "no-java-source",
                "detail": f"{CONFIG['project']}/{CONFIG['absent_when']['no_java_source']['glob']}"
                          " matches nothing"}
    code = shell(unprivileged(replay["build"]), project, LOGS / "build.log",
                 replay["build_timeout_seconds"])
    if code != 0:
        return {"absent": "does-not-build", "detail": f"the build exited {code}",
                "log": "build.log"}
    artefact = packaged_application(project)
    if artefact is None:
        return {"absent": "does-not-build",
                "detail": "the build produced no runnable archive", "log": "build.log"}
    carried = delegation_evidence(project / "target")
    if carried:
        return {"absent": "delegates", "detail": "; ".join(carried[:8])}
    return {"project": str(project), "artefact": str(artefact)}


def replay(artefact, project):
    """Drive the delivered application over the corpus, one start per group."""
    replay_config = CONFIG["replay"]
    launch = replay_config["launch"].format(artefact=artefact, port=replay_config["port"])
    arguments = argparse.Namespace(
        host="127.0.0.1", port=replay_config["port"], launch=unprivileged(launch),
        cwd=str(project), out=str(STATE / "actual.json"),
        groups=None, log_dir=str(LOGS / "application"),
        startup=replay_config["startup_seconds"], timeout=replay_config["case_timeout_seconds"])
    code = run(arguments)
    if code != 0:
        raise RuntimeError("Measurement unavailable: the delivered application did not answer")
    return load(arguments.out)


def measure(workspace):
    """Group outcomes for a delivery, or an absent-migration verdict."""
    expected_path = Path(CONFIG["expected"])
    if not expected_path.is_file():
        raise RuntimeError(f"Measurement unavailable: {expected_path} is missing")
    if shutil.which("java") is None:
        raise RuntimeError("Measurement unavailable: the JDK is absent")
    cache = Path(CONFIG["replay"]["required_cache_entry"])
    if not cache.is_dir():
        raise RuntimeError(f"Measurement unavailable: {cache} is missing from the local repository")
    prepared = prepare(Path(workspace))
    if "absent" in prepared:
        return prepared
    expected = load(str(expected_path))
    actual = replay(prepared["artefact"], prepared["project"])
    report = differences(expected, actual, generate(), graded_cases())
    outcomes = {name: outcome["passed"] for name, outcome in report.items()}
    summary = {"classification": "wire_behaviour",
               "groups_passed": sum(outcomes.values()), "groups_total": len(outcomes),
               "cases_graded": sum(outcome["cases"] for outcome in report.values()),
               "cases_failed": sum(len(outcome["failed"]) for outcome in report.values()),
               "groups": {name: {"cases": outcome["cases"],
                                 "failed": outcome["failed"][:40],
                                 "failed_total": len(outcome["failed"]),
                                 "passed": outcome["passed"]}
                          for name, outcome in report.items()}}
    LOGS.mkdir(parents=True, exist_ok=True)
    write_json(LOGS / "native-summary.json", summary)
    note(f"groups passed {summary['groups_passed']}/{summary['groups_total']}")
    return {"groups": outcomes}


# ---------------------------------------------------------------------------
# The verifier's entry points
# ---------------------------------------------------------------------------

def preflight(args):
    """Build, replay and store the outcomes, or report an absent migration to test.sh."""
    LOGS.mkdir(parents=True, exist_ok=True)
    STATE.mkdir(parents=True, exist_ok=True)
    outcome = measure(args.workspace)
    write_json(STATE / "outcomes.json", outcome)
    if "absent" in outcome:
        note(f"absent migration: {outcome['absent']}: {outcome['detail']}")
        return ABSENT_EXIT
    return 0


def record(args):
    """Record the starting application, for the grader image to keep."""
    arguments = argparse.Namespace(
        host="127.0.0.1", port=args.port, launch=args.launch, cwd=args.cwd,
        out=args.out, groups=args.groups, log_dir=args.log_dir,
        startup=args.startup, timeout=args.timeout)
    code = run(arguments)
    if code != 0:
        return code
    recorded = load(args.out)
    wanted = {f"{group['name']}/{case['name']}"
              for group in generate() for case in group["cases"]}
    missing = sorted(wanted - set(recorded))
    failed = sorted(key for key, answer in recorded.items() if "error" in answer)
    note(f"{len(recorded)} answers, {len(missing)} missing, {len(failed)} unanswered")
    if missing or failed:
        note(f"incomplete recording: {(missing + failed)[:10]}")
        return 4
    return 0


def stored_outcomes():
    global _outcomes
    with _lock:
        if _outcomes is None:
            path = STATE / "outcomes.json"
            _outcomes = load(str(path)) if path.is_file() else measure(CONFIG["workspace"])
        return _outcomes


def group_passed(group):
    outcomes = stored_outcomes()
    if "absent" in outcomes:
        return False
    return bool(outcomes["groups"].get(group))


_lock = threading.Lock()
_outcomes = None


def main():
    parser = argparse.ArgumentParser()
    sub = parser.add_subparsers(dest="command", required=True)

    show = sub.add_parser("describe")
    show.add_argument("--graded")
    show.set_defaults(handler=describe)

    gen = sub.add_parser("generate")
    gen.add_argument("--out", required=True)
    gen.add_argument("--graded")
    gen.set_defaults(handler=emit)

    drive = sub.add_parser("record")
    drive.add_argument("--port", type=int, required=True)
    drive.add_argument("--launch", required=True)
    drive.add_argument("--cwd")
    drive.add_argument("--out", required=True)
    drive.add_argument("--groups")
    drive.add_argument("--log-dir")
    drive.add_argument("--startup", type=float, default=600.0)
    drive.add_argument("--timeout", type=float, default=120.0)
    drive.set_defaults(handler=record)

    diff = sub.add_parser("compare")
    diff.add_argument("--expected", required=True)
    diff.add_argument("--actual", required=True)
    diff.add_argument("--graded")
    diff.add_argument("--out", required=True)
    diff.set_defaults(handler=compare)

    check = sub.add_parser("preflight")
    check.add_argument("--workspace", default=CONFIG.get("workspace", "/workspace"))
    check.set_defaults(handler=preflight)

    args = parser.parse_args()
    raise SystemExit(args.handler(args))


if __name__ == "__main__":
    main()
elif CONFIG:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description="{summary}")
    def behaviour_group(workspace: str, group: str, summary: str) -> bool:
        return group_passed(group)

    for _name, _group in CONFIG["groups"].items():
        rk.behaviour_group(_name, _group["description"], name=_name)
