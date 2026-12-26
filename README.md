# agent-secrets

Gives coding agents SSH keys and 1Password secrets while the 1Password app stays locked. This is a proof of concept for macOS.

- The macOS Keychain holds a 1Password service account token. Only this program can read it without a dialog.
- Agents sign with SSH keys through a socket. They cannot read or change the keys.
- Agents read only the vaults and secrets that you list.
- The daemon answers only processes that an allowed app started. It checks the Apple signature of the top-level parent process.

## Install

```nix
inputs.agent-secrets.url = "github:bwees/agent-secrets";
```

Import `agent-secrets.darwinModules.default`, then set the options:

```nix
services.agent-secrets = {
  enable = true;
  allowedApps = [
    { identifier = "com.t3tools.t3code"; teamId = "ARK85ZXQ4Z"; }
  ];
  sshKeys = [ "op://Developer/<item>/private key" ];
  readableVaults = [ "Agents" ];
};
```

1. Put `Include /etc/agent-secrets/ssh_config` at the top of `~/.ssh/config`.
2. Put `path = /etc/agent-secrets/gitconfig` in an `[include]` section after `[gpg "ssh"]` in the Git configuration.
3. Put the `op` of this module before the 1Password CLI in `PATH`.
4. Set `AGENT_SECRETS=1` in the environment of the agents.
5. Save the token:

```sh
op service-account create "Mac Agents" --vault Developer:read_items --vault Agents:read_items --raw | agent-secrets set-token
```

The log is in `~/.local/state/agent-secrets/agent-secrets.log`.

## Limits

- The daemon trusts the full process tree of an allowed app, including a terminal in that app.
- If malicious code runs as your user, it can start an allowed app through launchd and use the sockets. It cannot copy the token or the SSH keys. To prevent this, run the agents as a different macOS user.
- The build has no Developer ID signature. After each change of the program, macOS asks for permission to read the token.

## Platforms

Each of these packages has one file for each platform. A Linux version needs the three files and a `nix/nixos.nix` that imports `nix/common.nix`.

| Package | macOS | Linux plan |
|---|---|---|
| `internal/activation` | launchd sockets | systemd sockets |
| `internal/caller` | Apple signature of the top-level app | systemd unit of the process |
| `internal/token` | Keychain | systemd credential |
