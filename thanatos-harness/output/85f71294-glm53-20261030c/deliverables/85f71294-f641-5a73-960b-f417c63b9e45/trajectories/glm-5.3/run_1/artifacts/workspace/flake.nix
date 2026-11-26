{
  inputs = {

    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";

  };

  outputs =
    { self
    , nixpkgs
    }:
    let
      supportedSystems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
      nixpkgsFor = forAllSystems (system: import nixpkgs {
        inherit system;
      });
    in
    {

      packages = forAllSystems (system: {
        eva = with nixpkgsFor."${system}";
          stdenv.mkDerivation {
            pname = "eva";
            version = "0.3.1";

            src = ./.;

            nativeBuildInputs = [ makeWrapper ];

            installPhase = ''
              runHook preInstall

              mkdir -p $out/lib/eva/bin $out/lib/eva/src $out/bin
              cp -r src/. $out/lib/eva/src/
              cp bin/eva.js $out/lib/eva/bin/eva.js
              makeWrapper ${nodejs}/bin/node $out/bin/eva \
                --add-flags "$out/lib/eva/bin/eva.js"

              runHook postInstall
            '';

            meta = with lib; {
              description = "Calculator REPL similar to bc(1)";
              homepage = "https://github.com/nerdypepper/eva";
              license = licenses.mit;
            };
          };

        default = self.packages."${system}".eva;
      });

      defaultPackage = forAllSystems (system: self.packages."${system}".eva);

      devShell = forAllSystems (system:
        let pkgs = nixpkgsFor."${system}";
        in
        pkgs.mkShell {
          packages = [
            pkgs.nodejs
          ];
        });

    };
}
