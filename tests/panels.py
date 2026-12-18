"""Check SQL through the actual Grafana datasource, with example dashboard values."""
import http.cookiejar
import json
import urllib.request
from pathlib import Path
import re

client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
pw = dict(line.split("=",1) for line in Path(".env").read_text().splitlines() if "=" in line)["GRAFANA_PASSWORD"]

def post(path, body):
    req=urllib.request.Request("http://127.0.0.1:3001/"+path,json.dumps(body).encode(),{"Content-Type":"application/json"})
    with client.open(req,timeout=10) as r:
        return json.load(r)

post("login",{"user":"admin","password":pw})
params=dict(account="110",source="Все",state="Все",search="",score="",amount="")
for file in Path("grafana/live").glob("*.json"):
    count=0
    panels=json.loads(file.read_text(encoding="utf-8-sig"))["panels"]
    for panel in panels:
        panels.extend(panel.get("panels", []))
        for target in panel["targets"]:
            target["rawSql"]=re.sub(r"\$\{(\w+):sqlstring\}",lambda m:"'"+params[m[1]]+"'",target["rawSql"])
            result=post("api/ds/query",{"queries":[target],"from":"now-30d","to":"now"})
            assert not result["results"]["A"].get("error"),panel["title"]
            count+=1
    print(file.name,count)
