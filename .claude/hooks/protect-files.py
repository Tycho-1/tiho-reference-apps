#!/usr/bin/env python3
"""Keep agents out of local secrets, and stop hand edits of files that Composer writes."""
import os

from hooklib import read_payload, reply, tool_input

payload = read_payload()
data = tool_input(payload)
path = payload.get("file_path") or data.get("file_path") or data.get("path") or ""
path = path.replace("\\", "/")
name = os.path.basename(path)

# Cursor has its own event for reads. Claude Code uses one event and names the tool.
reading = payload.get("hook_event_name") == "beforeReadFile" or payload.get("tool_name") == "Read"

secret = (
    name in {"values.local.yaml", "auth.json", "kubeconfig", "id_rsa"}
    or (name.startswith(".env") and name != ".env.example")
    or name.endswith((".pem", ".key", ".kubeconfig"))
)

if secret:
    reply(payload, "deny", f"{name} holds local secrets. Use .env.example or values.yaml instead.")
if not reading and name == "composer.lock":
    reply(payload, "deny", "Composer writes composer.lock. Run composer require or composer update.")
if not reading and "/vendor/" in f"/{path}":
    reply(payload, "deny", "vendor/ is installed by Composer. Changes there are lost.")
reply(payload, "allow")
