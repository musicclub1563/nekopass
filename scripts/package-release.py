#!/usr/bin/env python3
"""Assemble release assets from prebuilt binaries and web output.

This mirrors scripts/package-panel.ps1 and scripts/package-agent.ps1 for
POSIX build hosts, so the CNB pipeline can publish the same eight files as
GitHub Releases. Run it from the repository root.
"""
import argparse
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE_BASE = 'https://github.com/musicclub1563/nekopass/releases/download'
SOURCE_LATEST = 'https://github.com/musicclub1563/nekopass/releases/latest/download'
VERSION_SHAPE = re.compile(r'v[0-9][0-9A-Za-z._-]{0,63}')
PANEL_DEFAULT = re.compile(r"RELEASE_VERSION='(v[0-9][^']*)'")
AGENT_DEFAULT = re.compile(r"VERSION='(v[0-9][^']*)'")

ROOT_ASSETS = ('install-panel.sh', 'install-agent.sh', 'nekopassctl.sh', 'nekopass-update.py')
RELEASE_ASSETS = (
    'nekopass-panel-linux-amd64.tar.gz',
    'nekopass-panel-linux-arm64.tar.gz',
    'nekopass-agent-linux-amd64',
    'nekopass-agent-linux-arm64',
)


def read(path):
    return path.read_text(encoding='utf-8').replace('\r\n', '\n')


def payload(function, marker, body):
    return f"{function}() {{\ncat <<'{marker}'\n" + body.rstrip('\n') + f"\n{marker}\n}}\n"


def latest_base(base):
    """Newest-release directory; GitHub and CNB both use releases/latest/download."""
    suffix = '/releases/download'
    return base[:-len(suffix)] + '/releases/latest/download' if base.endswith(suffix) else base


def build_installer(source, default, manager, updater, version, base):
    match = default.search(source)
    if not match:
        raise SystemExit('cannot determine the packaged default version')
    text = source.replace('# PACKAGED_MANAGER', manager).replace('# PACKAGED_UPDATER', updater)
    # The default version literal also appears in usage text; replace it everywhere
    # like the PowerShell packagers do, so the shipped help matches the release.
    text = text.replace(match.group(1), version)
    if base != SOURCE_BASE:
        text = text.replace(SOURCE_LATEST, latest_base(base)).replace(SOURCE_BASE, base)
    return text


def require_elf(path):
    with path.open('rb') as handle:
        if handle.read(4) != b'\x7fELF':
            raise SystemExit(f'{path.name} must be a Linux executable')


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--version', required=True)
    p.add_argument('--binaries', type=pathlib.Path, required=True)
    p.add_argument('--web', type=pathlib.Path, required=True)
    p.add_argument('--output', type=pathlib.Path, required=True)
    p.add_argument('--download-base', default=SOURCE_BASE)
    a = p.parse_args()

    if not VERSION_SHAPE.fullmatch(a.version) or '..' in a.version:
        raise SystemExit('invalid version: ' + a.version)
    base = a.download_base.rstrip('/')
    if not base.startswith('https://') or "'" in base or '\n' in base:
        raise SystemExit('download base must be an HTTPS directory URL')
    repo = pathlib.Path(__file__).resolve().parents[1]
    out = a.output.resolve()
    if not out.is_relative_to(repo / 'dist'):
        raise SystemExit('output must stay in dist')
    if not (a.web / 'pages').is_dir() or not (a.web / 'assets').is_dir():
        raise SystemExit('build the frontend first')

    manager = payload('write_manager_payload', 'NEKOPASS_MANAGER_PAYLOAD', read(repo / 'scripts/nekopassctl.sh'))
    updater = payload('write_updater_payload', 'NEKOPASS_UPDATER_PAYLOAD', read(repo / 'scripts/nekopass-update.py'))
    releases = out / 'releases' / a.version
    releases.mkdir(parents=True, exist_ok=True)

    for name, default in (('install-panel.sh', PANEL_DEFAULT), ('install-agent.sh', AGENT_DEFAULT)):
        text = build_installer(read(repo / 'scripts' / name), default, manager, updater, a.version, base)
        (out / name).write_text(text, encoding='utf-8', newline='\n')
    shutil.copyfile(repo / 'scripts/nekopassctl.sh', out / 'nekopassctl.sh')
    shutil.copyfile(repo / 'scripts/nekopass-update.py', out / 'nekopass-update.py')

    for arch in ('amd64', 'arm64'):
        binary = (a.binaries / f'panel-{arch}').resolve()
        require_elf(binary)
        subprocess.run(
            [sys.executable, 'scripts/package-panel.py', '--binary', str(binary), '--web', str(a.web),
             '--manager', 'scripts/nekopassctl.sh', '--output', str(releases / f'nekopass-panel-linux-{arch}.tar.gz')],
            check=True, cwd=repo)
        agent = (a.binaries / f'agent-{arch}').resolve()
        require_elf(agent)
        shutil.copyfile(agent, releases / f'nekopass-agent-linux-{arch}')

    missing = [n for n in ROOT_ASSETS if not (out / n).is_file()]
    missing += [n for n in RELEASE_ASSETS if not (releases / n).is_file()]
    if missing:
        raise SystemExit('missing release assets: ' + ', '.join(missing))
    print('Release assets ready:', out)


if __name__ == '__main__':
    main()
