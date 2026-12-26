class Nav < Formula
  desc "Terminal file navigator with arrow and Vim keys"
  homepage "https://github.com/TheGentleTurtle/nav"
  url "https://github.com/TheGentleTurtle/nav/archive/refs/tags/v1.5.2.tar.gz"
  sha256 "6262b8a6c5f91236697a3b06f26049fac99a83c716fe88a42d8ac3fb228fbb8c"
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
