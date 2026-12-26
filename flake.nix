{
  description = "SSH keys and 1Password secrets for coding agents, limited to the apps you allow";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { self, nixpkgs }:
    let
      system = "aarch64-darwin";
      package = nixpkgs.legacyPackages.${system}.callPackage ./nix/package.nix { };
    in
    {
      packages.${system}.default = package;
      checks.${system}.default = package;
      darwinModules.default = nixpkgs.lib.modules.importApply ./nix/darwin.nix { inherit self; };
    };
}
