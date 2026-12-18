import asyncio
import hashlib
import hmac
import os
import time
import uuid
import httpx
from fastapi import HTTPException

def digest(value):
    return hmac.new(os.environ["MESSAGE_KEY"].encode(), value.encode(), hashlib.sha256).hexdigest()

async def send(user, claims, kind, key, **extra):
    session = digest("session:" + claims["jti"])
    event = dict(user=user, session=session, kind=kind, key=digest(kind+":"+user+":"+key),
                 expiry=claims.get("exp") or int(time.time())+86400, **extra)
    async with httpx.AsyncClient(timeout=5) as client:
        for i in range(3):
            try:
                r = await client.post("http://backend:8081/internal/events", json=event,
                                      headers={"X-AF-Key": os.environ["INTERNAL_KEY"]})
                r.raise_for_status()
                return r.json()
            except httpx.HTTPError:
                await asyncio.sleep(.2*(i+1))
    raise HTTPException(503, "Сервис проверки доступа временно недоступен")

async def signed_in(request, user, token):
    from open_webui.utils.auth import decode_token
    claims = decode_token(token)
    kind = "registration" if request.url.path.endswith("/signup") else "login_success"
    await send(user.id, claims, kind, claims["jti"], domain=user.email.split("@")[-1])

async def signed_out(data):
    if data.get("jti"):
        try:
            await send(data["id"], data, "logout", data["jti"])
        except HTTPException:
            pass  # Never prevent local logout. The activity deadline closes abandoned sessions.

async def authorize(request, user, body):
    claims = getattr(request.state, "claims", {}) or {}
    if not claims.get("jti") or claims.get("id") != user.id:
        raise HTTPException(403,"Требуется вход через Open WebUI")
    msg = body.get("user_message") or body.get("parent_message") or next(
        (m for m in reversed(body.get("messages") or []) if m.get("role")=="user"), {})
    text = msg.get("content","")
    if isinstance(text,list):
        text = " ".join(x.get("text","") for x in text if isinstance(x,dict))
    if not isinstance(text,str) or not text.strip():
        raise HTTPException(400,"Введите текст сообщения")
    # Server-generated nonce: client-controlled message IDs cannot bypass counting.
    result = await send(user.id, claims, "message_sent", str(uuid.uuid4()),
                        domain=user.email.split("@")[-1], fingerprint=digest(user.id+":"+" ".join(text.casefold().split())))
    if not result["allowed"]:
        raise HTTPException(403,"Доступ временно ограничен в связи с подозрительной активностью аккаунта")
    request.state.af_ticket = result["ticket"]

async def register_model():
    """Publish only the local teaching model. Preserve existing ACLs on restart."""
    from open_webui.models.models import ModelForm, Models
    from open_webui.models.users import Users
    model_id = "qwen3:1.7b"
    if await Models.get_model_by_id(model_id):
        return
    owner = await Users.get_user_by_email(os.environ["WEBUI_ADMIN_EMAIL"])
    if not owner or owner.role != "admin":
        raise RuntimeError("Missing WebUI bootstrap admin")
    form = ModelForm(id=model_id, name=model_id, meta={}, params={},
                     access_grants=[{"principal_type":"user","principal_id":"*","permission":"read"}])
    await Models.insert_new_model(form, owner.id)
