{
  description = "1Password SSH keys for coding agents, limited to the apps and services you allow";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;
      packages = lib.genAttrs [ "aarch64-darwin" "aarch64-linux" "x86_64-linux" ] (system: {
        default = nixpkgs.legacyPackages.${system}.callPackage ./nix/package.nix { };
      });
      module = path: lib.modules.importApply path { inherit self; };
    in
    {
      inherit packages;
      checks = packages;
      darwinModules.default = module ./nix/darwin.nix;
      nixosModules.default = module ./nix/nixos.nix;
    };
}
