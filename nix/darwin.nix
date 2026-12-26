{ self }:
{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.services.agent-secrets;
  user = config.system.primaryUser;
  home = config.users.users.${user}.home;
  stateDir = "${home}/.local/state/agent-secrets";
  ownerOnlyMode = 384; # 0600, because property lists have no octal

  sshSign = pkgs.writeShellScript "agent-secrets-ssh-sign" ''
    if [ -n "$AGENT_SECRETS" ] && [ -S ${cfg.socket} ]; then
      SSH_AUTH_SOCK=${cfg.socket} exec ${lib.getExe' pkgs.openssh "ssh-keygen"} "$@"
    fi
    exec ${lib.escapeShellArg cfg.fallbackSshSign} "$@"
  '';
in
{
  imports = [ (lib.modules.importApply ./common.nix { inherit self; }) ];

  options.services.agent-secrets = {
    allowedApps = lib.mkOption {
      type = lib.types.listOf (
        lib.types.submodule {
          options = {
            identifier = lib.mkOption { type = lib.types.strMatching "[A-Za-z0-9.-]+"; };
            teamId = lib.mkOption { type = lib.types.strMatching "[A-Z0-9]{10}"; };
          };
        }
      );
      default = [ ];
      example = [
        {
          identifier = "com.t3tools.t3code";
          teamId = "ARK85ZXQ4Z";
        }
      ];
      description = "Apps whose child processes can use the socket. `codesign -dv <app>` shows both values.";
    };

    fallbackSshSign = lib.mkOption {
      type = lib.types.str;
      default = "/Applications/1Password.app/Contents/MacOS/op-ssh-sign";
      description = "The Git signature program outside agents.";
    };
  };

  config = lib.mkIf cfg.enable {
    services.agent-secrets = {
      callers = cfg.allowedApps;
      socket = "${stateDir}/ssh.sock";
    };

    environment.etc = {
      "agent-secrets/ssh_config".text = ''
        Match exec "test -n \"$AGENT_SECRETS\" -a -S ${cfg.socket}"
          IdentityAgent ${cfg.socket}
      '';
      "agent-secrets/gitconfig".text = ''
        [gpg "ssh"]
          program = ${sshSign}
      '';
    };

    environment.systemPackages = [ cfg.package ];

    system.activationScripts.extraActivation.text = ''
      sudo --user=${user} -- mkdir -p -m 0700 ${stateDir}
    '';

    launchd.user.agents.agent-secrets.serviceConfig = {
      ProgramArguments = [
        (lib.getExe cfg.package)
        "serve"
      ];
      # launchd restarts the program only when this property list changes.
      EnvironmentVariables.CONFIG_HASH =
        builtins.hashString "sha256"
          config.environment.etc."agent-secrets/config.json".text;
      RunAtLoad = true;
      KeepAlive = true;
      StandardErrorPath = "${stateDir}/agent-secrets.log";
      Sockets.ssh = {
        SockPathName = cfg.socket;
        SockPathMode = ownerOnlyMode;
      };
    };
  };
}
