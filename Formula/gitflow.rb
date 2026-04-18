# This is a template Homebrew formula. You don't normally edit it by hand —
# goreleaser auto-generates and commits the real formula to your tap repo on
# release (see the `brews:` section of .goreleaser.yaml).
#
# Keep this file for reference, and for users who want to see what the
# formula looks like before they install.

class Gitflow < Formula
  desc "A friendly git workflow automator"
  homepage "https://github.com/sshnox/gitflow"
  version "0.1.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/sshnox/gitflow/releases/download/v#{version}/gitflow_#{version}_darwin_arm64.tar.gz"
      sha256 "REPLACE_WITH_ARM64_MAC_SHA256"
    end
    on_intel do
      url "https://github.com/sshnox/gitflow/releases/download/v#{version}/gitflow_#{version}_darwin_x86_64.tar.gz"
      sha256 "REPLACE_WITH_AMD64_MAC_SHA256"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/sshnox/gitflow/releases/download/v#{version}/gitflow_#{version}_linux_arm64.tar.gz"
      sha256 "REPLACE_WITH_ARM64_LINUX_SHA256"
    end
    on_intel do
      url "https://github.com/sshnox/gitflow/releases/download/v#{version}/gitflow_#{version}_linux_x86_64.tar.gz"
      sha256 "REPLACE_WITH_AMD64_LINUX_SHA256"
    end
  end

  def install
    bin.install "gitflow"
  end

  test do
    assert_match "gitflow", shell_output("#{bin}/gitflow --version")
  end
end
