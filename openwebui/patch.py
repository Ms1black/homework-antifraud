"""Apply only to the pinned release. Fail the build on upstream changes."""
from pathlib import Path

def insert(file, needle, code):
    path = Path("open_webui", file + ".py")
    src = path.read_text()
    assert src.count(needle) == 1, needle
    src = src.replace(needle, needle + "\n" + code)
    compile(src, str(path), "exec")
    path.write_text(src)

insert("utils/auth", "        EVENTS.AUTH_LOGGED_IN,\n        actor=user,\n        subject_id=user.id,\n        subject_type='user',\n        source=source,\n        data={'auth_method': source},\n    )", """    from integration import signed_in
    await signed_in(request, user, token)""")
insert("routers/auths", "        data = decode_token(token)\n        if data and data.get('id'):", """            from integration import signed_out
            await signed_out(request, data)""")
insert("main", """async def chat_completion(
    request: Request,
    form_data: dict,
    user=Depends(get_verified_user),
):""", """    from integration import authorize
    await authorize(request, user, form_data)""")
insert("routers/ollama", "        headers, cookies = await get_headers_and_cookies(request, url, key, api_config, metadata, user=user)", """        headers['X-AF-Ticket'] = getattr(request.state, 'af_ticket', '') if request else ''""")
# The upstream bootstrap turns registration off even when the demo requests it.
path = Path("open_webui/main.py")
source = path.read_text()
needle = "await Config.upsert({'ui.enable_signup': False})"
assert source.count(needle) == 1
path.write_text(source.replace(needle, "await Config.upsert({'ui.enable_signup': True})"))

# Keep CPU generation short and avoid returning reasoning traces.
path = Path("open_webui/routers/ollama.py")
source = path.read_text()
needle = "    return await send_request(\n        f'{url}/api/chat',"
assert source.count(needle) == 1
path.write_text(source.replace(needle, """    payload['think'] = False
    payload.setdefault('options', {})['num_predict'] = 256
    payload['options']['num_ctx'] = 2048
""" + needle))

insert("main", "            await Config.upsert({'ui.enable_signup': True})", """
        from integration import register_model
        await register_model()""")
