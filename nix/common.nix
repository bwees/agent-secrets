{ self }:
{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.services.agent-secrets;
in
{
  options.services.agent-secrets = {
    enable = lib.mkEnableOption "1Password SSH keys for coding agents";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = "the package in this flake";
    };

    sshKeys = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [ ];
      example = [ "op://Developer/<item>/private key" ];
      description = "1Password references of the private keys that agents can sign with but not read.";
    };

    socket = lib.mkOption {
      type = lib.types.str;
      internal = true;
      description = "Path of the SSH agent socket.";
    };

    callers = lib.mkOption {
      type = lib.types.listOf lib.types.attrs;
      internal = true;
      description = "Platform rules that decide which processes can use the socket.";
    };
  };

  config = lib.mkIf cfg.enable {
    environment.etc."agent-secrets/config.json".text = builtins.toJSON {
      inherit (cfg) callers sshKeys;
    };
  };
}
