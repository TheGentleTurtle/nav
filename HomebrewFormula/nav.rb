class Nav < Formula
  desc "Terminal file navigator with arrow and Vim keys"
  homepage "https://github.com/TheGentleTurtle/nav"
  url "https://github.com/TheGentleTurtle/nav/archive/refs/tags/v1.4.2.tar.gz"
  sha256 "61df4edfc504b0b58267e131340fc783203fcc53b284c038b65e1250d8dda021"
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
