"""A fake of the calls to the API of Proxmox that the smoke test needs.

It keeps the VMs in memory, so that the test can see what has been changed.
Changes are done at once; their tasks have always finished.
"""

import http.server
import json
import re
import ssl
import sys
import urllib.parse

TOKEN = sys.argv[1]
AUTH = "PVEAPIToken=smoke@pve!test=" + TOKEN
PVE = "/api2/json"


def vm(vmid, name, node="ul-pve01", cpu="host", template=1):
    return {
        "resource": {"vmid": vmid, "name": name, "node": node, "type": "qemu",
                     "status": "stopped", "template": template},
        "config": {"name": name, "cpu": cpu, "ostype": "l26", "agent": "enabled=1",
                   "template": template, "scsi0": f"local-lvm:base-{vmid}-disk-0,size=32G",
                   "description": "password: must-not-be-shown"},
    }


vms = {
    100: vm(100, "ubuntu26-base-20261201-1200"),
    101: vm(101, "rocky10-base-20261201-1200", cpu="kvm64"),
}
tasks = []


class Handler(http.server.BaseHTTPRequestHandler):
    def answer(self, data, status=200):
        body = json.dumps({"data": data}).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def task(self, node, kind, vmid):
        upid = f"UPID:{node}:00000001:00000001:{len(tasks) + 1:08X}:{kind}:{vmid}:smoke@pve!test:"
        tasks.insert(0, {"upid": upid, "node": node, "type": kind, "id": str(vmid),
                         "user": "smoke@pve", "status": "OK", "starttime": 1, "endtime": 2})
        self.answer(upid)

    def body(self):
        text = self.rfile.read(int(self.headers.get("Content-Length") or 0)).decode()
        if text.startswith("{"):
            return json.loads(text)
        return {k: v[0] for k, v in urllib.parse.parse_qs(text).items()}

    def handle_call(self):
        body = self.body()
        if self.headers.get("Authorization") != AUTH:
            return self.answer(None, 401)
        url = urllib.parse.urlparse(self.path)
        path = url.path.removeprefix(PVE)
        query = urllib.parse.parse_qs(url.query)
        if self.command == "GET":
            if path == "/cluster/resources":
                return self.answer([v["resource"] for v in vms.values()])
            if path == "/cluster/tasks":
                return self.answer(tasks)
            if path == "/cluster/nextid":
                wanted = int(query.get("vmid", [0])[0])
                if wanted in vms:
                    return self.answer(None, 400)
                return self.answer(str(wanted or max(vms) + 1))
            if re.fullmatch(r"/nodes/[^/]+/tasks/[^/]+/status", path):
                upid = urllib.parse.unquote(path.split("/")[4])
                task = next(t for t in tasks if t["upid"] == upid)
                return self.answer({**task, "status": "stopped", "exitstatus": "OK"})
            if re.fullmatch(r"/nodes/[^/]+/tasks/[^/]+/log", path):
                return self.answer([])
        match = re.fullmatch(r"/nodes/([^/]+)/qemu/(\d+)/(\w+)", path)
        if not match:
            return self.answer(None, 501)
        node, vmid, action = match[1], int(match[2]), match[3]
        found = vms.get(vmid)
        if not found or found["resource"]["node"] != node:
            return self.answer(None, 500)
        call = (self.command, action)
        if call == ("GET", "config"):
            return self.answer(found["config"])
        if call == ("GET", "migrate"):
            return self.answer({"running": False, "local_disks": [], "allowed_nodes": ["ul-pve01", "ul-pve11"]})
        if call == ("POST", "migrate"):
            found["resource"]["node"] = body["target"]
            return self.task(node, "qmigrate", vmid)
        if call == ("POST", "clone"):
            new = int(body["newid"])
            vms[new] = vm(new, body["name"], node=body["target"], template=0)
            return self.task(node, "qmclone", vmid)
        if call == ("POST", "template"):
            found["resource"]["template"] = found["config"]["template"] = 1
            return self.task(node, "qmtemplate", vmid)
        # Only for the test: puts the template back to where it was.
        if call == ("POST", "reset"):
            found["resource"]["node"] = "ul-pve01"
            return self.answer(None)
        return self.answer(None, 501)

    do_GET = do_POST = handle_call


server = http.server.ThreadingHTTPServer(("", 8006), Handler)
context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
context.load_cert_chain("/tls/cert.pem", "/tls/key.pem")
server.socket = context.wrap_socket(server.socket, server_side=True)
server.serve_forever()
