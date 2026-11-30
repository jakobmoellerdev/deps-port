# deps' homebrew manager moves the urls, sha256 sums and version to each new release (one PR).
class Deps < Formula
  desc "Renovate-style dependency update pull requests from one static binary"
  homepage "https://github.com/open-component-model/deps"
  version "0.19.0"
  license "Apache-2.0"

  on_macos do
    on_arm do
      url "https://github.com/open-component-model/deps/releases/download/v0.19.0/deps_darwin_arm64.tar.xz"
      sha256 "2c196697a0598b2491c0337f96fc31dc9296be1bb288a396b6acc858d7763d67"
    end
    on_intel do
      url "https://github.com/open-component-model/deps/releases/download/v0.19.0/deps_darwin_amd64.tar.xz"
      sha256 "b1918dbc50a8c8952220fc7977b11581ec582ba7757b8292201fd20bd70448fb"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/open-component-model/deps/releases/download/v0.19.0/deps_linux_arm64.tar.xz"
      sha256 "493354df081780aef0aa07a3672bbb2cb6837c3fe19c6d8a67cca9a06b448649"
    end
    on_intel do
      url "https://github.com/open-component-model/deps/releases/download/v0.19.0/deps_linux_amd64.tar.xz"
      sha256 "5e6f9b194cf45314214e1251f49f5c55147cb239e32a8ac7002de00fbe47e8da"
    end
  end

  def install
    bin.install "deps"
    bash_completion.install "completions/deps.bash" => "deps"
    zsh_completion.install "completions/_deps"
    fish_completion.install "completions/deps.fish"
  end

  test do
    assert_equal "v#{version}", shell_output("#{bin}/deps version").strip
  end
end
