#!/usr/bin/env python3
"""Stop force-pushes to main. Ask before a command that publishes, or deletes cluster or database data."""
import re
import shlex

from hooklib import read_payload, reply, tool_input

ASK = [
    (r"\bkubectl\b.*\sdelete\b", "This deletes objects from a cluster."),
    (r"\bhelm\b.*\s(uninstall|delete)\b", "This removes a Helm release."),
    (r"\bkind\s+delete\b", "This deletes a Kind cluster."),
    (r"\bdocker[ -]compose\b.*\sdown\b.*\s(-v|--volumes)\b", "This deletes the Compose database volume."),
    (r"\bdocker\s+(volume\s+(rm|prune)|system\s+prune)\b", "This deletes Docker data."),
    (r"\bartisan\s+(migrate:(fresh|refresh|reset)|db:wipe)\b", "This drops the tables of the connected database."),
]


def git_push_args(segment):
    """The arguments after `git push`, or None when the segment is something else."""
    try:
        words = shlex.split(segment)
    except ValueError:
        words = segment.split()
    while words and (words[0] == "sudo" or re.match(r"\w+=", words[0])):
        words.pop(0)
    if not words or words.pop(0) != "git":
        return None
    while words and words[0].startswith("-"):
        words = words[2:] if words[0] in ("-C", "-c") else words[1:]
    return words[1:] if words and words[0] == "push" else None


def check(segment):
    args = git_push_args(segment)
    if args is not None:
        refs = [a for a in args if not a.startswith("-")]
        force = any(a.startswith("--force") or re.match(r"-[a-zA-Z]*f", a) for a in args)
        if force or any(r.startswith("+") for r in refs):
            if any(re.search(r"(^|[+:/])(main|master)$", r) for r in refs):
                return "deny", "Force-push to main is not allowed in this repo."
            return "ask", "This is a force-push."
        if "--tags" in args or "--follow-tags" in args or any(re.search(r"/v\d", r) for r in refs):
            return "ask", "A release tag publishes an image version to GHCR."
        return None
    for pattern, reason in ASK:
        if re.search(pattern, segment):
            return "ask", reason
    return None


payload = read_payload()
command = payload.get("command") or tool_input(payload).get("command") or ""
command = command.replace("\\\n", " ")
found = [r for r in map(check, (s.strip() for s in re.split(r"[;&|\n]+", command))) if r]
found.sort(key=lambda result: result[0] != "deny")
reply(payload, *(found[0] if found else ("allow",)))
