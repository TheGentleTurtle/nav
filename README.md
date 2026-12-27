# nav

Browse folders with the keyboard and press Enter to take your shell there. Press `:` to find a command or `t` to explore a tree.

**Website:** [getnav.dev](https://getnav.dev)

## First time using nav?

The last page of [shell setup](#shell-setup) asks whether you want a tutorial. Choose **Yes, show me around** to try the keys in a virtual folder or **No, skip for now** to finish setup. Replay it anytime with `nav --guide`.

| Arrow | Vim | Action |
|:-----:|:---:|--------|
| ↑ | `k` | Move up |
| ↓ | `j` | Move down |
| → | `l` | Enter folder |
| ← | `h` | Parent folder |

### Follow the practice folders

Run `nav --guide` anywhere. The arrow table opens inside a virtual `~/Practice`. Follow the highlighted key below the folder list. The progress bar shows your current step, and the arrow table highlights the matching Vim key. Each prompt advances when you do the action. You can explore along the way. If you take a wrong turn, the prompt shows how to get back.

All nine steps run in memory, even if you already have a folder named `~/Practice`.

```text
Practice/
├── Enter this folder/
│   └── Go to the parent folder/
├── Find a folder by name/
│   ├── Archive/
│   ├── Documents/
│   ├── Home/
│   ├── Photos/
│   └── Projects/
└── More topics/
```

| Step | What to do |
|---|---|
| Move | Press **↓** to move down one row, then **↑** to return to the first row. |
| Open | Press **→** on **Enter this folder**. |
| Return | Press **←** to go back to **Practice**. |
| Search | Press **↓** then **→** to open **Find a folder by name**. Press **/** and type `home`. Use **Backspace** to fix a typo. |
| Choose | Press **Enter** on **Home** to finish. In regular browsing this changes your shell directory. Here it only completes the exercise. |

Open **More topics** or press **?** to try eight optional exercises in your own folders. Each teaches one feature at a time, from previews and trees to bookmarks and settings. Finish the actions to earn a checkmark, then press **Enter** for the next topic. Choose **Practice folders** to resume the main walkthrough. **Esc** closes the picker or leaves practice.

After you choose **Home**, the practice folders give way to a read-only glimpse of your current directory, then the nav logo appears. The sequence takes eight seconds. Press **Space** to skip to the final page, or run `NAV_REDUCE_MOTION=1 nav --guide` to turn off the animation.

The final page stays open so you can follow the [keyboard reference](#keys) or [GitHub](https://github.com/TheGentleTurtle/nav) links. Press **?** to open help, just as you would while browsing. **Esc** closes help. Press **Enter** on the final page to return to your original selection or finish standalone practice.

Practice never changes files, settings, bookmarks, apps, the clipboard or your shell directory. If you added the shell function without running setup, your first regular launch shows a smaller reminder. Press **Tab** to practice or **Esc** to dismiss it. **Enter** still chooses a destination.

Setup and the first-run reminder record that you answered the tutorial prompt in `~/.config/nav/guide-seen`. It contains no folder names or progress. Replaying `nav --guide` leaves this marker alone.

<details>
<summary><b>Earlier version demo</b></summary>

![nav](assets/preview.png)

https://github.com/user-attachments/assets/e00f8d1d-b705-4cf3-bd14-0a6695a810fc

</details>

## Install

### Homebrew

```sh
brew install TheGentleTurtle/tap/nav
# Already installed?
brew upgrade TheGentleTurtle/tap/nav
```

### Go

```sh
go install github.com/TheGentleTurtle/nav@latest
```

### From source

```sh
git clone https://github.com/TheGentleTurtle/nav.git
cd nav
go build -o nav .
```

## Shell setup

Run `nav` for the first time or use `nav --setup` to repeat setup.

1. **Shell setup.** A shell function lets nav run `cd` when you choose a folder. **Set up automatically** writes the function to the file shown. **Set up manually** leaves the file for you to edit.
2. **Icons.** If any sample looks like a box or a blank, choose **Plain text**. If you see three icons, either option works. Press **Enter** to save or **Esc** to cancel before any files change.
3. **Try the tutorial?** Choose **Yes, show me around** to practice or **No, skip for now** to finish. You can also press **Y**, **N** or **Esc**. Skipping keeps your saved setup. Start the tutorial later with `nav --guide`.

**Manual setup** shows the function for your shell. Use **↑ ↓** to scroll if needed. Press **C** to copy the entire function. A checkmark confirms the copy next to the controls. Press **O** to open the file in your text editor, then paste and save. If the file is missing, save a new file at the path shown. The shortcut leaves symlinks and special files alone.

Press **Enter** to continue setup. Once setup is complete, open a new terminal and run `nav`.

**Upgrading an older wrapper?** Run `nav --setup` again. The updated functions preserve spaces, shell punctuation, and embedded or trailing newlines. Automatic setup recognizes the original and current managed blocks. It refuses ambiguous markers, customized blocks, symlinked destination files, and unrelated Fish function files. For custom startup files, use Manual or copy the matching function from `nav --help`.

The UI, help, setup, and diagnostics go to stderr. Only a selected directory goes to stdout. Existing wrappers using `NAV_WRAPPED=1` get newline-terminated output. The updated functions also set `NAV_OUTPUT=raw` to receive exactly the path bytes. Legacy integrations that could silently lose a newline get an upgrade diagnostic instead. Quit and failed selections produce no path. The wrapper checks success and directory existence before changing directories.

## Uninstall

In nav, press **?** or type `:uninstall` and press **Enter** to see instructions. This palette entry only shows help. Run these commands in your shell.

```sh
nav --uninstall --dry-run  # preview the shell files and Homebrew command
nav --uninstall            # remove matching functions and uninstall nav
```

The preview makes no changes. Uninstall checks all supported startup files before editing any of them. Only a complete, byte-for-byte match for a current or previous nav function for that shell is removed. Edited or duplicate marked blocks and symlinked files stop the check. Other shell content, bookmarks and settings stay in place. Open a new terminal afterward to clear the old function from memory.

If you use `brew uninstall` directly, Homebrew leaves the shell function in place. Run `nav --guide` to replay practice after reinstalling, or `nav --setup` to repeat the full setup.

## Commands

```sh
nav             # open navigator — pick a folder and cd into it
nav project     # jump to the bookmark named project
nav --setup     # install/show shell wrapper setup
nav --guide     # follow the interactive practice folders
nav --help      # show help and keybindings
nav --version   # print version
nav --uninstall # remove wrapper and uninstall Homebrew formula
```

## Try a bookmark

1. Use `↑` `↓` to highlight a folder and `→` to browse **into** it. Try `~/Documents/Projects`. The header shows the folder you are about to save.
2. Press `M`, type `project`, and press Enter. Press `q` to quit.
3. Run `nav project` from anywhere. The updated shell function takes you directly to that exact folder. If you have an older function, run `nav --setup` and restart the shell first.

For a quick bookmark, press `m` and then `p`. Jump with `'p` inside nav or `nav p` in your shell. Both forms use the same list. Names are case-sensitive, start with an ASCII letter or digit, and allow letters, digits, dots, underscores and hyphens up to 64 characters.

Press `b` to search bookmarks by name or path. Use `↑` `↓` to choose a match. Enter browses the folder. Ctrl+D removes the bookmark after confirmation and leaves the folder alone. To replace an existing name, save it again. Compare both paths in the bottom prompt and press `y` to replace or `n` or Esc to cancel.

Only explicitly saved bookmarks persist, in `~/.config/nav/bookmarks.json`. Paths are encoded to preserve arbitrary filename bytes. No visit log or automatic ranking is stored.

## Commands and preview

Press `:` (or `Ctrl+K`) to browse commands by category. Type a few letters like `copy` to see ranked matches. Use `↑` `↓` and Enter to run a command, Ctrl+U to clear the search, or Esc to return. Commands change with the active view. In settings, select a setting by name to move the cursor to it.

Press **p** to try the preview for this session. At 72 columns and six rows it shows folder contents or the first 16 KiB of text beside the list. At 118 columns it also shows the parent. Shrinking the window hides panes automatically. The preview skips binary content and shows symlink destinations as text. Large directory previews sample the first 1,000 entries and show up to 200 names. Press **p** again to turn it off.

## Create a folder or rename an item

- **`n` creates a folder** in the directory shown at the top. Type its name and press Enter. You can also search Commands for `new folder`, `mkdir` or `create`.
- **`N` (Shift+n) renames the highlighted file or folder**. For example, highlight `Brief.md`, press `N`, type `Overview`, then press Enter to get `Overview.md`. For folders and names like `.env`, typing replaces the whole name.

Use `←` or `→` to edit the existing name. Ctrl+A selects everything including the extension. Ctrl+U clears the field. Esc cancels. While typing a directory search, press Tab first to browse its results.

Enter saves the name and highlights the result. Press `→` to browse a new folder or Enter again to take your shell there. A search stays active if the new name matches. A leading dot reveals hidden entries for this session.

Use a single name. Spaces and Unicode are welcome. Existing items are never replaced. If a name is taken, edit the draft and retry. Rename supports regular files and folders on macOS and Linux filesystems with exclusive rename support. It skips symbolic links and special files. Saved bookmarks still point to their original paths.

## Keys

| Key | Action |
|-----|--------|
| `:` | Search commands |
| `n` | Create a folder here |
| `N` (Shift+n) | Rename the highlighted file or folder |
| `p` | Toggle preview |
| `m` + letter / `M` | Save current folder with a quick key / a name |
| `'` + letter / `b` | Jump to a quick bookmark / browse bookmarks |
| `↑` / `↓` or `k` / `j` | Up / down one row (cursor wraps) |
| `→` or `l` | Enter folder |
| `←` or `h` | Go to parent |
| `g` / `G` or `End` | First / last entry |
| `Shift+↑` / `Shift+↓` or `K` / `J` | Up / down ten entries |
| `PgDn` / `PgUp` | Down / up one screen |
| `r` | Reload and keep the selection by name |
| `Ctrl+C` | Quit from any screen |
| `Enter` | **cd** — folder = into it; file = current dir |
| `Space` | cd into current directory (ignore cursor) |
| `o` | Open selected item in the default app |
| `R` | Reveal selected item in Finder |
| `t` | Show file tree (interactive view) |
| `c` | Copy path to clipboard |
| `~` | Jump to home |
| `[.]` | Toggle hidden files |
| `s` | Cycle sort: name → modified → size |
| `/` | Fuzzy search |
| `/` or `Tab` during search | Keep the matches and resume normal navigation |
| `Backspace` / `Ctrl+U` during search | Delete one character / clear the query |
| `Esc` | Clear search and restore the starting selection, or cancel a pending directory load |
| `,` | Open settings |
| `?` | Open help |
| `q` | Quit without changing directory |

Search accepts Unicode and pasted text. Use arrows to navigate while typing. Enter with no matches keeps the search open. Sorting, toggling hidden files, and refreshing preserve an accepted query. Directory symlinks can be entered with the right arrow. The list displays control characters and invalid bytes as escapes while keeping the original path for actions.

Directory scans and large searches run in the background. A failed load keeps the last directory visible. Press `r` to retry. Selected-folder counts stop at 1,000 and show `1000+` for larger folders. Open, Finder, clipboard, and the save dialog use macOS tools.

The browser checks the current directory for changes every two seconds. A session cache holds up to eight name-sorted directories and 20,000 entries combined. The preview can warm this cache for parent and child folders. Press `r` for a fresh read, especially after file contents or sizes change.

## Tree

Press `t` on a folder to explore it. On a file, `t` shows the current folder. The first rows appear as the tree builds. You can scroll, change options or leave while work continues. Copy and save wait for the complete result.

nav sorts each folder once and reads a few siblings in parallel. It reuses listings across changes to depth, visibility and format. Up to four recent views fit in an 8 MiB history. **Press `r` to pick up filesystem changes** or close and reopen the tree. The cache lives only while the tree is open.

| Key | Action |
|-----|--------|
| `↑` / `↓` or `k` / `j` | Scroll one line |
| `g` / `G` | Top / bottom |
| `←` / `→` | Decrease/increase depth (0 → ∞ → 0) |
| `f` | Toggle files vs folders only |
| `.` | Toggle hidden files |
| `i` | Toggle skip-ignored (node_modules, .git, etc.) |
| `m` | Toggle format: ASCII ↔ Markdown |
| `c` | Copy tree to clipboard |
| `S` | Save tree to file (.txt or .md) |
| `r` | Drop cached views and reread the tree |
| `esc` / `q` | Back to file list |

Depth 0 lists immediate children. Pressing `←` at 0 selects unlimited depth. Use `PgUp` and `PgDn` to page, and `r` to rebuild. Changing options cancels the previous build. Tree walks skip symlink targets and mark unreadable folders. Safety limits are 100,000 entries, approximately 16 MiB of output, and a maximum traversal depth of 256. Truncation is marked in exports. Save requires a new filename and refuses to overwrite files.

## Settings

Press `,` to open settings. Use Space to toggle or cycle, `S` to save, or Esc to cancel. Confirm the prompt with `y`. Settings live in `~/.config/nav/config.json`. Invalid JSON falls back to defaults and must be repaired before saving. Unknown fields survive a save.

To add shortcuts, create `~/.config/nav/keys.json` with a JSON object such as `{"v":"p","a":"b","x":"filename"}`. This binds `v` to preview, `a` to bookmarks and `x` to copying the filename. Use unused single characters and browser command keys, or `filename`, `relative` and `quoted` for alternate copy actions. Restart nav to reload. Existing custom bindings for `n` and `N` take priority. You can still use `:` to find New folder and Rename.

**Display**
- Show hidden files (default)
- Folders always on top
- Sort mode (default): name / modified / size
- Nerd Font icons — turn these off if you see boxes
- Shortcut hints — `none` / `minimal` (default) / `full` — controls how much keyboard help is shown in the bottom status bars

**Behavior**
- Smart Enter — when on, pressing Enter on a file opens it instead of cd'ing

**Tree defaults** (used when you press `t`)
- Default depth (0–10 or ∞)
- Include files
- Include hidden files
- Skip ignored (node_modules, .git, etc.)
- Format (ASCII or Markdown)

**Help** — also accessible directly with `?`

### Nerd Font

nav uses [Nerd Font](https://www.nerdfonts.com/) glyphs for file icons and the cursor pill. Setup tests the actual folder, file and Git icons. Terminals that support enlarged text show them at four times the usual size. Other terminals show the same characters on a high-contrast strip. If you see boxes, you can do either of the following.

1. **Install a Nerd Font**: e.g. `brew install --cask font-jetbrains-mono-nerd-font`, then set it as your terminal's font in preferences.
2. **Turn icons off** in nav's settings (`,` → Display → Nerd Font icons). nav still works perfectly — just no icons or rounded cursor ends.

Icons default to off for Apple Terminal, the Linux console and dumb terminals. iTerm, WezTerm, Kitty, Alacritty default ON.

## Development

Use Go 1.24 or newer. Run `go test ./...`, `go test -race ./...`, `go vet ./...`, and `gofmt -l .`. Run `go test -run '^$' -bench . -benchmem` for temporary 10,000-file load, filter, and selected-folder render fixtures plus 20,200-entry tree builds, option changes and 100,000-row scrolling. Shell tests use isolated homes and skip unavailable shells.

For a manual terminal check, build into a private directory and point HOME at a disposable fixture. Try a narrow window, Unicode search, rapid tree option changes, settings confirmation, and quit. Check that the captured stdout is empty on quit and contains only the expected path on selection.

## License

[CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/) — free for personal use, no commercial use.
