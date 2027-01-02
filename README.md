# nav

Pick a folder. Press **Enter**. Your shell is there.

[Try the keyboard demo](https://getnav.dev/#demo) · [All shortcuts](#keys) · [Shell setup](#shell-setup) · [Releases](https://github.com/TheGentleTurtle/nav/releases)

## Install

### Homebrew

```sh
brew install TheGentleTurtle/tap/nav
# Already installed?
brew upgrade TheGentleTurtle/tap/nav
```

Run `nav` and follow the three setup screens. Open a new terminal to load the shell function.

<details>
<summary>Install with Go or build from source</summary>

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

</details>

## First time using nav?

Use the arrows or Vim keys to browse. **Enter** takes your shell to the highlighted folder. **Space** picks the folder you are already in. **q** leaves the shell where it was.

| Arrow | Vim | Action |
|:-----:|:---:|--------|
| ↑ | `k` | Move up |
| ↓ | `j` | Move down |
| → | `l` | Enter folder |
| ← | `h` | Parent folder |

| Try this | Keys |
|---|---|
| Find a folder | `/` opens **Search:**. Type part of its name. Press Tab to keep the matches. |
| Look inside | `p` previews the selection. `t` opens its tree. |
| Come back later | `m` saves the highlighted folder. `b` opens your [bookmarks](#try-a-bookmark). |
| Create or rename | `n` creates a folder. `N` renames a file or folder. |
| Find a command | `:` searches by action. `?` shows all the keys. |

Choose **Start tutorial** during setup or run `nav --guide` anytime. Practice in a virtual folder, then look through the shortcut guide. **Enter** reveals your folders. **Space** skips either animation.

<details>
<summary>Walk through the practice folders</summary>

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

Choosing **Home** plays the nav title, then opens the keyboard reference from `nav --help`. Scroll with **↑ ↓** or **PgUp/PgDn**. The footer links to the [docs](#keys) and [GitHub](https://github.com/TheGentleTurtle/nav). Press **Enter** when you are ready to see your folders. In the browser you return to your original selection. Standalone practice ends after the reveal.

Use `NAV_REDUCE_MOTION=1 nav --guide` to skip both animations and keep the reference page.

Practice never changes files, settings, bookmarks, apps, the clipboard or your shell directory. If you added the shell function without running setup, your first regular launch shows a smaller reminder. Press **Tab** to practice or **Esc** to dismiss it. **Enter** still chooses a destination.

Setup and the first-run reminder record that you answered the tutorial prompt in `~/.config/nav/guide-seen`. It contains no folder names or progress. Replaying `nav --guide` leaves this marker alone.

</details>

<details>
<summary>Watch an earlier version</summary>

![nav](assets/preview.png)

https://github.com/user-attachments/assets/e00f8d1d-b705-4cf3-bd14-0a6695a810fc

</details>

## Shell setup

Run `nav` for the first time or use `nav --setup` to repeat setup.

1. **Shell setup** — **Automatic** adds a function to the file shown so nav can run `cd` in your shell. **Manual** shows the function for you to copy.
2. **Folder icons** — Choose **Plain text** if you see boxes or blanks. If you see three icons, either option works. **Enter** saves your choices. **Esc** cancels before any files change.
3. **Quick tour** — Choose **Start tutorial** or **Skip for now**. You can also press **Y**, **N** or **Esc**. Skipping keeps your saved setup.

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
nav projects    # jump to the bookmark named projects
nav --setup     # install/show shell wrapper setup
nav --guide     # follow the interactive practice folders
nav --help      # show help and keybindings
nav --version   # print version
nav --uninstall # remove wrapper and uninstall Homebrew formula
```

## Try a bookmark

1. Highlight `Projects/` with **↑ ↓**. Press **m** once. The confirmation shows `nav projects`.
2. Press **b** and search by name or path. **Enter** takes your shell straight to the saved folder and closes nav. **Shift+Enter** or **→** opens it inside nav so you can keep browsing.
3. For a direct jump from your shell, run `nav projects`. If your shell function predates bookmark jumps, run `nav --setup` and restart your shell first.

**m** saves the highlighted folder, including a link to a folder. On a file or in an empty directory it saves the current folder. Pressing **m** again shows the saved name. Your next key is always free for another command.

A **★** beside a folder or the current path means it is saved. Press **r** to pick up bookmarks changed in another session. If your terminal sends the same key for Enter and Shift+Enter, use **→** to browse a bookmark.

Names come from the folder. `Project Notes/` becomes `project-notes`. If a name is taken, nav keeps both bookmarks and adds a number like `project-notes-2`. **b** shows each path alongside the command you can run. To forget a bookmark, select it there and press **Ctrl+D**, then **y**. The folder stays in place.

<details>
<summary>Custom names and earlier bookmarks</summary>

Existing bookmarks still work. **M** lets you type a custom name for the selection. Names are case-sensitive, start with an ASCII letter or digit, and allow letters, digits, dots, underscores and hyphens up to 64 characters. Reusing a name shows both paths. Press **y** to replace it or **Esc** to cancel.

The old two-key save (`m` then a letter) is now a single press of `m`. For a one-letter name like `p`, use **M**, type `p` and press **Enter**. You can still jump with `'p` or `nav p`. Plain `p` toggles preview.

</details>

Only explicitly saved bookmarks persist, in `~/.config/nav/bookmarks.json`. Paths are encoded to preserve arbitrary filename bytes. No visit log or automatic ranking is stored.

## Commands and preview

Press `:` (or `Ctrl+K`) to browse commands by category. Type a few letters like `copy` to see ranked matches. Use `↑` `↓` and Enter to run a command, Ctrl+U to clear the search, or Esc to return. Commands change with the active view. In settings, select a setting by name to move the cursor to it.

Press **p** to try the preview for this session. At 72 columns and six rows it shows folder contents or the first 16 KiB of text beside the list. At 118 columns it also shows the parent. Shrinking the window hides panes automatically. The preview skips binary content and shows symlink destinations as text. Large directory previews sample the first 1,000 entries and show up to 200 names. Moving the highlight starts the next preview immediately and cancels stale work. nav reuses up to eight recent folder previews in memory. File contents stay out of that cache. Press **r** to reread the folder or **p** to close the pane.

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
| `m` | Bookmark the highlighted folder or the folder containing a file |
| `b` | Browse bookmarks. Enter changes your shell directory, Shift+Enter or → opens in nav, Ctrl+D asks before removing |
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
| `.` | Toggle hidden files |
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
- Show hidden files (off by default)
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

Use Go 1.24 or newer. Run `go test ./...`, `go test -race ./...`, `go vet ./...`, and `gofmt -l .`. Run `go test -run '^$' -bench . -benchmem` for temporary 10,000-file load, filter, and selected-folder render fixtures plus 20,200-entry tree builds, option changes and 100,000-row scrolling. Use `go test -run '^$' -bench BenchmarkPreviewSelection -benchmem` for preview latency with two 1,001-entry folders. This measures the delay until content is ready, including scheduled waits and excluding terminal repaint. Shell tests use isolated homes and skip unavailable shells.

For a manual terminal check, build into a private directory and point HOME at a disposable fixture. Try a narrow window, Unicode search, rapid tree option changes, settings confirmation, and quit. Check that the captured stdout is empty on quit and contains only the expected path on selection.

## License

[CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/) — free for personal use, no commercial use.
