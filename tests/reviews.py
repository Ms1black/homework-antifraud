"""Run from the project root using Python 3 (standard library only)."""
import http.cookiejar
import json
import urllib.request
import urllib.error
from pathlib import Path

def request(path, method="GET", body=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request("http://127.0.0.1:3001"+path, data, {"Content-Type":"application/json"}, method=method)
    with client.open(req, timeout=10) as res:
        return json.load(res)

client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
pw = dict(line.split("=",1) for line in Path(".env").read_text().splitlines() if "=" in line)["GRAFANA_PASSWORD"]
base = "/manage/reviews"
try:
    request(base)
    raise AssertionError("Anonymous API access")
except urllib.error.HTTPError as ex:
    assert ex.code == 401
request("/login","POST",{"user":"admin","password":pw})
account = request("/manage/accounts")[0]["id"]
fields = {"account_id":account,"analyst":"reviewer","outcome":"Проверка API"}
row = request(base,"POST",fields)
path = base+"/"+str(row["id"])
assert request(path)["outcome"] == fields["outcome"]
assert request(path,"PUT",{"outcome":"Исправлено"})["outcome"]=="Исправлено"
assert request(path,"DELETE")["id"]==row["id"]
assert all(r["id"]!=row["id"] for r in request(base))
row = request(base,"POST",fields)
assert request(base+"/"+str(row["id"])+"/close","POST",{"outcome":"Тест завершён"})["closed_at"]
print("Reviews OK")
