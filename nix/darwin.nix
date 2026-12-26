{ self }:
{
  config,
  lib,
  ...
}:

let
  cfg = config.services.agent-secrets;
  user = config.system.primaryUser;
  home = config.users.users.${user}.home;
  stateDir = "${home}/.local/state/agent-secrets";
  ownerOnlyMode = 384; # 0600, because property lists have no octal

  socket = path: {
    SockPathName = path;
    SockPathMode = ownerOnlyMode;
  };
in
{
  imports = [ (lib.modules.importApply ./common.nix { inherit self; }) ];

  options.services.agent-secrets.allowedApps = lib.mkOption {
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
    description = "Apps whose child processes can use the sockets. `codesign -dv <app>` shows both values.";
  };

  config = lib.mkIf cfg.enable {
    services.agent-secrets = {
      callers = cfg.allowedApps;
      sockets = {
        ssh = "${stateDir}/ssh.sock";
        read = "${stateDir}/read.sock";
      };
      fallback = {
        op = lib.mkDefault "/opt/homebrew/bin/op";
        sshSign = lib.mkDefault "/Applications/1Password.app/Contents/MacOS/op-ssh-sign";
      };
    };

    system.activationScripts.extraActivation.text = ''
      sudo --user=${user} -- mkdir -p -m 0700 ${stateDir}
    '';

    launchd.user.agents.agent-secrets.serviceConfig = {
      ProgramArguments = [
        (lib.getExe cfg.package)
        "serve"
      ];
      RunAtLoad = true;
      KeepAlive = true;
      StandardErrorPath = "${stateDir}/agent-secrets.log";
      Sockets = {
        ssh = socket cfg.sockets.ssh;
        read = socket cfg.sockets.read;
      };
    };
  };
}
