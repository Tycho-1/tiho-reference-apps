"""Input and output shared by the hooks. Claude Code and Cursor send slightly different JSON."""
import json
import sys


def read_payload():
    try:
        payload = json.load(sys.stdin)
    except json.JSONDecodeError:
        payload = None
    if not isinstance(payload, dict):
        print("Blocked: can't read the hook input", file=sys.stderr)
        sys.exit(2)
    return payload


def tool_input(payload):
    value = payload.get("tool_input")
    return value if isinstance(value, dict) else {}


def reply(payload, decision, reason=""):
    """decision is allow, ask, or deny."""
    if payload.get("hook_event_name") == "PreToolUse":  # Claude Code
        # No output on allow, so the normal permission prompts still apply.
        if decision != "allow":
            print(json.dumps({"hookSpecificOutput": {
                "hookEventName": "PreToolUse",
                "permissionDecision": decision,
                "permissionDecisionReason": reason,
            }}))
    else:  # Cursor
        body = {"permission": decision}
        if reason:
            body.update(user_message=reason, agent_message=reason)
        print(json.dumps(body))
    sys.exit(0)
