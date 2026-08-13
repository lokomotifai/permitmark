# Local unpublished metadata draft. The .invalid URLs and zero digests are
# deliberate non-installable placeholders until Checkpoint C authorizes real
# release coordinates and checksums.
class PermitMark < Formula
  desc "Local governed secret access with verifiable evidence"
  homepage "https://example.invalid/lokomotifai/permitmark"
  version "0.1.0-preview.0"
  license "Apache-2.0"

  on_arm do
    url "https://example.invalid/lokomotifai/permitmark/releases/download/v0.1.0-preview.0/permitmark_0.1.0-preview.0_darwin_arm64.tar.gz"
    sha256 "0000000000000000000000000000000000000000000000000000000000000000"
  end

  on_intel do
    url "https://example.invalid/lokomotifai/permitmark/releases/download/v0.1.0-preview.0/permitmark_0.1.0-preview.0_darwin_amd64.tar.gz"
    sha256 "0000000000000000000000000000000000000000000000000000000000000000"
  end

  def install
    odie "unpublished PermitMark preview metadata cannot install"
  end

  test do
    assert false, "unpublished PermitMark preview metadata cannot test an install"
  end
end
