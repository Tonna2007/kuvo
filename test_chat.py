#!/usr/bin/env python3
"""Soma/Kuvo test chat, end-to-end against a locally running API (memory store).
Steps: health, OTP auth for two test users, set usernames, direct conversation,
B opens a WebSocket, A sends a message via REST, B must receive {t:"message"}.
Stdlib only (hand-rolled WS client)."""
import json, urllib.request, urllib.error, socket, base64, os, struct, time, sys

BASE = "http://localhost:8080/v1"
def call(method, path, token=None, body=None):
    req = urllib.request.Request(BASE + path, method=method,
        data=json.dumps(body).encode() if body is not None else None,
        headers={"Content-Type": "application/json", **({"Authorization": "Bearer " + token} if token else {})})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")

def auth_user(cc, phone, username, full_name):
    s, r = call("POST", "/auth/otp/request", body={"country_code": cc, "phone": phone, "sms": False})
    assert s == 200, f"otp request {s} {r}"
    assert "dev_otp" not in r, "dev code must never be returned in a response"
    code = os.environ.get("TEST_DEV_OTP")
    assert code, "set TEST_DEV_OTP to the server's DEV_OTP for this local test"
    s, r = call("POST", "/auth/otp/verify", body={"country_code": cc, "phone": phone, "code": code})
    assert s == 200, f"otp verify {s} {r}"
    token = r["access_token"]
    s, r = call("PATCH", "/me", token, {"username": username, "full_name": full_name})
    assert s == 200, f"patch me {s} {r}"
    print(f"  {username}: user_id={r.get('id')} campus={r.get('campus_id')}")
    return token, r.get("id")

class WS:
    def __init__(self, token):
        key = base64.b64encode(os.urandom(16)).decode()
        self.sock = socket.create_connection(("localhost", 8080), timeout=10)
        req = (f"GET /v1/ws?access_token={token} HTTP/1.1\r\nHost: localhost:8080\r\n"
               f"Upgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: {key}\r\n"
               "Sec-WebSocket-Version: 13\r\n\r\n")
        self.sock.sendall(req.encode())
        buf = b""
        while b"\r\n\r\n" not in buf:
            buf += self.sock.recv(4096)
        assert b"101" in buf.split(b"\r\n")[0], f"WS handshake failed: {buf[:200]}"
        print("  WS connected (101 Switching Protocols)")
    def recv(self, timeout=5):
        self.sock.settimeout(timeout)
        hdr = self.sock.recv(2)
        if len(hdr) < 2: return None
        ln = hdr[1] & 0x7F
        if ln == 126: ln = struct.unpack(">H", self.sock.recv(2))[0]
        elif ln == 127: ln = struct.unpack(">Q", self.sock.recv(8))[0]
        data = b""
        while len(data) < ln:
            data += self.sock.recv(ln - len(data))
        return data.decode()

def main():
    print("1. health")
    s, r = call("GET", "/health"); print("  ", s, r); assert s == 200 and r["ok"]
    print("2. auth user A (Tonna test)")
    tok_a, id_a = auth_user("+234", "8000000001", "tonna_test", "Tonna Test")
    print("3. auth user B (Ada test)")
    tok_b, id_b = auth_user("+234", "8000000002", "ada_test", "Ada Test")
    print("4. A creates direct conversation to ada_test")
    s, r = call("POST", "/conversations/direct", tok_a, {"username": "ada_test"})
    print("  ", s, r); assert s == 200, r
    conv = r["id"]
    print("5. B opens WebSocket")
    ws = WS(tok_b)
    print("6. A sends message via REST")
    s, r = call("POST", f"/conversations/{conv}/messages", tok_a, {"kind": "text", "text": "Hello from Soma test chat"})
    print("  ", s, r); assert s == 200, r
    msg_id = r["id"]
    print("7. B receives it on the socket")
    frame = ws.recv(5)
    print("   frame:", frame)
    assert frame and json.loads(frame).get("t") == "message", "no t:message frame"
    assert json.loads(frame)["message"]["id"] == msg_id
    print("8. B reads messages back via REST")
    s, r = call("GET", f"/conversations/{conv}/messages", tok_b)
    print("  ", s, r); assert s == 200 and any(m["id"] == msg_id for m in r["messages"])
    print("9. B marks read (broadcasts t:read)")
    s, r = call("POST", f"/conversations/{conv}/read", tok_b)
    print("  ", s, r); assert s == 200
    print("\nTEST CHAT PASSED — conversation", conv, "message", msg_id)

if __name__ == "__main__":
    main()
