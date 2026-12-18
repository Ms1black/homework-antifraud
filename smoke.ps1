$ErrorActionPreference='Stop'
$root='http://127.0.0.1:3001/manage'
$pw=((Get-Content .env|Where-Object {$_ -like 'GRAFANA_PASSWORD=*'}) -split '=')[1]
Invoke-RestMethod 'http://127.0.0.1:3001/login' -Method Post -ContentType application/json -Body (@{user='admin';password=$pw}|ConvertTo-Json) -SessionVariable af | Out-Null
function Invoke-DemoApi($method,$path,$data){
 $params=@{WebSession=$af; Uri=$root+$path; Method=$method; ContentType='application/json'}
 if($data){$params.Body=($data|ConvertTo-Json)}
 Invoke-RestMethod @params
}
function Assert-Demo($ok){if(!$ok){throw "Ошибка теста в строке $($MyInvocation.ScriptLineNumber)"}}
Assert-Demo ((Invoke-DemoApi GET /health).status -eq 'ok')
Assert-Demo ((Invoke-DemoApi GET /accounts).Count -ge 104)
$a=@{owner_country='DE';email_domain='demo.example.org';registration_client='web';current_plan='free'}
$id=(Invoke-DemoApi POST /accounts $a).id
$url="/accounts/$id"
Assert-Demo ((Invoke-DemoApi GET $url).trust_score -eq 50)
$a.owner_country='FI'
Invoke-DemoApi PUT $url $a
Assert-Demo ((Invoke-DemoApi GET $url).owner_country -eq 'FI')
Invoke-DemoApi DELETE $url
try {Invoke-DemoApi GET $url; throw '404 expected'} catch {Assert-Demo ($_.Exception.Response.StatusCode.value__ -eq 404)}
$id=(Invoke-DemoApi POST /accounts $a).id
$url="/accounts/$id"
foreach($kind in 'email_verified','payment_success','suspicious_activity','spam','failed_logins'){
 Invoke-DemoApi POST "$url/events" @{event_type=$kind}
}
$account=Invoke-DemoApi GET $url
Assert-Demo ($account.trust_score -eq 10 -and $account.blocked_at)
$d=@{analyst='developer';reason='demo'}
Invoke-DemoApi POST "$url/unblock" $d
$account=Invoke-DemoApi GET $url
Assert-Demo ($account.trust_score -eq 50 -and !$account.blocked_at)
Invoke-DemoApi POST "$url/block" $d
Assert-Demo ((Invoke-DemoApi GET $url).blocked_at)
try {Invoke-DemoApi DELETE $url;throw '409 expected'} catch {Assert-Demo ($_.Exception.Response.StatusCode.value__ -eq 409)}
Assert-Demo ((Invoke-DemoApi GET "$url/events").Count -eq 7)
'API OK'



