"""Run with demo thresholds, after both applications are ready. Creates a real test user."""
import http.cookiejar
import json
import secrets
import urllib.request
import urllib.error
from pathlib import Path

def api(port):
    client=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
    def call(path, body=None, method=None):
        data=json.dumps(body).encode() if body is not None else None
        req=urllib.request.Request(f"http://127.0.0.1:{port}"+path,data,{"Content-Type":"application/json"},method=method)
        try:
            with client.open(req,timeout=240) as r:
                return json.load(r)
        except urllib.error.HTTPError as ex:
            if ex.code == 403 and "Доступ временно ограничен" in ex.read().decode():
                return {"blocked":True}
            raise
    return call

chat=api(3000)
admin=api(3001)
config=dict(line.split("=",1) for line in Path(".env").read_text().splitlines() if "=" in line)
admin("/login",{"user":"admin","password":config["GRAFANA_PASSWORD"]})
creds={"email":secrets.token_hex(7)+"@example.org","password":secrets.token_urlsafe(16)+"1aA!"}
user=chat("/api/v1/auths/signup",{**creds,"name":"Тест чата"})
acc=next(a for a in admin("/manage/accounts") if a["openwebui_user_id"]==user["id"])
path="/manage/accounts/"+str(acc["id"])
assert acc["trust_score"]==50
print("Registered",acc["id"],flush=True)

def ask(text,blocked=False):
    payload={"model":"qwen3:1.7b","messages":[{"role":"user","content":text+" /no_think"}],"stream":False,"params":{"num_predict":64}}
    result=chat("/api/chat/completions",payload)
    if blocked:
        assert result.get("blocked"),"Expected denied request"
    else:
        assert result["choices"][0]["message"]["content"].strip(),"Empty completion"
    print("Blocked" if blocked else "Received answer",admin(path)["trust_score"],flush=True)

ask("Скажи А")
ask("Скажи А")
ask("Скажи Б")
ask("Скажи Б",True)
ask("Скажи В",True)
assert admin(path)["blocked_at"]
reviews="/manage/reviews"
row=admin(reviews,{"account_id":acc["id"],"analyst":"reviewer","outcome":"Учебная проверка"})
admin(path+"/unblock",{"analyst":"reviewer","reason":"Проверка завершена"})
admin(reviews+"/"+str(row["id"])+"/close",{"outcome":"Доступ восстановлен"})
assert admin(path)["trust_score"]==50
ask("Скажи Г")
chat("/api/v1/auths/signout",{})
chat("/api/v1/auths/signin",creds)
assert admin(path)["trust_score"]==55
chat("/api/v1/auths/signout",{})
events=admin(path+"/events")
assert sum(e["event_type"]=="logout" for e in events)==2
print("Chat OK")