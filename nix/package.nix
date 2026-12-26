{
  buildGoModule,
  lib,
  rcodesign,
  stdenv,
}:

buildGoModule {
  pname = "agent-secrets";
  version = "0.1.0";
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../cmd
      ../internal
      ../go.mod
      ../go.sum
    ];
  };
  vendorHash = "sha256-fF163tLWDRPejnX4ASaXX/4xw6Ox6KsDzUY94XGsOAQ=";

  ldflags = [
    "-s"
    "-w"
  ];
  # rcodesign cannot sign the layout that strip makes.
  dontStrip = stdenv.hostPlatform.isDarwin;

  # The hardened runtime stops other processes of the same user from reading the memory.
  # It also refuses libraries without an Apple signature, such as libresolv from Nix.
  # The 1Password library compiles WebAssembly at run time, which needs the entitlement.
  nativeBuildInputs = lib.optional stdenv.hostPlatform.isDarwin rcodesign;
  postFixup = lib.optionalString stdenv.hostPlatform.isDarwin ''
    for library in $(otool -L $out/bin/agent-secrets | grep -o '/nix/store/[^ ]*libresolv[^ ]*'); do
      install_name_tool -change "$library" /usr/lib/libresolv.9.dylib $out/bin/agent-secrets
    done
    rcodesign sign --code-signature-flags runtime --binary-identifier dev.bwees.agent-secrets \
      --entitlements-xml-file ${./entitlements.plist} $out/bin/agent-secrets
  '';

  doInstallCheck = true;
  installCheckPhase = ''
    [[ "$($out/bin/agent-secrets 2>&1 || true)" == usage:* ]]
  '';

  meta = {
    license = lib.licenses.mit;
    mainProgram = "agent-secrets";
  };
}
