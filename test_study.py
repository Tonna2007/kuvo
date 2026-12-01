#!/usr/bin/env python3
"""Soma Study V1 end-to-end test against a running API in Postgres mode.
Stdlib only. Covers: seeded KSP 203 sets, no answer key before finish,
attempt creation, server-side scoring, review after finish, history,
set creation (generating), and auth enforcement.

Correct indices for the first 5 Anatomy questions are taken from the
seed (007_seed_ksp203.sql) so scoring can be checked exactly:
  Q1=1, Q2=2, Q3=1, Q4=2, Q5=1 (Q5 corrected: long, thin trichomes).
"""
import json, urllib.request, urllib.error, os, sys

BASE = "http://localhost:8080/v1"

def call(method, path, token=None, body=None):
    req = urllib.request.Request(BASE + path, method=method,
        data=json.dumps(body).encode() if body is not None else None,
        headers={"Content-Type": "application/json", **({"Authorization": "Bearer " + token} if token else {})})
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            raw = r.read()
            return r.status, raw.decode(), json.loads(raw or b"{}")
    except urllib.error.HTTPError as e:
        raw = e.read().decode()
        try:
            return e.code, raw, json.loads(raw or "{}")
        except Exception:
            return e.code, raw, {}

def auth_user(cc, phone, username, full_name):
    s, raw, r = call("POST", "/auth/otp/request", body={"country_code": cc, "phone": phone, "sms": False})
    assert s == 200, f"otp request {s} {raw}"
    assert "dev_otp" not in r, "dev code must never be returned in a response"
    code = os.environ.get("TEST_DEV_OTP")
    assert code, "set TEST_DEV_OTP to the server's DEV_OTP for this local test"
    s, raw, r = call("POST", "/auth/otp/verify", body={"country_code": cc, "phone": phone, "code": code})
    assert s == 200, f"otp verify {s} {raw}"
    token = r["access_token"]
    s, raw, r = call("PATCH", "/me", token, {"username": username, "full_name": full_name})
    assert s == 200, f"patch me {s} {raw}"
    print(f"  {username}: user_id={r.get('id')}")
    return token

def main():
    print("1. health (must be postgres)")
    s, raw, r = call("GET", "/health"); print("  ", s, r)
    assert s == 200 and r["ok"] and r["store"] == "postgres", raw

    print("2. unauthenticated study list must be 401")
    s, raw, r = call("GET", "/study/sets")
    assert s == 401, f"expected 401, got {s} {raw}"
    print("   401 ok")

    print("3. auth users A and B")
    tok_a = auth_user("+234", "8000000001", "tonna_test", "Tonna Test")
    tok_b = auth_user("+234", "8000000002", "ada_test", "Ada Test")

    print("4. list seeded KSP 203 sets")
    s, raw, r = call("GET", "/study/sets?course_code=KSP%20203", tok_a)
    assert s == 200, raw
    sets = r["sets"]
    print("   sets:", [(x["title"], x["status"], x["question_count"]) for x in sets])
    assert len(sets) == 3, f"expected 3 seeded sets, got {len(sets)}"
    assert all(x["status"] == "live" and x["question_count"] == 8 for x in sets), raw
    by_title = {x["title"]: x for x in sets}
    anatomy = by_title["KSP 203 — Anatomy & Microscopy"]
    powders = by_title["KSP 203 — Powders, Starch & Crystals"]

    print("5. set detail must NOT leak the answer key")
    s, raw, r = call("GET", f"/study/sets/{anatomy['id']}", tok_a)
    assert s == 200, raw
    assert "correct_index" not in raw, "answer key leaked in set detail!"
    assert len(r["questions"]) == 8, raw
    print("   8 questions, no correct_index")

    print("6. A starts a practice attempt, length 5")
    s, raw, r = call("POST", f"/study/sets/{anatomy['id']}/attempts", tok_a, {"mode": "practice", "length": 5})
    assert s == 200, raw
    attempt = r["attempt"]
    qs = r["questions"]
    assert attempt["total"] == 5 and attempt["length"] == 5, raw
    assert len(qs) == 5, raw
    assert "correct_index" not in raw, "answer key leaked in attempt questions!"
    print(f"   attempt {attempt['id']}, 5 questions, no correct_index")

    print("7. attempt detail before finishing: no review, no key")
    s, raw, r = call("GET", f"/study/attempts/{attempt['id']}", tok_a)
    assert s == 200, raw
    assert "review" not in r or not r.get("review"), raw
    assert "correct_index" not in raw, "answer key leaked pre-finish!"
    print("   unfinished, no review")

    print("8. A answers: correct, wrong, correct, wrong, correct (expect score 3)")
    # seeded key for anatomy Q1..Q5: [1, 2, 1, 2, 1]
    chosen = [1, 0, 1, 0, 1]
    answers = [{"question_id": q["id"], "chosen_index": c} for q, c in zip(qs, chosen)]
    s, raw, r = call("POST", f"/study/attempts/{attempt['id']}/answers", tok_a,
                     {"answers": answers, "finish": True})
    assert s == 200, raw
    results = {x["question_id"]: x["correct"] for x in r["results"]}
    assert results == {q["id"]: (c == k) for q, c, k in zip(qs, chosen, [1, 2, 1, 2, 1])}, raw
    assert r["attempt"]["score"] == 3 and r["attempt"]["total"] == 5, raw
    assert r["attempt"]["finished_at"], raw
    print(f"   score {r['attempt']['score']}/{r['attempt']['total']}, duration {r['attempt'].get('duration_seconds')}s")

    print("9. review after finish: key + explanation + chosen answers")
    s, raw, r = call("GET", f"/study/attempts/{attempt['id']}", tok_a)
    assert s == 200, raw
    assert len(r["review"]) == 5, raw
    for item, c, k in zip(r["review"], chosen, [1, 2, 1, 2, 1]):
        assert item["correct_index"] == k and item["chosen_index"] == c, raw
        assert item["correct"] == (c == k), raw
        assert item["explanation"], raw
    print("   review matches key; Q5 explanation:", r["review"][4]["explanation"][:80])

    print("10. answering a finished attempt must fail")
    s, raw, r = call("POST", f"/study/attempts/{attempt['id']}/answers", tok_a,
                     {"question_id": qs[0]["id"], "chosen_index": 1})
    assert s in (400, 409), f"expected 4xx, got {s} {raw}"
    print(f"   {s} ok")

    print("11. B attempts another user's attempt: must be 404")
    s, raw, r = call("GET", f"/study/attempts/{attempt['id']}", tok_b)
    assert s == 404, f"expected 404, got {s} {raw}"
    print("   404 ok")

    print("12. B starts a timed attempt on Powders, answers 1 question, does not finish")
    s, raw, r = call("POST", f"/study/sets/{powders['id']}/attempts", tok_b, {"mode": "timed", "length": 8})
    assert s == 200, raw
    att_b = r["attempt"]
    qs_b = r["questions"]
    assert len(qs_b) == 8 and att_b["mode"] == "timed", raw
    s, raw, r = call("POST", f"/study/attempts/{att_b['id']}/answers", tok_b,
                     {"question_id": qs_b[0]["id"], "chosen_index": 2})
    assert s == 200, raw
    assert r["results"][0]["correct"] is True, raw  # potato starch Q1 key is 2
    s, raw, r = call("GET", f"/study/attempts/{att_b['id']}", tok_b)
    assert s == 200 and not r.get("finished_at") and "review" not in r, raw
    print("   unfinished attempt, no review, single-answer scoring works")

    print("13. my-attempts history")
    s, raw, r = call("GET", "/study/me/attempts", tok_a)
    assert s == 200, raw
    assert len(r["attempts"]) == 1 and r["attempts"][0]["score"] == 3, raw
    s, raw, r = call("GET", "/study/me/attempts", tok_b)
    assert len(r["attempts"]) == 1 and r["attempts"][0]["score"] == 0, raw
    print("   A: 1 finished attempt (3/5); B: 1 unfinished attempt (0/8)")

    print("14. create a set -> generating; attempting it must fail")
    s, raw, r = call("POST", "/study/sets", tok_a,
                     {"course_code": "KSP 203", "title": "Test Deck — ignore"})
    assert s == 200, raw
    assert r["status"] == "generating" and r["question_count"] == 0, raw
    s, raw, r = call("POST", f"/study/sets/{r['id']}/attempts", tok_a, {"mode": "practice", "length": 5})
    assert s in (404, 409), f"expected 4xx, got {s} {raw}"
    print(f"   generating set, attempt -> {s} ok")

    print("\nSTUDY TEST PASSED")

if __name__ == "__main__":
    main()
