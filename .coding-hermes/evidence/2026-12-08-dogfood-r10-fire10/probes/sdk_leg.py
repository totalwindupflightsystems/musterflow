#!/usr/bin/env python3
"""Official-SDK grading leg: mcp	streamable_http_client vs MusterFlow /mcp."""
import asyncio
import json
import os

from mcp.client.streamable_http import streamable_http_client
from mcp.client.session import ClientSession

URL = "http://127.0.0.1:20100/mcp"
OUT = os.path.join(os.path.dirname(__file__), "sdk_leg.jsonl")


def rec(obj):
    with open(OUT, "a") as f:
        f.write(json.dumps(obj, default=repr) + "\n")
    print(json.dumps(obj, default=repr)[:400])


async def main():
    async with streamable_http_client(URL) as (read, write):
        async with ClientSession(read, write) as s:
            init = await s.initialize()
            rec({"step": "initialize", "protocol": getattr(init, "protocol_version", getattr(init, "protocolVersion", None)),
                 "server_name": getattr(getattr(init, "server_info", None), "name", None)})
            tools = await s.list_tools()
            names = sorted(t.name for t in tools.tools)
            rec({"step": "list_tools", "count": len(names), "names": names})
            # headline workflow: echo read over MCP
            res = await s.call_tool("df-probe-a__getEcho", {})
            body = res.content[0].text if res.content else ""
            rec({"step": "call_tool.echo", "is_error": res.is_error, "text": body[:200]})
            # gated endpoint, auth argument (schema-less pass-through)
            res2 = await s.call_tool("df-probe-a__getSecure", {"auth": "df-probe-a"})
            body2 = res2.content[0].text if res2.content else ""
            rec({"step": "call_tool.secure", "is_error": res2.is_error, "text": body2[:300]})
            # unknown tool
            try:
                res3 = await s.call_tool("no-such-tool-z", {})
                tb = res3.content[0].text if res2.content else ""
                rec({"step": "call_tool.unknown", "is_error": res3.is_error, "text": str(tb)[:200]})
            except Exception as e:
                rec({"step": "call_tool.unknown", "exception": repr(e)[:200]})

asyncio.run(main())
