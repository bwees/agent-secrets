{ self }:
{
  config,
  lib,
  ...
}:

let
  cfg = config.services.agent-secrets;
in
{
  imports = [ (lib.modules.importApply ./common.nix { inherit self; }) ];

  options.services.agent-secrets = {
    allowedServices = lib.mkOption {
      type = lib.types.listOf (lib.types.strMatching "[A-Za-z0-9:_.-]+");
      default = [ ];
      example = [ "t3" ];
      description = "System services whose processes can use the socket. Each one gets `SSH_AUTH_SOCK`.";
    };

    user = lib.mkOption {
      type = lib.types.str;
      description = "The user of the allowed services.";
    };

    tokenFile = lib.mkOption {
      type = lib.types.str;
      description = "File with the 1Password service account token. Only root must have access to it.";
    };
  };

  config = lib.mkIf cfg.enable {
    services.agent-secrets = {
      callers = map (name: { unit = "${name}.service"; }) cfg.allowedServices;
      socket = "/run/agent-secrets/ssh.sock";
    };

    systemd.sockets.agent-secrets = {
      description = "SSH agent for coding agents";
      wantedBy = [ "sockets.target" ];
      listenStreams = [ cfg.socket ];
      socketConfig = {
        FileDescriptorName = "ssh";
        SocketUser = cfg.user;
        SocketMode = "0600";
      };
    };

    systemd.services = lib.mkMerge [
      {
        agent-secrets = {
          description = "1Password SSH keys for coding agents";
          wantedBy = [ "multi-user.target" ];
          requires = [ "agent-secrets.socket" ];
          wants = [ "network-online.target" ];
          after = [
            "agent-secrets.socket"
            "network-online.target"
          ];
          restartTriggers = [ config.environment.etc."agent-secrets/config.json".source ];
          unitConfig.RequiresMountsFor = cfg.tokenFile;
          serviceConfig = {
            ExecStart = "${lib.getExe cfg.package} serve";
            Restart = "always";
            LoadCredential = "token:${cfg.tokenFile}";
            DynamicUser = true;
            CapabilityBoundingSet = "";
            NoNewPrivileges = true;
            PrivateDevices = true;
            ProtectClock = true;
            ProtectControlGroups = true;
            ProtectHome = true;
            ProtectKernelModules = true;
            ProtectKernelTunables = true;
            RestrictAddressFamilies = [
              "AF_INET"
              "AF_INET6"
              "AF_UNIX"
            ];
            RestrictNamespaces = true;
          };
        };
      }
      (lib.genAttrs cfg.allowedServices (_: {
        wants = [ "agent-secrets.socket" ];
        after = [ "agent-secrets.socket" ];
        environment.SSH_AUTH_SOCK = cfg.socket;
      }))
    ];
  };
}
