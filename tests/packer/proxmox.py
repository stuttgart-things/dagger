"""A fake of the few calls to the API of Proxmox that the smoke test needs.

It keeps the name of one VM, so that the test can see what has been changed.
"""

import http.server
import json
import ssl
import sys
import urllib.parse

vm = {"vmid": 100, "name": "old", "node": "pve1", "type": "qemu", "status": "stopped", "template": 1}


class Handler(http.server.BaseHTTPRequestHandler):
    def answer(self, data, status=200):
        body = json.dumps({"data": data}).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.headers.get("Authorization") != "PVEAPIToken=smoke@pve!test=" + sys.argv[1]:
            self.answer(None, 401)
        elif self.path.startswith("/api2/json/cluster/resources"):
            self.answer([vm])
        else:
            self.answer(None, 404)

    def do_POST(self):
        text = self.rfile.read(int(self.headers.get("Content-Length") or 0)).decode()
        if self.path == "/api2/json/nodes/pve1/qemu/100/config":
            is_json = text.startswith("{")
            vm["name"] = json.loads(text)["name"] if is_json else urllib.parse.parse_qs(text)["name"][0]
            self.answer("UPID:pve1:00000001:00000001:00000001:qmconfig:100:smoke@pve!test:")
        else:
            self.answer(None, 404)


server = http.server.HTTPServer(("", 8006), Handler)
context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
context.load_cert_chain("/tls/cert.pem", "/tls/key.pem")
server.socket = context.wrap_socket(server.socket, server_side=True)
server.serve_forever()
