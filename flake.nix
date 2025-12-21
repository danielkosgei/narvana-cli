{
  description = "Narvana CLI development environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            golangci-lint
          ];

          shellHook = ''
            echo ""
            echo "Narvana CLI development environment ready!"
            echo ""
            echo "Run 'make build' to build the CLI"
            echo "Run 'make dev' to run the TUI dashboard"
            echo "Run 'make test' to run all tests"
            echo ""
          '';
        };
      });
}
