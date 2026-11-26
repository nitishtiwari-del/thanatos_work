
{ pkgs, lib, config, inputs, ... }:

let
  system = pkgs.stdenv.system;
  git-hooks = inputs.git-hooks.packages.${system}.git-hooks;
in {
  name = "bump-my-version";

  cachix.enable = false;

  # Languages to include in the environment
  languages = {
    javascript = {
      enable = true;
      package = pkgs.nodejs_22;
    };
  };

  # Define global environment variables. Private environment variables should reside in '.envrc.private'
  env = {
    NODE_ENV = "development";
  };

  # https://devenv.sh/packages/
  packages = with pkgs; [
    bashInteractive
    just
    git
    docker
    fish
    pre-commit
    nodejs_22
  ];

  # Commands which run when the shell is started
  enterShell = ''
    # Check the toolchain
    just ready

    # Own the local directory
    just own

    # Install the pre-commit hooks
    pre-commit install

    # Run the fish shell instead of bash
    fish

    # When the command 'exit' is run to exit the fish shell, then the bash shell is run, so exit that
    exit
  '';

  # See full reference at https://devenv.sh/reference/options/
}
