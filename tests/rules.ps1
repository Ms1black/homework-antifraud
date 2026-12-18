# Use a disposable backend and a separate copy of the database.
$ErrorActionPreference='Stop'
$testName='rules'+[guid]::NewGuid().ToString('N').Substring(0,8)
$key=[guid]::NewGuid().ToString('N')
function Assert-Rule($condition){if(!$condition){throw "Failed at line $($MyInvocation.ScriptLineNumber)"}}
$subject='test'
function Get-Score{
 $row=docker compose exec -T db psql -U postgres -d $testName -Atc "select trust_score from accounts where openwebui_user_id='$subject'"
 return [int]$row
}
function Send-Event($kind,$session,$text,$id,$country=''){
 $event=@{user=$subject;country=$country;domain='example.org';kind=$kind;key=([string]$id).PadLeft(64,'0');session=$session.PadLeft(64,'0');fingerprint=$text.PadLeft(64,'0');expiry=[DateTimeOffset]::UtcNow.ToUnixTimeSeconds()+3600}
 $result=$event|ConvertTo-Json -Compress|docker compose exec -T grafana curl -fsS -H "X-AF-Key: $key" -H "Content-Type: application/json" --data-binary '@-' "http://${testName}:8081/internal/events"
 if($LASTEXITCODE){throw "Event failed: $kind"}
 return ($result|ConvertFrom-Json).allowed
}
docker compose exec -T db createdb -U postgres $testName
if($LASTEXITCODE){throw 'Cannot create disposable database'}
try {
 docker compose exec -T db sh -ec "pg_dump -U postgres antifraud_test | psql -v ON_ERROR_STOP=1 -U postgres $testName >/dev/null"
 docker compose run -d --no-deps --rm --name $testName -e "PGDATABASE=$testName" -e "INTERNAL_KEY=$key" -e MESSAGE_LIMIT=3 -e REPEAT_LIMIT=2 -e SESSION_LIMIT=2 backend
 Assert-Rule (Send-Event registration a x 1)
 Assert-Rule ((Get-Score) -eq 50)
 Assert-Rule (Send-Event login_success b x 2)
 Assert-Rule (Send-Event login_success b x 2)
 Assert-Rule ((Get-Score) -eq 55)
 Assert-Rule (Send-Event login_success c x 3)
 Assert-Rule (Send-Event login_success d x 4)
 Assert-Rule ((Get-Score) -eq 45)
 Assert-Rule (Send-Event logout d x 5)
 Assert-Rule (Send-Event message_sent a x 6)
 Assert-Rule (Send-Event message_sent a x 7)
 Assert-Rule (Send-Event message_sent a x 8)
 Assert-Rule ((Get-Score) -eq 30)
 Assert-Rule (Send-Event message_sent a y 9)
 Assert-Rule ((Get-Score) -eq 20)
 Assert-Rule (!(Send-Event message_sent a y 10))
 Assert-Rule (!(Send-Event message_sent a z 11))
 Assert-Rule ((Get-Score) -eq 5)
 $subject='geo_demo'
 docker compose exec -T db psql -U postgres -d $testName -c "INSERT INTO country_policy(country,policy,reason) VALUES ('DE','deny','test') ON CONFLICT(country) DO UPDATE SET policy='deny'"
 Assert-Rule (Send-Event registration geo1 x 101 FR)
 Assert-Rule (!(Send-Event message_sent geo1 x 102 DE))
 Assert-Rule ((Get-Score) -eq 50)
 Assert-Rule (Send-Event message_sent geo1 x 103 FR)
 Assert-Rule (!(Send-Event login_success geo2 x 104 NL))
 Assert-Rule ((Get-Score) -eq 10)
 Assert-Rule (!(Send-Event login_success geo2 x 104 NL))
 Assert-Rule ((Get-Score) -eq 10)
 'Rules OK'
} finally {
 docker stop $testName
 if($testName -match '^rules[a-f0-9]{8}$'){docker compose exec -T db dropdb -U postgres $testName}
}
