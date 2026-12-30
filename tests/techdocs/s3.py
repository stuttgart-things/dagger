"""A fake of the calls to S3 that techdocs-cli makes.

It keeps the objects in memory. GET /keys lists them for the test, and
DELETE /keys removes all.
"""

import http.server
import sys
import urllib.parse
from xml.sax.saxutils import escape

ACCESS_KEY = sys.argv[1]
BUCKET = "/techdocs/"
objects = {}


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def answer(self, status, body=""):
        body = body.encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/xml")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    def handle_call(self):
        data = self.rfile.read(int(self.headers.get("Content-Length") or 0))
        url = urllib.parse.urlparse(self.path)
        path = urllib.parse.unquote(url.path)
        if path == "/keys":
            if self.command == "DELETE":
                objects.clear()
            return self.answer(200, "\n".join(sorted(objects)))
        if f"Credential={ACCESS_KEY}/" not in self.headers.get("Authorization", ""):
            return self.answer(403, "<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>")
        if not path.startswith(BUCKET):
            return self.answer(404, "<Error><Code>NoSuchBucket</Code><Message>No bucket</Message></Error>")
        key = path.removeprefix(BUCKET)
        if self.command == "PUT":
            objects[key] = data
            return self.answer(200)
        if self.command == "DELETE":
            objects.pop(key, None)
            return self.answer(204)
        if self.command == "GET":
            prefix = urllib.parse.parse_qs(url.query).get("prefix", [""])[0]
            found = "".join(f"<Contents><Key>{escape(k)}</Key></Contents>" for k in objects if k.startswith(prefix))
            return self.answer(200, f"<ListBucketResult><IsTruncated>false</IsTruncated>{found}</ListBucketResult>")
        return self.answer(200)

    do_GET = do_PUT = do_HEAD = do_DELETE = do_POST = handle_call


http.server.ThreadingHTTPServer(("", 9000), Handler).serve_forever()
