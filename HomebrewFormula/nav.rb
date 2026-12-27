class Nav < Formula
  desc "Terminal file navigator with arrow and Vim keys"
  homepage "https://github.com/TheGentleTurtle/nav"
  url "https://github.com/TheGentleTurtle/nav/archive/refs/tags/v1.5.6.tar.gz"
  sha256 "beb386524e7d10ac50f2df1fa09b4c4640a68f6c69638728c9210a123a28543a"
  license "CC-BY-NC-4.0"

  depends_on "go" => :build

  def install
    system Formula["go"].opt_bin/"go", "build", *std_go_args
  end

  test do
    assert_match "nav v#{version}", shell_output("#{bin}/nav --version 2>&1")
    assert_match "--guide", shell_output("#{bin}/nav --help 2>&1")
  end
end
