class Nav < Formula
  desc "Terminal file navigator with arrow and Vim keys"
  homepage "https://github.com/TheGentleTurtle/nav"
  url "https://github.com/TheGentleTurtle/nav/archive/refs/tags/v1.5.0.tar.gz"
  sha256 "9a57a2bf7194476d8da2b222f9aab55a0b361ca4160f5f206d22d66d277fe952"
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
