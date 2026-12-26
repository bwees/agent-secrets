# agent-secrets

Gives coding agents 1Password SSH keys without an unlock, on macOS and NixOS. The keys also sign Git commits.

- A 1Password service account token gets the keys. The daemon keeps them in memory.
- Agents sign through an SSH agent socket. They cannot read, add, or remove keys.
- The daemon answers only processes that an allowed app or service started.

## macOS

```nix
inputs.agent-secrets.url = "github:bwees/agent-secrets";
```

Import `agent-secrets.darwinModules.default`, then set the options:

```nix
services.agent-secrets = {
  enable = true;
  sshKeys = [ "op://Developer/<item>/private key" ];
  allowedApps = [
    { identifier = "com.t3tools.t3code"; teamId = "ARK85ZXQ4Z"; }
  ];
};
```

1. Put `Include /etc/agent-secrets/ssh_config` at the top of `~/.ssh/config`.
2. Put `path = /etc/agent-secrets/gitconfig` in an `[include]` section after `[gpg "ssh"]` in the Git configuration.
3. Set `AGENT_SECRETS=1` in the environment of the agents. The variable selects the socket. It does not give access.
4. Save the token in the Keychain:

```sh
op service-account create "Mac Agents" --vault Developer:read_items --raw | agent-secrets set-token
```

The daemon checks the Apple signature of the top-level parent process. The log is `~/.local/state/agent-secrets/agent-secrets.log`.

## NixOS

Import `agent-secrets.nixosModules.default`, then set the options:

```nix
services.agent-secrets = {
  enable = true;
  sshKeys = [ "op://Developer/<item>/private key" ];
  allowedServices = [ "t3" ];
  user = "bwees";
  tokenFile = "/run/op-token/token";
};
```

The daemon checks the systemd service of the calling process. It runs as its own user and gets the token as a systemd credential.

## Limits

- The daemon trusts all processes of an allowed app or service, including a terminal in that app.
- macOS: if malicious code runs as your user, it can start an allowed app through launchd and use the socket. It cannot copy the token or the keys.
- macOS: the build has no Developer ID signature. After each change of the program, macOS asks for permission to read the token.
- NixOS: a user with `sudo` or `docker` access can become root and get the token and the keys.
