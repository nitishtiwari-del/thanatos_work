{
  inputs = {

    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";

    gitignore = {
      url = "github:hercules-ci/gitignore.nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };

  };

  outputs =
    { self
    , nixpkgs
    , gitignore
    }:
    let
      inherit (gitignore.lib) gitignoreSource;

      supportedSystems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
      nixpkgsFor = forAllSystems (system:
        import nixpkgs {
          inherit system;
          overlays = [ self.overlay ];
        });

    in
    {

      overlay = final: prev: {

        eva = with final;
          let
            packageMeta = lib.importJSON ./package.json;
          in
          stdenv.mkDerivation {
            pname = packageMeta.name;
            inherit (packageMeta) version;

            src = gitignoreSource ./.;

            nativeBuildInputs = [ makeWrapper ];
            buildInputs = [ nodejs ];

            dontConfigure = true;
            dontBuild = true;

            doCheck = true;
            checkPhase = ''
              runHook preCheck
              ${nodejs}/bin/node --test
              runHook postCheck
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p $out/bin $out/libexec/eva
              cp -r package.json bin src $out/libexec/eva/
              makeWrapper ${nodejs}/bin/node $out/bin/eva \
                --add-flags $out/libexec/eva/bin/eva.js
              runHook postInstall
            '';

            meta = with lib; {
              inherit (packageMeta) description homepage;
              license = licenses.mit;
              mainProgram = "eva";
              platforms = platforms.unix;
            };
          };

      };

      packages = forAllSystems (system: {
        inherit (nixpkgsFor."${system}") eva;
        default = nixpkgsFor."${system}".eva;
      });

      defaultPackage =
        forAllSystems (system: self.packages."${system}".eva);

      devShell = forAllSystems (system:
        let
          pkgs = nixpkgsFor."${system}";
        in
        pkgs.mkShell {
          nativeBuildInputs = [
            pkgs.nodejs
          ];
        });

    };
}
