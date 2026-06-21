{
  description = "Golang Snippets";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
  };

  outputs =
    { nixpkgs, ... }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs {
        inherit system;
      };
      llvm = pkgs.llvmPackages;
    in
    {
      devShells.${system}.default =
        pkgs.mkShell.override
          {
            stdenv = llvm.libcxxStdenv;
          }
          {
            packages = with pkgs; [
              nixd
              nil
              package-version-server
              cloc
              go
              gopls
            ];

            shellHook = ''
              echo "======== Go DevShell ========"
            '';
          };

    };
}
