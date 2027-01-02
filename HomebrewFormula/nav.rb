class Nav < Formula
  desc "Terminal file navigator with arrow and Vim keys"
  homepage "https://github.com/TheGentleTurtle/nav"
  url "https://github.com/TheGentleTurtle/nav/archive/refs/tags/v1.7.1.tar.gz"
  sha256 "cb3529951ccc5eac14ae0cffdd807739c192751f813b8debfcd9780315f5f4a5"
  license "CC-BY-NC-4.0"

  depends_on "go" => :build

  def install
    system Formula["go"].opt_bin/"go", "build", *std_go_args
  end

  test do
    assert_match "nav v#{version}", shell_output("#{bin}/nav --version 2>&1")
    help = shell_output("#{bin}/nav --help 2>&1")
    assert_match "--guide", help
    assert_match "Create a folder here", help
    assert_match "Rename the selected file or folder", help
  end
end
