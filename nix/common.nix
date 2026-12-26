{ self }:
{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.services.agent-secrets;

  op = pkgs.writeShellScriptBin "op" ''
    denied=3
    if [ -n "$AGENT_SECRETS" ] && [ -S ${cfg.sockets.read} ] && [ "$#" -eq 2 ] && [ "$1" = read ]; then
      ${lib.getExe cfg.package} read ${cfg.sockets.read} "$2"
      status=$?
      [ "$status" -eq "$denied" ] || exit "$status"
    fi
    exec ${lib.escapeShellArg cfg.fallback.op} "$@"
  '';

  sshSign = pkgs.writeShellScript "agent-secrets-ssh-sign" ''
    if [ -n "$AGENT_SECRETS" ] && [ -S ${cfg.sockets.ssh} ]; then
      SSH_AUTH_SOCK=${cfg.sockets.ssh} exec ${lib.getExe' pkgs.openssh "ssh-keygen"} "$@"
    fi
    exec ${lib.escapeShellArg cfg.fallback.sshSign} "$@"
  '';
in
{
  options.services.agent-secrets = {
    enable = lib.mkEnableOption "SSH keys and 1Password secrets for coding agents";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = "the package in this flake";
    };

    sshKeys = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [ ];
      description = "1Password references of the private keys that agents can sign with but not read.";
    };

    readableVaults = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [ ];
      description = "Vaults that agents can read in full. Do not add the vault that holds the SSH keys.";
    };

    readableSecrets = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [ ];
      description = "Single 1Password references that agents can read from other vaults.";
    };

    fallback = {
      op = lib.mkOption {
        type = lib.types.str;
        description = "The `op` that runs for everything the daemon does not answer.";
      };
      sshSign = lib.mkOption {
        type = lib.types.str;
        description = "The Git signature program outside agents.";
      };
    };

    sockets = {
      ssh = lib.mkOption { type = lib.types.str; };
      read = lib.mkOption { type = lib.types.str; };
    };

    callers = lib.mkOption {
      type = lib.types.listOf lib.types.attrs;
      internal = true;
      description = "Platform rules that decide which processes can use the sockets.";
    };
  };

  config = lib.mkIf cfg.enable {
    environment.etc = {
      "agent-secrets/config.json".text = builtins.toJSON {
        inherit (cfg) callers sshKeys;
        readable = {
          vaults = cfg.readableVaults;
          references = cfg.readableSecrets;
        };
      };
      "agent-secrets/ssh_config".text = ''
        Match exec "test -n \"$AGENT_SECRETS\" -a -S ${cfg.sockets.ssh}"
          IdentityAgent ${cfg.sockets.ssh}
      '';
      "agent-secrets/gitconfig".text = ''
        [gpg "ssh"]
          program = ${sshSign}
      '';
    };

    environment.systemPackages = [
      cfg.package
      op
    ];
  };
}
