# deps' homebrew manager moves the urls, sha256 sums and version to each new release (one PR).
class Deps < Formula
  desc "Renovate-style dependency update pull requests from one static binary"
  homepage "https://github.com/open-component-model/deps"
  version "0.20.0"
  # share/deps/renovate/presets.json is Renovate's built-in presets file (AGPL-3.0-only), which deps
  # reads at run time; the deps binary itself is Apache-2.0.
  license all_of: ["Apache-2.0", "AGPL-3.0-only"]

  on_macos do
    on_arm do
      url "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_darwin_arm64.tar.xz"
      sha256 "c5697112a012db8f62552de24acc13f6b6540f55be7ffdf34dc763699354e97a"
    end
    on_intel do
      url "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_darwin_amd64.tar.xz"
      sha256 "5354b751561d1a0ef15c277c785816a8aa8966f63574cb9cfb6ef6b740b52822"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_linux_arm64.tar.xz"
      sha256 "25a2616df1937de21ad61ebb2a381714d88ea5394f08acb321fda0ceae0bafe9"
    end
    on_intel do
      url "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_linux_amd64.tar.xz"
      sha256 "142c15081afaf3c93f0bba7fb381aac8428db44df04e71e74b62c1d284b1179b"
    end
  end

  def install
    bin.install "deps"
    bash_completion.install "completions/deps.bash" => "deps"
    zsh_completion.install "completions/_deps"
    fish_completion.install "completions/deps.fish"
    # releases up to v0.20.0 have no renovate/; deps then downloads the file it needs
    (pkgshare/"renovate").install Dir["renovate/*"] if File.directory?("renovate")
  end

  test do
    assert_equal "v#{version}", shell_output("#{bin}/deps version").strip
  end
end
