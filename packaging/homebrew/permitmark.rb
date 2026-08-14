cask "permitmark" do
  version "0.1.0-preview.0"
  sha256 "2a011b2dae773cc38e86f48e177556eac575b5aca1ada4baa1b30b3a5a34bdf6"

  url "https://github.com/lokomotifai/permitmark/releases/download/v#{version}/permitmark_#{version}_darwin_arm64.tar.gz"
  name "PermitMark"
  desc "Local governed secret access with verifiable evidence"
  homepage "https://github.com/lokomotifai/permitmark"

  depends_on arch: :arm64

  binary "permitmark"

  caveats <<~EOS
    PermitMark #{version} is a macOS arm64 technical preview, not a stable
    release. The independent penetration test is temporarily deferred; use
    synthetic or non-critical workloads and review the release notes before use.
  EOS
end
