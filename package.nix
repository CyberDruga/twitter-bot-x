{
  pkgs ? import <nixpkgs> { },
  ...
}:

pkgs.buildGoModule {
  pname = "twitter-bot";
  version = "1.0.0";

  src = ./.;

  doCheck = false;

  vendorHash = "sha256-GhhSp23x6Q0jQkVwlzDwGYexQHw9WrCNH9mwEVvEGRc=";
}
