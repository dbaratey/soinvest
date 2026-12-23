#!/usr/bin/env python3
"""Check Git-tracked publication contents without printing secret values."""

import argparse
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FORBIDDEN_ROOTS = (
    'backend/data/', 'backend/bin/', 'lots/', 'output/', 'tmp/',
    'frontend/node_modules/', 'frontend/dist/', '.deploy-build/',
)
AGENT_DIRECTORIES = {
    '.agent', '.agents', '.codex', '.claude', '.gemini', '.cursor',
    '.windsurf', '.cline', '.continue', '.roo', '.copilot', '.opencode',
}
AGENT_NAMES = re.compile(
    r'^(?:agents.*|agent|claude.*|gemini.*|skills?|copilot)\.md$'
    r'|^\.(?:cursorrules|cursorignore|cursorindexingignore|windsurfrules|clinerules)$'
    r'|^\.aider', re.IGNORECASE,
)
SECRET_PATTERNS = {
    'private key': re.compile(rb'-----BEGIN (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----'),
    'GitHub token': re.compile(rb'\b(?:gh[pousr]_[A-Za-z0-9_]{20,}|github_pat_[A-Za-z0-9_]{20,})\b'),
    'AWS access key': re.compile(rb'\b(?:AKIA|ASIA)[A-Z0-9]{16}\b'),
    'service token': re.compile(rb'\b(?:sk-[A-Za-z0-9_-]{20,}|xox[baprs]-[A-Za-z0-9-]{15,})\b'),
}

def is_agent_file(path):
    parts = path.parts
    return (
        bool(AGENT_NAMES.search(path.name))
        or any(part.lower() in AGENT_DIRECTORIES or part.lower().startswith('.aider') or part.lower() == '.clinerules' for part in parts)
        or (len(parts) > 1 and parts[0] == '.github' and (
            parts[1] in {'instructions', 'agents', 'prompts', 'skills'}
            or parts[1] == 'copilot-instructions.md'
        ))
    )

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--history', action='store_true', help='also reject agent files anywhere in reachable Git history')
    args = parser.parse_args()
    raw = subprocess.check_output(['git', 'ls-files', '--cached', '-z'], cwd=ROOT)
    paths = [Path(p.decode()) for p in raw.split(b'\0') if p]
    problems = []
    for path in paths:
        name = path.as_posix()
        env_file = path.name == '.env' or path.name.startswith('.env.') or path.name.startswith('deploy.env')
        if (is_agent_file(path)
                or name.startswith(FORBIDDEN_ROOTS)
                or (env_file and not path.name.endswith('.example'))
                or path.suffix in {'.pdf', '.mhtml', '.pem', '.key', '.dump', '.backup', '.code-workspace'}
                or any(part in {'.idea', '.vscode'} for part in path.parts)):
            problems.append(f'{name}: local/private file must not be tracked')
            continue
        # Scan the exact indexed blob, including deletions or unstaged local edits.
        data = subprocess.check_output(['git', 'show', ':' + name], cwd=ROOT)
        if len(data) > 10 * 1024 * 1024:
            problems.append(f'{name}: unexpected file larger than 10 MiB')
        for label, pattern in SECRET_PATTERNS.items():
            for match in pattern.finditer(data):
                line = data.count(b'\n', 0, match.start()) + 1
                problems.append(f'{name}:{line}: possible {label}; value omitted')
    if args.history:
        # A clean final tree is insufficient if an earlier commit contained agent files.
        commits = subprocess.check_output(['git', 'rev-list', '--all'], cwd=ROOT, text=True).splitlines()
        for commit in commits:
            tree = subprocess.check_output(['git', 'ls-tree', '-r', '--name-only', '-z', commit], cwd=ROOT)
            for entry in tree.split(b'\0'):
                if entry and is_agent_file(Path(entry.decode())):
                    problems.append(f'{entry.decode()} (commit {commit[:12]}): agent file in Git history')
    if problems:
        print('\n'.join(problems), file=sys.stderr)
        return 1
    print(f'Publication check passed: {len(paths)} tracked files; no excluded files or recognized secret patterns.')
    if args.history:
        print(f'History check passed: {len(commits)} commits; no agent files.')
    return 0

if __name__ == '__main__':
    sys.exit(main())
