"""Behaviour score for the pay-ledger Dropwizard to Spring Boot migration (Harbor RewardKit criteria).

Every graded behaviour is differential: the original service (the base commit built at image build time, root-only
under /opt/ledref) is the oracle, and no expected value is written down anywhere in the grader. tests/test.sh runs this
file once with --collect, which

  * builds the delivery offline with Maven as the unprivileged grader user (no tests) and records an absent migration
    when the build fails, the jar is missing, Dropwizard framework classes are on the jar's runtime class path or in a
    jar the started service holds open, or the delivered service never starts (a Dropwizard mention in a file the
    build does not use is not an absent migration),
  * for every group, gives the original and the delivery each a fresh database migrated by the original and their
    own stand-in for Amazon SQS and SNS (this file run with --stub), starts both with the same environment variables
    (the group's configuration), runs every case of the group on both (requests, events written through the API or
    queued on the payment event queue, database updates that age transactions) and compares status, selected
    headers and entities after folding error log ids and ports, compares what each sent to its stand-in, and
    compares the database contents after writes,
  * runs each side's `db migrate` on an empty database, again on the migrated one, the delivery's on a database the
    original migrated, and `waitOnDependencies`.

RewardKit then registers one equal-weight criterion per group of config.json: a group passes only when every case in
it behaves like the original. A failure of the reference side (the original not starting, PostgreSQL missing) raises
RuntimeError: the trial is a verifier error, never a score.
"""
import hashlib
import http.client
import io
import json
import os
import pwd
import re
import shutil
import signal
import socket
import subprocess
import sys
import threading
import time
import urllib.parse
import urllib.request
import uuid
import zipfile
from collections import OrderedDict
from datetime import datetime, timedelta
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

try:
    import rewardkit as rk
    from rewardkit import criterion
except ImportError:  # test.sh runs --collect with the image's python3, which has no RewardKit
    rk = criterion = None


def log(msg):
    print("[grader %s] %s" % (time.strftime("%H:%M:%S"), msg), flush=True)


# ======================================================================== stub
# One HTTP server standing in for the AWS services ledger talks to: Amazon SQS (JSON protocol: the payment event
# queue) and Amazon SNS (query protocol: the card payment and dispute event topics). Everything it receives is kept
# in a journal that the grader reads and resets through the /__control endpoints:
#   GET  /__control/journal     every request received since the last reset
#   POST /__control/reset       clears the journal, the queues and the failure switches
#   POST /__control/enqueue     {"queue": "events", "body": "..."} puts one message on a queue
#   POST /__control/fail        {"sns": true} makes SNS Publish answer 500 until reset
#   GET  /__control/queues      the messages still on each queue
STUB_LOCK = threading.Lock()
STUB_STATE = {}


def stub_reset_state():
    STUB_STATE.update({"journal": [], "queues": {}, "inflight": {}, "seq": 0, "fail": {}})


stub_reset_state()


def next_id(prefix):
    STUB_STATE["seq"] += 1
    return str(uuid.UUID(int=(ord(prefix) << 64) | STUB_STATE["seq"]))


def md5(text):
    return hashlib.md5(text.encode("utf-8")).hexdigest()


def queue_name(url):
    return (url or "").rstrip("/").rsplit("/", 1)[-1]


class StubHandler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *args):
        pass

    def send(self, status, body, ctype="application/json"):
        if isinstance(body, bytes):
            data = body
        elif isinstance(body, str):
            data = body.encode()
        else:
            data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def read_body(self):
        n = int(self.headers.get("Content-Length") or 0)
        return self.rfile.read(n).decode("utf-8", "replace") if n else ""

    def record(self, kind, extra):
        entry = {"kind": kind, "method": self.command, "path": self.path}
        entry.update(extra)
        STUB_STATE["journal"].append(entry)

    def do_GET(self):
        with STUB_LOCK:
            if self.path == "/__control/journal":
                return self.send(200, STUB_STATE["journal"])
            if self.path == "/__control/queues":
                return self.send(200, STUB_STATE["queues"])
            self.record("unknown", {})
            return self.send(404, {"message": "unknown stub path"})

    def do_POST(self):
        body = self.read_body()
        with STUB_LOCK:
            if self.path == "/__control/reset":
                stub_reset_state()
                return self.send(200, {})
            if self.path == "/__control/enqueue":
                spec = json.loads(body)
                STUB_STATE["queues"].setdefault(spec["queue"], []).append(
                    {"MessageId": next_id("m"), "Body": spec["body"], "receives": 0})
                return self.send(200, {})
            if self.path == "/__control/fail":
                STUB_STATE["fail"].update(json.loads(body or "{}"))
                return self.send(200, {})
            target = self.headers.get("X-Amz-Target")
            if target:
                return self.sqs(target.split(".")[-1], json.loads(body or "{}"))
            form = urllib.parse.parse_qs(body, keep_blank_values=True)
            action = (form.get("Action") or [""])[0]
            if action:
                return self.sns(action, {k: v[0] for k, v in form.items()})
            self.record("unknown", {"body": body[:2000]})
            return self.send(404, {"message": "unknown stub path"})

    def sns(self, action, form):
        if action == "Publish":
            self.record("sns-publish", {"topic": form.get("TopicArn"), "message": form.get("Message"),
                                        "subject": form.get("Subject")})
            if STUB_STATE["fail"].get("sns"):
                return self.send(500, "<ErrorResponse><Error><Type>Receiver</Type><Code>InternalError</Code>"
                                      "<Message>stand-in failure</Message></Error><RequestId>r</RequestId>"
                                      "</ErrorResponse>", "text/xml")
            return self.send(200, "<PublishResponse xmlns=\"http://sns.amazonaws.com/doc/2010-03-31/\"><PublishResult>"
                                  "<MessageId>%s</MessageId></PublishResult><ResponseMetadata><RequestId>%s"
                                  "</RequestId></ResponseMetadata></PublishResponse>" % (next_id("p"), next_id("r")),
                             "text/xml")
        self.record("sns-other", {"action": action})
        return self.send(400, "<ErrorResponse><Error><Code>InvalidAction</Code></Error></ErrorResponse>", "text/xml")

    def sqs(self, action, doc):
        ctype = "application/x-amz-json-1.0"
        name = queue_name(doc.get("QueueUrl"))
        if action == "ReceiveMessage":
            msgs = []
            for m in STUB_STATE["queues"].get(name, [])[: int(doc.get("MaxNumberOfMessages") or 1)]:
                m["receives"] += 1
                handle = "%s-%d" % (m["MessageId"], m["receives"])
                STUB_STATE["inflight"][handle] = (name, m)
                msgs.append({"MessageId": m["MessageId"], "ReceiptHandle": handle, "MD5OfBody": md5(m["Body"]),
                             "Body": m["Body"], "Attributes": {}})
            if msgs:
                self.record("sqs-receive", {"queue": name, "max": doc.get("MaxNumberOfMessages"),
                                            "attributes": doc.get("MessageAttributeNames"), "count": len(msgs)})
            STUB_STATE["queues"][name] = STUB_STATE["queues"].get(name, [])[len(msgs):]
            return self.send(200, {"Messages": msgs} if msgs else {}, ctype)
        if action == "DeleteMessage":
            self.record("sqs-delete", {"queue": name, "handle": doc.get("ReceiptHandle")})
            STUB_STATE["inflight"].pop(doc.get("ReceiptHandle"), None)
            return self.send(200, {}, ctype)
        if action == "ChangeMessageVisibility":
            self.record("sqs-retry", {"queue": name, "visibility": doc.get("VisibilityTimeout"),
                                      "handle": doc.get("ReceiptHandle")})
            STUB_STATE["inflight"].pop(doc.get("ReceiptHandle"), None)
            return self.send(200, {}, ctype)
        if action == "SendMessage":
            self.record("sqs-send", {"queue": name, "body": doc.get("MessageBody"), "delay": doc.get("DelaySeconds")})
            return self.send(200, {"MD5OfMessageBody": md5(doc.get("MessageBody", "")), "MessageId": next_id("q")},
                             ctype)
        if action == "GetQueueAttributes":
            return self.send(200, {"Attributes": {"ApproximateNumberOfMessages":
                                                  str(len(STUB_STATE["queues"].get(name, [])))}}, ctype)
        self.record("sqs-other", {"action": action})
        return self.send(400, {"__type": "UnsupportedOperation", "message": action}, ctype)


def stub_main(port):
    ThreadingHTTPServer.daemon_threads = True
    ThreadingHTTPServer(("127.0.0.1", port), StubHandler).serve_forever()


# ======================================================================== replay
LOGID = re.compile(r"\(ID [0-9a-f]{16}\)")
DURATION = re.compile(r'"duration" ?: ?\d+')
HEALTH_TS = re.compile(r'"timestamp" ?: ?"[0-9T:.\-]+Z"')
KEPT_HEADERS = ("content-type", "allow", "cache-control", "location", "content-disposition")
VAR = re.compile(r"\{\{(\w+)\}\}")
# The gateway account ids of a search, as its _links repeat them: the original lists them from a set whose order
# changes from one start of the service to the next, so they compare sorted.
ACCOUNT_LIST = re.compile(r"((?:[?&]|^)(?:gateway_)?account_id=)([^&\"#\s]*)")


def sorted_accounts(match):
    sep = "%2C" if "%2C" in match.group(2) else ","
    return match.group(1) + sep.join(sorted(match.group(2).split(sep)))


class Side:
    """One implementation under test: its ports, database, stand-in and the values it handed out."""

    def __init__(self, name, ports, db):
        self.name = name
        self.ports = ports
        self.db = db
        self.reset(db)

    def reset(self, db):
        self.db = db
        self.vars, self.journal_seen = {}, 0

    def normalise(self, text):
        text = LOGID.sub("(ID <logid>)", text)
        text = ACCOUNT_LIST.sub(sorted_accounts, text)
        for role, port in self.ports.items():
            text = text.replace("localhost:%d" % port, "localhost:<%s>" % role)
            text = text.replace("127.0.0.1:%d" % port, "127.0.0.1:<%s>" % role)
        return text

    def subst(self, value):
        if value is None:
            return None
        return VAR.sub(lambda m: self.vars.get(m.group(1), "{{%s}}" % m.group(1)), value)


def jpath(doc, path):
    cur = doc
    for part in re.findall(r"[^.\[\]]+|\[\d+\]", path):
        if part.startswith("["):
            cur = cur[int(part[1:-1])]
        else:
            cur = cur[part]
    return cur


# Per-case timeout: one request that takes longer fails only its own case.
CASE_TIMEOUT = max(60, int(os.environ.get("VERIFIER_TEST_TIMEOUT", "60")))


def http_call(port, method, path, headers=(), body=None, timeout=CASE_TIMEOUT):
    # Non-ASCII characters in a request target travel percent-encoded as UTF-8, as clients send them.
    path = urllib.parse.quote(path, safe="".join(chr(c) for c in range(0x21, 0x7f)))
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=timeout)
    try:
        conn.putrequest(method, path, skip_host=True, skip_accept_encoding=True)
        if not any(k.lower() == "host" for k, _ in headers):
            conn.putheader("Host", "localhost:%d" % port)
        for k, v in headers:
            conn.putheader(k, v)
        data = None
        if body is not None:
            data = body.encode("utf-8") if isinstance(body, str) else body
            conn.putheader("Content-Length", str(len(data)))
        conn.endheaders(data)
        resp = conn.getresponse()
        raw = b"" if method == "HEAD" else resp.read()
        hdrs = [(k.lower(), v) for k, v in resp.getheaders()]
        return resp.status, hdrs, raw
    finally:
        conn.close()


class Case:
    """One step, run on both sides. A request (method, path, headers, body/json_body) or a statement (`sql`) or a
    stand-in command (`stub`: (path, json document)). `save` maps variable names to JSON paths of the answer;
    `upstream` compares what each side sent to its stand-in since the previous comparison (with `wait_upstream`
    seconds to let the queue receiver settle the messages it took); `db` compares the database contents afterwards;
    `fold_health` folds health check durations and timestamps; `compare=False` only runs it."""

    def __init__(self, name, method="GET", path="/", headers=None, body=None, json_body=None, port="app",
                 save=None, upstream=False, db=False, sql=None, stub=None, compare=True, sleep=0,
                 wait_upstream=0, fold_health=False, unordered_object=False):
        self.name = name
        self.method = method
        self.path = path
        self.headers = list((headers or {}).items()) if isinstance(headers, dict) else list(headers or [])
        if json_body is not None:
            body = json.dumps(json_body, ensure_ascii=False)
            if not any(k.lower() == "content-type" for k, _ in self.headers):
                self.headers.append(("Content-Type", "application/json"))
        self.body = body
        self.port = port
        self.save = save or {}
        self.upstream = upstream
        self.db = db
        self.sql = sql
        self.stub = stub
        self.compare = compare
        self.sleep = sleep
        self.wait_upstream = wait_upstream
        self.fold_health = fold_health
        self.unordered_object = unordered_object


def psql(db, sql):
    out = subprocess.run(["psql", "-X", "-q", "-h", "127.0.0.1", "-U", "postgres", "-d", db, "-tA", "-v",
                          "ON_ERROR_STOP=1", "-c", sql], capture_output=True, text=True, timeout=120)
    if out.returncode != 0:
        raise RuntimeError("psql failed on %s: %s" % (db, out.stderr.strip()[:500]))
    return out.stdout


# The database contents compared after writes. Rows are listed by their natural keys; the generated serial ids are
# left out (rows that refer to another table name it by its external id or key).
SNAPSHOT_QUERIES = OrderedDict([
    ("event", "SELECT coalesce(json_agg(json_build_object('sqs_message_id', e.sqs_message_id, 'resource_type', "
              "r.name, 'resource_external_id', e.resource_external_id, 'parent', e.parent_resource_external_id, "
              "'event_date', e.event_date, 'event_type', e.event_type, 'event_data', e.event_data::text, 'service_id', "
              "e.service_id, 'live', e.live) ORDER BY e.resource_external_id, e.event_date, e.event_type, "
              "e.event_data::text), '[]') FROM event e LEFT JOIN resource_type r ON r.id = e.resource_type_id"),
    ("transaction", "SELECT coalesce(json_agg(json_build_object('external_id', external_id, 'parent', "
                    "parent_external_id, 'service_id', service_id, 'live', live, 'gateway_account_id', "
                    "gateway_account_id, 'amount', amount, 'reference', reference, 'description', description, "
                    "'state', state, 'email', email, 'cardholder_name', cardholder_name, 'created_date', created_date, "
                    "'details', transaction_details::text, 'event_count', event_count, 'card_brand', card_brand, "
                    "'last4', last_digits_card_number, 'first6', first_digits_card_number, 'net_amount', net_amount, "
                    "'total_amount', total_amount, 'settlement_submitted_time', settlement_submitted_time, "
                    "'settled_time', settled_time, 'refund_status', refund_status, 'refund_amount_available', "
                    "refund_amount_available, 'refund_amount_refunded', refund_amount_refunded, 'fee', fee, "
                    "'gateway_transaction_id', gateway_transaction_id, 'type', type, 'source', source, 'moto', moto, "
                    "'gateway_payout_id', gateway_payout_id, 'agreement_id', agreement_id) ORDER BY external_id), "
                    "'[]') FROM transaction"),
    ("transaction_metadata", "SELECT coalesce(json_agg(json_build_array(t.external_id, k.key, m.value) ORDER BY "
                             "t.external_id, k.key, m.value), '[]') FROM transaction_metadata m JOIN transaction t ON "
                             "t.id = m.transaction_id JOIN metadata_key k ON k.id = m.metadata_key_id"),
    ("metadata_key", "SELECT coalesce(json_agg(key ORDER BY key), '[]') FROM metadata_key"),
    ("gateway_account_metadata", "SELECT coalesce(json_agg(json_build_array(g.gateway_account_id, k.key) ORDER BY "
                                 "g.gateway_account_id, k.key), '[]') FROM gateway_account_metadata g JOIN "
                                 "metadata_key k ON k.id = g.metadata_key_id"),
    ("payout", "SELECT coalesce(json_agg(json_build_object('gateway_payout_id', gateway_payout_id, 'amount', amount, "
               "'created_date', created_date, 'paid_out_date', paid_out_date, 'event_count', event_count, "
               "'payout_details', payout_details::text, 'state', state, 'gateway_account_id', gateway_account_id, "
               "'service_id', service_id, 'live', live) ORDER BY gateway_payout_id), '[]') FROM payout"),
    ("agreement", "SELECT coalesce(json_agg(json_build_object('external_id', external_id, 'gateway_account_id', "
                  "gateway_account_id, 'service_id', service_id, 'reference', reference, 'description', description, "
                  "'status', status, 'live', live, 'created_date', created_date, 'event_count', event_count, "
                  "'user_identifier', user_identifier, 'cancelled_date', cancelled_date, 'cancelled_by_user_email', "
                  "cancelled_by_user_email) ORDER BY external_id), '[]') FROM agreement"),
    ("payment_instrument", "SELECT coalesce(json_agg(json_build_object('external_id', external_id, "
                           "'agreement_external_id', agreement_external_id, 'email', email, 'cardholder_name', "
                           "cardholder_name, 'address_line1', address_line1, 'address_line2', address_line2, "
                           "'address_postcode', address_postcode, 'address_city', address_city, 'address_county', "
                           "address_county, 'address_country', address_country, 'last4', last_digits_card_number, "
                           "'first6', first_digits_card_number, 'expiry_date', expiry_date, 'card_brand', card_brand, "
                           "'card_type', card_type, 'event_count', event_count, 'created_date', created_date, 'type', "
                           "type) ORDER BY external_id), '[]') FROM payment_instrument"),
    ("transaction_summary", "SELECT coalesce(json_agg(json_build_object('gateway_account_id', gateway_account_id, "
                            "'type', type, 'transaction_date', transaction_date, 'state', state, 'live', live, 'moto', "
                            "moto, 'total', total_amount_in_pence, 'count', no_of_transactions, 'fee', "
                            "total_fee_in_pence) ORDER BY gateway_account_id, type, transaction_date, state, live, "
                            "moto), '[]') FROM transaction_summary"),
    ("transaction_redaction_info", "SELECT coalesce(json_agg(last_processed_transaction_created_date ORDER BY "
                                   "last_processed_transaction_created_date), '[]') FROM transaction_redaction_info"),
])
SNAPSHOT_SQL = "SELECT json_build_object(%s)" % ", ".join(
    "'%s', (%s)" % (name, query) for name, query in SNAPSHOT_QUERIES.items())


def db_snapshot(db):
    return json.dumps(json.loads(psql(db, SNAPSHOT_SQL)), ensure_ascii=False, sort_keys=True)


def stub_get(port, what):
    with urllib.request.urlopen("http://127.0.0.1:%d/__control/%s" % (port, what), timeout=30) as r:
        return json.loads(r.read())


def stub_post(port, what, doc=None):
    req = urllib.request.Request("http://127.0.0.1:%d/__control/%s" % (port, what),
                                 data=json.dumps(doc or {}).encode(), method="POST")
    with urllib.request.urlopen(req, timeout=30) as r:
        r.read()


# What is compared of each request a stand-in received, by kind.
JOURNAL_FIELDS = {"sqs-receive": ("kind", "queue", "max", "attributes"), "sqs-delete": ("kind", "queue", "handle"),
                  "sqs-retry": ("kind", "queue", "visibility", "handle"), "sqs-send": ("kind", "queue", "body", "delay"),
                  "sns-publish": ("kind", "topic", "message", "subject")}


def journal_view(entries):
    view = []
    for e in entries:
        item = {k: e.get(k) for k in JOURNAL_FIELDS.get(e.get("kind"), ("kind", "method", "path"))}
        view.append(json.dumps(item, sort_keys=True, ensure_ascii=False))
    # the order in which one step makes the service talk to SQS and SNS is compared as a multiset
    return "[" + ", ".join(sorted(view)) + "]"


def sorted_object(text):
    """An answer that is a map the original builds in no particular order (the application health check)."""
    try:
        doc = json.loads(text, object_pairs_hook=OrderedDict)
    except ValueError:
        return text
    if not isinstance(doc, dict):
        return text
    return json.dumps(OrderedDict(sorted(doc.items())), ensure_ascii=False, separators=(",", ":"))


def sorted_messages(text):
    """Bean Validation reports violations in no particular order: a 422 message list compares as a multiset."""
    try:
        doc = json.loads(text, object_pairs_hook=OrderedDict)
    except ValueError:
        return text
    if isinstance(doc, dict) and isinstance(doc.get("message"), list):
        doc["message"] = sorted(doc["message"], key=lambda e: json.dumps(e, ensure_ascii=False))
        return json.dumps(doc, ensure_ascii=False, separators=(",", ":"))
    return text


def run_case(side, case):
    """Executes the case on one side and returns its normalised outcome."""
    if case.sql:
        psql(side.db, side.subst(case.sql))
        out = {"sql": "done"}
    elif case.stub:
        what, doc = case.stub
        stub_post(side.ports["stub"], what, json.loads(side.subst(json.dumps(doc))))
        out = {"stub": what}
    else:
        port = side.ports[case.port]
        headers = [(k, side.subst(v)) for k, v in case.headers]
        status, hdrs, raw = http_call(port, case.method, side.subst(case.path), headers, side.subst(case.body))
        text = raw.decode("utf-8", "replace")
        if case.save:
            try:
                doc = json.loads(text)
            except ValueError:
                doc = None
            for var, path in case.save.items():
                try:
                    side.vars[var] = str(jpath(doc, path))
                except (KeyError, IndexError, TypeError):
                    side.vars[var] = "missing-" + var
        if status == 422:
            text = sorted_messages(text)
        if case.fold_health:
            text = HEALTH_TS.sub('"timestamp":"<ts>"', DURATION.sub('"duration":0', text))
        if case.unordered_object:
            text = sorted_object(text)
        kept = sorted((k, v) for k, v in hdrs if k in KEPT_HEADERS)
        out = {"status": status, "headers": [[k, side.normalise(v)] for k, v in kept], "body": side.normalise(text)}
    if case.sleep:
        time.sleep(case.sleep)
    if case.upstream:
        # with wait_upstream, poll until the service has settled every queue message it took (deleted it or made it
        # visible again later) or the time is up
        deadline = time.time() + case.wait_upstream
        while True:
            entries = stub_get(side.ports["stub"], "journal")
            fresh = entries[side.journal_seen:]
            taken = sum(e.get("count", 0) for e in fresh if e["kind"] == "sqs-receive")
            settled = sum(1 for e in fresh if e["kind"] in ("sqs-delete", "sqs-retry"))
            queued = stub_get(side.ports["stub"], "queues").get("events", [])
            if not case.wait_upstream or time.time() >= deadline or (not queued and taken and settled >= taken):
                break
            time.sleep(0.2)
        if case.wait_upstream:
            # then until the journal has been quiet for two seconds (SNS publishing and its retries come after the
            # message is settled)
            quiet_since, seen = time.time(), len(entries)
            while time.time() - quiet_since < 2 and time.time() < deadline + 20:
                time.sleep(0.25)
                entries = stub_get(side.ports["stub"], "journal")
                if len(entries) != seen:
                    quiet_since, seen = time.time(), len(entries)
        new, side.journal_seen = entries[side.journal_seen:], len(entries)
        out["upstream"] = side.normalise(journal_view(new))
    if case.db:
        out["db"] = side.normalise(db_snapshot(side.db))
    return out


def run_pair(sides, cases, results, prefix, detail):
    hung = 0
    for case in cases:
        t0 = time.time()
        key = "%s/%s" % (prefix, case.name)
        if hung >= 5:
            # five requests in a row timed out on the delivery: it is hung, and the rest of the group fails
            results[key] = False
            detail[key] = {"delivery": "not sent: the delivered service stopped answering"}
            continue
        outs = []
        for side in sides:
            try:
                outs.append(run_case(side, case))
            except (OSError, http.client.HTTPException, RuntimeError, ValueError) as exc:
                outs.append({"error": "%s: %s" % (type(exc).__name__, str(exc)[:300])})
        timed_out = "error" in outs[1] and "timed out" in outs[1]["error"]
        hung = hung + 1 if timed_out else 0
        ok = (outs[0] == outs[1]) and "error" not in outs[0]
        if not case.compare:
            ok = "error" not in outs[1] or "error" in outs[0]
        results[key] = ok
        took = time.time() - t0
        if took > 5:
            print("[grader] slow case %s: %.1fs" % (key, took), flush=True)
        if not ok:
            detail[key] = {"reference": outs[0], "delivery": outs[1]}
        elif os.environ.get("LEDGER_DUMP"):
            detail["dump/" + key] = outs[0]
    return results


class Server:
    """A service process: the original jar (with its YAML configuration) or the delivered jar."""

    def __init__(self, name, argv, ports, cwd, user=None, log=None):
        self.name = name
        self.argv = argv
        self.ports = ports
        self.cwd = cwd
        self.user = user
        self.log = log
        self.proc = None

    def start(self, env, timeout=180):
        self.stop()
        full = dict(os.environ)
        full.update(env)
        full["PORT"] = str(self.ports["app"])
        full["ADMIN_PORT"] = str(self.ports["admin"])
        logf = open(self.log, "ab") if self.log else subprocess.DEVNULL
        if self.user is not None:
            uid, gid = self.user

            def preexec():
                os.setsid()
                os.setgid(gid)
                os.setuid(uid)
        else:
            preexec = os.setsid
        self.proc = subprocess.Popen(self.argv, cwd=self.cwd, env=full, stdout=logf, stderr=subprocess.STDOUT,
                                     preexec_fn=preexec)
        deadline = time.time() + timeout
        while time.time() < deadline:
            if self.proc.poll() is not None:
                return False
            if port_open(self.ports["app"]) and port_open(self.ports["admin"]):
                time.sleep(0.5)
                return True
            time.sleep(0.3)
        return False

    def stop(self):
        if self.proc is not None and self.proc.poll() is None:
            try:
                os.killpg(self.proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            self.proc.wait(timeout=30)
        self.proc = None
        for port in (self.ports["app"], self.ports["admin"]):
            deadline = time.time() + 20
            while port_open(port) and time.time() < deadline:
                time.sleep(0.2)


def port_open(port):
    with socket.socket() as s:
        s.settimeout(0.5)
        return s.connect_ex(("127.0.0.1", port)) == 0


def create_db(name, template):
    psql("postgres", 'DROP DATABASE IF EXISTS "%s" WITH (FORCE)' % name)
    psql("postgres", 'CREATE DATABASE "%s" TEMPLATE "%s"' % (name, template))


# ======================================================================== cases
J = "application/json"


def ctype(value):
    return [("Content-Type", value)] if value else []


def js(doc):
    return json.dumps(doc, ensure_ascii=False)


# ---------------------------------------------------------------------------------------------------------------
# Event fixtures. Every event carries a distinct timestamp, so no answer depends on how ties are broken.

def ts(day, second=0, micros=0, month=9, year=2026):
    """A microsecond-precision UTC timestamp as the services that write to ledger send it."""
    h, rest = divmod(second, 3600)
    m, s = divmod(rest, 60)
    return "%04d-%02d-%02dT%02d:%02d:%02d.%06dZ" % (year, month, day, h, m, s, micros)


def ev(rid, etype, when, details=None, rtype="payment", parent=None, svc="svc-one", live=True, **extra):
    doc = {"service_id": svc, "live": live, "timestamp": when, "resource_external_id": rid,
           "event_type": etype, "resource_type": rtype, "event_details": details if details is not None else {}}
    if parent is not None:
        doc["parent_resource_external_id"] = parent
    doc.update(extra)
    return doc


def created(account="100", amount=1000, **fields):
    doc = {"amount": amount, "description": "Pay your parking fine", "reference": "REF-0001", "language": "en",
           "return_url": "https://service.test/return", "gateway_account_id": account, "payment_provider": "sandbox",
           "delayed_capture": False, "moto": False, "email": "payer@example.org", "cardholder_name": "Mr Test",
           "source": "CARD_API", "credential_external_id": "cred-1", "authorisation_mode": "web"}
    doc.update(fields)
    return {k: v for k, v in doc.items() if v is not None}


def card(brand="visa", label="Visa", ctype_="DEBIT", last4="4242", first6="424242", expiry="12/30", gw="gw-tx-1",
         **fields):
    doc = {"card_brand": brand, "card_brand_label": label, "card_type": ctype_, "last_digits_card_number": last4,
           "first_digits_card_number": first6, "expiry_date": expiry, "gateway_transaction_id": gw,
           "cardholder_name": "Mr Test", "address_line1": "125 Kingsway", "address_postcode": "WC2B 6NH",
           "address_city": "London", "address_country": "GB"}
    doc.update(fields)
    return {k: v for k, v in doc.items() if v is not None}


def captured(day, sec, fee=5, net=995):
    return {"gateway_event_date": ts(day, sec), "captured_date": ts(day, sec), "fee": fee, "net_amount": net}


def payment_flow(rid, day, kind, account="100", svc="svc-one", live=True, amount=1000, extra=None, cardinfo=None):
    """The events of one payment, one per minute from 10:00 on the given day, ending in a state named by kind."""
    base = 36000
    c = cardinfo or {}
    extra = dict(extra or {})
    fee = extra.pop("_fee", 5)
    amount = extra.pop("amount", amount)
    first = created(account, amount, **extra)
    evs = [ev(rid, "PAYMENT_CREATED", ts(day, base), first, svc=svc, live=live)]

    def add(etype, details=None, rtype="payment"):
        evs.append(ev(rid, etype, ts(day, base + 60 * len(evs), 250 * len(evs)), details or {}, rtype=rtype,
                      svc=svc, live=live))

    if kind == "created":
        return evs
    add("PAYMENT_STARTED")
    if kind == "started":
        return evs
    if kind == "expired":
        add("PAYMENT_EXPIRED")
        return evs
    if kind == "user-cancelled":
        add("CANCELLED_BY_USER", {"gateway_transaction_id": c.get("gw", "gw-%s" % rid)})
        return evs
    add("PAYMENT_DETAILS_ENTERED", card(gw="gw-%s" % rid, **c))
    if kind == "submitted":
        return evs
    if kind == "rejected":
        add("AUTHORISATION_REJECTED")
        return evs
    if kind == "auth-error":
        add("GATEWAY_ERROR_DURING_AUTHORISATION")
        return evs
    if kind == "auth-timeout":
        add("GATEWAY_TIMEOUT_DURING_AUTHORISATION")
        return evs
    add("AUTHORISATION_SUCCEEDED")
    if kind == "authorised":
        return evs
    if kind == "awaiting-approval":
        add("USER_APPROVED_FOR_CAPTURE_AWAITING_SERVICE_APPROVAL")
        return evs
    if kind == "service-cancelled":
        add("CANCEL_BY_EXTERNAL_SERVICE_SUBMITTED")
        add("CANCELLED_BY_EXTERNAL_SERVICE")
        return evs
    if kind == "capture-errored":
        add("CAPTURE_ERRORED")
        return evs
    add("CAPTURE_SUBMITTED", {"capture_submitted_date": ts(day, base + 600)})
    if kind == "capture-submitted":
        return evs
    add("CAPTURE_CONFIRMED", captured(day, base + 900, fee=fee, net=amount - fee))
    return evs


def refund_flow(rid, parent, day, kind, amount=100, account="100", svc="svc-one", live=True, by_user=True):
    base = 50000
    first = {"amount": amount, "gateway_account_id": account}
    if by_user:
        first.update({"refunded_by": "user-%s" % rid, "user_email": "refunder@example.gov.uk"})
    evs = [ev(rid, "REFUND_CREATED_BY_USER" if by_user else "REFUND_CREATED_BY_SERVICE", ts(day, base), first,
              rtype="refund", parent=parent, svc=svc, live=live)]
    if kind == "created":
        return evs
    evs.append(ev(rid, "REFUND_SUBMITTED", ts(day, base + 60), {}, rtype="refund", parent=parent, svc=svc, live=live))
    if kind == "submitted":
        return evs
    if kind == "error":
        evs.append(ev(rid, "REFUND_ERROR", ts(day, base + 120), {}, rtype="refund", parent=parent, svc=svc, live=live))
        return evs
    evs.append(ev(rid, "REFUND_SUCCEEDED", ts(day, base + 120), {"gateway_transaction_id": "gw-%s" % rid},
                  rtype="refund", parent=parent, svc=svc, live=live))
    return evs


def dispute_flow(rid, parent, day, kind, amount=1000, account="100", svc="svc-one", live=True):
    base = 60000
    evs = [ev(rid, "DISPUTE_CREATED", ts(day, base), {"gateway_account_id": account, "amount": amount,
                                                      "reason": "fraudulent",
                                                      "evidence_due_date": ts(day + 7, 86399, month=9)},
              rtype="dispute", parent=parent, svc=svc, live=live)]
    if kind == "created":
        return evs
    evs.append(ev(rid, "DISPUTE_EVIDENCE_SUBMITTED", ts(day, base + 300), {"gateway_account_id": account},
                  rtype="dispute", parent=parent, svc=svc, live=live))
    if kind == "evidence":
        return evs
    if kind == "won":
        evs.append(ev(rid, "DISPUTE_WON", ts(day, base + 600), {"gateway_account_id": account}, rtype="dispute",
                      parent=parent, svc=svc, live=live))
        return evs
    evs.append(ev(rid, "DISPUTE_LOST", ts(day, base + 600), {"gateway_account_id": account, "amount": amount,
                                                             "fee": 1500, "net_amount": -amount - 1500},
                  rtype="dispute", parent=parent, svc=svc, live=live))
    return evs


def payout_flow(rid, day, kind, account="100", svc="svc-one", live=True, amount=4200):
    base = 70000
    evs = [ev(rid, "PAYOUT_CREATED", ts(day, base), {"amount": amount, "gateway_account_id": account,
                                                     "estimated_arrival_date_in_bank": ts(day + 2, 0),
                                                     "gateway_status": "pending", "destination_type": "bank_account",
                                                     "statement_descriptor": "PARKING SERVICE"},
              rtype="payout", svc=svc, live=live)]
    if kind == "created":
        return evs
    if kind == "failed":
        evs.append(ev(rid, "PAYOUT_FAILED", ts(day, base + 300), {"gateway_status": "failed",
                                                                  "failure_code": "account_closed",
                                                                  "failure_message": "The bank account has been closed",
                                                                  "failure_balance_transaction": "ba_123"},
                      rtype="payout", svc=svc, live=live))
        return evs
    evs.append(ev(rid, "PAYOUT_PAID", ts(day, base + 300), {"gateway_status": "paid", "paid_out_date": ts(day + 2, 3600)},
                  rtype="payout", svc=svc, live=live))
    return evs


def agreement_flow(rid, day, kind, account="100", svc="svc-one", live=True, pi=None):
    base = 30000
    evs = [ev(rid, "AGREEMENT_CREATED", ts(day, base), {"gateway_account_id": account, "reference": "AGR-%s" % rid,
                                                        "description": "Monthly parking permit",
                                                        "user_identifier": "user-%s" % rid},
              rtype="agreement", svc=svc, live=live)]
    if pi:
        evs.append(ev(pi, "PAYMENT_INSTRUMENT_CREATED", ts(day, base + 30),
                      {"agreement_external_id": rid, "email": "holder@example.org", "cardholder_name": "Ms Holder",
                       "address_line1": "1 High Street", "address_postcode": "AB1 2CD", "address_city": "Leeds",
                       "address_country": "GB", "last_digits_card_number": "1234",
                       "first_digits_card_number": "411111", "expiry_date": "01/31", "card_brand": "visa",
                       "card_type": "CREDIT", "type": "CARD"},
                      rtype="payment_instrument", svc=svc, live=live))
    if kind == "created":
        return evs
    evs.append(ev(rid, "AGREEMENT_SET_UP", ts(day, base + 60), {"payment_instrument_external_id": pi or "none"},
                  rtype="agreement", svc=svc, live=live))
    if kind == "active":
        return evs
    if kind == "cancelled-by-user":
        evs.append(ev(rid, "AGREEMENT_CANCELLED_BY_USER", ts(day, base + 120), {"user_email": "canceller@example.org"},
                      rtype="agreement", svc=svc, live=live))
    elif kind == "cancelled-by-service":
        evs.append(ev(rid, "AGREEMENT_CANCELLED_BY_SERVICE", ts(day, base + 120), {}, rtype="agreement", svc=svc,
                      live=live))
    elif kind == "inactive":
        evs.append(ev(rid, "AGREEMENT_INACTIVATED", ts(day, base + 120), {}, rtype="agreement", svc=svc, live=live))
    return evs


# Payments whose times sit on calendar edges: British Summer Time ending and starting, midnight in London but not in
# UTC, the end of a month and of the year, and sub-millisecond fractions.
TZ_EDGES = [("pay-tz-bst-end-1", "2026-10-24T23:30:00.000000Z"), ("pay-tz-bst-end-2", "2026-10-25T00:59:59.999999Z"),
            ("pay-tz-bst-end-3", "2026-10-25T01:00:00.000001Z"), ("pay-tz-bst-start", "2026-03-29T00:30:00.500000Z"),
            ("pay-tz-month-end", "2026-09-30T23:15:00.000999Z"), ("pay-tz-year-end", "2026-12-31T23:59:59.999999Z"),
            ("pay-tz-noon", "2026-07-01T12:00:00.000000Z")]


def tz_payment(rid, start):
    head, frac = start[:19], start[20:26]
    import datetime as _dt
    t0 = _dt.datetime.strptime(head, "%Y-%m-%dT%H:%M:%S")

    def at(sec):
        return (t0 + _dt.timedelta(seconds=sec)).strftime("%Y-%m-%dT%H:%M:%S") + "." + frac + "Z"
    return [ev(rid, "PAYMENT_CREATED", at(0), created("100", 777, reference="TZ-" + rid[7:])),
            ev(rid, "PAYMENT_DETAILS_ENTERED", at(30), card(gw="gw-" + rid)),
            ev(rid, "AUTHORISATION_SUCCEEDED", at(40), {}),
            ev(rid, "CAPTURE_SUBMITTED", at(50), {"capture_submitted_date": at(50)}),
            ev(rid, "CAPTURE_CONFIRMED", at(3600), {"gateway_event_date": at(3600), "captured_date": at(3600),
                                                    "fee": 7, "net_amount": 770})]


def ledger_fixture():
    """The shared ledger: payments in every state over three gateway accounts, refunds, disputes, payouts and an
    agreement. Returns the event batches, posted one resource at a time."""
    batches = [
        payment_flow("pay-success-1", 1, "captured", extra={"reference": "REF-0001", "metadata":
                                                           {"ledger_code": 123, "fund_code": "ABC"}}),
        payment_flow("pay-declined-1", 2, "rejected", extra={"reference": "REF-0002", "email": "Other@Example.org"}),
        payment_flow("pay-expired-1", 3, "expired", extra={"reference": "ref-0003"}),
        payment_flow("pay-cancelled-1", 4, "user-cancelled", extra={"reference": "REF_%_0004"}),
        payment_flow("pay-capturable-1", 5, "awaiting-approval",
                     extra={"reference": "Invoice 5", "delayed_capture": True},
                     cardinfo={"brand": "master-card", "label": "Mastercard", "ctype_": "CREDIT", "last4": "4444",
                               "first6": "555555", "corporate_surcharge": 250, "total_amount": 1250}),
        payment_flow("pay-moto-1", 6, "captured", extra={"moto": True, "source": "CARD_AGENT_INITIATED_MOTO",
                                                         "reference": "MOTO-6", "_fee": 20}),
        payment_flow("pay-error-1", 7, "auth-error", extra={"reference": "ERR-7"}),
        payment_flow("pay-submitted-1", 8, "capture-submitted", extra={"reference": "SUB-8"},
                     cardinfo={"brand": "american-express", "label": "American Express", "ctype_": "CREDIT",
                               "last4": "0005", "first6": "378282"}),
        payment_flow("pay-started-1", 9, "started", extra={"reference": "START-9", "email": None}),
        payment_flow("pay-two-1", 10, "captured", account="200", svc="svc-two", live=False,
                     extra={"reference": "TWO-10", "cardholder_name": "Jane O'Brien"}),
        payment_flow("pay-two-2", 11, "authorised", account="200", svc="svc-two", live=False,
                     extra={"reference": "two-11", "email": "JANE@EXAMPLE.ORG", "language": "cy"}),
        payment_flow("pay-three-1", 12, "service-cancelled", account="300", svc="svc-three",
                     extra={"reference": "THREE-12", "amount": 5}),
        payment_flow("pay-wallet-1", 13, "captured", extra={"reference": "WAL-13", "wallet": "APPLE_PAY"}),
        payment_flow("pay-agreement-1", 14, "captured", extra={"reference": "AG-14", "authorisation_mode": "agreement",
                                                               "agreement_id": "agr-active-1"}),
        refund_flow("ref-success-1", "pay-success-1", 15, "success", amount=100),
        refund_flow("ref-error-1", "pay-success-1", 16, "error", amount=200, by_user=False),
        refund_flow("ref-moto-1", "pay-moto-1", 17, "submitted", amount=300),
        refund_flow("ref-two-1", "pay-two-1", 18, "success", amount=1000, account="200", svc="svc-two", live=False),
        dispute_flow("dsp-lost-1", "pay-success-1", 19, "lost", amount=1000),
        dispute_flow("dsp-won-1", "pay-moto-1", 20, "won", amount=1000),
        dispute_flow("dsp-open-1", "pay-two-1", 21, "evidence", amount=1000, account="200", svc="svc-two",
                     live=False),
        payout_flow("po-paid-1", 22, "paid"),
        payout_flow("po-failed-1", 23, "failed", account="200", svc="svc-two", live=False),
        payout_flow("po-created-1", 24, "created", account="300", svc="svc-three"),
        [ev("pay-success-1", "PAYMENT_INCLUDED_IN_PAYOUT", ts(25, 100), {"gateway_payout_id": "po-paid-1"}),
         ev("ref-success-1", "REFUND_INCLUDED_IN_PAYOUT", ts(25, 200), {"gateway_payout_id": "po-paid-1"},
            rtype="refund", parent="pay-success-1"),
         ev("pay-moto-1", "PAYMENT_INCLUDED_IN_PAYOUT", ts(25, 300), {"gateway_payout_id": "po-paid-1"})],
        agreement_flow("agr-active-1", 26, "active", pi="pi-active-1"),
        agreement_flow("agr-cancel-1", 27, "cancelled-by-user", pi="pi-cancel-1"),
        agreement_flow("agr-service-1", 28, "cancelled-by-service", account="200", svc="svc-two", live=False),
        agreement_flow("agr-new-1", 29, "created", account="100"),
    ]
    batches += [tz_payment(rid, start) for rid, start in TZ_EDGES]
    return batches


def post_events(name, events, db=False):
    return Case(name, "POST", "/v1/event", body=js(events), headers=ctype(J), db=db)


def distinct_resource_times(cases):
    """Within a group no two resources share a timestamp, so no listing depends on how the database breaks a tie. A
    resource that would collide moves by a few microseconds; its own events keep their order and milliseconds."""
    stamp = re.compile(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{6}Z")
    fmt = "%Y-%m-%dT%H:%M:%S.%fZ"
    owner, shift = {}, {}

    def moved(value, by):
        return (datetime.strptime(value, fmt) + timedelta(microseconds=by)).strftime(fmt)

    def valid(value):
        try:
            return bool(stamp.fullmatch(value)) and bool(moved(value, 0))
        except ValueError:
            return False

    for case in cases:
        if case.method != "POST" or case.path != "/v1/event" or not case.body:
            continue
        try:
            events = json.loads(case.body)
        except ValueError:
            continue
        if not isinstance(events, list):
            continue
        graded = [e for e in events if isinstance(e, dict) and isinstance(e.get("resource_external_id"), str)
                  and isinstance(e.get("timestamp"), str) and valid(e["timestamp"])]
        for rid in dict.fromkeys(e["resource_external_id"] for e in graded):
            if rid not in shift:
                own = [e["timestamp"] for e in graded if e["resource_external_id"] == rid]
                by = 0
                while any(owner.get(moved(value, by), rid) != rid for value in own):
                    by += 1
                shift[rid] = by
        changed = False
        for e in graded:
            rid = e["resource_external_id"]
            if shift[rid]:
                e["timestamp"] = moved(e["timestamp"], shift[rid])
                changed = True
            owner.setdefault(e["timestamp"], rid)
        if changed:
            case.body = js(events)
    return cases


def fixture_cases(tag, db_last=True):
    batches = ledger_fixture()
    cases = []
    for i, batch in enumerate(batches):
        cases.append(post_events("%s-fixture-%02d" % (tag, i), batch, db=db_last and i == len(batches) - 1))
    return cases


# ---------------------------------------------------------------------------------------------------------------
# The HTTP drift pool

ACCEPTS = ["application/json", "text/html", "application/xml", "text/plain", "*/*",
           "text/html, application/json;q=0.5", "application/json;charset=UTF-8", "application/*"]
BAD_BODIES = [
    ("empty", ""), ("null", "null"), ("object", "{}"), ("string", '"text"'), ("number", "42"), ("true", "true"),
    ("open", "["), ("unterminated-string", '[{"a": "b'), ("missing-value", '[{"a":}]'), ("trailing", "[] x"),
    ("two-arrays", "[][]"), ("single-quotes", "[{'a': 'b'}]"), ("comment", '/* c */ []'),
    ("trailing-comma", '[{"a": 1},]'), ("nan", '[{"a": NaN}]'), ("unquoted-key", "[{a: 1}]"), ("bom", "﻿[]"),
    ("control-char", '[{"a": "b\u0001c"}]'), ("bad-escape", '[{"a": "\\x41"}]'), ("deep", "[" * 40 + "]" * 40),
    ("big-number", '[{"a": 1e999999}]'), ("leading-zero", '[{"a": 012}]'), ("array-of-null", "[null]"),
    ("array-of-number", "[1]"), ("array-of-string", '["x"]'), ("nested-array", "[[]]"),
]
CONTENT_TYPES = [("text-plain", "text/plain"), ("xml", "application/xml"), ("absent", None),
                 ("json-utf8", "application/json; charset=UTF-8"), ("json-latin1", "application/json;charset=ISO-8859-1"),
                 ("json-bogus-charset", "application/json;charset=nope"), ("merge-patch", "application/merge-patch+json"),
                 ("form", "application/x-www-form-urlencoded"), ("json-upper", "APPLICATION/JSON"),
                 ("star", "*/*")]
OTHER_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE"]
HEADER_VARIANTS = [
    (("Accept", ""),), (("Accept", "application/json"), ("Accept", "text/html")),
    (("Accept", "json"),), (("Accept", "application/json,"),), (("Accept", "*"),), (("Accept", "application/vnd.ledger+json"),),
    (("Accept", "application/json; version=1"),),
    (("Accept", "application/json;q=0.5, application/json;q=0.9"),), (("Accept", "text/plain;q=0.9, */*;q=0.8"),),
    (("Content-Type", ";"),), (("Content-Type", "text"),), (("Content-Type", "application/json; charset=\"utf-8\""),),
    (("X-Body", "1"), ("Content-Type", "application/json")), (("Accept-Charset", "ISO-8859-1"),),
    (("Accept-Language", "cy"),), (("X-Request-Id", "req-123"),), (("X-Consistent", "yes"),), (("X-Consistent", "x"),),
    (("Accept", " application/json "),), (("Accept", "application/json ; q=0.5"),), (("Accept", "APPLICATION/JSON"),),
    (("Accept", "application/json;q=0.5;level=1"),), (("Accept", "*/*;q=0"),), (("Accept", "application/json;q=0"),),
    (("Accept", "image/png"),), (("Accept", "text/html;q=0.9, application/xhtml+xml"),),
    (("Accept", "application/json, text/csv"),), (("Accept", "text/csv, */*;q=0.1"),),
    (("Host", "Ledger.Example"),), (("Host", "ledger.example:80"),),
]
# Values every query parameter of an endpoint is retyped to: how Jersey parses (or refuses) them is the contract.
PARAM_VALUES = ["", " ", "true", "TRUE", "false", "1", "0", "-1", "yes", "on", "x", "1.5", "2147483648",
                "99999999999999999999", "%20", "é", "a,b", ",", "null", "2026-09-01", "2026-09-01T00:00:00Z"]


def path_drift(p, method, path, sample):
    """The path-level drift cases (OPTIONS, HEAD, other methods, path variants), once per path."""
    cases = []
    for i, acc in enumerate(["", "application/json", "text/html", "*/*", "text/plain"]):
        hdr = [("Accept", acc)] if acc else []
        cases.append(Case("%s-options-%d" % (p, i), "OPTIONS", path, headers=hdr))
    cases.append(Case("%s-options-with-body" % p, "OPTIONS", path, body="{}", headers=ctype(J)))
    cases.append(Case("%s-head" % p, "HEAD", path))
    for m in OTHER_METHODS:
        if m != method:
            cases.append(Case("%s-method-%s" % (p, m.lower()), m, path, body="{}" if m != "GET" else None,
                              headers=ctype(J) if m != "GET" else []))
    cases.append(Case("%s-method-trace" % p, "TRACE", path))
    cases.append(Case("%s-method-custom" % p, "PROPFIND", path))
    # method tokens are case-sensitive
    for j, m in enumerate([method.lower(), method.capitalize(), method + "X", "LINK"]):
        cases.append(Case("%s-method-token-%d" % (p, j), m, path, body=js(sample) if sample is not None else None,
                          headers=ctype(J) if sample is not None else []))
    # request headers the endpoint does not expect, and malformed or repeated Accept headers
    for j, hdr in enumerate(HEADER_VARIANTS):
        cases.append(Case("%s-header-%d" % (p, j), method, path, headers=list(hdr) + (ctype(J) if sample is not None and
                                                                                     not any(k == "Content-Type" for k, _ in hdr) else []),
                          body=js(sample) if sample is not None else ("{}" if hdr and hdr[0][0] == "X-Body" else None),
                          db=sample is not None and j % 4 == 0))
    bare, _, query = path.partition("?")
    q = "?" + query if query else ""
    for j, variant in enumerate([bare + "/" + q, bare + ";v=1" + q, bare + "/extra" + q, bare.upper() + q,
                                 bare.replace("/v1/", "/v1//", 1) + q, bare + "%20" + q, path + ("&" if q else "?"),
                                 path + "#frag", bare.replace("/v1/", "/v1/./", 1) + q,
                                 bare.replace("/v1/", "/v1/x/../", 1) + q, bare.replace("/v1/", "/v1%2F", 1) + q,
                                 bare.replace("/v1/", "/v1/%2e/", 1) + q, bare + "/." + q,
                                 "http://ledger.example:8443" + path, "http://localhost" + path]):
        cases.append(Case("%s-pathvar-%d" % (p, j), method, variant,
                          body=js(sample) if sample is not None else None,
                          headers=ctype(J) if sample is not None else [], db=sample is not None))
    return cases


def raw_queries(base):
    """The same query written in the ways query strings are written: separators, escapes and empty pairs."""
    b = base or "x=1"
    first = b.split("&")[0]
    name = first.split("=")[0]
    out = [b + "&&", "&" + b, b + "&=x", b + "&;x=1", b.replace("&", ";"), b + "&%zz=1", b + "&x=%zz",
           b + "&x=%", b + "&x=%e9", b + "&x=%C3%A9", b + "&x=a+b", b + "&x=a%2Bb", b + "&x",
           b.replace(name + "=", "%" + "%02x" % ord(name[0]) + name[1:] + "=", 1), b + "&" + name + "=",
           name + "=&" + b, b.replace("=", "%3D", 1), b + "#", b + "&" + "y" * 4000 + "=1"]
    return out


def get_drift(tag, label, path, params, fields, accepts=ACCEPTS, new_path=True):
    """Drift cases of a GET endpoint: path-level cases, Accept variants, and each named query parameter retyped,
    repeated and given without a value. params is the base query (a list of pairs) of a valid request."""
    p = "%s-%s" % (tag, label)
    base = urllib.parse.urlencode(params, safe=",:")
    full = path + ("?" + base if base else "")
    cases = path_drift(p, "GET", full, None) if new_path else []
    for j, acc in enumerate(accepts):
        cases.append(Case("%s-accept-%d" % (p, j), "GET", full, headers=[("Accept", acc)]))
    for j, q in enumerate(raw_queries(base)):
        cases.append(Case("%s-query-%d" % (p, j), "GET", path + "?" + q))
    for f in fields:
        rest = [(k, v) for k, v in params if k != f]
        for k, val in enumerate(PARAM_VALUES):
            q = urllib.parse.urlencode(rest + [(f, val)], safe=",:%")
            cases.append(Case("%s-param-%s-%d" % (p, f, k), "GET", path + "?" + q))
        given = [v for k, v in params if k == f]
        first = given[0] if given else "1"
        q = urllib.parse.urlencode(rest + [(f, first), (f, "other")], safe=",:")
        cases.append(Case("%s-param-%s-repeated" % (p, f), "GET", path + "?" + q))
        q = urllib.parse.urlencode(rest, safe=",:")
        cases.append(Case("%s-param-%s-novalue" % (p, f), "GET", path + "?" + (q + "&" if q else "") + f))
        cases.append(Case("%s-param-%s-upper" % (p, f), "GET",
                          path + "?" + urllib.parse.urlencode(rest + [(f.upper(), first)], safe=",:")))
    return cases


def post_drift(tag, label, path, sample, fields, new_path=True):
    """Drift cases of the JSON-entity endpoint: how the entity is sent and retyped, with database comparisons."""
    p = "%s-%s" % (tag, label)
    cases = path_drift(p, "POST", path, sample) if new_path else []
    body = js(sample)
    for j, acc in enumerate(ACCEPTS):
        cases.append(Case("%s-accept-%d" % (p, j), "POST", path, body=body, headers=[("Accept", acc)] + ctype(J),
                          db=j % 3 == 0))
    for name, ct in CONTENT_TYPES:
        cases.append(Case("%s-ctype-%s" % (p, name), "POST", path, body=body, headers=ctype(ct), db=True))
    for name, raw in BAD_BODIES:
        cases.append(Case("%s-body-%s" % (p, name), "POST", path, body=raw, headers=ctype(J),
                          db=name in ("empty", "null", "array-of-null")))
    item = sample[0]
    cases.append(Case("%s-body-unknown-field" % p, "POST", path, body=js([dict(item, unexpected_field=1)]),
                      headers=ctype(J), db=True))
    dup = js(item)[:-1] + ", " + js(item)[1:]
    cases.append(Case("%s-body-duplicate-keys" % p, "POST", path, body="[" + dup + "]", headers=ctype(J), db=True))
    for f in fields:
        for k, val in enumerate([123, True, None, [], {}, ["x"], 1.5, "", " ", "éè中\U0001F600",
                                 "x" * 300]):
            doc = dict(item)
            doc[f] = val
            cases.append(Case("%s-field-%s-%d" % (p, f, k), "POST", path, body=js([doc]), headers=ctype(J),
                              db=k % 2 == 0))
    return cases


SEGMENTS = ["pay%2Dsuccess%2D1", "pay-success-1%2F", "%2E%2E", "pay-success-1;jsessionid=x", "pay-success-1%3Bx",
            "pay-success-1%25", "pay+success", "pay-success-1.json", "PAY-SUCCESS-1", "pay-success-1%00",
            "%C3%A9", "%e9", "p" * 300, "pay-success-1%20", "%20pay-success-1"]


def segment_drift(t, template, query):
    """A path parameter written with escapes, matrix parameters and odd characters."""
    return [Case("%s-segment-%d" % (t, j), "GET", template.format(seg) + query) for j, seg in enumerate(SEGMENTS)]


def tx(path, **q):
    pairs = [(k, v) for k, v in q.items() if v is not None]
    return path + ("?" + urllib.parse.urlencode(pairs, safe=",:") if pairs else "")


# ---------------------------------------------------------------------------------------------------------------
# Groups

def g_events_write():
    """Writing events: the entity, its validation, duplicates, re-projection flags and failing batches."""
    t = "ew"
    cases = []
    good = ev("ew-pay-1", "PAYMENT_CREATED", ts(1, 100), created("100"))
    cases.append(post_events("%s-first" % t, [good], db=True))
    cases.append(post_events("%s-duplicate" % t, [good], db=True))
    cases.append(post_events("%s-duplicate-other-data" % t, [dict(good, event_details=created("100", 2000))], db=True))
    cases.append(post_events("%s-empty-list" % t, [], db=True))
    stamps = ["2026-09-01T10:00:00Z", "2026-09-01T10:00:00.1Z", "2026-09-01T10:00:00.123Z",
              "2026-09-01T10:00:00.123456Z", "2026-09-01T10:00:00.1234567Z", "2026-09-01T10:00:00.123456+01:00",
              "2026-09-01T10:00:00.123456+0100", "2026-09-01 10:00:00.123456Z", "2026-09-01",
              "2026-09-01T10:00:00.123456", "2026-09-01T10:00:00.123456z", "2026-02-30T10:00:00.000000Z",
              "2026-09-01T24:00:00.000000Z", "2026-09-01T10:00:00.123456Z[Europe/London]",
              "2026-03-29T01:30:00.000000Z", "1970-01-01T00:00:00.000000Z", 1767225600, None, ""]
    for i, stamp in enumerate(stamps):
        cases.append(post_events("%s-stamp-%d" % (t, i), [ev("ew-stamp-%d" % i, "PAYMENT_CREATED", stamp,
                                                             created("100"))], db=i % 3 == 0))
        cases.append(Case("%s-stamp-%d-read" % (t, i), "GET", tx("/v1/transaction/ew-stamp-%d" % i, account_id="100")))
    rtypes = ["payment", "PAYMENT", "Payment", "refund", "dispute", "payout", "agreement", "payment_instrument",
              "service", "card_payment", "nope", "", None, 3]
    for i, rt in enumerate(rtypes):
        doc = ev("ew-rt-%d" % i, "SOMETHING_HAPPENED", ts(2, i), {"gateway_account_id": "100", "amount": 1})
        doc["resource_type"] = rt
        cases.append(post_events("%s-rtype-%d" % (t, i), [doc], db=True))
    missing = ["service_id", "live", "timestamp", "resource_external_id", "event_type", "resource_type",
               "event_details", "parent_resource_external_id"]
    for i, f in enumerate(missing):
        doc = ev("ew-miss-%d" % i, "PAYMENT_CREATED", ts(3, i), created("100"))
        doc.pop(f, None)
        cases.append(post_events("%s-missing-%s" % (t, f), [doc], db=True))
    cases.append(post_events("%s-missing-all" % t, [{}], db=True))
    cases.append(post_events("%s-missing-two" % t, [{"live": True}, {"event_type": "X"}], db=True))
    for i, live in enumerate([True, False, None, "true", 1, "no"]):
        doc = ev("ew-live-%d" % i, "PAYMENT_CREATED", ts(4, i), created("100"))
        doc["live"] = live
        cases.append(post_events("%s-live-%d" % (t, i), [doc], db=True))
    for i, details in enumerate([None, {}, [], "text", 5, {"amount": "1000"}, {"amount": 1.5},
                                 {"amount": 99999999999999}, {"gateway_account_id": 100}, {"nested": {"a": [1, 2]}}]):
        doc = ev("ew-details-%d" % i, "PAYMENT_CREATED", ts(5, i), details)
        cases.append(post_events("%s-details-%d" % (t, i), [doc], db=True))
        cases.append(Case("%s-details-%d-read" % (t, i), "GET",
                          tx("/v1/transaction/ew-details-%d" % i, override_account_id_restriction="true")))
    # re-projection: the event is not stored, the domain object is projected again from the stored events
    re1 = ev("ew-pay-1", "PAYMENT_DETAILS_ENTERED", ts(1, 200), card(gw="gw-re"), reproject_domain_object=True)
    cases.append(post_events("%s-reproject" % t, [re1], db=True))
    cases.append(post_events("%s-reproject-unknown" % t, [dict(re1, resource_external_id="ew-nothing")], db=True))
    cases.append(post_events("%s-reproject-string" % t, [dict(re1, reproject_domain_object="true")], db=True))
    # batches: every event of a batch is stored, or none is
    a = ev("ew-batch-a", "PAYMENT_CREATED", ts(6, 1), created("100"))
    b = ev("ew-batch-b", "PAYMENT_CREATED", ts(6, 2), created("100"))
    bad = ev("ew-batch-bad", "WHATEVER", ts(6, 3), {"a": 1}, rtype="service")
    cases.append(post_events("%s-batch-fails-last" % t, [a, b, bad], db=True))
    cases.append(post_events("%s-batch-fails-first" % t, [bad, a, b], db=True))
    cases.append(post_events("%s-batch-ok" % t, [a, b], db=True))
    cases.append(post_events("%s-batch-dup-inside" % t, [dict(a, event_type="PAYMENT_STARTED", timestamp=ts(6, 9))] * 2,
                             db=True))
    long_id = ev("e" * 300, "PAYMENT_CREATED", ts(8, 5), created("100"))
    nul = ev("ew-nul-2", "PAYMENT_CREATED", ts(8, 6), created("100", reference="x\u0000y"))
    for i, batch in enumerate([[long_id, a, b], [a, long_id, b], [a, b, long_id], [nul, a], [a, nul, bad],
                               [ev("ew-mix-1", "PAYMENT_CREATED", ts(8, 10), created("100")), long_id,
                                ev("ew-mix-1", "AUTHORISATION_SUCCEEDED", ts(8, 11), {})],
                               [ev("ew-mix-2", "PAYMENT_CREATED", ts(8, 20), created("100")),
                                ev("ew-mix-2", "PAYMENT_CREATED", ts(8, 20), created("100")),
                                ev("ew-mix-2-ref", "REFUND_CREATED_BY_USER", ts(8, 21), {"amount": 1, "gateway_account_id": "100"},
                                   rtype="refund", parent="ew-mix-2")]]):
        cases.append(post_events("%s-mixed-batch-%d" % (t, i), batch, db=True))
    child_first = ev("ew-orphan-ref", "REFUND_CREATED_BY_USER", ts(6, 20), {"amount": 5, "gateway_account_id": "100"},
                     rtype="refund", parent="ew-no-such-payment")
    cases.append(post_events("%s-orphan-refund" % t, [child_first], db=True))
    cases.append(post_events("%s-refund-no-parent" % t, [dict(child_first, resource_external_id="ew-ref-2",
                                                              parent_resource_external_id=None)], db=True))
    cases.append(post_events("%s-payout-no-amount" % t, [ev("ew-po", "PAYOUT_CREATED", ts(6, 30), {}, rtype="payout")],
                             db=True))
    cases.append(post_events("%s-agreement-no-salient" % t, [ev("ew-ag", "AGREEMENT_SOMETHING", ts(6, 40),
                                                                {"gateway_account_id": "100"}, rtype="agreement")],
                             db=True))
    cases.append(post_events("%s-long-id" % t, [ev("e" * 300, "PAYMENT_CREATED", ts(6, 50), created("100"))], db=True))
    cases.append(post_events("%s-long-type" % t, [ev("ew-lt", "T" * 300, ts(6, 60), created("100"))], db=True))
    cases.append(post_events("%s-nul" % t, [ev("ew-nul", "PAYMENT_CREATED", ts(6, 70), created("100", reference="a\u0000b"))],
                             db=True))
    sample = [ev("ew-drift", "PAYMENT_CREATED", ts(7, 1), created("100"))]
    cases += post_drift(t, "write", "/v1/event", sample, ["resource_external_id", "event_type", "timestamp",
                                                          "resource_type", "event_details", "live", "service_id",
                                                          "parent_resource_external_id"])
    return {}, cases


def payment_kinds():
    return ["created", "started", "expired", "user-cancelled", "submitted", "rejected", "auth-error", "auth-timeout",
            "authorised", "awaiting-approval", "service-cancelled", "capture-errored", "capture-submitted", "captured"]


EXTRA_PAYMENT_EVENTS = [
    "PAYMENT_STATUS_CORRECTED_TO_SUCCESS_BY_ADMIN", "PAYMENT_STATUS_CORRECTED_TO_ERROR_BY_ADMIN",
    "STATUS_CORRECTED_TO_CAPTURED_TO_MATCH_GATEWAY_STATUS", "STATUS_CORRECTED_TO_SYSTEM_CANCELLED_TO_MATCH_GATEWAY_STATUS",
    "STATUS_CORRECTED_TO_USER_CANCELLED_TO_MATCH_GATEWAY_STATUS", "STATUS_CORRECTED_TO_AUTHORISATION_REJECTED_TO_MATCH_GATEWAY_STATUS",
    "STATUS_CORRECTED_TO_AUTHORISATION_ERROR_TO_MATCH_GATEWAY_STATUS", "CAPTURE_ABANDONED_AFTER_TOO_MANY_RETRIES",
    "QUEUED_FOR_CAPTURE", "USER_APPROVED_FOR_CAPTURE", "SERVICE_APPROVED_FOR_CAPTURE", "CAPTURE_CONFIRMED_BY_GATEWAY_NOTIFICATION",
    "CANCEL_BY_EXPIRATION_SUBMITTED", "CANCEL_BY_EXPIRATION_FAILED", "CANCELLED_BY_EXPIRATION",
    "CANCEL_BY_EXTERNAL_SERVICE_FAILED", "CANCEL_BY_USER_SUBMITTED", "CANCEL_BY_USER_FAILED", "AUTHORISATION_CANCELLED",
    "UNEXPECTED_GATEWAY_ERROR_DURING_AUTHORISATION", "PAYMENT_NOTIFICATION_CREATED", "SOME_UNKNOWN_EVENT",
]


def read_both(t, name, rid, account="100"):
    return [Case("%s-%s-v2" % (t, name), "GET", tx("/v1/transaction/%s" % rid, account_id=account)),
            Case("%s-%s-v1" % (t, name), "GET", tx("/v1/transaction/%s" % rid, account_id=account, status_version="1")),
            Case("%s-%s-events" % (t, name), "GET", tx("/v1/transaction/%s/event" % rid, gateway_account_id=account))]


def g_payment_lifecycle():
    """The payment state machine: the state, finished flag and fields a payment's events project to."""
    t = "pl"
    cases = []
    for i, kind in enumerate(payment_kinds()):
        rid = "pl-%s" % kind
        cases.append(post_events("%s-%s" % (t, kind), payment_flow(rid, 1 + i, kind), db=i % 4 == 0))
        cases += read_both(t, kind, rid)
    for i, etype in enumerate(EXTRA_PAYMENT_EVENTS):
        rid = "pl-x%d" % i
        cases.append(post_events("%s-x%d" % (t, i), payment_flow(rid, 1, "authorised") +
                                 [ev(rid, etype, ts(1, 50000 + i), {"gateway_account_id": "100"})], db=i % 5 == 0))
        cases += read_both(t, "x%d" % i, rid)
    # events that arrive out of order: the latest timestamp decides the state, the event count counts them all
    rid = "pl-order"
    flow = payment_flow(rid, 2, "captured")
    cases.append(post_events("%s-order-late-first" % t, list(reversed(flow[3:])), db=True))
    cases += read_both(t, "order-partial", rid)
    cases.append(post_events("%s-order-early" % t, flow[:3], db=True))
    cases += read_both(t, "order-complete", rid)
    rid = "pl-tie"
    cases.append(post_events("%s-same-stamp" % t, [ev(rid, "PAYMENT_CREATED", ts(3, 100), created("100")),
                                                   ev(rid, "AUTHORISATION_REJECTED", ts(3, 200), {}),
                                                   ev(rid, "AUTHORISATION_SUCCEEDED", ts(3, 150), {})], db=True))
    cases += read_both(t, "tie", rid)
    for i, kind in enumerate(["created", "submitted", "captured"]):
        rid = "pl-svc2-%s" % kind
        cases.append(post_events("%s-svc2-%s" % (t, kind), payment_flow(rid, 4, kind, account="200", svc="svc-two",
                                                                          live=False)))
        cases += read_both(t, "svc2-%s" % kind, rid, "200")
    # a payment created without PAYMENT_CREATED, and one whose first event comes again later
    cases.append(post_events("%s-no-created" % t, [ev("pl-nocreate", "AUTHORISATION_SUCCEEDED", ts(5, 1),
                                                      {"gateway_account_id": "100"})], db=True))
    cases += read_both(t, "no-created", "pl-nocreate")
    cases.append(post_events("%s-created-again" % t, payment_flow("pl-again", 5, "captured") +
                             [ev("pl-again", "PAYMENT_CREATED", ts(5, 90000), created("100", amount=5555))], db=True))
    cases += read_both(t, "created-again", "pl-again")
    cases += get_drift(t, "read", "/v1/transaction/pl-captured", [("account_id", "100")],
                       ["account_id", "status_version", "transaction_type", "override_account_id_restriction"])
    return {}, cases


PAYMENT_FIELD_VARIANTS = [
    {"description": "Café £ € 中", "reference": "Référence"},
    {"email": None, "cardholder_name": None},
    {"email": "", "cardholder_name": ""},
    {"language": "cy"}, {"language": "fr"},
    {"delayed_capture": True}, {"moto": True}, {"moto": "true"},
    {"source": "CARD_PAYMENT_LINK"}, {"source": "CARD_EXTERNAL_TELEPHONE"}, {"source": "NOPE"},
    {"authorisation_mode": "moto_api"}, {"authorisation_mode": "agreement", "agreement_id": "agr-x"},
    {"metadata": {"key": "value", "num": 12, "flag": True, "dec": 1.25}}, {"metadata": {}},
    {"external_metadata": {"a": "b"}},
    {"amount": 0}, {"amount": 2147483648}, {"amount": -5},
    {"address_line1": "Flat 1", "address_line2": "Line 2", "address_city": "York", "address_county": "Yorks",
     "address_postcode": "YO1 1AA", "address_country": "GB"},
    {"credential_external_id": None}, {"payment_provider": "worldpay"}, {"payment_provider": "stripe"},
    {"return_url": "https://x.test/?a=1&b=<2>"},
    {"wallet": "GOOGLE_PAY"},
]
CARD_VARIANTS = [
    {}, {"brand": "visa", "label": None}, {"brand": "unknown", "label": "Unknown"},
    {"ctype_": "CREDIT"}, {"ctype_": "credit"}, {"ctype_": None}, {"ctype_": "PREPAID"},
    {"last4": "12"}, {"first6": "1234567"}, {"expiry": None},
    {"corporate_surcharge": 250, "total_amount": 1250}, {"corporate_surcharge": 0},
    {"wallet_type": "APPLE_PAY"}, {"wallet": "APPLE_PAY"},
]
THREE_DS = [
    ("REQUESTED_3DS_EXEMPTION", {"exemption_3ds_requested": "OPTIMISED"}),
    ("GATEWAY_3DS_EXEMPTION_RESULT_OBTAINED", {"exemption3ds": "EXEMPTION_HONOURED"}),
    ("GATEWAY_3DS_EXEMPTION_RESULT_OBTAINED", {"exemption3ds": "EXEMPTION_REJECTED"}),
    ("GATEWAY_3DS_EXEMPTION_RESULT_OBTAINED", {"exemption3ds": "EXEMPTION_OUT_OF_SCOPE"}),
    ("GATEWAY_3DS_INFO_OBTAINED", {"version_3ds": "2.1.0"}),
    ("GATEWAY_REQUIRES_3DS_AUTHORISATION", {"version_3ds": "2.1.0", "requires_3ds": True}),
    ("GATEWAY_DOES_NOT_REQUIRE_3DS_AUTHORISATION", {"requires_3ds": False}),
    ("USER_EMAIL_COLLECTED", {"email": "later@example.org"}),
]


def g_payment_fields():
    """Which event details reach the transaction and how they are written: card details, addresses, metadata,
    wallets, 3-D Secure, surcharges, later events overwriting earlier details."""
    t = "pf"
    cases = []
    for i, extra in enumerate(PAYMENT_FIELD_VARIANTS):
        rid = "pf-v%d" % i
        cases.append(post_events("%s-v%d" % (t, i), payment_flow(rid, 1 + i % 20, "captured", extra=dict(extra)),
                                 db=i % 3 == 0))
        cases.append(Case("%s-v%d-read" % (t, i), "GET", tx("/v1/transaction/%s" % rid, account_id="100")))
        cases.append(Case("%s-v%d-events" % (t, i), "GET", tx("/v1/transaction/%s/event" % rid,
                                                              gateway_account_id="100")))
    for i, c in enumerate(CARD_VARIANTS):
        rid = "pf-c%d" % i
        cases.append(post_events("%s-c%d" % (t, i), payment_flow(rid, 2 + i, "captured", cardinfo=dict(c)),
                                 db=i % 3 == 0))
        cases.append(Case("%s-c%d-read" % (t, i), "GET", tx("/v1/transaction/%s" % rid, account_id="100")))
    for i, (etype, details) in enumerate(THREE_DS):
        rid = "pf-3ds%d" % i
        flow = payment_flow(rid, 3, "authorised")
        flow.insert(3, ev(rid, etype, ts(3, 36000 + 150), details))
        cases.append(post_events("%s-3ds%d" % (t, i), flow, db=i % 3 == 0))
        cases.append(Case("%s-3ds%d-read" % (t, i), "GET", tx("/v1/transaction/%s" % rid, account_id="100")))
    # telephone payments arrive as one notification event
    for i, extra in enumerate([{}, {"status": "failed", "code": "P0010", "message": "Declined"},
                               {"status": "success", "telephone_number": None}]):
        rid = "pf-tel%d" % i
        meta = {"telephone_number": "+447700900796", "processor_id": "proc-%d" % i, "authorised_date":
                "2026-02-21T16:05:33Z", "created_date": "2026-02-21T15:05:13Z", "auth_code": "012345",
                "status": "success"}
        meta.update({k: v for k, v in extra.items() if v is not None})
        details = {"gateway_account_id": "100", "amount": 1000, "description": "Phone payment", "reference": "TEL-%d" % i,
                   "email": "j.doe@example.org", "external_metadata": meta, "last_digits_card_number": "4242",
                   "first_digits_card_number": "424242", "cardholder_name": "Mr Phone", "expiry_date": "12/99",
                   "card_brand": "visa", "card_brand_label": "Visa", "payment_provider": "sandbox",
                   "gateway_transaction_id": "tel-gw-%d" % i, "source": "CARD_EXTERNAL_TELEPHONE",
                   "credential_external_id": "cred-1"}
        cases.append(post_events("%s-tel%d" % (t, i), [ev(rid, "PAYMENT_NOTIFICATION_CREATED", ts(4, 100 + i), details)],
                                 db=True))
        cases.append(Case("%s-tel%d-read" % (t, i), "GET", tx("/v1/transaction/%s" % rid, account_id="100")))
    # later details overwrite earlier ones, nulls included; an older event does not
    rid = "pf-overwrite"
    cases.append(post_events("%s-ow-1" % t, [ev(rid, "PAYMENT_CREATED", ts(5, 10), created("100", reference="FIRST"))]))
    cases.append(post_events("%s-ow-2" % t, [ev(rid, "PAYMENT_DETAILS_ENTERED", ts(5, 20),
                                                card(gw="gw-ow", cardholder_name="Second Name"))], db=True))
    cases.append(post_events("%s-ow-3" % t, [ev(rid, "USER_EMAIL_COLLECTED", ts(5, 5), {"email": "older@example.org",
                                                                                         "reference": "OLDER"})],
                             db=True))
    cases.append(post_events("%s-ow-4" % t, [ev(rid, "USER_EMAIL_COLLECTED", ts(5, 30), {"email": None})], db=True))
    cases.append(Case("%s-ow-read" % t, "GET", tx("/v1/transaction/%s" % rid, account_id="100")))
    cases.append(Case("%s-ow-events" % t, "GET", tx("/v1/transaction/%s/event" % rid, gateway_account_id="100",
                                                    include_all_events="true")))
    cases += get_drift(t, "read", "/v1/transaction/pf-v0", [("account_id", "100")],
                       ["account_id", "parent_external_id"])
    return {}, cases


def g_refunds():
    """Refunds: projection as child transactions, the payment fields they carry, the payment's refund summary (its
    drift cases are graded with transaction_read)."""
    t = "rf"
    cases = fixture_cases(t)
    kinds = ["created", "submitted", "error", "success"]
    for i, kind in enumerate(kinds):
        for j, by_user in enumerate([True, False]):
            rid = "rf-%s-%d" % (kind, j)
            cases.append(post_events("%s-%s-%d" % (t, kind, j), refund_flow(rid, "pay-capturable-1", 3 + i, kind,
                                                                             amount=50 + i, by_user=by_user),
                                     db=j == 0))
            cases.append(Case("%s-%s-%d-read" % (t, kind, j), "GET",
                              tx("/v1/transaction/%s" % rid, account_id="100", transaction_type="REFUND",
                                 parent_external_id="pay-capturable-1")))
            cases.append(Case("%s-%s-%d-read-v1" % (t, kind, j), "GET",
                              tx("/v1/transaction/%s" % rid, account_id="100", status_version="1")))
    for name, rid in [("pay-success", "pay-success-1"), ("pay-capturable", "pay-capturable-1"),
                      ("pay-moto", "pay-moto-1"), ("pay-two", "pay-two-1")]:
        acct = "200" if "two" in rid else "100"
        cases.append(Case("%s-parent-%s" % (t, name), "GET", tx("/v1/transaction/%s" % rid, account_id=acct)))
        cases.append(Case("%s-children-%s" % (t, name), "GET",
                          tx("/v1/transaction/%s/transaction" % rid, gateway_account_id=acct)))
        cases.append(Case("%s-children-refund-%s" % (t, name), "GET",
                          tx("/v1/transaction/%s/transaction" % rid, gateway_account_id=acct,
                             transaction_type="REFUND")))
    # a refund that arrives before its payment, then the payment
    cases.append(post_events("%s-early-refund" % t, refund_flow("rf-early", "rf-late-pay", 9, "success"), db=True))
    cases.append(Case("%s-early-read" % t, "GET", tx("/v1/transaction/rf-early", account_id="100")))
    cases.append(post_events("%s-late-payment" % t, payment_flow("rf-late-pay", 9, "captured",
                                                                  cardinfo={"brand": "master-card",
                                                                            "label": "Mastercard",
                                                                            "wallet_type": "GOOGLE_PAY"}), db=True))
    cases.append(Case("%s-early-read-after" % t, "GET", tx("/v1/transaction/rf-early", account_id="100")))
    cases.append(Case("%s-late-read" % t, "GET", tx("/v1/transaction/rf-late-pay", account_id="100")))
    # refund for more than is left, a refund in another account
    cases.append(post_events("%s-over" % t, refund_flow("rf-over", "pay-moto-1", 10, "success", amount=99999), db=True))
    cases.append(Case("%s-over-parent" % t, "GET", tx("/v1/transaction/pay-moto-1", account_id="100")))
    cases.append(post_events("%s-cross" % t, refund_flow("rf-cross", "pay-two-1", 11, "success", account="100"),
                             db=True))
    cases.append(Case("%s-cross-read-100" % t, "GET", tx("/v1/transaction/rf-cross", account_id="100")))
    cases.append(Case("%s-cross-read-200" % t, "GET", tx("/v1/transaction/rf-cross", account_id="200")))
    for st in ["success", "submitted", "error", "created", "success,error", "nope", ""]:
        cases.append(Case("%s-search-%s" % (t, st or "empty"), "GET",
                          tx("/v1/transaction", account_id="100", refund_states=st)))
    return {}, cases


def refunds_drift():
    return get_drift("rf", "children", "/v1/transaction/pay-success-1/transaction", [("gateway_account_id", "100")],
                     ["gateway_account_id", "transaction_type"])


def g_disputes():
    """Disputes: projection as child transactions of the payment, dispute states, the payment's disputed flag (its
    drift cases are graded with transaction_read)."""
    t = "dp"
    cases = fixture_cases(t)
    kinds = ["created", "evidence", "won", "lost"]
    for i, kind in enumerate(kinds):
        rid = "dp-%s" % kind
        cases.append(post_events("%s-%s" % (t, kind), dispute_flow(rid, "pay-capturable-1", 3 + i, kind,
                                                                    amount=700 + i), db=True))
        cases.append(Case("%s-%s-read" % (t, kind), "GET", tx("/v1/transaction/%s" % rid, account_id="100",
                                                              transaction_type="DISPUTE")))
        cases.append(Case("%s-%s-read-v1" % (t, kind), "GET", tx("/v1/transaction/%s" % rid, account_id="100",
                                                                 status_version="1")))
        cases.append(Case("%s-%s-events" % (t, kind), "GET", tx("/v1/transaction/%s/event" % rid,
                                                                gateway_account_id="100")))
    for rid, acct in [("pay-success-1", "100"), ("pay-moto-1", "100"), ("pay-two-1", "200"),
                      ("pay-capturable-1", "100")]:
        cases.append(Case("%s-parent-%s" % (t, rid), "GET", tx("/v1/transaction/%s" % rid, account_id=acct)))
        cases.append(Case("%s-children-%s" % (t, rid), "GET", tx("/v1/transaction/%s/transaction" % rid,
                                                                 gateway_account_id=acct, transaction_type="DISPUTE")))
    details = [{"reason": "duplicate"}, {"reason": "credit_not_processed"}, {"reason": "product_not_received"},
               {"reason": "general"}, {"reason": "unrecognized"}, {"reason": "subscription_canceled"},
               {"reason": "nonsense"}, {"reason": None}, {"evidence_due_date": None},
               {"evidence_due_date": "2026-12-01T00:00:00Z"}, {"amount": None}]
    for i, d in enumerate(details):
        rid = "dp-d%d" % i
        flow = dispute_flow(rid, "pay-success-1", 10 + i, "created")
        flow[0]["event_details"].update(d)
        flow[0]["event_details"] = {k: v for k, v in flow[0]["event_details"].items() if v is not None}
        cases.append(post_events("%s-d%d" % (t, i), flow, db=i % 3 == 0))
        cases.append(Case("%s-d%d-read" % (t, i), "GET", tx("/v1/transaction/%s" % rid, account_id="100")))
    cases.append(post_events("%s-orphan" % t, dispute_flow("dp-orphan", "dp-no-payment", 22, "lost"), db=True))
    cases.append(Case("%s-orphan-read" % t, "GET", tx("/v1/transaction/dp-orphan", account_id="100")))
    for st in ["needs_response", "under_review", "won", "lost", "won,lost", "nope", ""]:
        cases.append(Case("%s-search-%s" % (t, st or "empty"), "GET",
                          tx("/v1/transaction", account_id="100,200", dispute_states=st)))
    cases.append(Case("%s-search-type" % t, "GET", tx("/v1/transaction", account_id="100,200",
                                                      transaction_type="DISPUTE")))
    return {}, cases


def disputes_drift():
    return get_drift("dp", "read", "/v1/transaction/dsp-lost-1", [("account_id", "100"), ("transaction_type", "DISPUTE")],
                     ["transaction_type", "account_id"])


def g_transaction_read():
    """Reading one transaction: account restriction, override, transaction type and parent filters, status
    versions, unknown ids."""
    t = "tr"
    cases = fixture_cases(t)
    ids = ["pay-success-1", "pay-declined-1", "pay-capturable-1", "pay-two-1", "ref-success-1", "dsp-lost-1",
           "nosuch", "PAY-SUCCESS-1", "pay-success-1 ", "%20", "a%2Fb", "é"]
    for i, rid in enumerate(ids):
        for j, q in enumerate([{"account_id": "100"}, {"account_id": "200"}, {"account_id": ""}, {},
                               {"override_account_id_restriction": "true"},
                               {"override_account_id_restriction": "false"},
                               {"account_id": "100", "override_account_id_restriction": "true"},
                               {"account_id": "100,200"}]):
            cases.append(Case("%s-id%d-q%d" % (t, i, j), "GET", tx("/v1/transaction/%s" % rid, **q)))
    for i, q in enumerate([{"transaction_type": "PAYMENT"}, {"transaction_type": "REFUND"},
                           {"transaction_type": "DISPUTE"}, {"transaction_type": "payment"},
                           {"transaction_type": "nope"}, {"parent_external_id": "pay-success-1"},
                           {"parent_external_id": "nope"},
                           {"transaction_type": "REFUND", "parent_external_id": "pay-success-1"},
                           {"status_version": "1"}, {"status_version": "2"}, {"status_version": "3"},
                           {"status_version": "x"}, {"status_version": ""}]):
        for rid in ("pay-success-1", "ref-success-1", "dsp-lost-1"):
            cases.append(Case("%s-filter%d-%s" % (t, i, rid), "GET", tx("/v1/transaction/%s" % rid, account_id="100",
                                                                       **q)))
    cases.append(Case("%s-consistent" % t, "GET", tx("/v1/transaction/pay-success-1", account_id="100"),
                      headers=[("X-Consistent", "true")]))
    cases += segment_drift(t, "/v1/transaction/{}", "?account_id=100")
    cases += segment_drift(t + "-ev", "/v1/transaction/{}/event", "?gateway_account_id=100")
    cases += segment_drift(t + "-ch", "/v1/transaction/{}/transaction", "?gateway_account_id=100")
    cases.append(Case("%s-root" % t, "GET", "/v1/transaction/"))
    cases += get_drift(t, "read", "/v1/transaction/pay-declined-1", [("account_id", "100")],
                       ["account_id", "override_account_id_restriction", "status_version", "transaction_type",
                        "parent_external_id"])
    cases += gateway_lookup_drift()
    cases += refunds_drift()
    cases += disputes_drift()
    return {}, cases


def g_transaction_events():
    """A transaction's events: the gateway account check, include_all_events, status versions."""
    t = "te"
    cases = fixture_cases(t)
    for rid in ["pay-success-1", "pay-capturable-1", "pay-moto-1", "ref-success-1", "dsp-lost-1", "pay-two-1",
                "nosuch"]:
        for j, q in enumerate([{"gateway_account_id": "100"}, {"gateway_account_id": "200"},
                               {"gateway_account_id": "100", "include_all_events": "true"},
                               {"gateway_account_id": "100", "include_all_events": "false"},
                               {"gateway_account_id": "100", "status_version": "1"},
                               {"gateway_account_id": "100", "include_all_events": "true", "status_version": "1"},
                               {"gateway_account_id": ""}, {}, {"gateway_account_id": "100,200"}]):
            cases.append(Case("%s-%s-q%d" % (t, rid, j), "GET", tx("/v1/transaction/%s/event" % rid, **q)))
    cases += get_drift(t, "events", "/v1/transaction/pay-success-1/event", [("gateway_account_id", "100")],
                       ["gateway_account_id", "include_all_events", "status_version"])
    return {}, cases


def g_gateway_lookup():
    """Finding a transaction by its gateway transaction id and payment provider (its drift cases are graded with
    transaction_read)."""
    t = "gl"
    cases = fixture_cases(t)
    for i, q in enumerate([{"gateway_transaction_id": "gw-pay-success-1", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "gw-pay-success-1", "payment_provider": "stripe"},
                           {"gateway_transaction_id": "gw-pay-two-1", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "gw-ref-success-1", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "GW-PAY-SUCCESS-1", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "nosuch", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "gw-pay-success-1", "payment_provider": ""},
                           {"gateway_transaction_id": "gw-pay-success-1"}, {"payment_provider": "sandbox"}, {},
                           {"gateway_transaction_id": "gw-pay-cancelled-1", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "gw-pay-tz-year-end", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "gw-ref-error-1", "payment_provider": "sandbox"},
                           {"gateway_transaction_id": "gw-pay-capturable-1", "payment_provider": "SANDBOX"},
                           {"gateway_transaction_id": "gw-pay-moto-1", "payment_provider": "sandbox",
                            "account_id": "200"},
                           {"gateway_transaction_id": "gw-pay-two-2", "payment_provider": "sandbox",
                            "override_account_id_restriction": "true"},
                           {"gateway_transaction_id": "gw-pay-wallet-1 ", "payment_provider": "sandbox"}]):
        cases.append(Case("%s-q%d" % (t, i), "GET", tx("/v1/transaction/gateway-transaction", **q)))
    return {}, cases


def gateway_lookup_drift():
    return get_drift("gl", "lookup", "/v1/transaction/gateway-transaction",
                     [("gateway_transaction_id", "gw-pay-success-1"), ("payment_provider", "sandbox")],
                     ["gateway_transaction_id", "payment_provider"])


SEARCH_FILTERS = [
    {"email": "payer@example.org"}, {"email": "PAYER@example.org"}, {"email": "payer"}, {"email": "example"},
    {"email": "%"}, {"email": "_"}, {"email": "jane@example.org"},
    {"reference": "REF-0001"}, {"reference": "ref-000"}, {"reference": "REF_%"}, {"reference": "%"},
    {"reference": "_"}, {"reference": "\\"}, {"reference": "REF-0001", "exact_reference_match": "true"},
    {"reference": "ref-0001", "exact_reference_match": "true"}, {"reference": "REF", "exact_reference_match": "false"},
    {"cardholder_name": "mr test"}, {"cardholder_name": "o'brien"}, {"cardholder_name": "Test"},
    {"last_digits_card_number": "4242"}, {"last_digits_card_number": "4444"}, {"last_digits_card_number": "42"},
    {"first_digits_card_number": "424242"}, {"first_digits_card_number": "4242"},
    {"card_brands": "visa"}, {"card_brands": "visa,master-card"}, {"card_brands": "VISA"},
    {"card_brands": "visa,"}, {"card_brands": "american-express"},
    {"payment_states": "success"}, {"payment_states": "success,declined"}, {"payment_states": "created,started"},
    {"payment_states": "timedout,cancelled,error"}, {"payment_states": "capturable,submitted"},
    {"payment_states": "SUCCESS"}, {"payment_states": "nope"},
    {"state": "success"}, {"state": "declined"}, {"state": "nope"},
    {"transaction_type": "PAYMENT"}, {"transaction_type": "REFUND"}, {"transaction_type": "DISPUTE"},
    {"transaction_type": "payment"}, {"transaction_type": "nope"},
    {"payment_states": "success", "refund_states": "success"},
    {"gateway_transaction_id": "gw-pay-success-1"}, {"gateway_transaction_id": "gw-pay"},
    {"metadata_value": "123"}, {"metadata_value": "abc"}, {"metadata_value": "ABC"}, {"metadata_value": "nope"},
    {"agreement_id": "agr-active-1"}, {"agreement_id": "nope"},
    {"gateway_payout_id": "po-paid-1"},
    {"email": "payer@example.org", "card_brands": "visa", "payment_states": "success"},
    {"status_version": "1", "payment_states": "success"}, {"status_version": "1", "state": "success"},
    {"status_version": "1", "payment_states": "timedout"},
]


def g_search_filters():
    """Searching transactions: every filter, its matching rules (case, partial, wildcards) and combinations."""
    t = "sf"
    cases = fixture_cases(t)
    for i, f in enumerate(SEARCH_FILTERS):
        for j, acct in enumerate(["100", "100,200,300"]):
            cases.append(Case("%s-f%d-a%d" % (t, i, j), "GET", tx("/v1/transaction", account_id=acct, **f)))
    for i, q in enumerate([{}, {"account_id": ""}, {"account_id": "100"}, {"account_id": "100,200"},
                           {"account_id": "100,"}, {"account_id": ",100"}, {"account_id": "100,,200"},
                           {"account_id": " 100"}, {"account_id": "999"}, {"override_account_id_restriction": "true"},
                           {"override_account_id_restriction": "false"},
                           {"override_account_id_restriction": "true", "account_id": "200"}]):
        cases.append(Case("%s-accounts-%d" % (t, i), "GET", tx("/v1/transaction", **q)))
    cases += get_drift(t, "search", "/v1/transaction", [("account_id", "100"), ("payment_states", "success")],
                       ["email", "reference", "cardholder_name", "card_brands", "payment_states", "state",
                        "exact_reference_match", "last_digits_card_number", "first_digits_card_number"])
    return {}, cases


def g_search_paging():
    """Search pages and links: page, display_size, limit_total, dates and settled dates, the _links."""
    t = "sp"
    cases = fixture_cases(t)
    for i, q in enumerate([{"page": "1", "display_size": "5"}, {"page": "2", "display_size": "5"},
                           {"page": "3", "display_size": "5"}, {"page": "4", "display_size": "5"},
                           {"page": "99", "display_size": "5"}, {"page": "0"}, {"page": "-1"},
                           {"display_size": "0"}, {"display_size": "501"}, {"display_size": "500"},
                           {"display_size": "1"}, {"page": "2", "display_size": "3", "email": "payer@example.org"},
                           {"limit_total": "true"}, {"limit_total": "true", "limit_total_size": "3"},
                           {"limit_total": "true", "limit_total_size": "3", "display_size": "2", "page": "2"},
                           {"limit_total_size": "3"}, {"limit_total": "false", "limit_total_size": "3"}]):
        cases.append(Case("%s-page-%d" % (t, i), "GET", tx("/v1/transaction", account_id="100", **q)))
    dates = [{"from_date": "2026-09-05T00:00:00Z"}, {"to_date": "2026-09-05T00:00:00Z"},
             {"from_date": "2026-09-03T00:00:00Z", "to_date": "2026-09-08T00:00:00Z"},
             {"from_date": "2026-09-05T10:00:00Z"}, {"from_date": "2026-09-05T10:00:00.000Z"},
             {"from_date": "2026-09-05T11:00:00+01:00"}, {"from_date": "2026-09-05T11:00:00+0100"},
             {"from_date": "2026-09-05"}, {"from_date": "2026-09-05 10:00:00"}, {"from_date": "yesterday"},
             {"to_date": "2026-13-01T00:00:00Z"}, {"from_date": "2026-09-08T00:00:00Z", "to_date": "2026-09-03T00:00:00Z"},
             {"from_settled_date": "2026-09-01"}, {"to_settled_date": "2026-09-30"},
             {"from_settled_date": "2026-09-24", "to_settled_date": "2026-09-24"},
             {"from_settled_date": "2026-09-25"}, {"from_settled_date": "bad"}, {"to_settled_date": "2026-09-24T00:00:00Z"},
             {"from_date": "2026-10-25T00:00:00Z", "to_date": "2026-10-25T01:00:00Z"},
             {"from_date": "2026-10-25T01:00:00+01:00", "to_date": "2026-10-25T01:00:00Z"},
             {"from_date": "2026-10-24T23:30:00Z"}, {"to_date": "2026-10-24T23:30:00Z"},
             {"from_date": "2026-12-31T23:59:59.999Z"}, {"from_date": "2026-12-31T23:59:59.999999Z"},
             {"from_date": "2026-03-29T01:30:00+01:00", "to_date": "2026-03-29T02:30:00+01:00"}]
    for i, q in enumerate(dates):
        cases.append(Case("%s-date-%d" % (t, i), "GET", tx("/v1/transaction", account_id="100,200", **q)))
    for i, host in enumerate(["ledger.test", "ledger.test:8443", "LEDGER.TEST", "[::1]:9000", "", "a b"]):
        cases.append(Case("%s-host-%d" % (t, i), "GET", tx("/v1/transaction", account_id="100", display_size="4",
                                                           page="2"), headers=[("Host", host)]))
    for i, extra in enumerate([{"X-Forwarded-Proto": "https"}, {"X-Forwarded-Host": "proxy.test"},
                               {"Forwarded": "proto=https;host=f.test"}]):
        cases.append(Case("%s-fwd-%d" % (t, i), "GET", tx("/v1/transaction", account_id="100", display_size="4"),
                          headers=list(extra.items())))
    cases.append(Case("%s-links-encoded" % t, "GET", tx("/v1/transaction", account_id="100", display_size="2",
                                                       reference="REF_%", email="a b+c@x.org", cardholder_name="O'Brien")))
    cases.append(Case("%s-links-all" % t, "GET", tx("/v1/transaction", account_id="100,200", display_size="2", page="2",
                                                   payment_states="success,declined", card_brands="visa",
                                                   from_date="2026-09-01T00:00:00Z", to_date="2026-10-01T00:00:00Z",
                                                   transaction_type="PAYMENT", last_digits_card_number="4242")))
    # the CSV download streams the search in pages of STREAMING_CSV_PAGE_SIZE rows
    for i, q in enumerate([{"account_id": "100"}, {"account_id": "100,200,300"}, {"account_id": "100", "reference": "REF"},
                           {"account_id": "100", "from_date": "2026-09-05T00:00:00Z"},
                           {"account_id": "100,200", "payment_states": "success", "refund_states": "success"},
                           {"account_id": "100", "transaction_type": "REFUND"}, {"account_id": "100", "page": "2",
                                                                                 "display_size": "2"},
                           {"account_id": "100", "limit_total": "true", "limit_total_size": "3"},
                           {"account_id": "100", "fee_headers": "true", "moto_header": "true"}]):
        cases.append(Case("%s-csv-pages-%d" % (t, i), "GET", tx("/v1/transaction", **q), headers=[("Accept", "text/csv")]))
    cases += get_drift(t, "paging", "/v1/transaction", [("account_id", "100"), ("display_size", "3")],
                       ["page", "display_size", "limit_total", "limit_total_size", "from_date", "to_date",
                        "from_settled_date", "to_settled_date"], new_path=True)
    return {"STREAMING_CSV_PAGE_SIZE": "2"}, cases


CSV_ACCEPTS = ["text/csv", "text/csv;charset=UTF-8", "text/*", "application/json, text/csv",
               "text/csv, application/json", "application/json;q=0.4, text/csv", "text/csv;q=0.9, application/json;q=0.8",
               "*/*;q=0.1, text/csv", "text/csv;q=0", "text/html, text/csv;q=0.5", "TEXT/CSV", "text/csv; q=1.0"]


def g_search_csv():
    """The CSV download of a search: content negotiation, header flags, metadata columns, escaping."""
    t = "sc"
    cases = fixture_cases(t)
    for i, acc in enumerate(CSV_ACCEPTS):
        cases.append(Case("%s-accept-%d" % (t, i), "GET", tx("/v1/transaction", account_id="100"),
                          headers=[("Accept", acc)]))
    flags = [{}, {"fee_headers": "true"}, {"moto_header": "true"}, {"include_additional_fee_headers": "true"},
             {"fee_headers": "true", "moto_header": "true", "include_additional_fee_headers": "true"},
             {"fee_headers": "yes"}, {"fee_headers": "1"}, {"moto_header": "TRUE"}]
    for i, f in enumerate(flags):
        for j, acct in enumerate(["100", "100,200,300", "200"]):
            cases.append(Case("%s-flags%d-a%d" % (t, i, j), "GET", tx("/v1/transaction", account_id=acct, **f),
                              headers=[("Accept", "text/csv")]))
    for i, f in enumerate(SEARCH_FILTERS[::3]):
        cases.append(Case("%s-filter%d" % (t, i), "GET", tx("/v1/transaction", account_id="100,200", **f),
                          headers=[("Accept", "text/csv")]))
    for i, q in enumerate([{"from_date": "2026-10-24T00:00:00Z", "to_date": "2026-10-26T00:00:00Z"},
                           {"from_date": "2026-03-28T00:00:00Z", "to_date": "2026-03-30T00:00:00Z"},
                           {"from_date": "2026-12-31T00:00:00Z"}, {"reference": "TZ-"}]):
        for j, f in enumerate([{}, {"fee_headers": "true", "moto_header": "true"}]):
            cases.append(Case("%s-tz%d-%d" % (t, i, j), "GET", tx("/v1/transaction", account_id="100", **dict(q, **f)),
                              headers=[("Accept", "text/csv")]))
    for i, q in enumerate([{"account_id": ""}, {}, {"override_account_id_restriction": "true"},
                           {"account_id": "100", "page": "2", "display_size": "2"}, {"account_id": "999"}]):
        cases.append(Case("%s-misc%d" % (t, i), "GET", tx("/v1/transaction", **q), headers=[("Accept", "text/csv")]))
    # metadata keys of the accounts become columns
    cases.append(post_events("%s-meta" % t, payment_flow("sc-meta", 2, "captured", extra={
        "reference": "has,comma \"quoted\"", "description": "line\nbreak", "metadata": {"zeta": "z", "alpha": "a,b",
                                                                                      "num": 7}}), db=True))
    for j, acct in enumerate(["100", "100,200"]):
        cases.append(Case("%s-meta-csv-%d" % (t, j), "GET", tx("/v1/transaction", account_id=acct),
                          headers=[("Accept", "text/csv")]))
    cases += get_drift(t, "csv", "/v1/transaction", [("account_id", "100")],
                       ["fee_headers", "moto_header", "include_additional_fee_headers"],
                       accepts=["text/csv"] + ACCEPTS[:4], new_path=False)
    return {}, cases


def g_payouts():
    """Payouts: projection from payout events, the payout search, settlement details on transactions."""
    t = "po"
    cases = fixture_cases(t)
    for i, q in enumerate([{"gateway_account_id": "100"}, {"gateway_account_id": "200"},
                           {"gateway_account_id": "100,200,300"}, {"gateway_account_id": ""}, {},
                           {"override_account_id_restriction": "true"},
                           {"override_account_id_restriction": "true", "state": "paidout"},
                           {"gateway_account_id": "100,200,300", "state": "intransit"},
                           {"gateway_account_id": "100,200,300", "state": "failed"},
                           {"gateway_account_id": "100,200,300", "state": "paidout"},
                           {"gateway_account_id": "100,200,300", "state": "PAIDOUT"},
                           {"gateway_account_id": "100,200,300", "state": "nope"},
                           {"gateway_account_id": "100,200,300", "page": "2", "display_size": "1"},
                           {"gateway_account_id": "100,200,300", "display_size": "0"},
                           {"gateway_account_id": "100,200,300", "display_size": "101"},
                           {"gateway_account_id": "100,200,300", "page": "0"}]):
        cases.append(Case("%s-search-%d" % (t, i), "GET", tx("/v1/payout", **q)))
    more = payout_flow("po-extra-1", 3, "paid", amount=1) + payout_flow("po-extra-2", 4, "failed", amount=0)
    more += [ev("po-weird", "PAYOUT_PAID", ts(5, 1), {"paid_out_date": "2026-09-07T00:00:00Z"}, rtype="payout"),
             ev("po-weird", "PAYOUT_CREATED", ts(5, 0), {"amount": 10, "gateway_account_id": "100"}, rtype="payout")]
    for i, e in enumerate(more):
        cases.append(post_events("%s-more-%d" % (t, i), [e], db=i == len(more) - 1))
    cases.append(Case("%s-after-more" % t, "GET", tx("/v1/payout", gateway_account_id="100,200,300")))
    for i, q in enumerate([{"gateway_payout_id": "po-paid-1"}, {"from_settled_date": "2026-09-24"},
                           {"to_settled_date": "2026-09-24"}, {"from_settled_date": "2026-09-25"}]):
        cases.append(Case("%s-settled-%d" % (t, i), "GET", tx("/v1/transaction", account_id="100", **q)))
    for rid in ["pay-success-1", "ref-success-1", "pay-moto-1"]:
        cases.append(Case("%s-tx-%s" % (t, rid), "GET", tx("/v1/transaction/%s" % rid, account_id="100")))
    for i, host in enumerate(["ledger.test", "ledger.test:8443", "LEDGER.TEST", "[::1]:9000"]):
        cases.append(Case("%s-host-%d" % (t, i), "GET", tx("/v1/payout", gateway_account_id="100,200,300",
                                                           display_size="1", page="2"), headers=[("Host", host)]))
    cases += get_drift(t, "search", "/v1/payout", [("gateway_account_id", "100,200,300")],
                       ["gateway_account_id", "state", "page", "display_size", "override_account_id_restriction"])
    return {}, cases


def g_agreements():
    """Agreements and payment instruments: projection, search, single read, events, account and service checks."""
    t = "ag"
    cases = fixture_cases(t)
    for i, q in enumerate([{"account_id": "100"}, {"account_id": "200"}, {"service_id": "svc-one"},
                           {"service_id": "svc-two", "live": "false"}, {"service_id": "svc-one", "live": "true"},
                           {"account_id": "100", "status": "active"}, {"account_id": "100", "status": "ACTIVE"},
                           {"account_id": "100", "status": "cancelled"}, {"account_id": "100", "status": "created"},
                           {"account_id": "100", "status": "nope"}, {"account_id": "100", "reference": "AGR-agr"},
                           {"account_id": "100", "reference": "agr-agr-active-1", "exact_reference_match": "true"},
                           {"account_id": "100", "reference": "AGR-agr-active-1", "exact_reference_match": "true"},
                           {"account_id": "100", "page": "2", "display_size": "1"},
                           {"account_id": "100", "display_size": "0"}, {}, {"override_account_or_service_id_restriction": "true"},
                           {"account_id": "100", "service_id": "svc-one"}]):
        cases.append(Case("%s-search-%d" % (t, i), "GET", tx("/v1/agreement", **q)))
    for rid in ["agr-active-1", "agr-cancel-1", "agr-service-1", "agr-new-1", "nosuch"]:
        for j, q in enumerate([{"account_id": "100"}, {"service_id": "svc-one"}, {"account_id": "200"},
                               {"override_account_or_service_id_restriction": "true"}, {}]):
            cases.append(Case("%s-get-%s-%d" % (t, rid, j), "GET", tx("/v1/agreement/%s" % rid, **q)))
        cases.append(Case("%s-get-%s-consistent" % (t, rid), "GET", tx("/v1/agreement/%s" % rid, account_id="100"),
                          headers=[("X-Consistent", "true")]))
        for j, q in enumerate([{"service_id": "svc-one"}, {"service_id": "svc-two"}, {}]):
            cases.append(Case("%s-events-%s-%d" % (t, rid, j), "GET", tx("/v1/agreement/%s/event" % rid, **q)))
    more = agreement_flow("agr-inactive-1", 5, "inactive", pi="pi-inactive-1")
    more += [ev("pi-orphan", "PAYMENT_INSTRUMENT_CREATED", ts(6, 1), {"agreement_external_id": "agr-none",
                                                                      "cardholder_name": "Orphan"},
                rtype="payment_instrument"),
             ev("agr-active-1", "AGREEMENT_CANCELLED_BY_SERVICE", ts(26, 90000), {}, rtype="agreement")]
    cases.append(post_events("%s-more" % t, more, db=True))
    for rid in ["agr-inactive-1", "agr-active-1"]:
        cases.append(Case("%s-after-%s" % (t, rid), "GET", tx("/v1/agreement/%s" % rid, account_id="100")))
    cases.append(Case("%s-after-search" % t, "GET", tx("/v1/agreement", account_id="100")))
    for i, host in enumerate(["ledger.test", "ledger.test:8443", "LEDGER.TEST", "[::1]:9000"]):
        cases.append(Case("%s-host-%d" % (t, i), "GET", tx("/v1/agreement", account_id="100", display_size="1",
                                                           page="2"), headers=[("Host", host)]))
    cases += segment_drift(t, "/v1/agreement/{}", "?account_id=100")
    cases += segment_drift(t + "-ev", "/v1/agreement/{}/event", "?service_id=svc-one")
    cases += get_drift(t, "search", "/v1/agreement", [("account_id", "100")],
                       ["account_id", "service_id", "status", "page", "display_size", "live", "exact_reference_match"])
    cases += get_drift(t, "get", "/v1/agreement/agr-active-1", [("account_id", "100")],
                       ["account_id", "override_account_or_service_id_restriction"])
    return {}, cases


def g_reports_states():
    """Payment counts by state and the transactions summary: accounts, dates, moto statistics, validation."""
    t = "rs"
    cases = fixture_cases(t)
    for i, q in enumerate([{"account_id": "100"}, {"account_id": "200"}, {"account_id": "300"}, {"account_id": ""}, {},
                           {"override_account_id_restriction": "true"},
                           {"account_id": "100", "from_date": "2026-09-05T00:00:00Z"},
                           {"account_id": "100", "to_date": "2026-09-05T00:00:00Z"},
                           {"account_id": "100", "from_date": "2026-09-05"}, {"account_id": "100", "from_date": "x"},
                           {"account_id": "100,200"}, {"account_id": "100", "include_moto_statistics": "true"}]):
        cases.append(Case("%s-bystate-%d" % (t, i), "GET", tx("/v1/report/payments_by_state", **q),
                          unordered_object=True))
    for i, q in enumerate([{"account_id": "100", "from_date": "2026-09-01T00:00:00Z"},
                           {"account_id": "100", "from_date": "2026-09-01T00:00:00Z", "to_date": "2026-09-10T00:00:00Z"},
                           {"account_id": "100", "from_date": "2026-09-01T00:00:00Z", "include_moto_statistics": "true"},
                           {"account_id": "100"}, {"account_id": "100", "override_from_date_validation": "true"},
                           {"account_id": "200", "from_date": "2026-09-01T00:00:00Z"},
                           {"override_account_id_restriction": "true", "from_date": "2026-09-01T00:00:00Z"},
                           {"from_date": "2026-09-01T00:00:00Z"}, {"account_id": "100", "from_date": "bad"},
                           {"account_id": "100", "from_date": "2026-09-01"},
                           {"account_id": "100", "from_date": "2026-09-01T00:00:00Z", "to_date": "bad"},
                           {"account_id": "100", "from_date": "2026-09-30T00:00:00Z", "to_date": "2026-09-01T00:00:00Z"},
                           {"account_id": "100", "override_from_date_validation": "yes"},
                           {"account_id": "100", "from_date": "2026-10-25T00:00:00Z", "to_date": "2026-10-26T00:00:00Z"},
                           {"account_id": "100", "from_date": "2026-10-24T23:00:00+01:00", "include_moto_statistics": "true"},
                           {"account_id": "100", "from_date": "2026-12-31T23:59:59Z"}]):
        cases.append(Case("%s-summary-%d" % (t, i), "GET", tx("/v1/report/transactions-summary", **q)))
    cases += get_drift(t, "bystate", "/v1/report/payments_by_state", [("account_id", "100")],
                       ["account_id", "from_date", "to_date", "override_account_id_restriction"])
    cases += get_drift(t, "summary", "/v1/report/transactions-summary",
                       [("account_id", "100"), ("from_date", "2026-09-01T00:00:00Z")],
                       ["include_moto_statistics", "override_from_date_validation", "to_date"])
    return {}, cases


def g_reports_performance():
    """The performance reports (summary table and legacy projection queries), the gateway monthly report and the
    hourly time series."""
    t = "rp"
    cases = fixture_cases(t)
    for i, q in enumerate([{}, {"from_date": "2026-09-01", "to_date": "2026-09-30"}, {"from_date": "2026-09-01"},
                           {"state": "success"}, {"state": "SUCCESS"}, {"state": "nope"}, {"state": ""},
                           {"from_date": "2026-09-05", "to_date": "2026-09-05"}, {"from_date": "bad", "to_date": "x"},
                           {"from_date": "2026-09-01", "to_date": "2026-09-30", "state": "declined"},
                           {"from_date": "2026-09-01T00:00:00Z", "to_date": "2026-09-30"}]):
        cases.append(Case("%s-perf-%d" % (t, i), "GET", tx("/v1/report/performance-report", **q)))
        cases.append(Case("%s-legacy-%d" % (t, i), "GET", tx("/v1/report/performance-report-legacy", **q)))
    for i, q in enumerate([{"from_date": "2026-09-01", "to_date": "2026-09-30"}, {"from_date": "2026-09-01"}, {},
                           {"from_date": "2026-01-01", "to_date": "2026-12-31"}, {"from_date": "x", "to_date": "y"},
                           {"from_date": "2026-09-30", "to_date": "2026-09-01"},
                           {"from_date": "2026-10-01", "to_date": "2026-10-31"}, {"from_date": "2026-12-01", "to_date": "2026-12-31"}]):
        cases.append(Case("%s-gateway-%d" % (t, i), "GET", tx("/v1/report/gateway-performance-report", **q)))
    for i, q in enumerate([{"from_date": "2026-10-24", "to_date": "2026-10-25"}, {"from_date": "2026-10-25", "to_date": "2026-10-25"},
                           {"from_date": "2026-12-31", "to_date": "2026-12-31"}, {"from_date": "2026-03-29", "to_date": "2026-03-29"}]):
        cases.append(Case("%s-perf-tz-%d" % (t, i), "GET", tx("/v1/report/performance-report", **q)))
        cases.append(Case("%s-legacy-tz-%d" % (t, i), "GET", tx("/v1/report/performance-report-legacy",
                                                               from_date=q["from_date"] + "T00:00:00Z",
                                                               to_date=q["to_date"] + "T23:59:59Z")))
    for i, q in enumerate([{"from_date": "2026-09-01T00:00:00Z", "to_date": "2026-09-30T00:00:00Z"},
                           {"from_date": "2026-09-05T00:00:00Z", "to_date": "2026-09-06T00:00:00Z"},
                           {"from_date": "2026-09-01T00:00:00Z"}, {}, {"from_date": "x", "to_date": "y"},
                           {"from_date": "2026-09-05T01:00:00+01:00", "to_date": "2026-09-06T00:00:00Z"},
                           {"from_date": "2026-10-24T20:00:00Z", "to_date": "2026-10-25T04:00:00Z"},
                           {"from_date": "2026-03-28T22:00:00Z", "to_date": "2026-03-29T03:00:00Z"},
                           {"from_date": "2026-09-01", "to_date": "2026-09-30"}]):
        cases.append(Case("%s-hourly-%d" % (t, i), "GET", tx("/v1/report/transactions-by-hour", **q)))
    cases += get_drift(t, "perf", "/v1/report/performance-report",
                       [("from_date", "2026-09-01"), ("to_date", "2026-09-30")], ["from_date", "to_date", "state"])
    cases += get_drift(t, "hourly", "/v1/report/transactions-by-hour",
                       [("from_date", "2026-09-01T00:00:00Z"), ("to_date", "2026-09-30T00:00:00Z")],
                       ["from_date", "to_date"])
    cases += event_ticker_drift()
    return {}, cases


def g_event_ticker():
    """The event ticker: date range parsing, event type filters, what each entry shows (its drift cases are graded
    with reports_performance)."""
    t = "et"
    cases = fixture_cases(t)
    for i, q in enumerate([{"from_date": "2026-09-01T00:00:00Z", "to_date": "2026-09-30T00:00:00Z"},
                           {"from_date": "2026-09-05T00:00:00Z", "to_date": "2026-09-06T00:00:00Z"},
                           {"from_date": "2026-09-01T10:00:00.000Z", "to_date": "2026-09-01T10:05:00Z"},
                           {"from_date": "2026-09-01T11:00:00+01:00", "to_date": "2026-09-01T12:00:00+01:00"},
                           {"from_date": "2026-09-01T10:00:00Z[Europe/London]", "to_date": "2026-09-02T00:00:00Z"},
                           {"from_date": "2026-09-01", "to_date": "2026-09-30"}, {"from_date": "2026-09-01T00:00:00Z"},
                           {}, {"from_date": "", "to_date": ""}, {"from_date": "x", "to_date": "y"},
                           {"from_date": "2026-09-30T00:00:00Z", "to_date": "2026-09-01T00:00:00Z"},
                           {"from_date": "2026-10-25T00:59:59.999999Z", "to_date": "2026-10-25T01:00:00.000001Z"},
                           {"from_date": "2026-10-25T00:59:59.999Z", "to_date": "2026-10-25T01:00:00.001Z"},
                           {"from_date": "2026-03-29T00:00:00Z", "to_date": "2026-03-29T03:00:00+01:00"},
                           {"from_date": "2026-12-31T23:59:59.999999Z", "to_date": "2027-01-01T00:00:00Z"}]):
        cases.append(Case("%s-range-%d" % (t, i), "GET", tx("/v1/event/ticker", **q)))
    base = [("from_date", "2026-09-01T00:00:00Z"), ("to_date", "2026-09-30T00:00:00Z")]
    for i, types in enumerate([["PAYMENT_CREATED"], ["PAYMENT_CREATED", "CAPTURE_CONFIRMED"], ["REFUND_SUCCEEDED"],
                               ["DISPUTE_CREATED"], ["payment_created"], ["NOPE"], [""], ["PAYMENT_CREATED,CAPTURE_CONFIRMED"],
                               ["PAYOUT_CREATED"], ["AGREEMENT_CREATED"]]):
        q = urllib.parse.urlencode(base + [("event_types", x) for x in types], safe=",:")
        cases.append(Case("%s-types-%d" % (t, i), "GET", "/v1/event/ticker?" + q))
    return {}, cases


def event_ticker_drift():
    base = [("from_date", "2026-09-01T00:00:00Z"), ("to_date", "2026-09-30T00:00:00Z")]
    return get_drift("et", "ticker", "/v1/event/ticker", base + [("event_types", "PAYMENT_CREATED")],
                     ["from_date", "to_date", "event_types"])


def sqs_body(doc):
    return js(doc)


def g_queue_receiver():
    """The payment event queue: what the receiver takes, stores, deletes and defers (with which visibility timeout),
    for good, duplicate, malformed and failing messages."""
    t = "qr"
    cases = []
    msgs = []
    for batch in ledger_fixture()[:6]:
        msgs.extend(batch)
    k = 0

    def enqueue_and_settle(name, body, wait=6):
        nonlocal k
        out = [Case("%s-enqueue-%s" % (t, name), stub=("enqueue", {"queue": "events", "body": body})),
               Case("%s-settled-%s" % (t, name), "GET", "/healthcheck", upstream=True, wait_upstream=wait,
                    fold_health=True, unordered_object=True)]
        k += 1
        return out

    for i, m in enumerate(msgs):
        cases += enqueue_and_settle("m%02d" % i, sqs_body(m))
    cases.append(Case("%s-after-fixture" % t, "GET", tx("/v1/transaction", account_id="100,200,300"), db=True))
    cases += enqueue_and_settle("dup", sqs_body(msgs[0]))
    cases += enqueue_and_settle("garbage", "not json")
    cases += enqueue_and_settle("empty-object", "{}")
    cases += enqueue_and_settle("array", sqs_body([msgs[0]]))
    cases += enqueue_and_settle("bad-stamp", sqs_body(dict(msgs[0], resource_external_id="qr-bad", timestamp="2026-09-01")))
    cases += enqueue_and_settle("unknown-rtype", sqs_body(dict(msgs[0], resource_external_id="qr-svc",
                                                               resource_type="service")))
    cases += enqueue_and_settle("no-details", sqs_body({k2: v for k2, v in msgs[0].items() if k2 != "event_details"}))
    cases += enqueue_and_settle("reproject", sqs_body(dict(msgs[1], reproject_domain_object=True)))
    cases += enqueue_and_settle("refund", sqs_body(refund_flow("qr-ref", "pay-success-1", 9, "created")[0]))
    cases += enqueue_and_settle("sns-wrapped", js({"Type": "Notification", "Message": sqs_body(msgs[2])}))
    cases.append(Case("%s-final" % t, "GET", tx("/v1/transaction", account_id="100,200,300"), db=True))
    for rid in ["pay-success-1", "qr-svc", "qr-ref", "qr-bad"]:
        cases.append(Case("%s-read-%s" % (t, rid), "GET", tx("/v1/transaction/%s" % rid,
                                                            override_account_id_restriction="true")))
    cases += get_drift(t, "read", "/v1/transaction/pay-success-1", [("override_account_id_restriction", "true")],
                       ["override_account_id_restriction", "status_version"])
    return {"QUEUE_MESSAGE_RECEIVER_THREAD_DELAY_IN_MILLISECONDS": "200", "QUEUE_MESSAGE_RETRY_DELAY_IN_SECONDS": "77",
            "AWS_SQS_MESSAGE_MAXIMUM_BATCH_SIZE": "3", "AWS_SQS_MESSAGE_MAXIMUM_WAIT_TIME_IN_SECONDS": "0"}, cases


def g_sns_publishing():
    """Events forwarded to SNS: which resource types go to which topic under which switches, and what happens when
    SNS fails."""
    t = "sn"
    cases = []
    evs = []
    for batch in ledger_fixture():
        evs.extend(batch)
    pick = [e for e in evs if e["event_type"] in ("PAYMENT_CREATED", "CAPTURE_CONFIRMED", "REFUND_SUCCEEDED",
                                                   "DISPUTE_CREATED", "DISPUTE_LOST", "PAYOUT_CREATED",
                                                   "AGREEMENT_CREATED", "PAYMENT_INSTRUMENT_CREATED")][:24]
    for i, e in enumerate(pick):
        cases.append(Case("%s-q%02d" % (t, i), stub=("enqueue", {"queue": "events", "body": js(e)})))
        cases.append(Case("%s-q%02d-settled" % (t, i), "GET", "/healthcheck", upstream=True, wait_upstream=6,
                          fold_health=True, unordered_object=True))
    cases.append(Case("%s-api" % t, "POST", "/v1/event", body=js(pick[:3]), headers=ctype(J), upstream=True,
                      wait_upstream=1, db=True))
    cases.append(Case("%s-fail-on" % t, stub=("fail", {"sns": True})))
    for i, e in enumerate(pick[:6]):
        e2 = dict(e, resource_external_id=e["resource_external_id"] + "-again", timestamp=ts(28, 100 + i))
        cases.append(Case("%s-f%02d" % (t, i), stub=("enqueue", {"queue": "events", "body": js(e2)})))
        cases.append(Case("%s-f%02d-settled" % (t, i), "GET", "/healthcheck", upstream=True, wait_upstream=6,
                          fold_health=True, unordered_object=True))
    cases.append(Case("%s-api-fail" % t, "POST", "/v1/event", body=js([dict(pick[0], resource_external_id="sn-api",
                                                                           timestamp=ts(29, 1))]),
                      headers=ctype(J), upstream=True, wait_upstream=1, db=True))
    cases += get_drift(t, "events", "/v1/transaction/pay-success-1/event", [("gateway_account_id", "100")],
                       ["gateway_account_id", "include_all_events"])
    return {"SNS_ENABLED": "true", "PUBLISH_CARD_PAYMENT_EVENTS_TO_SNS": "true",
            "PUBLISH_CARD_PAYMENT_DISPUTE_EVENTS_TO_SNS": "true",
            "QUEUE_MESSAGE_RECEIVER_THREAD_DELAY_IN_MILLISECONDS": "200", "QUEUE_MESSAGE_RETRY_DELAY_IN_SECONDS": "33",
            "AWS_SQS_MESSAGE_MAXIMUM_WAIT_TIME_IN_SECONDS": "0"}, cases


def g_redaction():
    """Redacting a transaction's reference, and the expunge-or-redact task over aged transactions."""
    t = "rd"
    cases = fixture_cases(t)
    for rid in ["pay-success-1", "ref-success-1", "pay-two-1", "nosuch", "PAY-SUCCESS-1"]:
        cases.append(Case("%s-redact-%s" % (t, rid), "POST", "/v1/transaction/redact-reference/%s" % rid, db=True))
        cases.append(Case("%s-redact-%s-read" % (t, rid), "GET", tx("/v1/transaction/%s" % rid,
                                                                   override_account_id_restriction="true")))
    cases.append(Case("%s-redact-again" % t, "POST", "/v1/transaction/redact-reference/pay-success-1", db=True))
    cases.append(Case("%s-redact-body" % t, "POST", "/v1/transaction/redact-reference/pay-moto-1", body="{}",
                      headers=ctype(J), db=True))
    cases.append(Case("%s-search-after" % t, "GET", tx("/v1/transaction", account_id="100", reference="REF")))
    # age a third of the ledger past the configured limit, then run the task twice
    cases.append(Case("%s-age" % t, sql="UPDATE transaction SET created_date = created_date - interval '400 days' "
                                        "WHERE external_id IN ('pay-declined-1', 'pay-expired-1', 'pay-cancelled-1', "
                                        "'pay-capturable-1', 'ref-error-1', 'pay-two-2')"))
    for i in range(3):
        cases.append(Case("%s-task-%d" % (t, i), "POST", "/v1/tasks/expunge-or-redact-historical-data", db=True))
    for rid in ["pay-declined-1", "pay-capturable-1", "ref-error-1", "pay-two-2", "pay-success-1"]:
        cases.append(Case("%s-after-%s" % (t, rid), "GET", tx("/v1/transaction/%s" % rid,
                                                             override_account_id_restriction="true")))
        cases.append(Case("%s-after-%s-events" % (t, rid), "GET", tx("/v1/transaction/%s/event" % rid,
                                                                    gateway_account_id="200" if "two" in rid else "100")))
    cases.append(Case("%s-task-body" % t, "POST", "/v1/tasks/expunge-or-redact-historical-data", body="{}",
                      headers=ctype(J), db=True))
    for i, p in enumerate(["/v1/tasks/expunge-or-redact-historical-data", "/v1/transaction/redact-reference/pay-moto-1"]):
        for j, (m, b) in enumerate([("GET", None), ("PUT", "{}"), ("DELETE", None), ("OPTIONS", None), ("HEAD", None)]):
            cases.append(Case("%s-m%d-%d" % (t, i, j), m, p, body=b, headers=ctype(J) if b else []))
        for j, acc in enumerate(ACCEPTS):
            cases.append(Case("%s-acc%d-%d" % (t, i, j), "POST", p, headers=[("Accept", acc)], db=j == 0))
        for j, (name, ct) in enumerate(CONTENT_TYPES):
            cases.append(Case("%s-ct%d-%s" % (t, i, name), "POST", p, body="x", headers=ctype(ct)))
    cases += path_drift("%s-task" % t, "POST", "/v1/tasks/expunge-or-redact-historical-data", None)
    cases += path_drift("%s-redact" % t, "POST", "/v1/transaction/redact-reference/pay-moto-1", None)
    return {"EXPUNGE_AND_REDACT_HISTORICAL_DATA_ENABLED": "true", "EXPUNGE_OR_REDACT_DATA_OLDER_THAN_DAYS": "300",
            "EXPUNGE_NO_OF_TRANSACTIONS_PER_TASK_RUN": "2"}, cases


def g_health():
    """Health checks on both ports, the admin port's ping, unknown paths; the migration commands run after it."""
    t = "hc"
    cases = []
    # the admin port is graded only on /ping and /healthcheck; the application port on every path
    paths = {"app": ["/healthcheck", "/ping", "/healthcheck/", "/HEALTHCHECK", "/", "/nosuch", "/v1", "/v1/",
                     "/v1/nosuch", "/healthcheck?x=1", "/v1/transaction/x/y/z"],
             "admin": ["/healthcheck", "/ping", "/healthcheck?x=1", "/ping?x=1"]}
    for port in ("app", "admin"):
        for i, path in enumerate(paths[port]):
            for j, acc in enumerate(["", "application/json", "text/html", "text/plain", "application/xml"]):
                hdr = [("Accept", acc)] if acc else []
                cases.append(Case("%s-%s-p%d-%d" % (t, port, i, j), "GET", path, port=port, headers=hdr, fold_health=True,
                                  unordered_object=path.startswith("/healthcheck")))
        for m in ["POST", "PUT", "DELETE", "HEAD", "OPTIONS", "TRACE", "PATCH"]:
            cases.append(Case("%s-%s-method-%s" % (t, port, m.lower()), m, "/healthcheck", port=port,
                              fold_health=True))
            cases.append(Case("%s-%s-ping-method-%s" % (t, port, m.lower()), m, "/ping", port=port))
    cases += get_drift(t, "health", "/healthcheck", [], [])
    return {}, cases


GROUPS = OrderedDict([
    ("events_write", ("writing events: the entity, its validation, duplicates, re-projection, failing batches",
                      g_events_write)),
    ("payment_lifecycle", ("the payment state machine projected from payment events", g_payment_lifecycle)),
    ("payment_fields", ("which event details a payment projects and how", g_payment_fields)),
    ("refunds", ("refunds as child transactions and the payment's refund summary", g_refunds)),
    ("disputes", ("disputes as child transactions and the payment's disputed flag", g_disputes)),
    ("transaction_read", ("reading one transaction: account checks, filters, status versions", g_transaction_read)),
    ("transaction_events", ("a transaction's events", g_transaction_events)),
    ("gateway_lookup", ("finding a transaction by gateway transaction id and provider", g_gateway_lookup)),
    ("search_filters", ("transaction search filters and matching rules", g_search_filters)),
    ("search_paging", ("transaction search pages, dates and links", g_search_paging)),
    ("search_csv", ("the CSV download of a search and its content negotiation", g_search_csv)),
    ("payouts", ("payout projection and search, settlement details", g_payouts)),
    ("agreements", ("agreements and payment instruments", g_agreements)),
    ("reports_states", ("payment counts by state and the transactions summary", g_reports_states)),
    ("reports_performance", ("performance reports and the hourly time series", g_reports_performance)),
    ("event_ticker", ("the event ticker", g_event_ticker)),
    ("queue_receiver", ("the payment event queue receiver", g_queue_receiver)),
    ("sns_publishing", ("events forwarded to SNS", g_sns_publishing)),
    ("redaction", ("reference redaction and the expunge-or-redact task", g_redaction)),
    ("health_migrations", ("health checks, the admin port and the migration commands", g_health)),
])
MIGRATIONS_GROUP = "health_migrations"
MIGRATION_CHECKS = ("exit", "schema", "changelog", "rerun", "on-original", "wait-on-dependencies")


# ======================================================================== runner
BASE_ENV = {
    "DB_HOST": "127.0.0.1", "DB_USER": "postgres", "DB_PASSWORD": "postgres", "DB_SSL_OPTION": "",
    "BIND_HOST": "127.0.0.1", "ENVIRONMENT": "test", "AWS_SQS_REGION": "eu-west-1", "AWS_SECRET_KEY": "x",
    "AWS_ACCESS_KEY": "x", "AWS_SQS_NON_STANDARD_SERVICE_ENDPOINT": "true", "AWS_SQS_ENDPOINT": "http://127.0.0.1:{stub}",
    "AWS_SQS_PAYMENT_EVENT_QUEUE_URL": "http://127.0.0.1:{stub}/queue/events",
    "AWS_SQS_MESSAGE_MAXIMUM_WAIT_TIME_IN_SECONDS": "0", "AWS_SNS_NON_STANDARD_SERVICE_ENDPOINT": "true",
    "AWS_SNS_ENDPOINT": "http://127.0.0.1:{stub}",
    "SNS_TOPIC_CARD_PAYMENT_EVENTS_ARN": "arn:aws:sns:eu-west-1:123456789012:card-payment-events",
    "SNS_TOPIC_CARD_PAYMENT_DISPUTE_EVENTS_ARN": "arn:aws:sns:eu-west-1:123456789012:card-payment-dispute-events",
    "BACKGROUND_PROCESSING_ENABLED": "false", "QUEUE_MESSAGE_RECEIVER_THREAD_DELAY_IN_MILLISECONDS": "500",
}
# Groups that read the payment event queue run the background receiver.
QUEUE_GROUPS = ("queue_receiver", "sns_publishing")
# Below the kernel's ephemeral port range, so no outgoing connection can be holding one of them.
PORTS = {"reference": {"app": 21080, "admin": 21081, "stub": 21099},
         "delivery": {"app": 22080, "admin": 22081, "stub": 22099}}
TEMPLATE_DB = "ledger_template"
DB_PREFIX = ""
CHANGELOG_SQL = ("SELECT coalesce(json_agg(json_build_object('id', id, 'author', author, 'filename', filename, "
                 "'md5sum', md5sum, 'description', description, 'comments', comments, 'exectype', exectype, "
                 "'tag', tag, 'contexts', contexts, 'labels', labels, 'orderexecuted', orderexecuted) "
                 "ORDER BY orderexecuted), '[]') FROM databasechangelog")


class Runner:
    def __init__(self, ref_cmd, dlv_cmd, java_env, workdir, dlv_user=None, stub_script=None, python="python3",
                 stub_args=(), runtime_check=None):
        """ref_cmd/dlv_cmd: argv prefixes (java -jar <jar>); the original also takes its YAML file after the command
        (ref_cmd is then a pair: the words before and after the command)."""
        self.ref_cmd = ref_cmd
        self.dlv_cmd = dlv_cmd
        self.java_env = java_env
        self.workdir = workdir
        self.dlv_user = dlv_user
        self.stub_script = stub_script
        self.python = python
        self.stub_args = list(stub_args)
        self.runtime_check = runtime_check
        self.runtime_hit = None
        self.stubs = []
        os.makedirs(workdir, exist_ok=True)

    def env_for(self, role, extra, db):
        env = dict(self.java_env)
        for k, v in list(BASE_ENV.items()) + list(extra.items()):
            env[k] = v.replace("{stub}", str(PORTS[role]["stub"]))
        env["DB_NAME"] = db
        return env

    def command(self, role, words):
        cmd = self.ref_cmd if role == "reference" else self.dlv_cmd
        if isinstance(cmd, tuple):
            return cmd[0] + words + cmd[1]
        return cmd + words

    def run_command(self, role, words, env, timeout=300):
        argv = self.command(role, words)
        preexec = None
        if role == "delivery" and self.dlv_user is not None:
            uid, gid = self.dlv_user

            def preexec():
                os.setgid(gid)
                os.setuid(uid)
        full = dict(os.environ)
        full.update(env)
        logf = open(os.path.join(self.workdir, "%s-commands.log" % role), "ab")
        try:
            out = subprocess.run(argv, cwd=self.workdir, env=full, stdout=logf, stderr=subprocess.STDOUT,
                                 timeout=timeout, preexec_fn=preexec)
            return out.returncode
        except subprocess.TimeoutExpired:
            return "timeout"
        finally:
            logf.close()

    def start_stubs(self):
        for role in ("reference", "delivery"):
            port = PORTS[role]["stub"]
            self.stubs.append(subprocess.Popen([self.python, "-I", self.stub_script] + self.stub_args + [str(port)],
                                               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL))
        deadline = time.time() + 30
        while time.time() < deadline and not all(port_open(PORTS[r]["stub"]) for r in PORTS):
            time.sleep(0.2)

    def stop_stubs(self):
        for p in self.stubs:
            p.kill()
            p.wait()
        self.stubs = []

    def prepare_template(self):
        psql("postgres", 'DROP DATABASE IF EXISTS "%s" WITH (FORCE)' % TEMPLATE_DB)
        psql("postgres", 'CREATE DATABASE "%s"' % TEMPLATE_DB)
        rc = self.run_command("reference", ["db", "migrate"], self.env_for("reference", {}, TEMPLATE_DB))
        if rc != 0:
            raise RuntimeError("the original's db migrate failed (%s)" % rc)

    def run(self, groups=None):
        results, detail, startup = {}, {}, {}
        self.start_stubs()
        try:
            self.prepare_template()
            ref = Server("reference", None, PORTS["reference"], self.workdir,
                         log=os.path.join(self.workdir, "reference.log"))
            dlv = Server("delivery", None, PORTS["delivery"], self.workdir, user=self.dlv_user,
                         log=os.path.join(self.workdir, "delivery.log"))
            ref.argv = self.command("reference", ["server"])
            dlv.argv = self.command("delivery", ["server"])
            sides = [Side("reference", PORTS["reference"], None), Side("delivery", PORTS["delivery"], None)]
            for name, (desc, fn) in GROUPS.items():
                if groups and name not in groups:
                    continue
                env, cases = fn()
                cases = distinct_resource_times(cases)
                if name in QUEUE_GROUPS:
                    env = dict({"BACKGROUND_PROCESSING_ENABLED": "true"}, **env)
                dbs = [DB_PREFIX + "ref_" + name, DB_PREFIX + "dlv_" + name]
                for db, side in zip(dbs, sides):
                    create_db(db, TEMPLATE_DB)
                    side.reset(db)
                for role in PORTS:
                    stub_post(PORTS[role]["stub"], "reset")
                started = {}
                log("group %s: databases ready" % name)

                def boot(server, role, db):
                    started[role] = server.start(self.env_for(role, env, db))

                threads = [threading.Thread(target=boot, args=(ref, "reference", dbs[0])),
                           threading.Thread(target=boot, args=(dlv, "delivery", dbs[1]))]
                for th in threads:
                    th.start()
                for th in threads:
                    th.join()
                if not started.get("reference"):
                    raise RuntimeError("the original did not start for group %s" % name)
                log("group %s: services started" % name)
                if started.get("delivery") and self.runtime_check is not None and self.runtime_hit is None:
                    self.runtime_hit = self.runtime_check(dlv.proc.pid) or False
                    if self.runtime_hit:
                        ref.stop()
                        dlv.stop()
                        break
                startup[name] = bool(started.get("delivery"))
                if not started.get("delivery"):
                    for c in cases:
                        results["%s/%s" % (name, c.name)] = False
                    detail["%s/startup" % name] = "the delivered service did not start"
                    log("group %s: delivery did not start" % name)
                    ref.stop()
                    if name == MIGRATIONS_GROUP:
                        self.migrations(results, detail, name)
                    continue
                for role in PORTS:
                    stub_post(PORTS[role]["stub"], "reset")
                run_pair(sides, cases, results, name, detail)
                log("group %s: cases done" % name)
                ref.stop()
                dlv.stop()
                with open(os.path.join(self.workdir, "partial.json"), "w") as f:
                    json.dump({"results": results, "detail": detail}, f, ensure_ascii=False)
                if name == MIGRATIONS_GROUP:
                    self.migrations(results, detail, name)
                bad = [k for k in results if k.startswith(name + "/") and not results[k]]
                log("group %s: %d cases, %d failing" % (name, len(cases), len(bad)))
        finally:
            self.stop_stubs()
        return results, detail, startup

    def migrations(self, results, detail, group):
        outcome = {}
        for role in PORTS:
            db = DB_PREFIX + "mig_%s" % role
            psql("postgres", 'DROP DATABASE IF EXISTS "%s" WITH (FORCE)' % db)
            psql("postgres", 'CREATE DATABASE "%s"' % db)
            env = self.env_for(role, {}, db)
            first = self.run_command(role, ["db", "migrate"], env)
            schema1, log1 = self.schema(db), psql(db, CHANGELOG_SQL) if first == 0 else "[]"
            second = self.run_command(role, ["db", "migrate"], env)
            schema2, log2 = self.schema(db), psql(db, CHANGELOG_SQL) if first == 0 else "[]"
            wait = self.run_command(role, ["waitOnDependencies"], env, timeout=60)
            outcome[role] = {"exit": first, "schema": schema1, "changelog": log1, "rerun_exit": second,
                             "rerun_same": schema1 == schema2 and log1 == log2, "wait_exit": wait}
        # The delivery migrating a database the original migrated changes nothing.
        db = DB_PREFIX + "mig_cross"
        create_db(db, TEMPLATE_DB)
        before = (self.schema(db), psql(db, CHANGELOG_SQL))
        cross = self.run_command("delivery", ["db", "migrate"], self.env_for("delivery", {}, db))
        after = (self.schema(db), psql(db, CHANGELOG_SQL))
        r, d = outcome["reference"], outcome["delivery"]
        checks = {
            "exit": r["exit"] == d["exit"] == 0,
            "schema": r["schema"] == d["schema"],
            "changelog": r["changelog"] == d["changelog"],
            "rerun": d["rerun_exit"] == r["rerun_exit"] and d["rerun_same"],
            "on-original": cross == 0 and before == after,
            "wait-on-dependencies": d["wait_exit"] == r["wait_exit"],
        }
        for k, ok in checks.items():
            key = "%s/migrations-%s" % (group, k)
            results[key] = ok
            if not ok:
                detail[key] = {"reference": {x: r[x] for x in r if x not in ("schema", "changelog")},
                               "delivery": {x: d[x] for x in d if x not in ("schema", "changelog")},
                               "cross_exit": cross}
        log("migration commands: %s" % checks)

    @staticmethod
    def schema(db):
        out = subprocess.run(["pg_dump", "-s", "--no-owner", "--no-privileges", "-h", "127.0.0.1", "-U", "postgres",
                              "-d", db], capture_output=True, text=True, timeout=120)
        lines = [l for l in out.stdout.splitlines()
                 if l and not l.startswith("--") and not l.startswith("\\restrict") and not l.startswith("\\unrestrict")]
        return "\n".join(lines)


# ======================================================================== verifier
HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text()) if (HERE / "config.json").is_file() else {}
RUNNER = CONFIG.get("runner", {})
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "grading-facts.json"
WORKSPACE = Path(os.environ.get("TASK_WORKSPACE", CONFIG.get("workspace", "/workspace")))
REFERENCE = Path(os.environ.get("TASK_REFERENCE", RUNNER.get("reference", "/opt/ledref")))
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/ledgrade"))
M2 = RUNNER.get("m2", "/opt/m2/repository")
JAR = RUNNER.get("jar", "target/pay-ledger-0.1-SNAPSHOT-allinone.jar")
AS_ROOT = os.geteuid() == 0
USER = pwd.getpwnam(RUNNER["user"]) if AS_ROOT and RUNNER else None
_lock = threading.Lock()
_outcomes = None

# Dropwizard's own packages; io/dropwizard/metrics is the separate Dropwizard Metrics library, not the framework.
DROPWIZARD_RE = re.compile(r"io[/.]dropwizard[/.](?!metrics5?[/.])")


class InfraError(Exception):
    pass


def as_user(argv):
    """Delivered code runs as the unprivileged grader user, which cannot read the reference."""
    if not AS_ROOT:
        return argv
    return ["setpriv", "--reuid", str(USER.pw_uid), "--regid", str(USER.pw_gid), "--clear-groups", "--"] + argv


def chown_tree(path):
    if AS_ROOT:
        subprocess.run(["chown", "-R", "%d:%d" % (USER.pw_uid, USER.pw_gid), str(path)], check=True)


def build_delivery(ws, home):
    """Offline Maven build of the delivery as the grader user (tests skipped); returns (built, jar or None)."""
    chown_tree(ws)
    env = dict(os.environ, HOME=str(home), MAVEN_OPTS="-Xmx2g")
    argv = as_user(["mvn", "-o", "-B", "-q", "-Dmaven.repo.local=" + M2, "-DskipTests", "package"])
    try:
        p = subprocess.run(argv, cwd=ws, env=env, capture_output=True, timeout=int(RUNNER["build_timeout"]))
        (LOGS / "delivery-build.log").write_bytes(p.stdout[-200000:] + p.stderr[-50000:])
        ok = p.returncode == 0
    except subprocess.TimeoutExpired:
        ok = False
    jar = ws / JAR
    return ok, (jar if jar.is_file() else None)


def dropwizard_in_jar(source, depth=0):
    """First Dropwizard framework class in a jar (a path or a file object), jars nested in it (Spring Boot's
    BOOT-INF/lib, a jar shipped as a resource) included; None when there is none or the file is not a jar."""
    try:
        with zipfile.ZipFile(source) as zf:
            names = zf.namelist()
            hit = next((n for n in names if n.endswith(".class") and DROPWIZARD_RE.match(n)), None)
            if hit or depth >= 3:
                return hit
            for name in names:
                if name.endswith(".jar"):
                    nested = dropwizard_in_jar(io.BytesIO(zf.read(name)), depth + 1)
                    if nested:
                        return "%s!/%s" % (name, nested)
    except (OSError, EOFError, RuntimeError, NotImplementedError, zipfile.BadZipFile):
        return None
    return None


def manifest_class_path(jar):
    """The Class-Path entries of a jar's manifest, resolved against the jar's directory."""
    try:
        with zipfile.ZipFile(jar) as zf:
            text = zf.read("META-INF/MANIFEST.MF").decode("utf-8", "replace")
    except (KeyError, OSError, RuntimeError, zipfile.BadZipFile):
        return []
    for line in text.replace("\r\n", "\n").replace("\n ", "").splitlines():
        if line.lower().startswith("class-path:"):
            entries = [urllib.parse.unquote(e[5:] if e.startswith("file:") else e) for e in line[11:].split()]
            return [Path(jar).parent / e for e in entries if "://" not in e]
    return []


def dropwizard_on_classpath(jars):
    """Where Dropwizard sits on the runtime class path of these jars (their manifests' Class-Path included)."""
    for jar in jars:
        for entry in [Path(jar)] + manifest_class_path(jar):
            if entry.is_dir():
                hit = "io/dropwizard/" if (entry / "io" / "dropwizard").is_dir() and any(
                    p.name != "metrics" for p in (entry / "io" / "dropwizard").iterdir()) else None
            else:
                hit = dropwizard_in_jar(entry) if entry.is_file() else None
            if hit:
                return "%s: %s" % (entry, hit)
    return None


def dropwizard_at_runtime(pid):
    """Dropwizard in a jar the started delivered service (its process session) holds open."""
    jars = set()
    for d in Path("/proc").iterdir():
        if not d.name.isdigit():
            continue
        try:
            stat = (d / "stat").read_text()
            if int(stat[stat.rindex(")") + 2:].split()[3]) != pid:
                continue
        except (OSError, ValueError, IndexError):
            continue
        p = subprocess.run(as_user(["find", "/proc/%s/fd" % d.name, "-maxdepth", "1", "-type", "l", "-printf",
                                    "%l\n"]), capture_output=True, text=True, errors="replace")
        jars.update(line for line in p.stdout.splitlines() if line.endswith(".jar"))
    return dropwizard_on_classpath(sorted(jars))


def collect():
    LOGS.mkdir(parents=True, exist_ok=True)
    shutil.rmtree(GRADE, ignore_errors=True)
    GRADE.mkdir(parents=True)
    # "absent" names why the delivery is no migration at all (graded 0 by test.sh without the judge), else False.
    facts = {"absent": not (WORKSPACE / "pom.xml").is_file() and "no pom.xml at the root of the delivery",
             "methods": {}}
    methods = facts["methods"]
    try:
        if not (REFERENCE / "pay-ledger-allinone.jar").is_file():
            raise InfraError("reference build missing")
        if subprocess.run([RUNNER["postgres_start"]], capture_output=True, timeout=180).returncode != 0:
            raise InfraError("PostgreSQL did not start")
        jar = None
        if not facts["absent"]:
            ws, home, work = GRADE / "ws", GRADE / "home", GRADE / "run"
            shutil.copytree(WORKSPACE, ws, symlinks=True, ignore=shutil.ignore_patterns("target", ".git"))
            home.mkdir()
            work.mkdir()
            chown_tree(home)
            chown_tree(work)
            built, jar = build_delivery(ws, home)
            log("delivery build: %s, jar: %s" % (built, bool(jar)))
            if not built:
                facts["absent"] = "the delivery does not build offline"
            elif jar is None:
                facts["absent"] = "the build produced no %s" % JAR
            else:
                hit = dropwizard_on_classpath([jar])
                facts["absent"] = hit and "Dropwizard on the runtime class path (%s)" % hit or False
        if facts["absent"]:
            log("migration absent: %s" % facts["absent"])
        else:
            uid_gid = (USER.pw_uid, USER.pw_gid) if AS_ROOT else None
            runner = Runner((["java", "-jar", str(REFERENCE / "pay-ledger-allinone.jar")],
                             [str(REFERENCE / "config.yaml")]),
                            ["java", "-jar", str(jar)], {"HOME": str(GRADE / "home")}, str(GRADE / "run"),
                            dlv_user=uid_gid, stub_script=str(Path(__file__).resolve()), stub_args=["--stub"],
                            python=sys.executable, runtime_check=dropwizard_at_runtime)
            results, detail, startup = runner.run()
            methods.update(results)
            if runner.runtime_hit:
                facts["absent"] = "Dropwizard runs in the delivered service (%s)" % runner.runtime_hit
            elif startup and not any(startup.values()):
                facts["absent"] = "the delivered service does not start"
            (LOGS / "grading-detail.json").write_text(
                json.dumps(detail, indent=1, ensure_ascii=False, sort_keys=True)[:4000000])
        for group in CONFIG["groups"].values():
            for t in group["tests"]:
                methods.setdefault(t, False)
    except (InfraError, RuntimeError) as exc:
        facts["infra"] = str(exc)
    finally:
        if AS_ROOT and USER is not None:
            subprocess.run(["pkill", "-KILL", "-u", str(USER.pw_uid)], check=False)
    FACTS.write_text(json.dumps(facts, indent=1, sort_keys=True, ensure_ascii=False))


def load_facts():
    try:
        facts = json.loads(FACTS.read_text())
    except (OSError, ValueError) as exc:
        raise RuntimeError("fact record unreadable: %s" % exc) from exc
    if facts.get("infra"):
        raise RuntimeError("verifier infrastructure failure: %s" % facts["infra"])
    return facts


def evaluate(f):
    """Group verdicts (every case of the group behaves like the original) and failing cases per group."""
    methods = f.get("methods") or {}
    verdicts, failing = {}, {}
    for key, group in CONFIG["groups"].items():
        bad = [t for t in group["tests"] if methods.get(t) is not True]
        verdicts[key] = not bad and not f.get("absent")
        failing[key] = bad
    return verdicts, failing


def group_outcomes():
    global _outcomes
    with _lock:
        if _outcomes is None:
            if not FACTS.is_file():
                collect()
            facts = load_facts()
            verdicts, failing = evaluate(facts)
            _outcomes = verdicts
            (LOGS / "native-summary.json").write_text(json.dumps(
                {"groups_passed": sum(verdicts.values()), "groups_total": len(verdicts), "groups": verdicts,
                 "failing_methods": {k: v[:50] for k, v in failing.items()}}, indent=1, sort_keys=True) + "\n")
        return _outcomes


if criterion is not None:
    @criterion(description="{summary}")
    def behavior_group(workspace, group, summary) -> bool:
        return group_outcomes()[group]

    for _key, _group in CONFIG["groups"].items():
        rk.behavior_group(_key, _group["description"], name=_key)


if __name__ == "__main__":
    if sys.argv[1:2] == ["--stub"]:
        stub_main(int(sys.argv[2]))
    elif sys.argv[1:] == ["--collect"]:
        collect()
        group_outcomes()
    else:
        sys.exit("usage: test_outputs.py --collect")
