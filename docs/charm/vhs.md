Directory structure:
└── charmbracelet-vhs/
    ├── README.md
    ├── command.go
    ├── command_test.go
    ├── Dockerfile
    ├── draw.go
    ├── embed.go
    ├── error.go
    ├── evaluator.go
    ├── ffmpeg.go
    ├── go.mod
    ├── go.sum
    ├── keys.go
    ├── LICENSE
    ├── main.go
    ├── Makefile
    ├── man.go
    ├── publish.go
    ├── record.go
    ├── record_test.go
    ├── screenshot.go
    ├── screenshot_test.go
    ├── serve.go
    ├── serve_unix.go
    ├── serve_windows.go
    ├── shell.go
    ├── style.go
    ├── syntax.go
    ├── testing.go
    ├── themes.go
    ├── themes.json
    ├── THEMES.md
    ├── themes_test.go
    ├── tty.go
    ├── tty_unix.go
    ├── tty_windows.go
    ├── vhs.go
    ├── video.go
    ├── .golangci.yml
    ├── .goreleaser.yml
    ├── examples/
    │   ├── README.md
    │   ├── demo.tape
    │   ├── demo.webm
    │   ├── meta.tape
    │   ├── screenshot.tape
    │   ├── vhs-promo.webm
    │   ├── welcome.tape
    │   ├── bubbletea/
    │   │   ├── altscreen-toggle.tape
    │   │   ├── chat.tape
    │   │   ├── composable-views.tape
    │   │   ├── credit-card-form.tape
    │   │   ├── debounce.tape
    │   │   ├── exec.tape
    │   │   ├── fullscreen.tape
    │   │   ├── glamour.tape
    │   │   ├── help.tape
    │   │   ├── http.tape
    │   │   ├── list-default.tape
    │   │   ├── list-fancy.tape
    │   │   ├── list-simple.tape
    │   │   ├── package-manager.tape
    │   │   ├── pager.tape
    │   │   ├── paginator.tape
    │   │   ├── pipe.tape
    │   │   ├── progress-animated.tape
    │   │   ├── progress-static.tape
    │   │   ├── realtime.tape
    │   │   ├── result.tape
    │   │   ├── send-msg.tape
    │   │   ├── sequence.tape
    │   │   ├── simple.tape
    │   │   ├── spinner.tape
    │   │   ├── spinners.tape
    │   │   ├── split-editors.tape
    │   │   ├── stopwatch.tape
    │   │   ├── table.tape
    │   │   ├── tabs.tape
    │   │   ├── textarea.tape
    │   │   ├── textinput.tape
    │   │   ├── textinputs.tape
    │   │   ├── timer.tape
    │   │   ├── tui-daemon-combo.tape
    │   │   └── views.tape
    │   ├── cli-ui/
    │   │   ├── README.md
    │   │   ├── format.tape
    │   │   ├── Gemfile
    │   │   ├── interactive-prompt.tape
    │   │   ├── nested-frames.tape
    │   │   ├── progress.tape
    │   │   ├── spinner.tape
    │   │   ├── status-widget.tape
    │   │   ├── symbols.tape
    │   │   ├── text-prompt.ascii
    │   │   └── text-prompt.tape
    │   ├── commands/
    │   │   ├── README.md
    │   │   ├── alt.tape
    │   │   ├── arrow.tape
    │   │   ├── backspace.tape
    │   │   ├── clipboard.tape
    │   │   ├── comment.tape
    │   │   ├── ctrl.tape
    │   │   ├── enter.tape
    │   │   ├── hide.tape
    │   │   ├── show.tape
    │   │   ├── space.tape
    │   │   ├── tab.tape
    │   │   └── type.tape
    │   ├── decorations/
    │   │   └── decorations.tape
    │   ├── errors/
    │   │   ├── dimensions.tape
    │   │   ├── parser.tape
    │   │   └── require.tape
    │   ├── fixtures/
    │   │   └── all.tape
    │   ├── gh-cli/
    │   │   ├── README.md
    │   │   ├── gh-issue.tape
    │   │   └── gh-pr.tape
    │   ├── glow/
    │   │   ├── README.md
    │   │   ├── CarrotCake.md
    │   │   ├── glow-edit.tape
    │   │   ├── glow-simple.ascii
    │   │   ├── glow-simple.tape
    │   │   ├── glow.ascii
    │   │   ├── glow.tape
    │   │   ├── NiHao.md
    │   │   ├── StewedPeaches.md
    │   │   ├── notes/
    │   │   │   ├── Currywurst.md
    │   │   │   ├── Kasewurst.md
    │   │   │   ├── Spatzle.md
    │   │   │   └── Weibwurst.md
    │   │   └── to-do/
    │   │       ├── Okonomiyaki.md
    │   │       └── Takoyaki.md
    │   ├── gum/
    │   │   ├── README.md
    │   │   ├── file.tape
    │   │   ├── pager.tape
    │   │   ├── superhero.csv
    │   │   ├── table.tape
    │   │   └── src/
    │   │       ├── id_rsa
    │   │       ├── id_rsa.pub
    │   │       ├── super_secret_message.txt
    │   │       └── lipgloss/
    │   │           ├── README.md
    │   │           ├── align.go
    │   │           ├── borders.go
    │   │           ├── colors.go
    │   │           ├── join.go
    │   │           └── style.go
    │   ├── jqp/
    │   │   ├── README.md
    │   │   └── jqp.tape
    │   ├── neofetch/
    │   │   ├── README.md
    │   │   ├── colorize-ascii.go
    │   │   ├── neofetch.tape
    │   │   ├── neofetch.webm
    │   │   ├── vhs-color.ascii
    │   │   ├── vhs.ascii
    │   │   └── vhs.conf
    │   ├── publish/
    │   │   ├── cassette.tape
    │   │   └── publish.tape
    │   ├── settings/
    │   │   ├── README.md
    │   │   ├── height.tape
    │   │   ├── set-border-radius.tape
    │   │   ├── set-cursor-blink.tape
    │   │   ├── set-font-family.tape
    │   │   ├── set-font-size-10.tape
    │   │   ├── set-font-size-20.tape
    │   │   ├── set-font-size-40.tape
    │   │   ├── set-letter-spacing.tape
    │   │   ├── set-line-height.tape
    │   │   ├── set-loop-offset.tape
    │   │   ├── set-margin.tape
    │   │   ├── set-padding.tape
    │   │   ├── set-shell-bash.tape
    │   │   ├── set-shell-cmd.tape
    │   │   ├── set-shell-custom.tape
    │   │   ├── set-shell-fish.tape
    │   │   ├── set-shell-nu.tape
    │   │   ├── set-shell-osh.tape
    │   │   ├── set-shell-pwsh.tape
    │   │   ├── set-shell-xonsh.tape
    │   │   ├── set-shell-zsh.tape
    │   │   ├── set-theme-name.tape
    │   │   ├── set-theme.tape
    │   │   ├── set-typing-speed.tape
    │   │   ├── set-window-bar.tape
    │   │   └── width.tape
    │   ├── slides/
    │   │   ├── README.md
    │   │   └── slides.tape
    │   └── split/
    │       └── split.tape
    ├── lexer/
    │   ├── lexer.go
    │   └── lexer_test.go
    ├── parser/
    │   ├── parser.go
    │   └── parser_test.go
    ├── scripts/
    │   └── download_theme.sh
    ├── token/
    │   ├── token.go
    │   └── token_test.go
    └── .github/
        ├── CODEOWNERS
        ├── dependabot.yml
        ├── ISSUE_TEMPLATE/
        │   ├── bug_report.md
        │   ├── config.yml
        │   └── feature_request.md
        └── workflows/
            ├── build.yml
            ├── dependabot-sync.yml
            ├── goreleaser.yml
            ├── lint-sync.yml
            ├── lint.yml
            └── nightly.yml

================================================
FILE: README.md
================================================
# VHS

<p>
  <img src="https://user-images.githubusercontent.com/42545625/198402537-12ca2f6c-0779-4eb8-a67c-8db9cb3df13c.png#gh-dark-mode-only" width="500" />
  <img src="https://user-images.githubusercontent.com/42545625/198402542-a305f669-a05a-4d91-b18b-ca76e72b655a.png#gh-light-mode-only" width="500" />
  <br>
  <a href="https://github.com/charmbracelet/vhs/releases"><img src="https://img.shields.io/github/release/charmbracelet/vhs.svg" alt="Latest Release"></a>
  <a href="https://pkg.go.dev/github.com/charmbracelet/vhs?tab=doc"><img src="https://godoc.org/github.com/golang/gddo?status.svg" alt="Go Docs"></a>
  <a href="https://github.com/charmbracelet/vhs/actions"><img src="https://github.com/charmbracelet/vhs/workflows/build/badge.svg" alt="Build Status"></a>
</p>

Write terminal GIFs as code for integration testing and demoing your CLI tools.

<img alt="Welcome to VHS" src="https://stuff.charm.sh/vhs/examples/neofetch_3.gif" width="600" />

The above example was generated with VHS ([view source](./examples/neofetch/neofetch.tape)).

## Tutorial

To get started, [install VHS](#installation) and create a new `.tape` file.

```sh
vhs new demo.tape
```

Open the `.tape` file with your favorite `$EDITOR`.

```sh
vim demo.tape
```

Tape files consist of a series of [commands](#vhs-command-reference). The commands are
instructions for VHS to perform on its virtual terminal. For a list of all
possible commands see [the command reference](#vhs-command-reference).

```elixir
# Where should we write the GIF?
Output demo.gif

# Set up a 1200x600 terminal with 46px font.
Set FontSize 46
Set Width 1200
Set Height 600

# Type a command in the terminal.
Type "echo 'Welcome to VHS!'"

# Pause for dramatic effect...
Sleep 500ms

# Run the command by pressing enter.
Enter

# Admire the output for a bit.
Sleep 5s
```

Once you've finished, save the file and feed it into VHS.

```sh
vhs demo.tape
```

All done! You should see a new file called `demo.gif` (or whatever you named
the `Output`) in the directory.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/demo.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/demo.gif">
  <img width="600" alt="A GIF produced by the VHS code above" src="https://stuff.charm.sh/vhs/examples/demo.gif">
</picture>

For more examples see the [`examples/`](https://github.com/charmbracelet/vhs/tree/main/examples) directory.

## Installation

> [!NOTE]
> VHS requires [`ttyd`](https://github.com/tsl0922/ttyd) and [`ffmpeg`](https://ffmpeg.org) to be installed and available on your `PATH`.

Use a package manager:

```sh
# macOS or Linux
brew install vhs

# Arch Linux (btw)
pacman -S vhs

# Nix
nix-env -iA nixpkgs.vhs

# Windows using scoop
scoop install vhs
```

Or, use Docker to run VHS directly, dependencies included:

```sh
docker run --rm -v $PWD:/vhs ghcr.io/charmbracelet/vhs <cassette>.tape
```

Or, download it:

- [Packages][releases] are available in Debian and RPM formats
- [Binaries][releases] are available for Linux, macOS, and Windows

Or, just install it with `go`:

```sh
go install github.com/charmbracelet/vhs@latest
```

<details>
<summary>Windows, Debian, Ubuntu, Fedora, RHEL, Void Instructions</summary>

- Debian / Ubuntu

```sh
# Debian/Ubuntu
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://repo.charm.sh/apt/gpg.key | sudo gpg --dearmor -o /etc/apt/keyrings/charm.gpg
echo "deb [signed-by=/etc/apt/keyrings/charm.gpg] https://repo.charm.sh/apt/ * *" | sudo tee /etc/apt/sources.list.d/charm.list
# Install ttyd from https://github.com/tsl0922/ttyd/releases
sudo apt update && sudo apt install vhs ffmpeg
```

- Fedora / RHEL

```sh
echo '[charm]
name=Charm
baseurl=https://repo.charm.sh/yum/
enabled=1
gpgcheck=1
gpgkey=https://repo.charm.sh/yum/gpg.key' | sudo tee /etc/yum.repos.d/charm.repo
# Install ttyd from https://github.com/tsl0922/ttyd/releases
sudo yum install vhs ffmpeg
```

- Void

```sh
sudo xbps-install vhs
```

- Windows

```sh
winget install charmbracelet.vhs
# or scoop
scoop install vhs
```

</details>

[releases]: https://github.com/charmbracelet/vhs/releases

## Record Tapes

VHS has the ability to generate tape files from your terminal actions!

To record to a tape file, run:

```bash
vhs record > cassette.tape
```

Perform any actions you want and then `exit` the terminal session to stop
recording. You may want to manually edit the generated `.tape` file to add
settings or modify actions. Then, you can generate the GIF:

```bash
vhs cassette.tape
```

## Publish Tapes

VHS allows you to publish your GIFs to our servers for easy sharing with your
friends and colleagues. Specify which file you want to share, then use the
`publish` sub-command to host it on `vhs.charm.sh`. The output will provide you
with links to share your GIF via browser, HTML, and Markdown.

```bash
vhs publish demo.gif
```

## The VHS Server

VHS has an SSH server built in! When you self-host VHS you can access it as
though it were installed locally. VHS will have access to commands and
applications on the host, so you don't need to install them on your machine.

To start the server run:

```sh
vhs serve
```

<details>
<summary>Configuration Options</summary>

- `VHS_PORT`: The port to listen on (`1976`)
- `VHS_HOST`: The host to listen on (`localhost`)
- `VHS_GID`: The Group ID to run the server as (current user's GID)
- `VHS_UID`: The User ID to run the server as (current user's UID)
- `VHS_KEY_PATH`: The path to the SSH key to use (`.ssh/vhs_ed25519`)
- `VHS_AUTHORIZED_KEYS_PATH`: The path to the authorized keys file (empty, publicly accessible)

</details>

Then, simply access VHS from a different machine via `ssh`:

```sh
ssh vhs.example.com < demo.tape > demo.gif
```

## VHS Command Reference

> [!NOTE]
> You can view all VHS documentation on the command line with `vhs manual`.

There are a few basic types of VHS commands:

- [`Output <path>`](#output): specify file output
- [`Require <program>`](#require): specify required programs for tape file
- [`Set <Setting> Value`](#settings): set recording settings
- [`Type "<characters>"`](#type): emulate typing
- [`Left`](#arrow-keys) [`Right`](#arrow-keys) [`Up`](#arrow-keys) [`Down`](#arrow-keys): arrow keys
- [`Backspace`](#backspace) [`Enter`](#enter) [`Tab`](#tab) [`Space`](#space): special keys
- [`Ctrl[+Alt][+Shift]+<char>`](#ctrl): press control + key and/or modifier
- [`Sleep <time>`](#sleep): wait for a certain amount of time
- [`Wait[+Screen][+Line] /regex/`](#wait): wait for specific conditions
- [`Hide`](#hide): hide commands from output
- [`Show`](#show): stop hiding commands from output
- [`Screenshot`](#screenshot): screenshot the current frame
- [`Copy/Paste`](#copy--paste): copy and paste text from clipboard.
- [`Source`](#source): source commands from another tape
- [`Env <Key> Value`](#env): set environment variables

### Output

The `Output` command allows you to specify the location and file format
of the render. You can specify more than one output in a tape file which
will render them to the respective locations.

```elixir
Output out.gif
Output out.mp4
Output out.webm
Output frames/ # a directory of frames as a PNG sequence
```

### Require

The `Require` command allows you to specify dependencies for your tape file.
These are useful to fail early if a required program is missing from the
`$PATH`, and it is certain that the VHS execution will not work as expected.

Require commands must be defined at the top of a tape file, before any non-
setting or non-output command.

```elixir
# A tape file that requires gum and glow to be in the $PATH
Require gum
Require glow
```

### Settings

The `Set` command allows you to change global aspects of the terminal, such as
the font settings, window dimensions, and GIF output location.

Setting must be administered at the top of the tape file. Any setting (except
`TypingSpeed`) applied after a non-setting or non-output command will be
ignored.

#### Set Shell

Set the shell with the `Set Shell <shell>` command

```elixir
Set Shell fish
```

#### Set Font Size

Set the font size with the `Set FontSize <number>` command.

```elixir
Set FontSize 10
Set FontSize 20
Set FontSize 40
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/font-size-10.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/font-size-10.gif">
  <img width="600" alt="Example of setting the font size to 10 pixels" src="https://stuff.charm.sh/vhs/examples/font-size-10.gif">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/font-size-20.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/font-size-20.gif">
  <img width="600" alt="Example of setting the font size to 20 pixels" src="https://stuff.charm.sh/vhs/examples/font-size-20.gif">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/font-size-40.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/font-size-40.gif">
  <img width="600" alt="Example of setting the font size to 40 pixels" src="https://stuff.charm.sh/vhs/examples/font-size-40.gif">
</picture>

#### Set Font Family

Set the font family with the `Set FontFamily "<font>"` command

```elixir
Set FontFamily "Monoflow"
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/font-family.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/font-family.gif">
  <img width="600" alt="Example of changing the font family to Monoflow" src="https://stuff.charm.sh/vhs/examples/font-family.gif">
</picture>

#### Set Width

Set the width of the terminal with the `Set Width` command.

```elixir
Set Width 300
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/width.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/width.gif">
  <img width="300" alt="Example of changing the width of the terminal" src="https://stuff.charm.sh/vhs/examples/width.gif">
</picture>

#### Set Height

Set the height of the terminal with the `Set Height` command.

```elixir
Set Height 1000
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/height.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/height.gif">
  <img width="300" alt="Example of changing the height of the terminal" src="https://stuff.charm.sh/vhs/examples/height.gif">
</picture>

#### Set Letter Spacing

Set the spacing between letters (tracking) with the `Set LetterSpacing`
Command.

```elixir
Set LetterSpacing 20
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/letter-spacing.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/letter-spacing.gif">
  <img width="600" alt="Example of changing the letter spacing to 20 pixels between characters" src="https://stuff.charm.sh/vhs/examples/letter-spacing.gif">
</picture>

#### Set Line Height

Set the spacing between lines with the `Set LineHeight` Command.

```elixir
Set LineHeight 1.8
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/line-height.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/line-height.gif">
  <img width="600" alt="Example of changing the line height to 1.8" src="https://stuff.charm.sh/vhs/examples/line-height.gif">
</picture>

#### Set Typing Speed

```elixir
Set TypingSpeed 500ms # 500ms
Set TypingSpeed 1s    # 1s
```

Set the typing speed of seconds per key press. For example, a typing speed of
`0.1` would result in a `0.1s` (`100ms`) delay between each character being typed.

This setting can also be overwritten per command with the `@<time>` syntax.

```elixir
Set TypingSpeed 0.1
Type "100ms delay per character"
Type@500ms "500ms delay per character"
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/typing-speed.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/typing-speed.gif">
  <img width="600" alt="Example of using the Type command in VHS" src="https://stuff.charm.sh/vhs/examples/typing-speed.gif">
</picture>

#### Set Theme

Set the theme of the terminal with the `Set Theme` command. The theme value
should be a JSON string with the base 16 colors and foreground + background.

```elixir
Set Theme { "name": "Whimsy", "black": "#535178", "red": "#ef6487", "green": "#5eca89", "yellow": "#fdd877", "blue": "#65aef7", "magenta": "#aa7ff0", "cyan": "#43c1be", "white": "#ffffff", "brightBlack": "#535178", "brightRed": "#ef6487", "brightGreen": "#5eca89", "brightYellow": "#fdd877", "brightBlue": "#65aef7", "brightMagenta": "#aa7ff0", "brightCyan": "#43c1be", "brightWhite": "#ffffff", "background": "#29283b", "foreground": "#b3b0d6", "selection": "#3d3c58", "cursor": "#b3b0d6" }
```

<img alt="Example of changing the theme to Whimsy" src="https://stuff.charm.sh/vhs/examples/theme.gif" width="600" />

You can also set themes by name:

```elixir
Set Theme "Catppuccin Frappe"
```

See the full list by running `vhs themes`, or in [THEMES.md](./THEMES.md).

#### Set Padding

Set the padding (in pixels) of the terminal frame with the `Set Padding`
command.

```elixir
Set Padding 0
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/padding.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/padding.gif">
  <img width="600" alt="Example of setting the padding" src="https://stuff.charm.sh/vhs/examples/padding.gif">
</picture>

#### Set Margin

Set the margin (in pixels) of the video with the `Set Margin` command.

```elixir
Set Margin 60
Set MarginFill "#6B50FF"
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://vhs.charm.sh/vhs-1miKMtNHenh7O4sv76TMwG.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://vhs.charm.sh/vhs-1miKMtNHenh7O4sv76TMwG.gif">
  <img width="600" alt="Example of setting the margin" src="https://vhs.charm.sh/vhs-1miKMtNHenh7O4sv76TMwG.gif">
</picture>

#### Set Window Bar

Set the type of window bar (Colorful, ColorfulRight, Rings, RingsRight) on the terminal window with the `Set WindowBar` command.

```elixir
Set WindowBar Colorful
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://vhs.charm.sh/vhs-4VgviCu38DbaGtbRzhtOUI.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://vhs.charm.sh/vhs-4VgviCu38DbaGtbRzhtOUI.gif">
  <img width="600" alt="Example of setting the margin" src="https://vhs.charm.sh/vhs-4VgviCu38DbaGtbRzhtOUI.gif">
</picture>

#### Set Border Radius

Set the border radius (in pixels) of the terminal window with the `Set BorderRadius` command.

```elixir
# You'll likely want to add a Margin + MarginFill if you use BorderRadius.
Set Margin 20
Set MarginFill "#674EFF"
Set BorderRadius 10
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://vhs.charm.sh/vhs-4nYoy6IsUKmleJANG7N1BH.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://vhs.charm.sh/vhs-4nYoy6IsUKmleJANG7N1BH.gif">
  <img width="400" alt="Example of setting the margin" src="https://vhs.charm.sh/vhs-4nYoy6IsUKmleJANG7N1BH.gif">
</picture>

#### Set Framerate

Set the rate at which VHS captures frames with the `Set Framerate` command.

```elixir
Set Framerate 60
```

#### Set Playback Speed

Set the playback speed of the final render.

```elixir
Set PlaybackSpeed 0.5 # Make output 2 times slower
Set PlaybackSpeed 1.0 # Keep output at normal speed (default)
Set PlaybackSpeed 2.0 # Make output 2 times faster
```

#### Set Loop Offset

Set the offset for when the GIF loop should begin. This allows you to make the
first frame of the GIF (generally used for previews) more interesting.

```elixir
Set LoopOffset 5 # Start the GIF at the 5th frame
Set LoopOffset 50% # Start the GIF halfway through
```

#### Set Cursor Blink

Set whether the cursor should blink. Enabled by default.

```elixir
Set CursorBlink false
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://vhs.charm.sh/vhs-3rMCb80VEkaDdTOJMCrxKy.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://vhs.charm.sh/vhs-3rMCb80VEkaDdTOJMCrxKy.gif">
  <img width="600" alt="Example of setting the cursor blink." src="https://vhs.charm.sh/vhs-3rMCb80VEkaDdTOJMCrxKy.gif">
</picture>

### Type

Use `Type` to emulate key presses. That is, you can use `Type` to script typing
in a terminal. Type is handy for both entering commands and interacting with
prompts and TUIs in the terminal. The command takes a string argument of the
characters to type.

You can set the standard typing speed with [`Set TypingSpeed`](#set-typing-speed)
and override it in places with a `@time` argument.

```elixir
# Type something
Type "Whatever you want"

# Type something really slowly!
Type@500ms "Slow down there, partner."
```

Escape single and double quotes with backticks.

```elixir
Type `VAR="Escaped"`
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/type.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/type.gif">
  <img width="600" alt="Example of using the Type command in VHS" src="https://stuff.charm.sh/vhs/examples/type.gif">
</picture>

### Keys

Key commands take an optional `@time` and optional repeat `count` for repeating
the key press every interval of `<time>`.

```
Key[@<time>] [count]
```

#### Backspace

Press the backspace key with the `Backspace` command.

```elixir
Backspace 18
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/backspace.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/backspace.gif">
  <img width="600" alt="Example of pressing the Backspace key 18 times" src="https://stuff.charm.sh/vhs/examples/backspace.gif">
</picture>

#### Ctrl

You can access the control modifier and send control sequences with the `Ctrl`
command.

```elixir
Ctrl+R
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/ctrl.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/ctrl.gif">
  <img width="600" alt="Example of pressing the Ctrl+R key to reverse search" src="https://stuff.charm.sh/vhs/examples/ctrl.gif">
</picture>

#### Enter

Press the enter key with the `Enter` command.

```elixir
Enter 2
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/enter.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/enter.gif">
  <img width="600" alt="Example of pressing the Enter key twice" src="https://stuff.charm.sh/vhs/examples/enter.gif">
</picture>

#### Arrow Keys

Press any of the arrow keys with the `Up`, `Down`, `Left`, `Right` commands.

```elixir
Up 2
Down 2
Left
Right
Left
Right
Type "B"
Type "A"
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/arrow.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/arrow.gif">
  <img width="600" alt="Example of pressing the arrow keys to navigate text" src="https://stuff.charm.sh/vhs/examples/arrow.gif">
</picture>

#### Tab

Enter a tab with the `Tab` command.

```elixir
Tab@500ms 2
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/tab.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/tab.gif">
  <img width="600" alt="Example of pressing the tab key twice for autocomplete" src="https://stuff.charm.sh/vhs/examples/tab.gif">
</picture>

#### Space

Press the space bar with the `Space` command.

```elixir
Space 10
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/space.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/space.gif">
  <img width="600" alt="Example of pressing the space key" src="https://stuff.charm.sh/vhs/examples/space.gif">
</picture>

#### Page Up / Down

Press the Page Up / Down keys with the `PageUp` or `PageDown` commands.

```elixir
PageUp 3
PageDown 5
```

### Wait

The `Wait` command allows you to wait for something to appear on the screen.
This is useful when you need to wait on something to complete, even if you don't
know how long it'll take, while including it in the recording like a spinner or
loading state.
The command takes a regular expression as an argument, and optionally allows to
set the duration to wait and if you want to check the whole screen or just the
last line (the scope).

```elixir
Wait
Wait            /World/
Wait+Screen     /World/
Wait+Line       /World/
Wait@10ms       /World/
Wait+Line@10ms  /World/
```

The default regular expression is `/>$/`, the wait timeout is `15s`, and the
default scope is `Line`.

### Sleep

The `Sleep` command allows you to continue capturing frames without interacting
with the terminal. This is useful when you need to wait on something to
complete while including it in the recording like a spinner or loading state.
The command takes a number argument in seconds.

```elixir
Sleep 0.5   # 500ms
Sleep 2     # 2s
Sleep 100ms # 100ms
Sleep 1s    # 1s
```

### Hide

The `Hide` command instructs VHS to stop capturing frames. It's useful to pause
a recording to perform hidden commands.

```elixir
Hide
```

This command is helpful for performing any setup and cleanup required to record
a GIF, such as building the latest version of a binary and removing the binary
once the demo is recorded.

```elixir
Output example.gif

# Setup
Hide
Type "go build -o example . && clear"
Enter
Show

# Recording...
Type 'Running ./example'
...
Enter

# Cleanup
Hide
Type 'rm example'
Enter
```

### Show

The `Show` command instructs VHS to begin capturing frames, again. It's useful
after a `Hide` command to resume frame recording for the output.

```elixir
Hide
Type "You won't see this being typed."
Show
Type "You will see this being typed."
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://stuff.charm.sh/vhs/examples/hide.gif">
  <source media="(prefers-color-scheme: light)" srcset="https://stuff.charm.sh/vhs/examples/hide.gif">
  <img width="600" alt="Example of typing something while hidden" src="https://stuff.charm.sh/vhs/examples/hide.gif">
</picture>

### Screenshot

The `Screenshot` command captures the current frame (png format).

```elixir
# At any point...
Screenshot examples/screenshot.png
```

### Copy / Paste

The `Copy` and `Paste` copy and paste the string from clipboard.

```elixir
Copy "https://github.com/charmbracelet"
Type "open "
Sleep 500ms
Paste
```

### Env

`Env` command sets the environment variable via key-value pair.

```elixir
Env HELLO "WORLD"

Type "echo $HELLO"
Enter
Sleep 1s
```

### Source

The `source` command allows you to execute commands from another tape.

```elixir
Source config.tape
```

---

## Continuous Integration

You can hook up VHS to your CI pipeline to keep your GIFs up-to-date with
the official VHS GitHub Action:

> [⚙️ charmbracelet/vhs-action](https://github.com/charmbracelet/vhs-action)

VHS can also be used for integration testing. Use the `.txt` or `.ascii` output
to generate golden files. Store these files in a git repository to ensure there
are no diffs between runs of the tape file.

```elixir
Output golden.ascii
```

## Syntax Highlighting

There’s a tree-sitter grammar for `.tape` files available for editors that
support syntax highlighting with tree-sitter:

> [🌳 charmbracelet/tree-sitter-vhs](https://github.com/charmbracelet/tree-sitter-vhs)

It works great with Neovim, Emacs, and so on!

## Contributing

See [contributing][contribute].

[contribute]: https://github.com/charmbracelet/vhs/contribute

## Feedback

We’d love to hear your thoughts on this project. Feel free to drop us a note!

- [Twitter](https://twitter.com/charmcli)
- [The Fediverse](https://mastodon.social/@charmcli)
- [Discord](https://charm.sh/chat)

## License

[MIT](https://github.com/charmbracelet/vhs/raw/main/LICENSE)

---

Part of [Charm](https://charm.sh).

<a href="https://charm.sh/">
  <img
    alt="The Charm logo"
    width="400"
    src="https://stuff.charm.sh/charm-badge.jpg"
  />
</a>

Charm热爱开源 • Charm loves open source



================================================
FILE: command.go
================================================
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/vhs/parser"
	"github.com/charmbracelet/vhs/token"
	"github.com/go-rod/rod/lib/input"
)

// Execute executes a command on a running instance of vhs.
func Execute(c parser.Command, v *VHS) error {
	err := CommandFuncs[c.Type](c, v)
	if err != nil {
		return fmt.Errorf("failed to execute command: %w", err)
	}

	if v.recording && v.Options.Test.Output != "" {
		err := v.SaveOutput()
		if err != nil {
			return fmt.Errorf("failed to save output: %w", err)
		}
	}

	return nil
}

// CommandFunc is a function that executes a command on a running
// instance of vhs.
type CommandFunc func(c parser.Command, v *VHS) error

// CommandFuncs maps command types to their executable functions.
var CommandFuncs = map[parser.CommandType]CommandFunc{
	token.BACKSPACE:  ExecuteKey(input.Backspace),
	token.DELETE:     ExecuteKey(input.Delete),
	token.INSERT:     ExecuteKey(input.Insert),
	token.DOWN:       ExecuteKey(input.ArrowDown),
	token.ENTER:      ExecuteKey(input.Enter),
	token.LEFT:       ExecuteKey(input.ArrowLeft),
	token.RIGHT:      ExecuteKey(input.ArrowRight),
	token.SPACE:      ExecuteKey(input.Space),
	token.UP:         ExecuteKey(input.ArrowUp),
	token.TAB:        ExecuteKey(input.Tab),
	token.ESCAPE:     ExecuteKey(input.Escape),
	token.PAGE_UP:    ExecuteKey(input.PageUp),
	token.PAGE_DOWN:  ExecuteKey(input.PageDown),
	token.HIDE:       ExecuteHide,
	token.REQUIRE:    ExecuteRequire,
	token.SHOW:       ExecuteShow,
	token.SET:        ExecuteSet,
	token.OUTPUT:     ExecuteOutput,
	token.SLEEP:      ExecuteSleep,
	token.TYPE:       ExecuteType,
	token.CTRL:       ExecuteCtrl,
	token.ALT:        ExecuteAlt,
	token.SHIFT:      ExecuteShift,
	token.ILLEGAL:    ExecuteNoop,
	token.SCREENSHOT: ExecuteScreenshot,
	token.COPY:       ExecuteCopy,
	token.PASTE:      ExecutePaste,
	token.ENV:        ExecuteEnv,
	token.WAIT:       ExecuteWait,
}

// ExecuteNoop is a no-op command that does nothing.
// Generally, this is used for Unknown commands when dealing with
// commands that are not recognized.
func ExecuteNoop(_ parser.Command, _ *VHS) error { return nil }

// ExecuteKey is a higher-order function that returns a CommandFunc to execute
// a key press for a given key. This is so that the logic for key pressing
// (since they are repeatable and delayable) can be re-used.
//
// i.e. ExecuteKey(input.ArrowDown) would return a CommandFunc that executes
// the ArrowDown key press.
func ExecuteKey(k input.Key) CommandFunc {
	return func(c parser.Command, v *VHS) error {
		typingSpeed, err := time.ParseDuration(c.Options)
		if err != nil {
			typingSpeed = v.Options.TypingSpeed
		}
		repeat, err := strconv.Atoi(c.Args)
		if err != nil {
			repeat = 1
		}
		for i := 0; i < repeat; i++ {
			err = v.Page.Keyboard.Type(k)
			if err != nil {
				return fmt.Errorf("failed to type key %c: %w", k, err)
			}
			time.Sleep(typingSpeed)
		}

		return nil
	}
}

// WaitTick is the amount of time to wait between checking for a match.
const WaitTick = 10 * time.Millisecond

// ExecuteWait is a CommandFunc that waits for a regex match for the given amount of time.
func ExecuteWait(c parser.Command, v *VHS) error {
	scope, rxStr, ok := strings.Cut(c.Args, " ")
	rx := v.Options.WaitPattern
	if ok {
		// This is validated on parse so using MustCompile reduces noise.
		rx = regexp.MustCompile(rxStr)
	}

	timeout := v.Options.WaitTimeout
	if c.Options != "" {
		t, err := time.ParseDuration(c.Options)
		if err != nil {
			// Shouldn't be possible due to parse validation.
			return fmt.Errorf("failed to parse duration: %w", err)
		}
		timeout = t
	}

	checkT := time.NewTicker(WaitTick)
	defer checkT.Stop()
	timeoutT := time.NewTimer(timeout)
	defer timeoutT.Stop()

	for {
		var last string
		switch scope {
		case "Line":
			line, err := v.CurrentLine()
			if err != nil {
				return fmt.Errorf("failed to get current line: %w", err)
			}
			last = line

			if rx.MatchString(line) {
				return nil
			}
		case "Screen":
			lines, err := v.Buffer()
			if err != nil {
				return fmt.Errorf("failed to get buffer: %w", err)
			}
			last = strings.Join(lines, "\n")

			if rx.MatchString(last) {
				return nil
			}
		default:
			// Should be impossible due to parse validation, but we don't want to
			// hang if it does happen due to a bug.
			return fmt.Errorf("invalid scope %q", scope)
		}

		select {
		case <-checkT.C:
			continue
		case <-timeoutT.C:
			return fmt.Errorf("timeout waiting for %q to match %s; last value was: %s", c.Args, rx.String(), last)
		}
	}
}

// ExecuteCtrl is a CommandFunc that presses the argument keys and/or modifiers
// with the ctrl key held down on the running instance of vhs.
func ExecuteCtrl(c parser.Command, v *VHS) error {
	// Create key combination by holding ControlLeft
	action := v.Page.KeyActions().Press(input.ControlLeft)
	keys := strings.Split(c.Args, " ")

	for i, key := range keys {
		var inputKey *input.Key

		switch key {
		case "Shift":
			inputKey = &input.ShiftLeft
		case "Alt":
			inputKey = &input.AltLeft
		case "Enter":
			inputKey = &input.Enter
		case "Space":
			inputKey = &input.Space
		case "Backspace":
			inputKey = &input.Backspace
		default:
			r := rune(key[0])
			if k, ok := keymap[r]; ok {
				inputKey = &k
			}
		}

		// Press or hold key in case it's valid
		if inputKey != nil {
			if i != len(keys)-1 {
				action.Press(*inputKey)
			} else {
				// Other keys will remain pressed until the combination reaches the end
				action.Type(*inputKey)
			}
		}
	}

	err := action.Do()
	if err != nil {
		return fmt.Errorf("failed to type key %s: %w", c.Args, err)
	}

	return nil
}

// ExecuteAlt is a CommandFunc that presses the argument key with the alt key
// held down on the running instance of vhs.
func ExecuteAlt(c parser.Command, v *VHS) error {
	err := v.Page.Keyboard.Press(input.AltLeft)
	if err != nil {
		return fmt.Errorf("failed to press Alt key: %w", err)
	}
	if k, ok := token.Keywords[c.Args]; ok { //nolint:nestif
		switch k {
		case token.ENTER:
			err = v.Page.Keyboard.Type(input.Enter)
			if err != nil {
				return fmt.Errorf("failed to type Enter key: %w", err)
			}
		case token.TAB:
			err := v.Page.Keyboard.Type(input.Tab)
			if err != nil {
				return fmt.Errorf("failed to type Tab key: %w", err)
			}
		}
	} else {
		for _, r := range c.Args {
			if k, ok := keymap[r]; ok {
				err = v.Page.Keyboard.Type(k)
				if err != nil {
					return fmt.Errorf("failed to type key %c: %w", r, err)
				}
			}
		}
	}

	err = v.Page.Keyboard.Release(input.AltLeft)
	if err != nil {
		return fmt.Errorf("failed to release Alt key: %w", err)
	}

	return nil
}

// ExecuteShift is a CommandFunc that presses the argument key with the shift
// key held down on the running instance of vhs.
func ExecuteShift(c parser.Command, v *VHS) error {
	err := v.Page.Keyboard.Press(input.ShiftLeft)
	if err != nil {
		return fmt.Errorf("failed to press Shift key: %w", err)
	}

	if k, ok := token.Keywords[c.Args]; ok { //nolint:nestif
		switch k {
		case token.ENTER:
			err = v.Page.Keyboard.Type(input.Enter)
			if err != nil {
				return fmt.Errorf("failed to type Enter key: %w", err)
			}
		case token.TAB:
			err = v.Page.Keyboard.Type(input.Tab)
			if err != nil {
				return fmt.Errorf("failed to type Tab key: %w", err)
			}
		}
	} else {
		for _, r := range c.Args {
			if k, ok := keymap[r]; ok {
				err = v.Page.Keyboard.Type(k)
				if err != nil {
					return fmt.Errorf("failed to type key %c: %w", r, err)
				}
			}
		}
	}

	err = v.Page.Keyboard.Release(input.ShiftLeft)
	if err != nil {
		return fmt.Errorf("failed to release Shift key: %w", err)
	}

	return nil
}

// ExecuteHide is a CommandFunc that starts or stops the recording of the vhs.
func ExecuteHide(_ parser.Command, v *VHS) error {
	v.PauseRecording()
	return nil
}

// ExecuteRequire is a CommandFunc that checks if all the binaries mentioned in the
// Require command are present. If not, it exits with a non-zero error.
func ExecuteRequire(c parser.Command, _ *VHS) error {
	_, err := exec.LookPath(c.Args)
	return err //nolint:wrapcheck
}

// ExecuteShow is a CommandFunc that resumes the recording of the vhs.
func ExecuteShow(_ parser.Command, v *VHS) error {
	v.ResumeRecording()
	return nil
}

// ExecuteSleep sleeps for the desired time specified through the argument of
// the Sleep command.
func ExecuteSleep(c parser.Command, _ *VHS) error {
	dur, err := time.ParseDuration(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse duration: %w", err)
	}
	time.Sleep(dur)
	return nil
}

// ExecuteType types the argument string on the running instance of vhs.
func ExecuteType(c parser.Command, v *VHS) error {
	typingSpeed := v.Options.TypingSpeed
	if c.Options != "" {
		var err error
		typingSpeed, err = time.ParseDuration(c.Options)
		if err != nil {
			return fmt.Errorf("failed to parse typing speed: %w", err)
		}
	}
	for _, r := range c.Args {
		k, ok := keymap[r]
		if ok {
			err := v.Page.Keyboard.Type(k)
			if err != nil {
				return fmt.Errorf("failed to type key %c: %w", r, err)
			}
		} else {
			err := v.Page.MustElement("textarea").Input(string(r))
			if err != nil {
				return fmt.Errorf("failed to input text: %w", err)
			}

			v.Page.MustWaitIdle()
		}
		time.Sleep(typingSpeed)
	}

	return nil
}

// ExecuteOutput applies the output on the vhs videos.
func ExecuteOutput(c parser.Command, v *VHS) error {
	switch c.Options {
	case ".mp4":
		v.Options.Video.Output.MP4 = c.Args
	case ".test", ".ascii", ".txt":
		v.Options.Test.Output = c.Args
	case ".png":
		v.Options.Video.Output.Frames = c.Args
	case ".webm":
		v.Options.Video.Output.WebM = c.Args
	default:
		v.Options.Video.Output.GIF = c.Args
	}

	return nil
}

// ExecuteCopy copies text to the clipboard.
func ExecuteCopy(c parser.Command, _ *VHS) error {
	return clipboard.WriteAll(c.Args) //nolint:wrapcheck
}

// ExecuteEnv sets env with given key-value pair.
func ExecuteEnv(c parser.Command, _ *VHS) error {
	return os.Setenv(c.Options, c.Args) //nolint:wrapcheck
}

// ExecutePaste pastes text from the clipboard.
func ExecutePaste(_ parser.Command, v *VHS) error {
	clip, err := clipboard.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read clipboard: %w", err)
	}
	for _, r := range clip {
		k, ok := keymap[r]
		if ok {
			err = v.Page.Keyboard.Type(k)
			if err != nil {
				return fmt.Errorf("failed to type key %c: %w", r, err)
			}
		} else {
			err = v.Page.MustElement("textarea").Input(string(r))
			if err != nil {
				return fmt.Errorf("failed to input text: %w", err)
			}
			v.Page.MustWaitIdle()
		}
	}

	return nil
}

// Settings maps the Set commands to their respective functions.
var Settings = map[string]CommandFunc{
	"FontFamily":    ExecuteSetFontFamily,
	"FontSize":      ExecuteSetFontSize,
	"Framerate":     ExecuteSetFramerate,
	"Height":        ExecuteSetHeight,
	"LetterSpacing": ExecuteSetLetterSpacing,
	"LineHeight":    ExecuteSetLineHeight,
	"PlaybackSpeed": ExecuteSetPlaybackSpeed,
	"Padding":       ExecuteSetPadding,
	"Theme":         ExecuteSetTheme,
	"TypingSpeed":   ExecuteSetTypingSpeed,
	"Width":         ExecuteSetWidth,
	"Shell":         ExecuteSetShell,
	"LoopOffset":    ExecuteLoopOffset,
	"MarginFill":    ExecuteSetMarginFill,
	"Margin":        ExecuteSetMargin,
	"WindowBar":     ExecuteSetWindowBar,
	"WindowBarSize": ExecuteSetWindowBarSize,
	"BorderRadius":  ExecuteSetBorderRadius,
	"WaitPattern":   ExecuteSetWaitPattern,
	"WaitTimeout":   ExecuteSetWaitTimeout,
	"CursorBlink":   ExecuteSetCursorBlink,
}

// ExecuteSet applies the settings on the running vhs specified by the
// option and argument pass to the command.
func ExecuteSet(c parser.Command, v *VHS) error {
	return Settings[c.Options](c, v)
}

// ExecuteSetFontSize applies the font size on the vhs.
func ExecuteSetFontSize(c parser.Command, v *VHS) error {
	fontSize, err := strconv.Atoi(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse font size: %w", err)
	}
	v.Options.FontSize = fontSize
	_, err = v.Page.Eval(fmt.Sprintf("() => term.options.fontSize = %d", fontSize))
	if err != nil {
		return fmt.Errorf("failed to set font size: %w", err)
	}

	// When changing the font size only the canvas dimensions change which are
	// scaled back during the render to fit the aspect ration and dimensions.
	//
	// We need to call term.fit to ensure that everything is resized properly.
	_, err = v.Page.Eval("term.fit")
	if err != nil {
		return fmt.Errorf("failed to fit terminal: %w", err)
	}

	return nil
}

// ExecuteSetFontFamily applies the font family on the vhs.
func ExecuteSetFontFamily(c parser.Command, v *VHS) error {
	v.Options.FontFamily = c.Args
	_, err := v.Page.Eval(fmt.Sprintf("() => term.options.fontFamily = '%s'", withSymbolsFallback(c.Args)))
	if err != nil {
		return fmt.Errorf("failed to set font family: %w", err)
	}

	return nil
}

// ExecuteSetHeight applies the height on the vhs.
func ExecuteSetHeight(c parser.Command, v *VHS) error {
	height, err := strconv.Atoi(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse height: %w", err)
	}
	v.Options.Video.Style.Height = height

	return nil
}

// ExecuteSetWidth applies the width on the vhs.
func ExecuteSetWidth(c parser.Command, v *VHS) error {
	width, err := strconv.Atoi(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse width: %w", err)
	}
	v.Options.Video.Style.Width = width

	return nil
}

// ExecuteSetShell applies the shell on the vhs.
func ExecuteSetShell(c parser.Command, v *VHS) error {
	s, ok := Shells[c.Args]
	if !ok {
		return fmt.Errorf("invalid shell %s", c.Args)
	}

	v.Options.Shell = s
	return nil
}

const (
	bitSize = 64
	base    = 10
)

// ExecuteSetLetterSpacing applies letter spacing (also known as tracking) on
// the vhs.
func ExecuteSetLetterSpacing(c parser.Command, v *VHS) error {
	letterSpacing, err := strconv.ParseFloat(c.Args, bitSize)
	if err != nil {
		return fmt.Errorf("failed to parse letter spacing: %w", err)
	}

	v.Options.LetterSpacing = letterSpacing
	_, err = v.Page.Eval(fmt.Sprintf("() => term.options.letterSpacing = %f", letterSpacing))
	if err != nil {
		return fmt.Errorf("failed to set letter spacing: %w", err)
	}

	return nil
}

// ExecuteSetLineHeight applies the line height on the vhs.
func ExecuteSetLineHeight(c parser.Command, v *VHS) error {
	lineHeight, err := strconv.ParseFloat(c.Args, bitSize)
	if err != nil {
		return fmt.Errorf("failed to parse line height: %w", err)
	}

	v.Options.LineHeight = lineHeight
	_, err = v.Page.Eval(fmt.Sprintf("() => term.options.lineHeight = %f", lineHeight))
	if err != nil {
		return fmt.Errorf("failed to set line height: %w", err)
	}

	return nil
}

// ExecuteSetTheme applies the theme on the vhs.
func ExecuteSetTheme(c parser.Command, v *VHS) error {
	var err error
	v.Options.Theme, err = getTheme(c.Args)
	if err != nil {
		return err
	}

	bts, err := json.Marshal(v.Options.Theme)
	if err != nil {
		return fmt.Errorf("failed to marshal theme: %w", err)
	}

	_, err = v.Page.Eval(fmt.Sprintf("() => term.options.theme = %s", string(bts)))
	if err != nil {
		return fmt.Errorf("failed to set theme: %w", err)
	}

	v.Options.Video.Style.BackgroundColor = v.Options.Theme.Background
	v.Options.Video.Style.WindowBarColor = v.Options.Theme.Background

	return nil
}

// ExecuteSetTypingSpeed applies the default typing speed on the vhs.
func ExecuteSetTypingSpeed(c parser.Command, v *VHS) error {
	typingSpeed, err := time.ParseDuration(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse typing speed: %w", err)
	}

	v.Options.TypingSpeed = typingSpeed
	return nil
}

// ExecuteSetWaitTimeout applies the default wait timeout on the vhs.
func ExecuteSetWaitTimeout(c parser.Command, v *VHS) error {
	waitTimeout, err := time.ParseDuration(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse wait timeout: %w", err)
	}
	v.Options.WaitTimeout = waitTimeout
	return nil
}

// ExecuteSetWaitPattern applies the default wait pattern on the vhs.
func ExecuteSetWaitPattern(c parser.Command, v *VHS) error {
	rx, err := regexp.Compile(c.Args)
	if err != nil {
		return fmt.Errorf("failed to compile regexp: %w", err)
	}
	v.Options.WaitPattern = rx
	return nil
}

// ExecuteSetPadding applies the padding on the vhs.
func ExecuteSetPadding(c parser.Command, v *VHS) error {
	padding, err := strconv.Atoi(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse padding: %w", err)
	}

	v.Options.Video.Style.Padding = padding
	return nil
}

// ExecuteSetFramerate applies the framerate on the vhs.
func ExecuteSetFramerate(c parser.Command, v *VHS) error {
	framerate, err := strconv.ParseInt(c.Args, base, 0)
	if err != nil {
		return fmt.Errorf("failed to parse framerate: %w", err)
	}

	v.Options.Video.Framerate = int(framerate)
	return nil
}

// ExecuteSetPlaybackSpeed applies the playback speed option on the vhs.
func ExecuteSetPlaybackSpeed(c parser.Command, v *VHS) error {
	playbackSpeed, err := strconv.ParseFloat(c.Args, bitSize)
	if err != nil {
		return fmt.Errorf("failed to parse playback speed: %w", err)
	}

	v.Options.Video.PlaybackSpeed = playbackSpeed
	return nil
}

// ExecuteLoopOffset applies the loop offset option on the vhs.
func ExecuteLoopOffset(c parser.Command, v *VHS) error {
	loopOffset, err := strconv.ParseFloat(strings.TrimRight(c.Args, "%"), bitSize)
	if err != nil {
		return fmt.Errorf("failed to parse loop offset: %w", err)
	}

	v.Options.LoopOffset = loopOffset
	return nil
}

// ExecuteSetMarginFill sets vhs margin fill.
func ExecuteSetMarginFill(c parser.Command, v *VHS) error {
	v.Options.Video.Style.MarginFill = c.Args
	return nil
}

// ExecuteSetMargin sets vhs margin size.
func ExecuteSetMargin(c parser.Command, v *VHS) error {
	margin, err := strconv.Atoi(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse margin: %w", err)
	}

	v.Options.Video.Style.Margin = margin
	return nil
}

// ExecuteSetWindowBar sets window bar type.
func ExecuteSetWindowBar(c parser.Command, v *VHS) error {
	v.Options.Video.Style.WindowBar = c.Args
	return nil
}

// ExecuteSetWindowBarSize sets window bar size.
func ExecuteSetWindowBarSize(c parser.Command, v *VHS) error {
	windowBarSize, err := strconv.Atoi(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse window bar size: %w", err)
	}

	v.Options.Video.Style.WindowBarSize = windowBarSize
	return nil
}

// ExecuteSetBorderRadius sets corner radius.
func ExecuteSetBorderRadius(c parser.Command, v *VHS) error {
	borderRadius, err := strconv.Atoi(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse border radius: %w", err)
	}

	v.Options.Video.Style.BorderRadius = borderRadius
	return nil
}

// ExecuteSetCursorBlink sets cursor blinking.
func ExecuteSetCursorBlink(c parser.Command, v *VHS) error {
	var err error
	v.Options.CursorBlink, err = strconv.ParseBool(c.Args)
	if err != nil {
		return fmt.Errorf("failed to parse cursor blink: %w", err)
	}

	return nil
}

// ExecuteScreenshot is a CommandFunc that indicates a new screenshot must be taken.
func ExecuteScreenshot(c parser.Command, v *VHS) error {
	v.ScreenshotNextFrame(c.Args)
	return nil
}

func getTheme(s string) (Theme, error) {
	if strings.TrimSpace(s) == "" {
		return DefaultTheme, nil
	}
	switch s[0] {
	case '{':
		return getJSONTheme(s)
	default:
		return findTheme(s)
	}
}

func getJSONTheme(s string) (Theme, error) {
	var t Theme
	if err := json.Unmarshal([]byte(s), &t); err != nil {
		return DefaultTheme, fmt.Errorf("invalid `Set Theme %q: %w`", s, err)
	}
	return t, nil
}



================================================
FILE: command_test.go
================================================
package main

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/vhs/parser"
)

func TestCommand(t *testing.T) {
	const numberOfCommands = 29
	if len(parser.CommandTypes) != numberOfCommands {
		t.Errorf("Expected %d commands, got %d", numberOfCommands, len(parser.CommandTypes))
	}

	const numberOfCommandFuncs = 29
	if len(CommandFuncs) != numberOfCommandFuncs {
		t.Errorf("Expected %d commands, got %d", numberOfCommandFuncs, len(CommandFuncs))
	}
}

func TestExecuteSetTheme(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		theme, err := getTheme("  ")
		requireNoErr(t, err)
		requireDefaultTheme(t, theme)
	})
	t.Run("named", func(t *testing.T) {
		theme, err := getTheme("Andromeda")
		requireNoErr(t, err)
		requireNotDefaultTheme(t, theme)
	})
	t.Run("json", func(t *testing.T) {
		theme, err := getTheme(`{"background": "#29283b"}`)
		requireNoErr(t, err)
		requireNotDefaultTheme(t, theme)
		if "#29283b" != theme.Background {
			t.Errorf("wrong background, expected %q, got %q", "#29283b", theme.Background)
		}
	})
	t.Run("suggestion", func(t *testing.T) {
		theme, err := getTheme("cattppuccin latt")
		requireEqualErr(t, err, "invalid `Set Theme \"cattppuccin latt\"`: did you mean \"Catppuccin Latte\"")
		requireDefaultTheme(t, theme)
	})
	t.Run("invalid json", func(t *testing.T) {
		theme, err := getTheme(`{"background`)
		requireErr(t, err)
		requireDefaultTheme(t, theme)
	})
	t.Run("unknown theme", func(t *testing.T) {
		theme, err := getTheme("foobar")
		requireErr(t, err)
		requireDefaultTheme(t, theme)
	})
}

func requireErr(tb testing.TB, err error) {
	tb.Helper()
	if err == nil {
		tb.Fatalf("expected an error, got nil")
	}
}

func requireEqualErr(tb testing.TB, err1 error, err2 string) {
	tb.Helper()
	if err1 == nil {
		tb.Fatalf("expected an error, got nil")
	}
	if err1.Error() != err2 {
		tb.Fatalf("errors do not match: %q != %q", err1.Error(), err2)
	}
}

func requireNoErr(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatalf("expected no error, got: %v", err)
	}
}

func requireDefaultTheme(tb testing.TB, theme Theme) {
	tb.Helper()
	if !reflect.DeepEqual(DefaultTheme, theme) {
		tb.Fatalf("expected theme to be the default theme, got something else: %+v", theme)
	}
}

func requireNotDefaultTheme(tb testing.TB, theme Theme) {
	tb.Helper()
	if reflect.DeepEqual(DefaultTheme, theme) {
		tb.Fatalf("expected theme to be different from the default theme, got the default instead")
	}
}



================================================
FILE: Dockerfile
================================================
FROM tsl0922/ttyd:alpine as ttyd
FROM alpine:latest as fontcollector

# Install Fonts
RUN apk add --no-cache \
    --repository=http://dl-cdn.alpinelinux.org/alpine/edge/main \
    --repository=http://dl-cdn.alpinelinux.org/alpine/edge/community \
    --repository=http://dl-cdn.alpinelinux.org/alpine/edge/testing \
    font-adobe-source-code-pro font-source-code-pro-nerd \
    font-dejavu font-dejavu-sans-mono-nerd \
    font-fira-code font-fira-code-nerd \
    font-hack font-hack-nerd \
    font-ibm-plex-mono-nerd \
    font-inconsolata font-inconsolata-nerd \
    font-jetbrains-mono font-jetbrains-mono-nerd \
    font-liberation font-liberation-mono-nerd \
    font-noto \
    font-roboto-mono \
    font-ubuntu font-ubuntu-mono-nerd \
    font-noto-emoji

FROM debian:stable-slim

RUN apt-get update

# Add fonts
COPY --from=fontcollector /usr/share/fonts/ /usr/share/fonts

# Install latest ttyd
COPY --from=ttyd /usr/bin/ttyd /usr/bin/ttyd

# Expose port
EXPOSE 1976

# Create volume
VOLUME /vhs
WORKDIR /vhs

# Install Dependencies
RUN apt-get -y install ffmpeg chromium bash

# Create user
RUN useradd -u 1976 -U -s /bin/false vhs
# Mimic alpine default color option
RUN echo 'alias ls="ls --color"' >> ~/.bashrc
# Install
COPY vhs /usr/bin/

ENV VHS_PORT "1976"
ENV VHS_HOST "0.0.0.0"
ENV VHS_GID "1976"
ENV VHS_UID "1976"
ENV VHS_KEY_PATH "/vhs/vhs"
ENV VHS_AUTHORIZED_KEYS_PATH ""
ENV VHS_NO_SANDBOX "true"

ENTRYPOINT ["/usr/bin/vhs"]



================================================
FILE: draw.go
================================================
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

type circle struct {
	p image.Point
	r int
}

const (
	white = 0xFF
	black = 0x17
)

func (c *circle) ColorModel() color.Model {
	return color.AlphaModel
}

func (c *circle) Bounds() image.Rectangle {
	return image.Rect(
		c.p.X-c.r,
		c.p.Y-c.r,
		c.p.X+c.r,
		c.p.Y+c.r,
	)
}

const (
	halfPixel      = 0.5
	doublingFactor = 2
)

func double(i int) int { return i * doublingFactor }
func half(i int) int   { return i / doublingFactor }

func (c *circle) At(x, y int) color.Color {
	// Prepare points for circle calculations.
	// We subtract 1 from the radius to leave space for
	// antialiased pixels.
	xx := float64(x-c.p.X) + halfPixel
	yy := float64(y-c.p.Y) + halfPixel
	rr := float64(c.r) - 1

	// The distance from this pixel to the closest point
	// in the circle.
	dist := math.Sqrt(xx*xx+yy*yy) - rr

	if dist < 0 {
		// This pixel is inside the circle
		return color.Alpha{white}
	} else if dist <= 1 {
		// This pixel is partly inside the circle
		// and needs antialiasing
		return color.Alpha{
			uint8((1 - dist) * white),
		}
	}

	// This pixel is outside the circle
	// and should be fully transparent
	return color.Alpha{0x00}
}

type rect struct {
	pa image.Point
	pb image.Point
}

func (r *rect) ColorModel() color.Model {
	return color.AlphaModel
}

func (r *rect) Bounds() image.Rectangle {
	return image.Rect(r.pa.X, r.pa.Y, r.pb.X, r.pb.Y)
}

func (r *rect) At(x, y int) color.Color {
	if (x >= r.pa.X) &&
		(x < r.pb.X) &&
		(y >= r.pa.Y) &&
		(y < r.pb.Y) {
		return color.Alpha{white}
	}
	return color.Alpha{0x00}
}

type roundedrect struct {
	pa     image.Point
	pb     image.Point
	radius int
}

func (r *roundedrect) ColorModel() color.Model {
	return color.AlphaModel
}

func (r *roundedrect) Bounds() image.Rectangle {
	return image.Rect(r.pa.X, r.pa.Y, r.pb.X, r.pb.Y)
}

func (r *roundedrect) At(x, y int) color.Color {
	// Top-left corner
	if (x >= r.pa.X) &&
		(x < r.pa.X+r.radius) &&
		(y >= r.pa.Y) &&
		(y < r.pa.Y+r.radius) {
		c := circle{
			image.Point{
				r.radius,
				r.radius,
			},
			// Add one to corner radius so that
			// fully-opaque pixels match the rectangle.
			// The outermost pixels of a circle are
			// always antialiased and thus transparent.
			r.radius + 1,
		}
		return c.At(x, y)
	}

	// Top-right corner
	if (x >= r.pb.X-r.radius) &&
		(x < r.pb.X) &&
		(y >= r.pa.Y) &&
		(y < r.pa.Y+r.radius) {
		c := circle{
			image.Point{
				r.pb.X - r.radius,
				r.radius,
			},
			r.radius + 1,
		}
		return c.At(x, y)
	}

	// Bottom-left corner
	if (x >= r.pa.X) &&
		(x < r.pa.X+r.radius) &&
		(y >= r.pb.Y-r.radius) &&
		(y < r.pb.Y) {
		c := circle{
			image.Point{
				r.radius,
				r.pb.Y - r.radius,
			},
			r.radius + 1,
		}
		return c.At(x, y)
	}

	// Bottom-right corner
	if (x >= r.pb.X-r.radius) &&
		(x < r.pb.X) &&
		(y >= r.pb.Y-r.radius) &&
		(y < r.pb.Y) {
		c := circle{
			image.Point{
				r.pb.X - r.radius,
				r.pb.Y - r.radius,
			},
			r.radius + 1,
		}
		return c.At(x, y)
	}

	return color.Alpha{white}
}

// MakeBorderRadiusMask a mask to round a terminal's corners.
func MakeBorderRadiusMask(width, height, radius int, targetpng string) {
	img := image.NewGray(
		image.Rectangle{
			image.Point{0, 0},
			image.Point{width, height},
		},
	)

	// Fill image with black
	draw.DrawMask(
		img, img.Bounds(), &image.Uniform{color.Gray{0x00}}, image.Point{0, 0},
		&rect{image.Point{0, 0}, image.Point{width, height}},
		image.Point{0, 0}, draw.Src,
	)

	// Put mask in white on top
	draw.DrawMask(
		img, img.Bounds(), &image.Uniform{color.Gray{white}}, image.Point{0, 0},
		&roundedrect{image.Point{0, 0}, image.Point{width, height}, radius},
		image.Point{0, 0}, draw.Over,
	)

	f, err := os.Create(targetpng)
	if err != nil {
		fmt.Println(ErrorStyle.Render("Could not draw Border Mask: unable to save file."))
	} else {
		err = png.Encode(f, img)
	}

	if err != nil {
		fmt.Println(ErrorStyle.Render("Could not draw Border Mask: encoding failed."))
	}
}

// MakeWindowBar a window bar and save it to a file.
func MakeWindowBar(termWidth, termHeight int, opts StyleOptions, file string) {
	var err error
	switch opts.WindowBar {
	case "Colorful":
		err = makeColorfulBar(termWidth, termHeight, false, opts, file)
	case "ColorfulRight":
		err = makeColorfulBar(termWidth, termHeight, true, opts, file)
	case "Rings":
		err = makeRingBar(termWidth, termHeight, false, opts, file)
	case "RingsRight":
		err = makeRingBar(termWidth, termHeight, true, opts, file)
	}

	if err != nil {
		fmt.Println(ErrorStyle.Render("Couldn't draw Bar: encoding failed"))
	}
}

const (
	barToDotRatio       = 6
	barToDotBorderRatio = 5
)

func makeColorfulBar(termWidth int, termHeight int, isRight bool, opts StyleOptions, targetpng string) error {
	// Radius of dots
	dotRad := opts.WindowBarSize / barToDotRatio
	dotDia := double(dotRad)
	// Space between dots and edge
	dotGap := half(opts.WindowBarSize - dotDia)
	// Space between dot centers
	dotSpace := dotDia + opts.WindowBarSize/barToDotRatio

	// Dimensions of bar image
	width := termWidth
	height := termHeight + opts.WindowBarSize

	img := image.NewRGBA(
		image.Rectangle{
			image.Point{0, 0},
			image.Point{width, height},
		},
	)

	bg, _ := parseHexColor(opts.WindowBarColor)
	dotA := color.RGBA{white, 0x4F, 0x4D, white}
	dotB := color.RGBA{0xFE, 0xBB, 0x00, white}
	dotC := color.RGBA{0x00, 0xCC, 0x1D, white}

	var pta, ptb, ptc image.Point
	if isRight {
		pta = image.Point{termWidth - (dotGap + dotRad), dotRad + dotGap}
		ptb = image.Point{termWidth - (dotGap + dotRad + dotSpace), dotRad + dotGap}
		ptc = image.Point{termWidth - (dotGap + dotRad + 2*dotSpace), dotRad + dotGap}
	} else {
		pta = image.Point{dotGap + dotRad, dotRad + dotGap}
		ptb = image.Point{dotGap + dotRad + dotSpace, dotRad + dotGap}
		ptc = image.Point{dotGap + dotRad + 2*dotSpace, dotRad + dotGap}
	}

	draw.DrawMask(
		img, img.Bounds(), &image.Uniform{bg}, image.Point{0, 0},
		&rect{image.Point{0, 0}, image.Point{width, height}},
		image.Point{0, 0}, draw.Src,
	)

	draw.DrawMask(
		img,
		img.Bounds(),
		&image.Uniform{dotA},
		image.Point{0, 0},
		&circle{pta, dotRad},
		image.Point{0, 0},
		draw.Over,
	)

	draw.DrawMask(
		img,
		img.Bounds(),
		&image.Uniform{dotB},
		image.Point{0, 0},
		&circle{ptb, dotRad},
		image.Point{0, 0},
		draw.Over,
	)

	draw.DrawMask(
		img,
		img.Bounds(),
		&image.Uniform{dotC},
		image.Point{0, 0},
		&circle{ptc, dotRad},
		image.Point{0, 0},
		draw.Over,
	)

	f, err := os.Create(targetpng)
	if err != nil {
		fmt.Println(ErrorStyle.Render("Couldn't draw colorful bar: unable to save file."))
	} else {
		err = png.Encode(f, img)
	}
	return err //nolint:wrapcheck
}

func makeRingBar(termWidth int, termHeight int, isRight bool, opts StyleOptions, targetpng string) error {
	// Radius of dots
	outerRad := opts.WindowBarSize / barToDotBorderRatio
	outerDia := double(outerRad)
	innerRad := double(outerDia) / barToDotBorderRatio
	// Space between dots and edge
	ringGap := half(opts.WindowBarSize - outerDia)
	// Space between dot centers
	ringSpace := outerDia + opts.WindowBarSize/barToDotRatio

	// Dimensions of bar image
	width := termWidth
	height := termHeight + opts.WindowBarSize

	img := image.NewRGBA(
		image.Rectangle{
			image.Point{0, 0},
			image.Point{width, height},
		},
	)

	bg, _ := parseHexColor(opts.WindowBarColor)
	ring := color.RGBA{0x33, 0x33, 0x33, white}

	draw.DrawMask(
		img, img.Bounds(), &image.Uniform{bg}, image.Point{0, 0},
		&rect{image.Point{0, 0}, image.Point{width, height}},
		image.Point{0, 0}, draw.Src,
	)

	for i := 0; i <= 2; i++ {
		var pt image.Point
		if isRight {
			pt = image.Point{
				termWidth - (ringGap + outerRad + i*ringSpace),
				outerRad + ringGap,
			}
		} else {
			pt = image.Point{
				ringGap + outerRad + i*ringSpace,
				outerRad + ringGap,
			}
		}

		draw.DrawMask(
			img,
			img.Bounds(),
			&image.Uniform{ring},
			image.Point{0, 0},
			&circle{pt, outerRad},
			image.Point{0, 0},
			draw.Over,
		)

		draw.DrawMask(
			img,
			img.Bounds(),
			&image.Uniform{bg},
			image.Point{0, 0},
			&circle{pt, innerRad},
			image.Point{0, 0},
			draw.Over,
		)
	}

	f, err := os.Create(targetpng)
	if err != nil {
		fmt.Println(ErrorStyle.Render("Couldn't draw ring bar: unable to save file."))
	} else {
		err = png.Encode(f, img)
	}
	return err //nolint:wrapcheck
}

//nolint:mnd
func parseHexColor(s string) (c color.RGBA, err error) {
	c.R, c.G, c.B, c.A = black, black, black, white
	switch len(s) {
	case 7:
		_, err = fmt.Sscanf(s, "#%02x%02x%02x", &c.R, &c.G, &c.B)
	case 6:
		_, err = fmt.Sscanf(s, "%02x%02x%02x", &c.R, &c.G, &c.B)
	case 4:
		_, err = fmt.Sscanf(s, "#%1x%1x%1x", &c.R, &c.G, &c.B)
		// Double the hex digits:
		c.R *= 17
		c.G *= 17
		c.B *= 17
	case 3:
		_, err = fmt.Sscanf(s, "%1x%1x%1x", &c.R, &c.G, &c.B)
		// Double the hex digits:
		c.R *= 17
		c.G *= 17
		c.B *= 17
	default:
		err = fmt.Errorf("%s color of invalid length", s)
	}
	return
}



================================================
FILE: embed.go
================================================
package main

import _ "embed"

//go:embed examples/demo.tape
var demoTape []byte



================================================
FILE: error.go
================================================
package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/vhs/parser"
)

// InvalidSyntaxError is returned when the parser encounters one or more errors.
type InvalidSyntaxError struct {
	Errors []parser.Error
}

func (e InvalidSyntaxError) Error() string {
	return fmt.Sprintf("parser: %d error(s)", len(e.Errors))
}

// ErrorColumnOffset is the number of columns that an error should be printed
// to the left to account for the line number.
const ErrorColumnOffset = 5

// Underline returns a string of ^ characters which helps underline the problematic token
// in a parser.Error.
func Underline(n int) string {
	return ErrorStyle.Render(strings.Repeat("^", n))
}

// LineNumber returns a formatted version of the given line number.
func LineNumber(line int) string {
	return LineNumberStyle.Render(fmt.Sprintf(" %2d │ ", line))
}

func printError(out io.Writer, tape string, err parser.Error) {
	lines := strings.Split(tape, "\n")

	_, _ = fmt.Fprint(out, LineNumber(err.Token.Line))
	_, _ = fmt.Fprintln(out, lines[err.Token.Line-1])
	_, _ = fmt.Fprint(out, strings.Repeat(" ", err.Token.Column+ErrorColumnOffset))
	_, _ = fmt.Fprintln(out, Underline(len(err.Token.Literal)), err.Msg)
	_, _ = fmt.Fprintln(out)
}

func printErrors(out io.Writer, tape string, errs []error) {
	for _, err := range errs {
		switch err := err.(type) {
		case InvalidSyntaxError:
			for _, v := range err.Errors {
				printError(out, tape, v)
			}
			_, _ = fmt.Fprintln(out, ErrorStyle.Render(err.Error()))

		default:
			_, _ = fmt.Fprintln(out, ErrorStyle.Render(err.Error()))
		}
	}
}



================================================
FILE: evaluator.go
================================================
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/charmbracelet/vhs/lexer"
	"github.com/charmbracelet/vhs/parser"
	"github.com/charmbracelet/vhs/token"
	"github.com/go-rod/rod"
)

// EvaluatorOption is a function that can be used to modify the VHS instance.
type EvaluatorOption func(*VHS)

// Evaluate takes as input a tape string, an output writer, and an output file
// and evaluates all the commands within the tape string and produces a GIF.
func Evaluate(ctx context.Context, tape string, out io.Writer, opts ...EvaluatorOption) []error {
	l := lexer.New(tape)
	p := parser.New(l)

	cmds := p.Parse()
	errs := p.Errors()
	if len(errs) != 0 || len(cmds) == 0 {
		return []error{InvalidSyntaxError{errs}}
	}

	v := New()
	for _, cmd := range cmds {
		if cmd.Type == token.SET && cmd.Options == "Shell" || cmd.Type == token.ENV {
			err := Execute(cmd, &v)
			if err != nil {
				return []error{err}
			}
		}
	}

	// Start things up
	if err := v.Start(); err != nil {
		return []error{err}
	}
	defer func() { _ = v.close() }()

	// Let's wait until we can access the window.term variable.
	//
	// This is necessary because some SET commands modify the terminal.
	err := v.Page.Wait(rod.Eval("() => window.term != undefined"))
	if err != nil {
		return []error{err}
	}

	var offset int
	for i, cmd := range cmds {
		if cmd.Type == token.SET || cmd.Type == token.OUTPUT || cmd.Type == token.REQUIRE {
			_, _ = fmt.Fprintln(out, Highlight(cmd, false))
			if cmd.Options != "Shell" {
				err := Execute(cmd, &v)
				if err != nil {
					return []error{err}
				}
			}
		} else {
			offset = i
			break
		}
	}

	// Make sure image is big enough to fit padding, bar, and margins
	video := v.Options.Video
	minWidth := double(video.Style.Padding) + double(video.Style.Margin)
	minHeight := double(video.Style.Padding) + double(video.Style.Margin)
	if video.Style.WindowBar != "" {
		minHeight += video.Style.WindowBarSize
	}
	if video.Style.Height < minHeight || video.Style.Width < minWidth {
		//nolint:staticcheck
		v.Errors = append(
			v.Errors,
			fmt.Errorf(
				"Dimensions must be at least %d x %d",
				minWidth, minHeight,
			),
		)
	}

	if len(v.Errors) > 0 {
		return v.Errors
	}

	// Setup the terminal session so we can start executing commands.
	v.Setup()

	// If the first command (after Settings and Outputs) is a Hide command, we can
	// begin executing the commands before we start recording to avoid capturing
	// any unwanted frames.
	if cmds[offset].Type == token.HIDE {
		for i, cmd := range cmds[offset:] {
			if cmd.Type == token.SHOW {
				offset += i
				break
			}
			_, _ = fmt.Fprintln(out, Highlight(cmd, true))
			err := Execute(cmd, &v)
			if err != nil {
				return []error{err}
			}
		}
	}

	// Begin recording frames as we are now in a recording state.
	ctx, cancel := context.WithCancel(ctx)
	ch := v.Record(ctx)

	// Clean up temporary files at the end.
	defer func() {
		if v.Options.Video.Output.Frames != "" {
			// Move the frames to the output directory.
			_ = os.Rename(v.Options.Video.Input, v.Options.Video.Output.Frames)
		}

		_ = v.Cleanup()
	}()

	teardown := func() {
		// Stop recording frames.
		cancel()
		// Read from channel to ensure recorder is done.
		<-ch
	}

	// Log errors from the recording process.
	go func() {
		for err := range ch {
			log.Print(err.Error())
		}
	}()

	for _, cmd := range cmds[offset:] {
		if ctx.Err() != nil {
			teardown()
			return []error{ctx.Err()}
		}

		// When changing the FontFamily, FontSize, LineHeight, Padding
		// The xterm.js canvas changes dimensions and causes FFMPEG to not work
		// correctly (specifically) with palettegen.
		// It will be possible to change settings on the fly in the future, but
		// it is currently not as it does not result in a proper render of the
		// GIF as the frame sequence will change dimensions. This is fixable.
		//
		// We should remove if isSetting statement.
		isSetting := cmd.Type == token.SET && cmd.Options != "TypingSpeed"

		if isSetting {
			fmt.Println(ErrorStyle.Render(fmt.Sprintf("WARN: 'Set %s %s' has been ignored. Move the directive to the top of the file.\nLearn more: https://github.com/charmbracelet/vhs#settings", cmd.Options, cmd.Args)))
		}
		if isSetting || cmd.Type == token.REQUIRE {
			_, _ = fmt.Fprintln(out, Highlight(cmd, true))
			continue
		}
		_, _ = fmt.Fprintln(out, Highlight(cmd, !v.recording || cmd.Type == token.SHOW || cmd.Type == token.HIDE || isSetting))
		err := Execute(cmd, &v)
		if err != nil {
			teardown()
			return []error{err}
		}
	}

	// If running as an SSH server, the output file is a temporary file
	// to use for the output.
	//
	// We need to set the GIF file path before it is created but after all of
	// the settings and commands are executed. This is done in `serve.go`.
	//
	// Since the GIF creation is deferred, setting the output file here will
	// achieve what we want.
	for _, opt := range opts {
		opt(&v)
	}

	teardown()
	if err := v.Render(); err != nil {
		return []error{err}
	}
	return nil
}



================================================
FILE: ffmpeg.go
================================================
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FilterComplexBuilder generates -filter_complex option of ffmepg.
type FilterComplexBuilder struct {
	filterComplex *strings.Builder
	style         *StyleOptions
	termWidth     int
	termHeight    int
	prevStageName string
}

// NewVideoFilterBuilder returns instance of FilterComplexBuilder with video config.
func NewVideoFilterBuilder(videoOpts *VideoOptions) *FilterComplexBuilder {
	filterCode := strings.Builder{}
	termWidth, termHeight := calcTermDimensions(*videoOpts.Style)

	filterCode.WriteString(
		fmt.Sprintf(`
		[0][1]overlay[merged];
		[merged]scale=%d:%d:force_original_aspect_ratio=1[scaled];
		[scaled]fps=%d,setpts=PTS/%f[speed];
		[speed]pad=%d:%d:(ow-iw)/2:(oh-ih)/2:%s[padded];
		[padded]fillborders=left=%d:right=%d:top=%d:bottom=%d:mode=fixed:color=%s[padded]
		`,
			termWidth-double(videoOpts.Style.Padding),
			termHeight-double(videoOpts.Style.Padding),

			videoOpts.Framerate,
			videoOpts.PlaybackSpeed,

			termWidth,
			termHeight,
			videoOpts.Style.BackgroundColor,

			videoOpts.Style.Padding,
			videoOpts.Style.Padding,
			videoOpts.Style.Padding,
			videoOpts.Style.Padding,
			videoOpts.Style.BackgroundColor,
		),
	)

	return &FilterComplexBuilder{
		filterComplex: &filterCode,
		termHeight:    termHeight,
		termWidth:     termWidth,
		style:         videoOpts.Style,
		prevStageName: "padded",
	}
}

// NewScreenshotFilterComplexBuilder returns instance of FilterComplexBuilder with screenshot config.
func NewScreenshotFilterComplexBuilder(style *StyleOptions) *FilterComplexBuilder {
	filterCode := strings.Builder{}
	termWidth, termHeight := calcTermDimensions(*style)

	filterCode.WriteString(
		fmt.Sprintf(`
		[0][1]overlay[merged];
		[merged]scale=%d:%d:force_original_aspect_ratio=1[scaled];
		[scaled]pad=%d:%d:(ow-iw)/2:(oh-ih)/2:%s[padded];
		[padded]fillborders=left=%d:right=%d:top=%d:bottom=%d:mode=fixed:color=%s[padded]
		`,
			termWidth-double(style.Padding),
			termHeight-double(style.Padding),

			termWidth,
			termHeight,
			style.BackgroundColor,

			style.Padding,
			style.Padding,
			style.Padding,
			style.Padding,
			style.BackgroundColor,
		),
	)

	return &FilterComplexBuilder{
		filterComplex: &filterCode,
		termHeight:    termHeight,
		termWidth:     termWidth,
		style:         style,
		prevStageName: "padded",
	}
}

// calcTermDimensions computes terminal dimensions.
// It returns width and height values.
func calcTermDimensions(style StyleOptions) (int, int) {
	width := style.Width
	height := style.Height
	if style.MarginFill != "" {
		width = width - double(style.Margin)
		height = height - double(style.Margin)
	}
	if style.WindowBar != "" {
		height = height - style.WindowBarSize
	}

	return width, height
}

// WithWindowBar adds window bar options to ffmepg filter_complex.
func (fb *FilterComplexBuilder) WithWindowBar(barStream int) *FilterComplexBuilder {
	if fb.style.WindowBar != "" {
		fb.filterComplex.WriteString(";")
		_, _ = fmt.Fprintf(
			fb.filterComplex,
			`
			[%d]loop=-1[loopbar];
			[loopbar][%s]overlay=0:%d[withbar]
			`,
			barStream,
			fb.prevStageName,
			fb.style.WindowBarSize,
		)

		fb.prevStageName = "withbar"
	}

	return fb
}

// WithBorderRadius adds border radius options to ffmepg filter_complex.
func (fb *FilterComplexBuilder) WithBorderRadius(cornerMarkStream int) *FilterComplexBuilder {
	if fb.style.BorderRadius != 0 {
		fb.filterComplex.WriteString(";")
		_, _ = fmt.Fprintf(
			fb.filterComplex,
			`
			[%d]loop=-1[loopmask];
			[%s][loopmask]alphamerge[rounded]
			`,
			cornerMarkStream,
			fb.prevStageName,
		)
		fb.prevStageName = "rounded"
	}

	return fb
}

// WithMarginFill adds margin options to ffmepg filter_complex.
func (fb *FilterComplexBuilder) WithMarginFill(marginStream int) *FilterComplexBuilder {
	// Overlay terminal on margin
	if fb.style.MarginFill != "" {
		// ffmpeg will complain if the final filter ends with a semicolon,
		// so we add one BEFORE we start adding filters.
		fb.filterComplex.WriteString(";")
		_, _ = fmt.Fprintf(
			fb.filterComplex,
			`
			[%d]scale=%d:%d[bg];
			[bg][%s]overlay=(W-w)/2:(H-h)/2:shortest=1[withbg]
			`,
			marginStream,
			fb.style.Width,
			fb.style.Height,
			fb.prevStageName,
		)
		fb.prevStageName = "withbg"
	}

	return fb
}

// WithGIF adds gif options to ffmepg filter_complex.
func (fb *FilterComplexBuilder) WithGIF() *FilterComplexBuilder {
	fb.filterComplex.WriteString(";")
	_, _ = fmt.Fprintf(
		fb.filterComplex,
		`
		[%s]split[plt_a][plt_b];
		[plt_a]palettegen=max_colors=256[plt];
		[plt_b][plt]paletteuse[palette]`,
		fb.prevStageName,
	)
	fb.prevStageName = "palette"

	return fb
}

// Build returns filter_complex used in ffmepg.
func (fb *FilterComplexBuilder) Build() []string {
	return []string{
		"-filter_complex", fb.filterComplex.String(),
		"-map", "[" + fb.prevStageName + "]",
	}
}

// StreamBuilder generates streams used by ffmepg.
type StreamBuilder struct {
	args         []string
	counter      int
	style        *StyleOptions
	termWidth    int
	termHeight   int
	input        string
	barStream    int
	cornerStream int
	marginStream int
}

// NewStreamBuilder returns instance of StreamBuilder.
func NewStreamBuilder(streamCounter int, input string, style *StyleOptions) *StreamBuilder {
	termWidth, termHeight := calcTermDimensions(*style)

	return &StreamBuilder{
		counter:    streamCounter,
		args:       []string{},
		style:      style,
		termWidth:  termWidth,
		termHeight: termHeight,
		input:      input,
	}
}

// WithMargin adds margin stream.
func (sb *StreamBuilder) WithMargin() *StreamBuilder {
	if sb.style.MarginFill != "" {
		if marginFillIsColor(sb.style.MarginFill) {
			// Create plain color stream
			sb.args = append(sb.args,
				"-f", "lavfi",
				"-i",
				fmt.Sprintf(
					"color=%s:s=%dx%d",
					sb.style.MarginFill,
					sb.style.Width,
					sb.style.Height,
				),
			)
		} else {
			// Check for existence first.
			_, err := os.Stat(sb.style.MarginFill)
			if err != nil {
				fmt.Println(ErrorStyle.Render("Unable to read margin file: "), sb.style.MarginFill)
			}

			// Add image stream
			sb.args = append(sb.args,
				"-loop", "1",
				"-i", sb.style.MarginFill,
			)
		}

		sb.marginStream = sb.counter
		sb.counter++
	}

	return sb
}

// WithBar adds bar stream.
func (sb *StreamBuilder) WithBar() *StreamBuilder {
	barPath := filepath.Join(sb.input, "bar.png")

	if sb.style.WindowBar != "" {
		MakeWindowBar(sb.termWidth, sb.termHeight, *sb.style, barPath)

		sb.args = append(sb.args,
			"-i", barPath,
		)

		sb.barStream = sb.counter
		sb.counter++
	}

	return sb
}

// WithCorner adds corner stream.
func (sb *StreamBuilder) WithCorner() *StreamBuilder {
	maskPath := filepath.Join(sb.input, "mask.png")

	if sb.style.BorderRadius != 0 {
		if sb.style.WindowBar != "" {
			MakeBorderRadiusMask(sb.termWidth, sb.termHeight+sb.style.WindowBarSize, sb.style.BorderRadius, maskPath)
		} else {
			MakeBorderRadiusMask(sb.termWidth, sb.termHeight, sb.style.BorderRadius, maskPath)
		}

		sb.args = append(sb.args,
			"-i", maskPath,
		)

		sb.cornerStream = sb.counter
		sb.counter++
	}

	return sb
}

// WithMP4 adds mp4 stream with required config.
func (sb *StreamBuilder) WithMP4() *StreamBuilder {
	sb.args = append(sb.args,
		"-vcodec", "libx264",
		"-pix_fmt", "yuv420p",
		"-an",
		"-crf", "20",
	)

	return sb
}

// WithWebm adds webm stream with required config.
func (sb *StreamBuilder) WithWebm() *StreamBuilder {
	sb.args = append(sb.args,
		"-pix_fmt", "yuv420p",
		"-an",
		"-crf", "30",
		"-b:v", "0",
	)
	return sb
}

// Build returns streams for using with ffmepg.
func (sb *StreamBuilder) Build() []string {
	return sb.args
}



================================================
FILE: go.mod
================================================
module github.com/charmbracelet/vhs

go 1.24.1

require (
	github.com/agnivade/levenshtein v1.2.1
	github.com/atotto/clipboard v0.1.4
	github.com/caarlos0/env/v11 v11.3.1
	github.com/charmbracelet/glamour v0.10.0
	github.com/charmbracelet/keygen v0.5.4
	github.com/charmbracelet/lipgloss v1.1.1-0.20250404203927-76690c660834
	github.com/charmbracelet/ssh v0.0.0-20250128164007-98fd5ae11894
	github.com/charmbracelet/wish v1.4.7
	github.com/creack/pty v1.1.24
	github.com/go-rod/rod v0.116.2
	github.com/hashicorp/go-version v1.8.0
	github.com/mattn/go-isatty v0.0.20
	github.com/mattn/go-runewidth v0.0.19
	github.com/muesli/go-app-paths v0.2.2
	github.com/muesli/mango-cobra v1.3.0
	github.com/muesli/roff v0.1.0
	github.com/muesli/termenv v0.16.0
	github.com/spf13/cobra v1.10.2
	golang.org/x/crypto v0.46.0
	golang.org/x/term v0.39.0
)

require (
	github.com/alecthomas/chroma/v2 v2.14.0 // indirect
	github.com/anmitsu/go-shlex v0.0.0-20200514113438-38f4b401e2be // indirect
	github.com/aymanbagabas/go-osc52/v2 v2.0.1 // indirect
	github.com/aymerick/douceur v0.2.0 // indirect
	github.com/charmbracelet/bubbletea v1.3.4 // indirect
	github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc // indirect
	github.com/charmbracelet/log v0.4.1 // indirect
	github.com/charmbracelet/x/ansi v0.8.0 // indirect
	github.com/charmbracelet/x/cellbuf v0.0.13 // indirect
	github.com/charmbracelet/x/conpty v0.1.0 // indirect
	github.com/charmbracelet/x/errors v0.0.0-20240904165849-e8e43e13f84b // indirect
	github.com/charmbracelet/x/exp/golden v0.0.0-20240815200342-61de596daa2b // indirect
	github.com/charmbracelet/x/exp/slice v0.0.0-20250327172914-2fdc97757edf // indirect
	github.com/charmbracelet/x/term v0.2.1 // indirect
	github.com/charmbracelet/x/termios v0.1.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.2.0 // indirect
	github.com/dlclark/regexp2 v1.11.0 // indirect
	github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f // indirect
	github.com/go-logfmt/logfmt v0.6.0 // indirect
	github.com/gorilla/css v1.0.1 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/lucasb-eyer/go-colorful v1.2.0 // indirect
	github.com/mattn/go-localereader v0.0.1 // indirect
	github.com/microcosm-cc/bluemonday v1.0.27 // indirect
	github.com/mitchellh/go-homedir v1.1.0 // indirect
	github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/muesli/mango v0.2.0 // indirect
	github.com/muesli/mango-pflag v0.1.0 // indirect
	github.com/muesli/reflow v0.3.0 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e // indirect
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.40.0 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.9.0 // indirect
	github.com/yuin/goldmark v1.7.8 // indirect
	github.com/yuin/goldmark-emoji v1.0.5 // indirect
	golang.org/x/exp v0.0.0-20240719175910-8a7402abbf56 // indirect
	golang.org/x/net v0.47.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/sys v0.40.0 // indirect
	golang.org/x/text v0.32.0 // indirect
)



================================================
FILE: go.sum
================================================
github.com/agnivade/levenshtein v1.2.1 h1:EHBY3UOn1gwdy/VbFwgo4cxecRznFk7fKWN1KOX7eoM=
github.com/agnivade/levenshtein v1.2.1/go.mod h1:QVVI16kDrtSuwcpd0p1+xMC6Z/VfhtCyDIjcwga4/DU=
github.com/alecthomas/assert/v2 v2.7.0 h1:QtqSACNS3tF7oasA8CU6A6sXZSBDqnm7RfpLl9bZqbE=
github.com/alecthomas/assert/v2 v2.7.0/go.mod h1:Bze95FyfUr7x34QZrjL+XP+0qgp/zg8yS+TtBj1WA3k=
github.com/alecthomas/chroma/v2 v2.14.0 h1:R3+wzpnUArGcQz7fCETQBzO5n9IMNi13iIs46aU4V9E=
github.com/alecthomas/chroma/v2 v2.14.0/go.mod h1:QolEbTfmUHIMVpBqxeDnNBj2uoeI4EbYP4i6n68SG4I=
github.com/alecthomas/repr v0.4.0 h1:GhI2A8MACjfegCPVq9f1FLvIBS+DrQ2KQBFZP1iFzXc=
github.com/alecthomas/repr v0.4.0/go.mod h1:Fr0507jx4eOXV7AlPV6AVZLYrLIuIeSOWtW57eE/O/4=
github.com/anmitsu/go-shlex v0.0.0-20200514113438-38f4b401e2be h1:9AeTilPcZAjCFIImctFaOjnTIavg87rW78vTPkQqLI8=
github.com/anmitsu/go-shlex v0.0.0-20200514113438-38f4b401e2be/go.mod h1:ySMOLuWl6zY27l47sB3qLNK6tF2fkHG55UZxx8oIVo4=
github.com/arbovm/levenshtein v0.0.0-20160628152529-48b4e1c0c4d0 h1:jfIu9sQUG6Ig+0+Ap1h4unLjW6YQJpKZVmUzxsD4E/Q=
github.com/arbovm/levenshtein v0.0.0-20160628152529-48b4e1c0c4d0/go.mod h1:t2tdKJDJF9BV14lnkjHmOQgcvEKgtqs5a1N3LNdJhGE=
github.com/atotto/clipboard v0.1.4 h1:EH0zSVneZPSuFR11BlR9YppQTVDbh5+16AmcJi4g1z4=
github.com/atotto/clipboard v0.1.4/go.mod h1:ZY9tmq7sm5xIbd9bOK4onWV4S6X0u6GY7Vn0Yu86PYI=
github.com/aymanbagabas/go-osc52/v2 v2.0.1 h1:HwpRHbFMcZLEVr42D4p7XBqjyuxQH5SMiErDT4WkJ2k=
github.com/aymanbagabas/go-osc52/v2 v2.0.1/go.mod h1:uYgXzlJ7ZpABp8OJ+exZzJJhRNQ2ASbcXHWsFqH8hp8=
github.com/aymanbagabas/go-udiff v0.2.0 h1:TK0fH4MteXUDspT88n8CKzvK0X9O2xu9yQjWpi6yML8=
github.com/aymanbagabas/go-udiff v0.2.0/go.mod h1:RE4Ex0qsGkTAJoQdQQCA0uG+nAzJO/pI/QwceO5fgrA=
github.com/aymerick/douceur v0.2.0 h1:Mv+mAeH1Q+n9Fr+oyamOlAkUNPWPlA8PPGR0QAaYuPk=
github.com/aymerick/douceur v0.2.0/go.mod h1:wlT5vV2O3h55X9m7iVYN0TBM0NH/MmbLnd30/FjWUq4=
github.com/caarlos0/env/v11 v11.3.1 h1:cArPWC15hWmEt+gWk7YBi7lEXTXCvpaSdCiZE2X5mCA=
github.com/caarlos0/env/v11 v11.3.1/go.mod h1:qupehSf/Y0TUTsxKywqRt/vJjN5nz6vauiYEUUr8P4U=
github.com/charmbracelet/bubbletea v1.3.4 h1:kCg7B+jSCFPLYRA52SDZjr51kG/fMUEoPoZrkaDHyoI=
github.com/charmbracelet/bubbletea v1.3.4/go.mod h1:dtcUCyCGEX3g9tosuYiut3MXgY/Jsv9nKVdibKKRRXo=
github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc h1:4pZI35227imm7yK2bGPcfpFEmuY1gc2YSTShr4iJBfs=
github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc/go.mod h1:X4/0JoqgTIPSFcRA/P6INZzIuyqdFY5rm8tb41s9okk=
github.com/charmbracelet/glamour v0.10.0 h1:MtZvfwsYCx8jEPFJm3rIBFIMZUfUJ765oX8V6kXldcY=
github.com/charmbracelet/glamour v0.10.0/go.mod h1:f+uf+I/ChNmqo087elLnVdCiVgjSKWuXa/l6NU2ndYk=
github.com/charmbracelet/keygen v0.5.4 h1:XQYgf6UEaTGgQSSmiPpIQ78WfseNQp4Pz8N/c1OsrdA=
github.com/charmbracelet/keygen v0.5.4/go.mod h1:t4oBRr41bvK7FaJsAaAQhhkUuHslzFXVjOBwA55CZNM=
github.com/charmbracelet/lipgloss v1.1.1-0.20250404203927-76690c660834 h1:ZR7e0ro+SZZiIZD7msJyA+NjkCNNavuiPBLgerbOziE=
github.com/charmbracelet/lipgloss v1.1.1-0.20250404203927-76690c660834/go.mod h1:aKC/t2arECF6rNOnaKaVU6y4t4ZeHQzqfxedE/VkVhA=
github.com/charmbracelet/log v0.4.1 h1:6AYnoHKADkghm/vt4neaNEXkxcXLSV2g1rdyFDOpTyk=
github.com/charmbracelet/log v0.4.1/go.mod h1:pXgyTsqsVu4N9hGdHmQ0xEA4RsXof402LX9ZgiITn2I=
github.com/charmbracelet/ssh v0.0.0-20250128164007-98fd5ae11894 h1:Ffon9TbltLGBsT6XE//YvNuu4OAaThXioqalhH11xEw=
github.com/charmbracelet/ssh v0.0.0-20250128164007-98fd5ae11894/go.mod h1:hg+I6gvlMl16nS9ZzQNgBIrrCasGwEw0QiLsDcP01Ko=
github.com/charmbracelet/wish v1.4.7 h1:O+jdLac3s6GaqkOHHSwezejNK04vl6VjO1A+hl8J8Yc=
github.com/charmbracelet/wish v1.4.7/go.mod h1:OBZ8vC62JC5cvbxJLh+bIWtG7Ctmct+ewziuUWK+G14=
github.com/charmbracelet/x/ansi v0.8.0 h1:9GTq3xq9caJW8ZrBTe0LIe2fvfLR/bYXKTx2llXn7xE=
github.com/charmbracelet/x/ansi v0.8.0/go.mod h1:wdYl/ONOLHLIVmQaxbIYEC/cRKOQyjTkowiI4blgS9Q=
github.com/charmbracelet/x/cellbuf v0.0.13 h1:/KBBKHuVRbq1lYx5BzEHBAFBP8VcQzJejZ/IA3iR28k=
github.com/charmbracelet/x/cellbuf v0.0.13/go.mod h1:xe0nKWGd3eJgtqZRaN9RjMtK7xUYchjzPr7q6kcvCCs=
github.com/charmbracelet/x/conpty v0.1.0 h1:4zc8KaIcbiL4mghEON8D72agYtSeIgq8FSThSPQIb+U=
github.com/charmbracelet/x/conpty v0.1.0/go.mod h1:rMFsDJoDwVmiYM10aD4bH2XiRgwI7NYJtQgl5yskjEQ=
github.com/charmbracelet/x/errors v0.0.0-20240904165849-e8e43e13f84b h1:mRcbrwMt9VQa1LW/Q3Vty0nricT8TdiEDAX+A2bZVMM=
github.com/charmbracelet/x/errors v0.0.0-20240904165849-e8e43e13f84b/go.mod h1:2P0UgXMEa6TsToMSuFqKFQR+fZTO9CNGUNokkPatT/0=
github.com/charmbracelet/x/exp/golden v0.0.0-20240815200342-61de596daa2b h1:MnAMdlwSltxJyULnrYbkZpp4k58Co7Tah3ciKhSNo0Q=
github.com/charmbracelet/x/exp/golden v0.0.0-20240815200342-61de596daa2b/go.mod h1:wDlXFlCrmJ8J+swcL/MnGUuYnqgQdW9rhSD61oNMb6U=
github.com/charmbracelet/x/exp/slice v0.0.0-20250327172914-2fdc97757edf h1:rLG0Yb6MQSDKdB52aGX55JT1oi0P0Kuaj7wi1bLUpnI=
github.com/charmbracelet/x/exp/slice v0.0.0-20250327172914-2fdc97757edf/go.mod h1:B3UgsnsBZS/eX42BlaNiJkD1pPOUa+oF1IYC6Yd2CEU=
github.com/charmbracelet/x/term v0.2.1 h1:AQeHeLZ1OqSXhrAWpYUtZyX1T3zVxfpZuEQMIQaGIAQ=
github.com/charmbracelet/x/term v0.2.1/go.mod h1:oQ4enTYFV7QN4m0i9mzHrViD7TQKvNEEkHUMCmsxdUg=
github.com/charmbracelet/x/termios v0.1.0 h1:y4rjAHeFksBAfGbkRDmVinMg7x7DELIGAFbdNvxg97k=
github.com/charmbracelet/x/termios v0.1.0/go.mod h1:H/EVv/KRnrYjz+fCYa9bsKdqF3S8ouDK0AZEbG7r+/U=
github.com/clipperhouse/uax29/v2 v2.2.0 h1:ChwIKnQN3kcZteTXMgb1wztSgaU+ZemkgWdohwgs8tY=
github.com/clipperhouse/uax29/v2 v2.2.0/go.mod h1:EFJ2TJMRUaplDxHKj1qAEhCtQPW2tJSwu5BF98AuoVM=
github.com/cpuguy83/go-md2man/v2 v2.0.6/go.mod h1:oOW0eioCTA6cOiMLiUPZOpcVxMig6NIQQ7OS05n1F4g=
github.com/creack/pty v1.1.24 h1:bJrF4RRfyJnbTJqzRLHzcGaZK1NeM5kTC9jGgovnR1s=
github.com/creack/pty v1.1.24/go.mod h1:08sCNb52WyoAwi2QDyzUCTgcvVFhUzewun7wtTfvcwE=
github.com/davecgh/go-spew v1.1.1 h1:vj9j/u1bqnvCEfJOwUhtlOARqs3+rkHYY13jYWTU97c=
github.com/davecgh/go-spew v1.1.1/go.mod h1:J7Y8YcW2NihsgmVo/mv3lAwl/skON4iLHjSsI+c5H38=
github.com/dgryski/trifles v0.0.0-20230903005119-f50d829f2e54 h1:SG7nF6SRlWhcT7cNTs5R6Hk4V2lcmLz2NsG2VnInyNo=
github.com/dgryski/trifles v0.0.0-20230903005119-f50d829f2e54/go.mod h1:if7Fbed8SFyPtHLHbg49SI7NAdJiC5WIA09pe59rfAA=
github.com/dlclark/regexp2 v1.11.0 h1:G/nrcoOa7ZXlpoa/91N3X7mM3r8eIlMBBJZvsz/mxKI=
github.com/dlclark/regexp2 v1.11.0/go.mod h1:DHkYz0B9wPfa6wondMfaivmHpzrQ3v9q8cnmRbL6yW8=
github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f h1:Y/CXytFA4m6baUTXGLOoWe4PQhGxaX0KpnayAqC48p4=
github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f/go.mod h1:vw97MGsxSvLiUE2X8qFplwetxpGLQrlU1Q9AUEIzCaM=
github.com/go-logfmt/logfmt v0.6.0 h1:wGYYu3uicYdqXVgoYbvnkrPVXkuLM1p1ifugDMEdRi4=
github.com/go-logfmt/logfmt v0.6.0/go.mod h1:WYhtIu8zTZfxdn5+rREduYbwxfcBr/Vr6KEVveWlfTs=
github.com/go-rod/rod v0.116.2 h1:A5t2Ky2A+5eD/ZJQr1EfsQSe5rms5Xof/qj296e+ZqA=
github.com/go-rod/rod v0.116.2/go.mod h1:H+CMO9SCNc2TJ2WfrG+pKhITz57uGNYU43qYHh438Mg=
github.com/gorilla/css v1.0.1 h1:ntNaBIghp6JmvWnxbZKANoLyuXTPZ4cAMlo6RyhlbO8=
github.com/gorilla/css v1.0.1/go.mod h1:BvnYkspnSzMmwRK+b8/xgNPLiIuNZr6vbZBTPQ2A3b0=
github.com/hashicorp/go-version v1.8.0 h1:KAkNb1HAiZd1ukkxDFGmokVZe1Xy9HG6NUp+bPle2i4=
github.com/hashicorp/go-version v1.8.0/go.mod h1:fltr4n8CU8Ke44wwGCBoEymUuxUHl09ZGVZPK5anwXA=
github.com/hexops/gotextdiff v1.0.3 h1:gitA9+qJrrTCsiCl7+kh75nPqQt1cx4ZkudSTLoUqJM=
github.com/hexops/gotextdiff v1.0.3/go.mod h1:pSWU5MAI3yDq+fZBTazCSJysOMbxWL1BSow5/V2vxeg=
github.com/inconshreveable/mousetrap v1.1.0 h1:wN+x4NVGpMsO7ErUn/mUI3vEoE6Jt13X2s0bqwp9tc8=
github.com/inconshreveable/mousetrap v1.1.0/go.mod h1:vpF70FUmC8bwa3OWnCshd2FqLfsEA9PFc4w1p2J65bw=
github.com/lucasb-eyer/go-colorful v1.2.0 h1:1nnpGOrhyZZuNyfu1QjKiUICQ74+3FNCN69Aj6K7nkY=
github.com/lucasb-eyer/go-colorful v1.2.0/go.mod h1:R4dSotOR9KMtayYi1e77YzuveK+i7ruzyGqttikkLy0=
github.com/mattn/go-isatty v0.0.20 h1:xfD0iDuEKnDkl03q4limB+vH+GxLEtL/jb4xVJSWWEY=
github.com/mattn/go-isatty v0.0.20/go.mod h1:W+V8PltTTMOvKvAeJH7IuucS94S2C6jfK/D7dTCTo3Y=
github.com/mattn/go-localereader v0.0.1 h1:ygSAOl7ZXTx4RdPYinUpg6W99U8jWvWi9Ye2JC/oIi4=
github.com/mattn/go-localereader v0.0.1/go.mod h1:8fBrzywKY7BI3czFoHkuzRoWE9C+EiG4R1k4Cjx5p88=
github.com/mattn/go-runewidth v0.0.12/go.mod h1:RAqKPSqVFrSLVXbA8x7dzmKdmGzieGRCM46jaSJTDAk=
github.com/mattn/go-runewidth v0.0.19 h1:v++JhqYnZuu5jSKrk9RbgF5v4CGUjqRfBm05byFGLdw=
github.com/mattn/go-runewidth v0.0.19/go.mod h1:XBkDxAl56ILZc9knddidhrOlY5R/pDhgLpndooCuJAs=
github.com/microcosm-cc/bluemonday v1.0.27 h1:MpEUotklkwCSLeH+Qdx1VJgNqLlpY2KXwXFM08ygZfk=
github.com/microcosm-cc/bluemonday v1.0.27/go.mod h1:jFi9vgW+H7c3V0lb6nR74Ib/DIB5OBs92Dimizgw2cA=
github.com/mitchellh/go-homedir v1.1.0 h1:lukF9ziXFxDFPkA1vsr5zpc1XuPDn/wFntq5mG+4E0Y=
github.com/mitchellh/go-homedir v1.1.0/go.mod h1:SfyaCUpYCn1Vlf4IUYiD9fPX4A5wJrkLzIz1N1q0pr0=
github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6 h1:ZK8zHtRHOkbHy6Mmr5D264iyp3TiX5OmNcI5cIARiQI=
github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6/go.mod h1:CJlz5H+gyd6CUWT45Oy4q24RdLyn7Md9Vj2/ldJBSIo=
github.com/muesli/cancelreader v0.2.2 h1:3I4Kt4BQjOR54NavqnDogx/MIoWBFa0StPA8ELUXHmA=
github.com/muesli/cancelreader v0.2.2/go.mod h1:3XuTXfFS2VjM+HTLZY9Ak0l6eUKfijIfMUZ4EgX0QYo=
github.com/muesli/go-app-paths v0.2.2 h1:NqG4EEZwNIhBq/pREgfBmgDmt3h1Smr1MjZiXbpZUnI=
github.com/muesli/go-app-paths v0.2.2/go.mod h1:SxS3Umca63pcFcLtbjVb+J0oD7cl4ixQWoBKhGEtEho=
github.com/muesli/mango v0.2.0 h1:iNNc0c5VLQ6fsMgAqGQofByNUBH2Q2nEbD6TaI+5yyQ=
github.com/muesli/mango v0.2.0/go.mod h1:5XFpbC8jY5UUv89YQciiXNlbi+iJgt29VDC5xbzrLL4=
github.com/muesli/mango-cobra v1.3.0 h1:vQy5GvPg3ndOSpduxutqFoINhWk3vD5K2dXo5E8pqec=
github.com/muesli/mango-cobra v1.3.0/go.mod h1:Cj1ZrBu3806Qw7UjxnAUgE+7tllUBj1NCLQDwwGx19E=
github.com/muesli/mango-pflag v0.1.0 h1:UADqbYgpUyRoBja3g6LUL+3LErjpsOwaC9ywvBWe7Sg=
github.com/muesli/mango-pflag v0.1.0/go.mod h1:YEQomTxaCUp8PrbhFh10UfbhbQrM/xJ4i2PB8VTLLW0=
github.com/muesli/reflow v0.3.0 h1:IFsN6K9NfGtjeggFP+68I4chLZV2yIKsXJFNZ+eWh6s=
github.com/muesli/reflow v0.3.0/go.mod h1:pbwTDkVPibjO2kyvBQRBxTWEEGDGq0FlB1BIKtnHY/8=
github.com/muesli/roff v0.1.0 h1:YD0lalCotmYuF5HhZliKWlIx7IEhiXeSfq7hNjFqGF8=
github.com/muesli/roff v0.1.0/go.mod h1:pjAHQM9hdUUwm/krAfrLGgJkXJ+YuhtsfZ42kieB2Ig=
github.com/muesli/termenv v0.16.0 h1:S5AlUN9dENB57rsbnkPyfdGuWIlkmzJjbFf0Tf5FWUc=
github.com/muesli/termenv v0.16.0/go.mod h1:ZRfOIKPFDYQoDFF4Olj7/QJbW60Ol/kL1pU3VfY/Cnk=
github.com/pmezard/go-difflib v1.0.0 h1:4DBwDE0NGyQoBHbLQYPwSUPoCMWR5BEzIk/f1lZbAQM=
github.com/pmezard/go-difflib v1.0.0/go.mod h1:iKH77koFhYxTK1pcRnkKkqfTogsbg7gZNVY4sRDYZ/4=
github.com/rivo/uniseg v0.1.0/go.mod h1:J6wj4VEh+S6ZtnVlnTBMWIodfgj8LQOQFoIToxlJtxc=
github.com/rivo/uniseg v0.2.0/go.mod h1:J6wj4VEh+S6ZtnVlnTBMWIodfgj8LQOQFoIToxlJtxc=
github.com/rivo/uniseg v0.4.7 h1:WUdvkW8uEhrYfLC4ZzdpI2ztxP1I582+49Oc5Mq64VQ=
github.com/rivo/uniseg v0.4.7/go.mod h1:FN3SvrM+Zdj16jyLfmOkMNblXMcoc8DfTHruCPUcx88=
github.com/russross/blackfriday/v2 v2.1.0/go.mod h1:+Rmxgy9KzJVeS9/2gXHxylqXiyQDYRxCVz55jmeOWTM=
github.com/spf13/cobra v1.10.2 h1:DMTTonx5m65Ic0GOoRY2c16WCbHxOOw6xxezuLaBpcU=
github.com/spf13/cobra v1.10.2/go.mod h1:7C1pvHqHw5A4vrJfjNwvOdzYu0Gml16OCs2GRiTUUS4=
github.com/spf13/pflag v1.0.9 h1:9exaQaMOCwffKiiiYk6/BndUBv+iRViNW+4lEMi0PvY=
github.com/spf13/pflag v1.0.9/go.mod h1:McXfInJRrz4CZXVZOBLb0bTZqETkiAhM9Iw0y3An2Bg=
github.com/stretchr/testify v1.10.0 h1:Xv5erBjTwe/5IxqUQTdXv5kgmIvbHo3QQyRwhJsOfJA=
github.com/stretchr/testify v1.10.0/go.mod h1:r2ic/lqez/lEtzL7wO/rwa5dbSLXVDPFyf8C91i36aY=
github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e h1:JVG44RsyaB9T2KIHavMF/ppJZNG9ZpyihvCd0w101no=
github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e/go.mod h1:RbqR21r5mrJuqunuUZ/Dhy/avygyECGrLceyNeo4LiM=
github.com/ysmood/fetchup v0.2.3 h1:ulX+SonA0Vma5zUFXtv52Kzip/xe7aj4vqT5AJwQ+ZQ=
github.com/ysmood/fetchup v0.2.3/go.mod h1:xhibcRKziSvol0H1/pj33dnKrYyI2ebIvz5cOOkYGns=
github.com/ysmood/goob v0.4.0 h1:HsxXhyLBeGzWXnqVKtmT9qM7EuVs/XOgkX7T6r1o1AQ=
github.com/ysmood/goob v0.4.0/go.mod h1:u6yx7ZhS4Exf2MwciFr6nIM8knHQIE22lFpWHnfql18=
github.com/ysmood/gop v0.2.0 h1:+tFrG0TWPxT6p9ZaZs+VY+opCvHU8/3Fk6BaNv6kqKg=
github.com/ysmood/gop v0.2.0/go.mod h1:rr5z2z27oGEbyB787hpEcx4ab8cCiPnKxn0SUHt6xzk=
github.com/ysmood/got v0.40.0 h1:ZQk1B55zIvS7zflRrkGfPDrPG3d7+JOza1ZkNxcc74Q=
github.com/ysmood/got v0.40.0/go.mod h1:W7DdpuX6skL3NszLmAsC5hT7JAhuLZhByVzHTq874Qg=
github.com/ysmood/gotrace v0.6.0 h1:SyI1d4jclswLhg7SWTL6os3L1WOKeNn/ZtzVQF8QmdY=
github.com/ysmood/gotrace v0.6.0/go.mod h1:TzhIG7nHDry5//eYZDYcTzuJLYQIkykJzCRIo4/dzQM=
github.com/ysmood/gson v0.7.3 h1:QFkWbTH8MxyUTKPkVWAENJhxqdBa4lYTQWqZCiLG6kE=
github.com/ysmood/gson v0.7.3/go.mod h1:3Kzs5zDl21g5F/BlLTNcuAGAYLKt2lV5G8D1zF3RNmg=
github.com/ysmood/leakless v0.9.0 h1:qxCG5VirSBvmi3uynXFkcnLMzkphdh3xx5FtrORwDCU=
github.com/ysmood/leakless v0.9.0/go.mod h1:R8iAXPRaG97QJwqxs74RdwzcRHT1SWCGTNqY8q0JvMQ=
github.com/yuin/goldmark v1.7.1/go.mod h1:uzxRWxtg69N339t3louHJ7+O03ezfj6PlliRlaOzY1E=
github.com/yuin/goldmark v1.7.8 h1:iERMLn0/QJeHFhxSt3p6PeN9mGnvIKSpG9YYorDMnic=
github.com/yuin/goldmark v1.7.8/go.mod h1:uzxRWxtg69N339t3louHJ7+O03ezfj6PlliRlaOzY1E=
github.com/yuin/goldmark-emoji v1.0.5 h1:EMVWyCGPlXJfUXBXpuMu+ii3TIaxbVBnEX9uaDC4cIk=
github.com/yuin/goldmark-emoji v1.0.5/go.mod h1:tTkZEbwu5wkPmgTcitqddVxY9osFZiavD+r4AzQrh1U=
go.yaml.in/yaml/v3 v3.0.4/go.mod h1:DhzuOOF2ATzADvBadXxruRBLzYTpT36CKvDb3+aBEFg=
golang.org/x/crypto v0.46.0 h1:cKRW/pmt1pKAfetfu+RCEvjvZkA9RimPbh7bhFjGVBU=
golang.org/x/crypto v0.46.0/go.mod h1:Evb/oLKmMraqjZ2iQTwDwvCtJkczlDuTmdJXoZVzqU0=
golang.org/x/exp v0.0.0-20240719175910-8a7402abbf56 h1:2dVuKD2vS7b0QIHQbpyTISPd0LeHDbnYEryqj5Q1ug8=
golang.org/x/exp v0.0.0-20240719175910-8a7402abbf56/go.mod h1:M4RDyNAINzryxdtnbRXRL/OHtkFuWGRjvuhBJpk2IlY=
golang.org/x/net v0.47.0 h1:Mx+4dIFzqraBXUugkia1OOvlD6LemFo1ALMHjrXDOhY=
golang.org/x/net v0.47.0/go.mod h1:/jNxtkgq5yWUGYkaZGqo27cfGZ1c5Nen03aYrrKpVRU=
golang.org/x/sync v0.19.0 h1:vV+1eWNmZ5geRlYjzm2adRgW2/mcpevXNg50YZtPCE4=
golang.org/x/sync v0.19.0/go.mod h1:9KTHXmSnoGruLpwFjVSX0lNNA75CykiMECbovNTZqGI=
golang.org/x/sys v0.0.0-20210809222454-d867a43fc93e/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
golang.org/x/sys v0.6.0/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
golang.org/x/sys v0.40.0 h1:DBZZqJ2Rkml6QMQsZywtnjnnGvHza6BTfYFWY9kjEWQ=
golang.org/x/sys v0.40.0/go.mod h1:OgkHotnGiDImocRcuBABYBEXf8A9a87e/uXjp9XT3ks=
golang.org/x/term v0.39.0 h1:RclSuaJf32jOqZz74CkPA9qFuVTX7vhLlpfj/IGWlqY=
golang.org/x/term v0.39.0/go.mod h1:yxzUCTP/U+FzoxfdKmLaA0RV1WgE0VY7hXBwKtY/4ww=
golang.org/x/text v0.32.0 h1:ZD01bjUt1FQ9WJ0ClOL5vxgxOI/sVCNgX1YtKwcY0mU=
golang.org/x/text v0.32.0/go.mod h1:o/rUWzghvpD5TXrTIBuJU77MTaN0ljMWE47kxGJQ7jY=
gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405/go.mod h1:Co6ibVJAznAaIkqp8huTwlJQCZ016jof/cbN4VW5Yz0=
gopkg.in/yaml.v3 v3.0.1 h1:fxVm/GzAzEWqLHuvctI91KS9hhNmmWOoWu0XTYJS7CA=
gopkg.in/yaml.v3 v3.0.1/go.mod h1:K4uyk7z7BCEPqu6E+C64Yfv1cQ7kz7rIZviUmN+EgEM=



================================================
FILE: keys.go
================================================
// Package vhs keys.go defines the key map for the Type command.
// The `keymap` map is used to convert runes from a string into the appropriate
// go-rod input.
//
// Type Hello, world!
//
// The above command will type the string "Hello, world!" into the terminal,
// by converting each rune into the correct input.
//
// Hello, world!
// { shift(input.KeyH), input.KeyE, ..., input.KeyD, shift(input.Digit1) }
package main

import (
	"github.com/go-rod/rod/lib/input"
)

// shift returns the input.Key with the shift modifier set.
func shift(k input.Key) input.Key {
	k, _ = k.Shift()
	return k
}

// keymap is the map of runes to input.Keys.
// It is used to convert a string to the correct set of input.Keys for go-rod.
var keymap = map[rune]input.Key{
	' ':    input.Space,
	'!':    shift(input.Digit1),
	'"':    shift(input.Quote),
	'#':    shift(input.Digit3),
	'$':    shift(input.Digit4),
	'%':    shift(input.Digit5),
	'&':    shift(input.Digit7),
	'(':    shift(input.Digit9),
	')':    shift(input.Digit0),
	'*':    shift(input.Digit8),
	'+':    shift(input.Equal),
	',':    input.Comma,
	'-':    input.Minus,
	'.':    input.Period,
	'/':    input.Slash,
	'0':    input.Digit0,
	'1':    input.Digit1,
	'2':    input.Digit2,
	'3':    input.Digit3,
	'4':    input.Digit4,
	'5':    input.Digit5,
	'6':    input.Digit6,
	'7':    input.Digit7,
	'8':    input.Digit8,
	'9':    input.Digit9,
	':':    shift(input.Semicolon),
	';':    input.Semicolon,
	'<':    shift(input.Comma),
	'=':    input.Equal,
	'>':    shift(input.Period),
	'?':    shift(input.Slash),
	'@':    shift(input.Digit2),
	'A':    shift(input.KeyA),
	'B':    shift(input.KeyB),
	'C':    shift(input.KeyC),
	'D':    shift(input.KeyD),
	'E':    shift(input.KeyE),
	'F':    shift(input.KeyF),
	'G':    shift(input.KeyG),
	'H':    shift(input.KeyH),
	'I':    shift(input.KeyI),
	'J':    shift(input.KeyJ),
	'K':    shift(input.KeyK),
	'L':    shift(input.KeyL),
	'M':    shift(input.KeyM),
	'N':    shift(input.KeyN),
	'O':    shift(input.KeyO),
	'P':    shift(input.KeyP),
	'Q':    shift(input.KeyQ),
	'R':    shift(input.KeyR),
	'S':    shift(input.KeyS),
	'T':    shift(input.KeyT),
	'U':    shift(input.KeyU),
	'V':    shift(input.KeyV),
	'W':    shift(input.KeyW),
	'X':    shift(input.KeyX),
	'Y':    shift(input.KeyY),
	'Z':    shift(input.KeyZ),
	'[':    input.BracketLeft,
	'\'':   input.Quote,
	'\\':   input.Backslash,
	'\b':   input.Backspace,
	'\n':   input.Enter,
	'\r':   input.Enter,
	'\t':   input.Tab,
	'\x1b': input.Escape,
	']':    input.BracketRight,
	'^':    shift(input.Digit6),
	'_':    shift(input.Minus),
	'`':    input.Backquote,
	'a':    input.KeyA,
	'b':    input.KeyB,
	'c':    input.KeyC,
	'd':    input.KeyD,
	'e':    input.KeyE,
	'f':    input.KeyF,
	'g':    input.KeyG,
	'h':    input.KeyH,
	'i':    input.KeyI,
	'j':    input.KeyJ,
	'k':    input.KeyK,
	'l':    input.KeyL,
	'm':    input.KeyM,
	'n':    input.KeyN,
	'o':    input.KeyO,
	'p':    input.KeyP,
	'q':    input.KeyQ,
	'r':    input.KeyR,
	's':    input.KeyS,
	't':    input.KeyT,
	'u':    input.KeyU,
	'v':    input.KeyV,
	'w':    input.KeyW,
	'x':    input.KeyX,
	'y':    input.KeyY,
	'z':    input.KeyZ,
	'{':    shift(input.BracketLeft),
	'|':    shift(input.Backslash),
	'}':    shift(input.BracketRight),
	'~':    shift(input.Backquote),
	'←':    input.ArrowLeft,
	'↑':    input.ArrowUp,
	'→':    input.ArrowRight,
	'↓':    input.ArrowDown,
}



================================================
FILE: LICENSE
================================================
MIT License

Copyright (c) 2022-2023 Charmbracelet, Inc

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.



================================================
FILE: main.go
================================================
package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/charmbracelet/vhs/lexer"
	"github.com/charmbracelet/vhs/parser"
	version "github.com/hashicorp/go-version"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

const extension = ".tape"

var (
	// Version stores the build version of VHS at the time of packaging through -ldflags.
	Version string

	// CommitSHA stores the commit SHA of VHS at the time of packaging through -ldflags.
	CommitSHA string

	ttydMinVersion = version.Must(version.NewVersion("1.7.2"))

	publishFlag bool
	outputs     *[]string

	quietFlag bool

	//nolint:wrapcheck
	rootCmd = &cobra.Command{
		Use:           "vhs <file>",
		Short:         "Run a given tape file and generates its outputs.",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true, // we print our own errors
		PersistentPreRun: func(_ *cobra.Command, _ []string) {
			log.SetFlags(0)
			if quietFlag {
				log.SetOutput(io.Discard)
			}
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			err := ensureDependencies()
			if err != nil {
				return err
			}

			in := cmd.InOrStdin()
			// Set the input to the file contents if a file is given
			// otherwise, use stdin
			if len(args) > 0 && args[0] != "-" {
				in, err = os.Open(args[0])
				if err != nil {
					return err
				}
				log.Println(GrayStyle.Render("File: " + args[0]))
			} else {
				stat, _ := os.Stdin.Stat()
				if (stat.Mode() & os.ModeCharDevice) != 0 {
					// The user ran vhs without any arguments or stdin.
					// Print the usage.
					return cmd.Help()
				}
			}

			input, err := io.ReadAll(in)
			if err != nil {
				return err
			}
			if string(input) == "" {
				return errors.New("no input provided")
			}

			var publishFile string
			out := cmd.OutOrStdout()
			if quietFlag {
				out = io.Discard
			}
			errs := Evaluate(cmd.Context(), string(input), out, func(v *VHS) {
				// Output is being overridden, prevent all outputs
				if len(*outputs) <= 0 {
					publishFile = v.Options.Video.Output.GIF
					return
				}

				for _, output := range *outputs {
					if strings.HasSuffix(output, gif) {
						v.Options.Video.Output.GIF = output
					} else if strings.HasSuffix(output, webm) {
						v.Options.Video.Output.WebM = output
					} else if strings.HasSuffix(output, mp4) {
						v.Options.Video.Output.MP4 = output
					}
				}

				publishFile = v.Options.Video.Output.GIF
			})

			publishEnv, publishEnvSet := os.LookupEnv("VHS_PUBLISH")
			if !publishEnvSet && !publishFlag && len(errs) == 0 {
				log.Println(FaintStyle.Render("Host your GIF on vhs.charm.sh: vhs publish <file>.gif"))
			}

			if len(errs) > 0 {
				printErrors(os.Stderr, string(input), errs)
				return errors.New("recording failed")
			}

			if (publishFlag || publishEnv == "true") && publishFile != "" {
				if isatty.IsTerminal(os.Stdout.Fd()) {
					log.Printf(GrayStyle.Render("Publishing %s... "), publishFile)
				}

				url, err := Publish(cmd.Context(), publishFile)
				if err != nil {
					return err
				}
				if quietFlag {
					cmd.Println(url)
					return nil
				}
				if isatty.IsTerminal(os.Stdout.Fd()) {
					log.Println(StringStyle.Render("Done!"))
					publishShareInstructions(url)
				}
				log.Println("  " + URLStyle.Render(url))
				if isatty.IsTerminal(os.Stdout.Fd()) {
					log.Println()
				}
			}

			return nil
		},
	}

	markdown  bool
	themesCmd = &cobra.Command{
		Use:   "themes",
		Short: "List all the available themes, one per line",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			var prefix, suffix string
			if markdown {
				log.Printf("# Themes\n\n")
				prefix, suffix = "* `", "`"
			}
			themes, err := sortedThemeNames()
			if err != nil {
				return err
			}
			for _, theme := range themes {
				log.Printf("%s%s%s\n", prefix, theme, suffix)
			}
			return nil
		},
	}

	shell     string
	recordCmd = &cobra.Command{
		Use:   "record",
		Short: "Create a new tape file by recording your actions",
		Args:  cobra.NoArgs,
		RunE:  Record,
	}

	//nolint:wrapcheck
	newCmd = &cobra.Command{
		Use:   "new <name>",
		Short: "Create a new tape file with example tape file contents and documentation",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := strings.TrimSuffix(args[0], extension)
			fileName := name + extension

			f, err := os.Create(fileName)
			if err != nil {
				return err
			}

			_, err = f.Write(bytes.Replace(demoTape, []byte("examples/demo.gif"), []byte(name+".gif"), 1))
			if err != nil {
				return err
			}

			log.Println("Created " + fileName)

			return nil
		},
	}

	validateCmd = &cobra.Command{
		Use:   "validate <file>...",
		Short: "Validate a glob file path and parses all the files to ensure they are valid without running them.",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			valid := true

			for _, file := range args {
				b, err := os.ReadFile(file)
				if err != nil {
					continue
				}

				l := lexer.New(string(b))
				p := parser.New(l)

				_ = p.Parse()
				errs := p.Errors()

				if len(errs) != 0 {
					log.Println(ErrorFileStyle.Render(file))

					for _, err := range errs {
						printError(os.Stderr, string(b), err)
					}
					valid = false
				}
			}

			if !valid {
				return errors.New("invalid tape file(s)")
			}

			return nil
		},
	}
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt, syscall.SIGTERM,
	)
	defer cancel()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVarP(&publishFlag, "publish", "p", false, "publish your GIF to vhs.charm.sh and get a shareable URL")
	rootCmd.PersistentFlags().BoolVarP(&quietFlag, "quiet", "q", false, "quiet do not log messages. If publish flag is provided, it will log shareable URL")

	outputs = rootCmd.Flags().StringSliceP("output", "o", []string{}, "file name(s) of video output")
	themesCmd.Flags().BoolVar(&markdown, "markdown", false, "output as markdown")
	_ = themesCmd.Flags().MarkHidden("markdown")
	recordShell := filepath.Base(os.Getenv("SHELL"))
	if recordShell == "" {
		recordShell = defaultShell
	}
	recordCmd.Flags().StringVarP(&shell, "shell", "s", recordShell, "shell for recording")
	rootCmd.AddCommand(
		recordCmd,
		newCmd,
		themesCmd,
		validateCmd,
		manCmd,
		serveCmd,
		publishCmd,
	)
	rootCmd.CompletionOptions.HiddenDefaultCmd = true

	if len(CommitSHA) >= 7 { //nolint:mnd
		vt := rootCmd.VersionTemplate()
		rootCmd.SetVersionTemplate(vt[:len(vt)-1] + " (" + CommitSHA[0:7] + ")\n")
	}
	if Version == "" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Sum != "" {
			Version = info.Main.Version
		} else {
			Version = "unknown (built from source)"
		}
	}
	rootCmd.Version = Version
}

var versionRegex = regexp.MustCompile(`\d+\.\d+\.\d+`)

// getVersion returns the parsed version of a program.
func getVersion(program string) *version.Version {
	cmd := exec.Command(program, "--version")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	programVersion, _ := version.NewVersion(versionRegex.FindString(string(out)))
	return programVersion
}

// ensureDependencies ensures that all dependencies are correctly installed
// and versioned before continuing.
func ensureDependencies() error {
	_, ffmpegErr := exec.LookPath("ffmpeg")
	if ffmpegErr != nil {
		return fmt.Errorf("ffmpeg is not installed. Install it from: http://ffmpeg.org")
	}
	_, ttydErr := exec.LookPath("ttyd")
	if ttydErr != nil {
		return fmt.Errorf("ttyd is not installed. Install it from: https://github.com/tsl0922/ttyd")
	}
	_, shellErr := exec.LookPath(defaultShell)
	if shellErr != nil {
		return fmt.Errorf("%v is not installed", defaultShell)
	}

	ttydVersion := getVersion("ttyd")
	if ttydVersion == nil || ttydVersion.LessThan(ttydMinVersion) {
		return fmt.Errorf("ttyd version (%s) is out of date, VHS requires %s\n%s",
			ttydVersion,
			ttydMinVersion,
			"Install the latest version from: https://github.com/tsl0922/ttyd")
	}

	return nil
}



================================================
FILE: Makefile
================================================
themes.json:
	# this is the url used by https://windowsterminalthemes.dev/
	# See https://github.com/atomcorp/themes/blob/master/app/src/App.tsx#L18
	@./scripts/download_theme.sh \
		https://2zrysvpla9.execute-api.eu-west-2.amazonaws.com/prod/themes \
		themes

THEMES.md:
	@go run . themes --markdown 2> THEMES.md

all: themes.json THEMES.md
	@echo "Running all"

refresh:
	@rm -rf themes.json themes.json THEMES.md
	@$(MAKE) all




================================================
FILE: man.go
================================================
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/mattn/go-isatty"
	mcobra "github.com/muesli/mango-cobra"
	"github.com/muesli/roff"
	"github.com/spf13/cobra"
)

// We use this special character to represent the character that delimits the
// important symbols in the text. We replace these to code in markdown and bold
// in roff.
const specialChar = "%"

var (
	manDescription = `VHS lets you write terminal GIFs as code.
VHS reads .tape files and renders GIFs (videos).
A tape file is a script made up of commands describing what actions to perform in the render.

The following is a list of all possible commands in VHS:

* %Output% <path>.(gif|webm|mp4)
* %Require% <program>
* %Set% <setting> <value>
* %Sleep% <time>
* %Type% "<string>"
* %Ctrl% [+Alt][+Shift]+<char>
* %Backspace% [repeat]
* %Delete% [repeat]
* %Insert% [repeat]
* %Down% [repeat]
* %Enter% [repeat]
* %Left% [repeat]
* %Right% [repeat]
* %Tab% [repeat]
* %Up% [repeat]
* %PageUp% [repeat]
* %PageDown% [repeat]
* %Hide%
* %Show%
* %Wait%[+Screen][@<timeout>] /<regexp>/
* %Escape%
* %Alt%+<key>
* %Space% [repeat]
* %Source% <path>.tape
* %Screenshot% <path>.png
* %Copy% "<string>"
* %Paste%
`

	manOutput = `The Output command instructs VHS where to save the output of the recording.
File names with the extension %.gif%, %.webm%, %.mp4% will have the respective file types.
`

	manSettings = `The Set command allows VHS to adjust settings in the terminal, such as fonts, dimensions, and themes.

The following is a list of all possible setting commands in VHS:

* Set %Shell% <string>
* Set %FontSize% <number>
* Set %FontFamily% <string>
* Set %Height% <number>
* Set %Width% <number>
* Set %LetterSpacing% <float>
* Set %LineHeight% <float>
* Set %TypingSpeed% <time>
* Set %Theme% <json|string>
* Set %Padding% <number>
* Set %Framerate% <number>
* Set %PlaybackSpeed% <float>
* Set %WaitTimeout% <time>
* Set %WaitPattern% <regexp>
`
	manBugs = "See GitHub Issues: <https://github.com/charmbracelet/vhs/issues>"

	manAuthor = "Charm <vt100@charm.sh>"
)

//nolint:wrapcheck
var manCmd = &cobra.Command{
	Use:     "manual",
	Aliases: []string{"man"},
	Short:   "Generate man pages",
	Args:    cobra.NoArgs,
	Hidden:  true,
	RunE: func(_ *cobra.Command, _ []string) error {
		if isatty.IsTerminal(os.Stdout.Fd()) {
			renderer, err := glamour.NewTermRenderer(
				glamour.WithStyles(GlamourTheme),
			)
			if err != nil {
				return err
			}
			v, err := renderer.Render(markdownManual())
			if err != nil {
				return err
			}
			fmt.Println(v)
			return nil
		}

		manPage, err := mcobra.NewManPage(1, rootCmd)
		if err != nil {
			return err
		}

		manPage = manPage.
			WithLongDescription(sanitizeSpecial(manDescription)).
			WithSection("Output", sanitizeSpecial(manOutput)).
			WithSection("Settings", sanitizeSpecial(manSettings)).
			WithSection("Bugs", sanitizeSpecial(manBugs)).
			WithSection("Author", sanitizeSpecial(manAuthor)).
			WithSection("Copyright", "(C) 2021-2022 Charmbracelet, Inc.\n"+
				"Released under MIT license.")

		fmt.Println(manPage.Build(roff.NewDocument()))
		return nil
	},
}

func markdownManual() string {
	return fmt.Sprint(
		"# MANUAL\n", sanitizeMarkdown(manDescription),
		"# OUTPUT\n", sanitizeMarkdown(manOutput),
		"# SETTING\n", sanitizeMarkdown(manSettings),
		"# BUGS\n", manBugs,
		"\n# AUTHOR\n", manAuthor,
	)
}

func sanitizeMarkdown(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(
		s, "<", "&lt;"), ">", "&gt;"), specialChar, "`")
}

func sanitizeSpecial(s string) string {
	return strings.ReplaceAll(s, specialChar, "")
}



================================================
FILE: publish.go
================================================
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/keygen"
	"github.com/mattn/go-isatty"
	gap "github.com/muesli/go-app-paths"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

const (
	ghostHost = "ghost.charm.sh"
	ghostPort = 22
)

var publishCmd = &cobra.Command{
	Use:           "publish <gif>",
	Short:         "Publish your GIF to vhs.charm.sh and get a shareable URL",
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true, // we print our own errors
	RunE: func(cmd *cobra.Command, args []string) error {
		file := args[0]
		if strings.HasSuffix(file, ".tape") {
			log.Printf("Use vhs %s --publish flag to publish tapes\n", file)
			return errors.New("must pass a GIF file")
		}
		if !strings.HasSuffix(file, gif) {
			return errors.New("must pass a GIF file")
		}

		url, err := Publish(cmd.Context(), file)
		if err != nil {
			return err
		}
		if quietFlag || !isatty.IsTerminal(os.Stdout.Fd()) {
			fmt.Println(url)
			return nil
		}
		publishShareInstructions(url)
		cmd.Print("  " + URLStyle.Render(url))
		cmd.Println()
		return nil
	},
}

//nolint:wrapcheck
func dataPath() (string, error) {
	scope := gap.NewScope(gap.User, "vhs")
	dataPath, err := scope.DataPath("")
	if err != nil {
		return "", err
	}
	return dataPath, nil
}

// hostKeyCallback returns a callback that will be used to verify the host key.
//
// it creates a file in the given path, and uses that to verify hosts and keys.
// if the host does not exist there, it adds it so its available next time, as plain old `ssh` does.
func hostKeyCallback(path string) ssh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		kh, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600) //nolint:mnd
		if err != nil {
			return fmt.Errorf("failed to open known_hosts: %w", err)
		}
		defer func() { _ = kh.Close() }()

		callback, err := knownhosts.New(kh.Name())
		if err != nil {
			return fmt.Errorf("failed to check known_hosts: %w", err)
		}

		if err := callback(hostname, remote, key); err != nil {
			var kerr *knownhosts.KeyError
			if errors.As(err, &kerr) {
				if len(kerr.Want) > 0 {
					return fmt.Errorf("possible man-in-the-middle attack: %w", err)
				}
				// if want is empty, it means the host was not in the known_hosts file, so lets add it there.
				_, _ = fmt.Fprintln(kh, knownhosts.Line([]string{hostname}, key))
				return nil
			}
			return fmt.Errorf("failed to check known_hosts: %w", err)
		}
		return nil
	}
}

//nolint:wrapcheck
func sshSession() (*ssh.Session, error) {
	dp, err := dataPath()
	if err != nil {
		return nil, err
	}
	kp, err := keygen.New(filepath.Join(dp, "vhs_ed25519"), keygen.WithKeyType(keygen.Ed25519), keygen.WithWrite())
	if err != nil {
		return nil, err
	}

	signer, err := ssh.NewSignerFromKey(kp.PrivateKey())
	if err != nil {
		return nil, err
	}

	pkam := ssh.PublicKeys(signer)
	sshConfig := &ssh.ClientConfig{
		User:            "vhs",
		Auth:            []ssh.AuthMethod{pkam},
		HostKeyCallback: hostKeyCallback(filepath.Join(dp, "known_hosts")),
	}

	c, err := ssh.Dial("tcp", fmt.Sprintf("%s:%d", ghostHost, ghostPort), sshConfig)
	if err != nil {
		return nil, err
	}
	s, err := c.NewSession()
	if err != nil {
		return nil, err
	}

	return s, nil
}

// publishShareInstructions log shareable URL
// If log level is set to `logLevelQuiet` the log message will be forced.
func publishShareInstructions(url string) {
	log.Println("\n" + GrayStyle.Render("  Share your GIF with Markdown:"))
	log.Println(CommandStyle.Render("  ![Made with VHS]") + URLStyle.Render("("+url+")"))
	log.Println(GrayStyle.Render("\n  Or HTML (with badge):"))
	log.Println(CommandStyle.Render("  <img ") + CommandStyle.Render("src=") + URLStyle.Render(`"`+url+`"`) + CommandStyle.Render(" alt=") + URLStyle.Render(`"Made with VHS"`) + CommandStyle.Render(">"))
	log.Println(CommandStyle.Render("  <a ") + CommandStyle.Render("href=") + URLStyle.Render(`"https://vhs.charm.sh"`) + CommandStyle.Render(">"))
	log.Println(CommandStyle.Render("    <img ") + CommandStyle.Render("src=") + URLStyle.Render(`"https://stuff.charm.sh/vhs/badge.svg"`) + CommandStyle.Render(">"))
	log.Println(CommandStyle.Render("  </a>"))
	log.Println(GrayStyle.Render("\n  Or link to it:"))
}

// Publish publishes the given GIF file to the web.
//
//nolint:wrapcheck
func Publish(ctx context.Context, path string) (string, error) {
	s, err := sshSession()
	if err != nil {
		return "", err
	}
	defer s.Close() //nolint:errcheck

	// Close connection when context is done
	go func() {
		<-ctx.Done()
		_ = s.Close()
	}()

	in, err := s.StdinPipe()
	if err != nil {
		return "", err
	}
	out, err := s.StdoutPipe()
	if err != nil {
		return "", err
	}

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close() //nolint:errcheck

	if err := s.Start(""); err != nil {
		return "", err
	}

	_, err = io.Copy(in, f)
	if err != nil {
		return "", err
	}
	_ = in.Close()

	b, err := io.ReadAll(out)
	if err != nil {
		return "", err
	}

	return string(b), nil
}



================================================
FILE: record.go
================================================
package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/vhs/token"
	"github.com/creack/pty"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// sleepThreshold is the time at which if there has been no activity in the
// tape file we insert a Sleep command.
const sleepThreshold = 500 * time.Millisecond

// EscapeSequences is a map of escape sequences to their VHS commands.
var EscapeSequences = map[string]string{
	"\x1b[A":  token.UP,
	"\x1b[B":  token.DOWN,
	"\x1b[C":  token.RIGHT,
	"\x1b[D":  token.LEFT,
	"\x1b[1~": token.HOME,
	"\x1b[2~": token.INSERT,
	"\x1b[3~": token.DELETE,
	"\x1b[4~": token.END,
	"\x1b[5~": token.PAGE_UP,
	"\x1b[6~": token.PAGE_DOWN,
	"\x01":    token.CTRL + "+A",
	"\x02":    token.CTRL + "+B",
	"\x03":    token.CTRL + "+C",
	"\x04":    token.CTRL + "+D",
	"\x05":    token.CTRL + "+E",
	"\x06":    token.CTRL + "+F",
	"\x07":    token.CTRL + "+G",
	"\x08":    token.BACKSPACE,
	"\x09":    token.TAB,
	"\x0b":    token.CTRL + "+K",
	"\x0c":    token.CTRL + "+L",
	"\x0d":    token.ENTER,
	"\x0e":    token.CTRL + "+N",
	"\x0f":    token.CTRL + "+O",
	"\x10":    token.CTRL + "+P",
	"\x11":    token.CTRL + "+Q",
	"\x12":    token.CTRL + "+R",
	"\x13":    token.CTRL + "+S",
	"\x14":    token.CTRL + "+T",
	"\x15":    token.CTRL + "+U",
	"\x16":    token.CTRL + "+V",
	"\x17":    token.CTRL + "+W",
	"\x18":    token.CTRL + "+X",
	"\x19":    token.CTRL + "+Y",
	"\x1a":    token.CTRL + "+Z",
	"\x1b":    token.ESCAPE,
	"\x7f":    token.BACKSPACE,
}

// Record is a command that starts a pseudo-terminal for the user to begin
// writing to, it records all the key presses on stdin and uses them to write
// Tape commands.
//
//	vhs record > file.tape
//
//nolint:wrapcheck
func Record(_ *cobra.Command, _ []string) error {
	command := exec.Command(shell)

	command.Env = append(os.Environ(), "VHS_RECORD=true")

	terminal, err := pty.Start(command)
	if err != nil {
		return err
	}

	if err := pty.InheritSize(os.Stdin, terminal); err != nil {
		log.Printf("error resizing pty: %s", err)
	}

	prevState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}

	// We'll need to display the stdin on the screen but we'll also need a copy to
	// analyze later and create a tape file.
	tape := &bytes.Buffer{}
	in := io.MultiWriter(tape, terminal)

	if shell != defaultShell {
		_, _ = fmt.Fprintf(tape, "%s Shell %s\n", token.SET, shell)
	}

	go func() {
		var length int
		for {
			length = tape.Len()
			time.Sleep(sleepThreshold)
			if length == tape.Len() {
				// Tape has not changed in a while, write a Sleep command.
				_, _ = fmt.Fprintf(tape, "\n%s\n", token.SLEEP)
			}
		}
	}()

	// Write to the buffer and PTY's stdin and stderr so that stdout is reserved
	// for the output tape file.
	go func() { _, _ = io.Copy(in, os.Stdin) }()
	_, _ = io.Copy(os.Stderr, terminal)

	// PTY cleanup and restore terminal
	_ = terminal.Close()
	_ = term.Restore(int(os.Stdin.Fd()), prevState)

	fmt.Println(inputToTape(tape.String()))
	return nil
}

var (
	cursorResponse = regexp.MustCompile(`\x1b\[\d+;\d+R`)
	oscResponse    = regexp.MustCompile(`\x1b\]\d+;rgb:....\/....\/....(\x07|\x1b\\)`)
)

// inputToTape takes input from a PTY stdin and converts it into a tape file.
func inputToTape(input string) string {
	// If the user exited the shell by typing exit don't record this in the
	// command.
	//
	// NOTE: this is not very robust as if someone types exii<BS>t it will not work
	// correctly and the exit will show up. In this case, the user should edit the
	// tape file.
	s := strings.TrimSuffix(strings.TrimSpace(input), "exit")

	// Remove cursor / osc responses
	s = cursorResponse.ReplaceAllString(s, "")
	s = oscResponse.ReplaceAllString(s, "")

	// Substitute escape sequences for commands
	for sequence, command := range EscapeSequences {
		s = strings.ReplaceAll(s, sequence, "\n"+command+"\n")
	}

	s = strings.ReplaceAll(s, "\n\n", "\n")

	var sanitized strings.Builder
	lines := strings.Split(s, "\n")

	for i := 0; i < len(lines)-1; i++ {
		// Group repeated commands to compress file and make it more readable.
		repeat := 1
		for lines[i] == lines[i+repeat] {
			repeat++
			if i+repeat == len(lines) {
				break
			}
		}
		i += repeat - 1

		// We've encountered some non-command, assume that we need to type these
		// characters.
		if token.Type(lines[i]) == token.SLEEP { //nolint:nestif
			sleep := sleepThreshold * time.Duration(repeat)
			if sleep >= time.Minute {
				sanitized.WriteString(fmt.Sprintf("%s %gs", token.Type(token.SLEEP), sleep.Seconds()))
			} else {
				sanitized.WriteString(fmt.Sprintf("%s %s", token.Type(token.SLEEP), sleep))
			}
		} else if strings.HasPrefix(lines[i], token.CTRL) {
			for j := 0; j < repeat; j++ {
				sanitized.WriteString("Ctrl" + strings.TrimPrefix(lines[i], token.CTRL) + "\n")
			}
			continue
		} else if strings.HasPrefix(lines[i], token.ALT) {
			for j := 0; j < repeat; j++ {
				sanitized.WriteString("Alt" + strings.TrimPrefix(lines[i], token.ALT) + "\n")
			}
			continue
		} else if strings.HasPrefix(lines[i], token.SET) {
			sanitized.WriteString("Set" + strings.TrimPrefix(lines[i], token.SET))
		} else if token.IsCommand(token.Type(lines[i])) {
			sanitized.WriteString(fmt.Sprint(token.Type(lines[i])))
			if repeat > 1 {
				sanitized.WriteString(fmt.Sprint(" ", repeat))
			}
		} else {
			if lines[i] != "" {
				sanitized.WriteString(fmt.Sprintln(token.Type(token.TYPE), quote(lines[i])))
			}
			continue
		}
		sanitized.WriteRune('\n')
	}

	return sanitized.String()
}

// quote wraps a string in (single or double) quotes.
func quote(s string) string {
	if strings.ContainsRune(s, '"') && strings.ContainsRune(s, '\'') {
		return fmt.Sprintf("`%s`", s)
	}
	if strings.ContainsRune(s, '"') {
		return fmt.Sprintf(`'%s'`, s)
	}
	return fmt.Sprintf(`"%s"`, s)
}



================================================
FILE: record_test.go
================================================
package main

import (
	"strings"
	"testing"
)

func TestInputToTape(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "ctrl key combinations",
			input: `echo "Hello,.
BACKSPACE
LEFT
LEFT
RIGHT
RIGHT
 world"
ENTER
ENTER
ENTER
ls
ENTER
ENTER
BACKSPACE
CTRL+C
CTRL+C
CTRL+C
CTRL+W
CTRL+A
CTRL+E
SLEEP
SLEEP
ALT+.
SLEEP
exit
`,
			want: `Type 'echo "Hello,.'
Backspace
Left 2
Right 2
Type ' world"'
Enter 3
Type "ls"
Enter 2
Backspace
Ctrl+C
Ctrl+C
Ctrl+C
Ctrl+W
Ctrl+A
Ctrl+E
Sleep 1s
Alt+.
Sleep 500ms
`,
		},
		{
			name: "PageUp, PageDown #559",
			input: `echo "Hello,.
PAGE_UP
PAGE_UP
PAGE_UP
PAGE_UP
PAGE_UP
PAGE_UP
PAGE_UP
PAGE_UP
PAGE_DOWN
PAGE_DOWN
PAGE_DOWN
PAGE_DOWN
exit
`,
			want: `Type 'echo "Hello,.'
PageUp 8
PageDown 4
`,
		},
	}
	for _, tc := range tests {
		got := inputToTape(tc.input)
		if tc.want != got {
			t.Fatalf("want:\n%s\ngot:\n%s\n", tc.want, got)
		}
	}
}

func TestInputToTapeLongSleep(t *testing.T) {
	input := strings.Repeat("SLEEP\n", 121) + "exit"
	want := "Sleep 60.5s\n"
	got := inputToTape(input)
	if want != got {
		t.Fatalf("want:\n%s\ngot:\n%s\n", want, got)
	}
}

func TestInputToTape_RepeatedSleepAfterExit(t *testing.T) {
	input := "SLEEP\nexit\nSLEEP\nSLEEP"
	want := "Sleep 500ms\nType \"exit\"\nSleep 1s\n"
	got := inputToTape(input)
	if want != got {
		t.Fatalf("want:\n%s\ngot:\n%s\n", want, got)
	}
}



================================================
FILE: screenshot.go
================================================
package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

// ScreenshotOptions holds options related with screenshots.
type ScreenshotOptions struct {
	// frameCapture holds a flag indicating if screenshots must be taken.
	frameCapture bool

	// nextScreenshotPath holds the path of new screenshot.
	nextScreenshotPath string

	// screenshots represents a map holding screenshot path as key and frame as value.
	screenshots map[string]int

	// Input represents location of cursor and text frames png files.
	input string

	style *StyleOptions
}

// NewScreenshotOptions returns ScreenshotOptions by given input.
func NewScreenshotOptions(input string, style *StyleOptions) ScreenshotOptions {
	return ScreenshotOptions{
		frameCapture:       false,
		nextScreenshotPath: "",
		screenshots:        make(map[string]int),
		input:              input,
		style:              style,
	}
}

// makeScreenshot stores in screenshots map the target frame of the screenshot.
// After storing frame it disables frame capture.
func (opts *ScreenshotOptions) makeScreenshot(frame int) {
	opts.screenshots[opts.nextScreenshotPath] = frame

	opts.frameCapture = false
	opts.nextScreenshotPath = ""
}

// captureNextFrame prepares capture of next frame by given path.
func (opts *ScreenshotOptions) enableFrameCapture(path string) {
	opts.frameCapture = true
	opts.nextScreenshotPath = path
}

// MakeScreenshots generates screenshots by given ScreenshotOptions.
func MakeScreenshots(opts ScreenshotOptions) []*exec.Cmd {
	cmds := []*exec.Cmd{}

	for path, frame := range opts.screenshots {
		cursorStream := filepath.Join(opts.input, fmt.Sprintf(cursorFrameFormat, frame))
		textStream := filepath.Join(opts.input, fmt.Sprintf(textFrameFormat, frame))

		args := opts.buildFFopts(path, textStream, cursorStream)

		cmds = append(cmds, exec.Command(
			"ffmpeg",
			args...,
		))
	}

	return cmds
}

// buildFFopts assembles an ffmpeg command from some VideoOptions.
func (opts *ScreenshotOptions) buildFFopts(targetFile, textStream, cursorStream string) []string {
	var args []string
	streamCounter := 2

	streamBuilder := NewStreamBuilder(streamCounter, opts.input, opts.style)
	// Input frame options, used no matter what
	// Stream 0: text frames
	// Stream 1: cursor frames
	streamBuilder.args = append(streamBuilder.args,
		"-y",
		"-i", textStream,
		"-i", cursorStream,
	)

	streamBuilder = streamBuilder.
		WithMargin().
		WithBar().
		WithCorner()

	filterBuilder := NewScreenshotFilterComplexBuilder(opts.style).
		WithWindowBar(streamBuilder.barStream).
		WithBorderRadius(streamBuilder.cornerStream).
		WithMarginFill(streamBuilder.marginStream)

	args = append(args, streamBuilder.Build()...)
	args = append(args, filterBuilder.Build()...)
	args = append(args, targetFile)

	return args
}



================================================
FILE: screenshot_test.go
================================================
package main

import "testing"

func TestScreenshot(t *testing.T) {
	t.Run("makeScreenshot should add screenshot to map and disable capture", func(t *testing.T) {
		path := "sample.png"
		targetFrame := 60
		opts := ScreenshotOptions{
			nextScreenshotPath: path,
			frameCapture:       true,
			screenshots:        make(map[string]int),
		}

		opts.makeScreenshot(targetFrame)

		frame, ok := opts.screenshots[path]
		if !ok {
			t.Errorf("Unable to create screenshot: %s", path)
		}

		if frame != targetFrame {
			t.Errorf("Unable to create screenshot: %s", path)
		}

		if opts.frameCapture {
			t.Error("frameCapture should be false after invoking makeScreenshot")
		}
	})

	t.Run("enableFrameCapture", func(t *testing.T) {
		path := "sample.png"

		opts := ScreenshotOptions{
			frameCapture: false,
		}

		opts.enableFrameCapture(path)

		if !opts.frameCapture {
			t.Error("frameCapture should be true after invoking enableFrameCapture")
		}

		if opts.nextScreenshotPath != path {
			t.Errorf("nextScreenshotPath: %s, expected: %s", opts.nextScreenshotPath, path)
		}
	})
}



================================================
FILE: serve.go
================================================
package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/logging"
	"github.com/spf13/cobra"
)

const (
	maxNumber = 1000000000
	timeout   = 30 * time.Second
)

type config struct {
	Port               int    `env:"PORT" envDefault:"1976"`
	Host               string `env:"HOST" envDefault:"localhost"`
	GID                int    `env:"GID" envDefault:"0"`
	UID                int    `env:"UID" envDefault:"0"`
	KeyPath            string `env:"KEY_PATH" envDefault:""`
	AuthorizedKeysPath string `env:"AUTHORIZED_KEYS_PATH"`
}

//nolint:wrapcheck
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the VHS SSH server",
	RunE: func(cmd *cobra.Command, _ []string) error {
		var cfg config
		if err := env.ParseWithOptions(&cfg, env.Options{
			Prefix: "VHS_",
		}); err != nil {
			return err
		}
		key := cfg.KeyPath
		if key == "" {
			key = filepath.Join(".ssh", "vhs_ed25519")
		}
		addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
		s, err := wish.NewServer(
			wish.WithAddress(addr),
			wish.WithHostKeyPath(key),
			func(s *ssh.Server) error {
				if cfg.AuthorizedKeysPath == "" {
					return nil
				}
				return wish.WithAuthorizedKeys(cfg.AuthorizedKeysPath)(s)
			},
			wish.WithMiddleware(
				func(h ssh.Handler) ssh.Handler {
					return func(s ssh.Session) {
						// Request for vhs must be passed in through stdin, which
						// implies that there is no PTY.
						//
						// In the future, we should support PTY by providing a
						// Bubble Tea interface for VHS.
						//
						// Ideally, users can SSH into the server and get a
						// walk through of how to write a .tape file.
						_, _, isPty := s.Pty()
						if isPty {
							wish.Println(s, "PTY is not supported")
							_ = s.Exit(1)
							return
						}

						// Read stdin passed from the client.
						// This is the .tape file which contains the VHS commands.
						//
						// ssh vhs.charm.sh < demo.tape
						var b bytes.Buffer
						_, err := io.Copy(&b, s)
						if err != nil {
							wish.Errorln(s, err)
							_ = s.Exit(1)
							return
						}

						//nolint:gosec
						rand := rand.Int63n(maxNumber)
						tempFile := filepath.Join(os.TempDir(), fmt.Sprintf("vhs-%d", rand))
						defer func() { _ = os.Remove(tempFile) }()
						errs := Evaluate(s.Context(), b.String(), s.Stderr(), func(v *VHS) {
							var gifOutput, mp4Output, webmOutput string
							switch {
							case v.Options.Video.Output.MP4 != "":
								tempFile += mp4
								mp4Output = tempFile
							case v.Options.Video.Output.WebM != "":
								tempFile += webm
								webmOutput = tempFile
							default:
								tempFile += gif
								gifOutput = tempFile
							}
							v.Options.Video.Output.GIF = gifOutput
							v.Options.Video.Output.MP4 = mp4Output
							v.Options.Video.Output.WebM = webmOutput
						})

						if len(errs) > 0 {
							printErrors(s.Stderr(), b.String(), errs)
							_ = s.Exit(1)
						}

						gif, _ := os.ReadFile(tempFile)
						wish.Print(s, string(gif))

						h(s)
					}
				},
				logging.Middleware(),
			),
		)
		if err != nil {
			return err
		}

		// listen
		log.Printf("Starting SSH server on %s", addr)
		ls, err := net.Listen("tcp", addr)
		if err != nil {
			return fmt.Errorf("failed to listen on %s: %w", addr, err)
		}

		// drop privileges
		gid, uid := cfg.GID, cfg.UID
		if gid != 0 && uid != 0 {
			log.Printf("Starting server with GID: %d, UID: %d", gid, uid)
			if err := dropUserPrivileges(gid, uid); err != nil {
				return err
			}
		}

		sch := make(chan error)
		go func() {
			defer close(sch)
			sch <- s.Serve(ls)
		}()

		<-cmd.Context().Done()
		log.Println("Stopping SSH server")
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := s.Shutdown(ctx); err != nil {
			return err
		}

		// wait for serve to finish
		return <-sch
	},
}



================================================
FILE: serve_unix.go
================================================
//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris
// +build darwin dragonfly freebsd linux netbsd openbsd solaris

package main

import (
	"fmt"
	"syscall"
)

func dropUserPrivileges(gid int, uid int) error {
	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("setgid error: %s", err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("setuid error: %s", err)
	}
	return nil
}



================================================
FILE: serve_windows.go
================================================
//go:build windows
// +build windows

package main

// Windows doesn't support UID and GID, so we need to skip this.
func dropUserPrivileges(int, int) error {
	return nil
}



================================================
FILE: shell.go
================================================
package main

// Supported shells of VH.
const (
	bash       = "bash"
	cmdexe     = "cmd"
	fish       = "fish"
	nushell    = "nu"
	osh        = "osh"
	powershell = "powershell"
	pwsh       = "pwsh"
	xonsh      = "xonsh"
	zsh        = "zsh"
)

// Shell is a type that contains a prompt and the command to set up the shell.
type Shell struct {
	Command []string
	Env     []string
}

// Shells contains a mapping from shell names to their Shell struct.
var Shells = map[string]Shell{
	bash: {
		Env:     []string{"PS1=\\[\\e[38;2;90;86;224m\\]> \\[\\e[0m\\]", "BASH_SILENCE_DEPRECATION_WARNING=1"},
		Command: []string{"bash", "--noprofile", "--norc", "--login", "+o", "history"},
	},
	zsh: {
		Env:     []string{`PROMPT=%F{#5B56E0}> %F{reset_color}`},
		Command: []string{"zsh", "--histnostore", "--no-rcs"},
	},
	fish: {
		Command: []string{
			"fish",
			"--login",
			"--no-config",
			"--private",
			"-C", "function fish_greeting; end",
			"-C", `function fish_prompt; set_color 5B56E0; echo -n "> "; set_color normal; end`,
		},
	},
	powershell: {
		Command: []string{
			"powershell",
			"-NoLogo",
			"-NoExit",
			"-NoProfile",
			"-Command",
			`Set-PSReadLineOption -HistorySaveStyle SaveNothing; function prompt { Write-Host '>' -NoNewLine -ForegroundColor Blue; return ' ' }`,
		},
	},
	pwsh: {
		Command: []string{
			"pwsh",
			"-Login",
			"-NoLogo",
			"-NoExit",
			"-NoProfile",
			"-Command",
			`Set-PSReadLineOption -HistorySaveStyle SaveNothing; Function prompt { Write-Host -ForegroundColor Blue -NoNewLine '>'; return ' ' }`,
		},
	},
	cmdexe: {
		Command: []string{"cmd.exe", "/k", "prompt=^> "},
	},
	nushell: {
		Command: []string{"nu", "--execute", "$env.PROMPT_COMMAND = {'\033[;38;2;91;86;224m>\033[m '}; $env.PROMPT_COMMAND_RIGHT = {''}"},
	},
	osh: {
		Env:     []string{"PS1=\\[\\e[38;2;90;86;224m\\]> \\[\\e[0m\\]"},
		Command: []string{"osh", "--norc"},
	},
	xonsh: {
		Command: []string{"xonsh", "--no-rc", "-D", "PROMPT=\033[;38;2;91;86;224m>\033[m "},
	},
}



================================================
FILE: style.go
================================================
package main

import (
	"github.com/charmbracelet/lipgloss"
)

// Theme colors.
const (
	Background    = "#171717"
	Foreground    = "#dddddd"
	Black         = "#282a2e" // ansi 0
	BrightBlack   = "#4d4d4d" // ansi 8
	Red           = "#D74E6F" // ansi 1
	BrightRed     = "#FE5F86" // ansi 9
	Green         = "#31BB71" // ansi 2
	BrightGreen   = "#00D787" // ansi 10
	Yellow        = "#D3E561" // ansi 3
	BrightYellow  = "#EBFF71" // ansi 11
	Blue          = "#8056FF" // ansi 4
	BrightBlue    = "#9B79FF" // ansi 12
	Magenta       = "#ED61D7" // ansi 5
	BrightMagenta = "#FF7AEA" // ansi 13
	Cyan          = "#04D7D7" // ansi 6
	BrightCyan    = "#00FEFE" // ansi 14
	White         = "#bfbfbf" // ansi 7
	BrightWhite   = "#e6e6e6" // ansi 15
	Indigo        = "#5B56E0"
)

const (
	defaultColumns       = 80
	defaultHeight        = 600
	defaultMaxColors     = 256
	defaultPadding       = 60
	defaultWindowBarSize = 30
	defaultPlaybackSpeed = 1.0
	defaultWidth         = 1200
)

// Styles for syntax highlightin.
var (
	CommandStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	FaintStyle      = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "242", Dark: "238"})
	NoneStyle       = lipgloss.NewStyle()
	KeywordStyle    = lipgloss.NewStyle()
	URLStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	NumberStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	StringStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	TimeStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	LineNumberStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	ErrorStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	GrayStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	ErrorFileStyle  = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("8")).
			Foreground(lipgloss.Color("1")).
			Padding(0, 1).
			Width(defaultColumns)
)

// StyleOptions represents the ui options for video and screenshots.
type StyleOptions struct {
	Width           int
	Height          int
	Padding         int
	BackgroundColor string
	MarginFill      string
	Margin          int
	WindowBar       string
	WindowBarSize   int
	WindowBarColor  string
	BorderRadius    int
}

// DefaultStyleOptions returns default Style config.
func DefaultStyleOptions() *StyleOptions {
	return &StyleOptions{
		Width:           defaultWidth,
		Height:          defaultHeight,
		Padding:         defaultPadding,
		MarginFill:      DefaultTheme.Background,
		Margin:          0,
		WindowBar:       "",
		WindowBarSize:   defaultWindowBarSize,
		WindowBarColor:  DefaultTheme.Background,
		BorderRadius:    0,
		BackgroundColor: DefaultTheme.Background,
	}
}



================================================
FILE: syntax.go
================================================
package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/vhs/parser"
	"github.com/charmbracelet/vhs/token"
	"github.com/mattn/go-runewidth"
)

const sourceDisplayMaxLength = 10

// Highlight syntax highlights a command for prettier printing.
// It takes an argument whether or not to print the command in a faint style to
// represent hidden commands.
func Highlight(c parser.Command, faint bool) string {
	var (
		optionsStyle = TimeStyle
		argsStyle    = NumberStyle
	)

	sourcePrefix := ""
	if c.Source != "" {
		displayPath := runewidth.Truncate(strings.TrimSuffix(c.Source, extension), sourceDisplayMaxLength, "…")
		sourcePrefix = GrayStyle.Render(displayPath+":") + " "
	}

	if faint {
		if c.Options != "" {
			return sourcePrefix + FaintStyle.Render(fmt.Sprintf("%s %s %s", c.Type, c.Options, c.Args))
		}
		return sourcePrefix + FaintStyle.Render(fmt.Sprintf("%s %s", c.Type, c.Args))
	}

	switch c.Type {
	case token.REGEX:
		argsStyle = StringStyle
	case token.SET:
		optionsStyle = KeywordStyle
		if isNumber(c.Args) {
			argsStyle = NumberStyle
		} else if isTime(c.Args) {
			argsStyle = TimeStyle
		} else {
			argsStyle = StringStyle
		}
	case token.ENV:
		optionsStyle = NoneStyle
		argsStyle = StringStyle
	case token.OUTPUT:
		optionsStyle = NoneStyle
		argsStyle = StringStyle
	case token.CTRL:
		argsStyle = CommandStyle
	case token.SLEEP:
		argsStyle = TimeStyle
	case token.TYPE:
		optionsStyle = TimeStyle
		argsStyle = StringStyle
	case token.HIDE, token.SHOW:
		return FaintStyle.Render(c.Type.String())
	}

	var s strings.Builder
	s.WriteString(sourcePrefix)
	s.WriteString(CommandStyle.Render(c.Type.String()) + " ")
	if c.Options != "" {
		s.WriteString(optionsStyle.Render(c.Options))
		switch c.Type {
		case token.ENV:
			s.WriteString("=")
		default:
			s.WriteString(" ")
		}
	}
	s.WriteString(argsStyle.Render(c.Args))
	return s.String()
}

var numberRegex = regexp.MustCompile("^[0-9]+$")

func isNumber(s string) bool {
	return numberRegex.MatchString(s)
}

var timeRegex = regexp.MustCompile("^[0-9]+m?s$")

func isTime(s string) bool {
	return timeRegex.MatchString(s)
}



================================================
FILE: testing.go
================================================
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// TestOptions is the set of options for the testing functionality.
type TestOptions struct {
	Output string
	Golden string
}

// DefaultTestOptions returns the default set of options for the testing functionality.
func DefaultTestOptions() TestOptions {
	return TestOptions{
		Output: "out.test",
	}
}

// Alternatively, `var separator = strings.Repeat("─", 80)`.
const separator = "────────────────────────────────────────────────────────────────────────────────"

var (
	once sync.Once
	file *os.File
)

// SaveOutput saves the current buffer to the output file.
func (v *VHS) SaveOutput() error {
	var err error
	// Create output file (once)
	once.Do(func() {
		err = os.MkdirAll(filepath.Dir(v.Options.Test.Output), 0o750)
		if err != nil {
			file, err = os.CreateTemp(os.TempDir(), "vhs-*.txt")
			return
		}
		file, err = os.Create(v.Options.Test.Output)
	})
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}

	lines, err := v.Buffer()
	if err != nil {
		return fmt.Errorf("failed to get buffer: %w", err)
	}

	for _, line := range lines {
		_, err = file.WriteString(line + "\n")
		if err != nil {
			return fmt.Errorf("failed to write buffer to file: %w", err)
		}
	}

	_, err = file.WriteString(separator + "\n")
	if err != nil {
		return fmt.Errorf("failed to write separator to file: %w", err)
	}

	return nil
}

// Buffer returns the current buffer.
func (v *VHS) Buffer() ([]string, error) {
	// Get the current buffer.
	buf, err := v.Page.Eval("() => Array(term.rows).fill(0).map((e, i) => term.buffer.active.getLine(i).translateToString().trimEnd())")
	if err != nil {
		return nil, fmt.Errorf("read buffer: %w", err)
	}

	arr := buf.Value.Arr()
	lines := make([]string, 0, len(arr))
	for _, line := range arr {
		lines = append(lines, line.Str())
	}

	return lines, nil
}

// CurrentLine returns the current line from the buffer.
func (v *VHS) CurrentLine() (string, error) {
	buf, err := v.Page.Eval("() => term.buffer.active.getLine(term.buffer.active.cursorY+term.buffer.active.viewportY).translateToString().trimEnd()")
	if err != nil {
		return "", fmt.Errorf("read current line from buffer: %w", err)
	}

	return buf.Value.Str(), nil
}



================================================
FILE: themes.go
================================================
// Package main theme.go contains the information about a terminal theme.
// It stores the 16 base colors as well as the background and foreground colors
// of the terminal theme.
//
// It can be changed through the Set command.
//
// Set Theme {"background": "#171717"}
// Set Theme "Catppuccin Mocha"
//
//go:generate make all
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/glamour/ansi"

	_ "embed"

	"github.com/agnivade/levenshtein"
)

// Theme is a terminal theme for xterm.js
// It is used for marshalling between the xterm.js readable json format and a
// valid go struct.
// https://xtermjs.org/docs/api/terminal/interfaces/itheme/
type Theme struct {
	Name          string `json:"name"`
	Background    string `json:"background"`
	Foreground    string `json:"foreground"`
	Selection     string `json:"selection"`
	Cursor        string `json:"cursor"`
	CursorAccent  string `json:"cursorAccent"`
	Black         string `json:"black"`
	BrightBlack   string `json:"brightBlack"`
	Red           string `json:"red"`
	BrightRed     string `json:"brightRed"`
	Green         string `json:"green"`
	BrightGreen   string `json:"brightGreen"`
	Yellow        string `json:"yellow"`
	BrightYellow  string `json:"brightYellow"`
	Blue          string `json:"blue"`
	BrightBlue    string `json:"brightBlue"`
	Magenta       string `json:"magenta"`
	BrightMagenta string `json:"brightMagenta"`
	Cyan          string `json:"cyan"`
	BrightCyan    string `json:"brightCyan"`
	White         string `json:"white"`
	BrightWhite   string `json:"brightWhite"`
}

func (t Theme) String() string {
	ts, err := json.Marshal(t)
	if err != nil {
		dts, _ := json.Marshal(DefaultTheme)
		return string(dts)
	}
	return string(ts)
}

// DefaultTheme is the default theme to use for recording demos and
// screenshots.
//
// Taken from https://github.com/meowgorithm/dotfiles.
var DefaultTheme = Theme{
	Background:    Background,
	Foreground:    Foreground,
	Cursor:        Foreground,
	CursorAccent:  Background,
	Black:         Black,
	BrightBlack:   BrightBlack,
	Red:           Red,
	BrightRed:     BrightRed,
	Green:         Green,
	BrightGreen:   BrightGreen,
	Yellow:        Yellow,
	BrightYellow:  BrightYellow,
	Blue:          Blue,
	BrightBlue:    BrightBlue,
	Magenta:       Magenta,
	BrightMagenta: BrightMagenta,
	Cyan:          Cyan,
	BrightCyan:    BrightCyan,
	White:         White,
	BrightWhite:   BrightWhite,
}

const margin = 2

// GlamourTheme is the theme for printing out the manual page ('vhs man').
var GlamourTheme = ansi.StyleConfig{
	Document: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockPrefix: "\n",
			BlockSuffix: "\n",
		},
		Margin: uintPtr(margin),
	},
	Heading: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockSuffix: "\n",
			Color:       stringPtr("99"),
			Bold:        boolPtr(true),
		},
	},
	Item:     ansi.StylePrimitive{Prefix: "· "},
	Emph:     ansi.StylePrimitive{Color: stringPtr(BrightBlack)},
	Strong:   ansi.StylePrimitive{Bold: boolPtr(true)},
	Link:     ansi.StylePrimitive{Color: stringPtr("42"), Underline: boolPtr(true)},
	LinkText: ansi.StylePrimitive{Color: stringPtr("207")},
	Code:     ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: stringPtr("204")}},
}

func boolPtr(b bool) *bool       { return &b }
func stringPtr(s string) *string { return &s }
func uintPtr(u uint) *uint       { return &u }

//go:embed themes.json
var themesBts []byte

// ThemeNotFoundError is returned when a requested theme is not found.
type ThemeNotFoundError struct {
	Theme       string
	Suggestions []string
}

func (e ThemeNotFoundError) Error() string {
	if len(e.Suggestions) == 0 {
		return fmt.Sprintf("invalid `Set Theme %q`: theme does not exist", e.Theme)
	}

	return fmt.Sprintf("invalid `Set Theme %q`: did you mean %q",
		e.Theme,
		strings.Join(e.Suggestions, ", "),
	)
}

// sortedThemeNames returns the names of the themes, sorted.
func sortedThemeNames() ([]string, error) {
	var keys []string
	for _, bts := range [][]byte{themesBts} {
		themes, err := parseThemes(bts)
		if err != nil {
			return nil, err
		}

		for _, theme := range themes {
			keys = append(keys, theme.Name)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		return strings.ToLower(keys[i]) < strings.ToLower(keys[j])
	})
	return keys, nil
}

const distance = 2

// findTheme return the given theme, if it exists.
func findTheme(name string) (Theme, error) {
	for _, bts := range [][]byte{themesBts} {
		themes, err := parseThemes(bts)
		if err != nil {
			return DefaultTheme, err
		}

		for _, theme := range themes {
			if theme.Name == name {
				return theme, nil
			}
		}
	}

	// not found, lets find similar themes!
	keys, err := sortedThemeNames()
	if err != nil {
		return DefaultTheme, err
	}

	suggestions := []string{}
	lname := strings.ToLower(name)
	for _, theme := range keys {
		ltheme := strings.ToLower(theme)
		levenshteinDistance := levenshtein.ComputeDistance(lname, ltheme)
		suggestByLevenshtein := levenshteinDistance <= distance
		suggestByPrefix := strings.HasPrefix(lname, ltheme)
		if suggestByLevenshtein || suggestByPrefix {
			suggestions = append(suggestions, theme)
		}
	}
	return DefaultTheme, ThemeNotFoundError{name, suggestions}
}

func parseThemes(bts []byte) ([]Theme, error) {
	var themes []Theme
	if err := json.Unmarshal(bts, &themes); err != nil {
		return nil, fmt.Errorf("could not load themes.json: %w", err)
	}
	return themes, nil
}



================================================
FILE: themes.json
================================================
[
  {
    "name": "3024 Day",
    "black": "#090300",
    "red": "#db2d20",
    "green": "#01a252",
    "yellow": "#fded02",
    "blue": "#01a0e4",
    "magenta": "#a16a94",
    "cyan": "#b5e4f4",
    "white": "#a5a2a2",
    "brightBlack": "#5c5855",
    "brightRed": "#e8bbd0",
    "brightGreen": "#3a3432",
    "brightYellow": "#4a4543",
    "brightBlue": "#807d7c",
    "brightMagenta": "#d6d5d4",
    "brightCyan": "#cdab53",
    "brightWhite": "#f7f7f7",
    "background": "#f7f7f7",
    "foreground": "#4a4543",
    "cursor": "#4a4543",
    "selection": "#a5a2a2",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "0x3024",
          "link": "https://github.com/0x3024"
        }
      ]
    }
  },
  {
    "name": "3024 Night",
    "black": "#090300",
    "red": "#db2d20",
    "green": "#01a252",
    "yellow": "#fded02",
    "blue": "#01a0e4",
    "magenta": "#a16a94",
    "cyan": "#b5e4f4",
    "white": "#a5a2a2",
    "brightBlack": "#5c5855",
    "brightRed": "#e8bbd0",
    "brightGreen": "#3a3432",
    "brightYellow": "#4a4543",
    "brightBlue": "#807d7c",
    "brightMagenta": "#d6d5d4",
    "brightCyan": "#cdab53",
    "brightWhite": "#f7f7f7",
    "background": "#090300",
    "foreground": "#a5a2a2",
    "cursor": "#a5a2a2",
    "selection": "#4a4543",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "0x3024",
          "link": "https://github.com/0x3024"
        }
      ]
    }
  },
  {
    "name": "Aardvark Blue",
    "black": "#191919",
    "red": "#aa342e",
    "green": "#4b8c0f",
    "yellow": "#dbba00",
    "blue": "#1370d3",
    "magenta": "#c43ac3",
    "cyan": "#008eb0",
    "white": "#bebebe",
    "brightBlack": "#454545",
    "brightRed": "#f05b50",
    "brightGreen": "#95dc55",
    "brightYellow": "#ffe763",
    "brightBlue": "#60a4ec",
    "brightMagenta": "#e26be2",
    "brightCyan": "#60b6cb",
    "brightWhite": "#f7f7f7",
    "background": "#102040",
    "foreground": "#dddddd",
    "cursor": "#007acc",
    "selection": "#bfdbfe",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Abernathy",
    "black": "#000000",
    "red": "#cd0000",
    "green": "#00cd00",
    "yellow": "#cdcd00",
    "blue": "#1093f5",
    "magenta": "#cd00cd",
    "cyan": "#00cdcd",
    "white": "#faebd7",
    "brightBlack": "#404040",
    "brightRed": "#ff0000",
    "brightGreen": "#00ff00",
    "brightYellow": "#ffff00",
    "brightBlue": "#11b5f6",
    "brightMagenta": "#ff00ff",
    "brightCyan": "#00ffff",
    "brightWhite": "#ffffff",
    "background": "#111416",
    "foreground": "#eeeeec",
    "cursor": "#bbbbbb",
    "selection": "#eeeeec",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Adventure",
    "black": "#040404",
    "red": "#d84a33",
    "green": "#5da602",
    "yellow": "#eebb6e",
    "blue": "#417ab3",
    "magenta": "#e5c499",
    "cyan": "#bdcfe5",
    "white": "#dbded8",
    "brightBlack": "#685656",
    "brightRed": "#d76b42",
    "brightGreen": "#99b52c",
    "brightYellow": "#ffb670",
    "brightBlue": "#97d7ef",
    "brightMagenta": "#aa7900",
    "brightCyan": "#bdcfe5",
    "brightWhite": "#e4d5c7",
    "background": "#040404",
    "foreground": "#feffff",
    "cursor": "#feffff",
    "selection": "#606060",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "hongzimao",
          "link": "https://github.com/hongzimao/iTerm2-Color-Schemes"
        }
      ]
    }
  },
  {
    "name": "AdventureTime",
    "black": "#050404",
    "red": "#bd0013",
    "green": "#4ab118",
    "yellow": "#e7741e",
    "blue": "#0f4ac6",
    "magenta": "#665993",
    "cyan": "#70a598",
    "white": "#f8dcc0",
    "brightBlack": "#4e7cbf",
    "brightRed": "#fc5f5a",
    "brightGreen": "#9eff6e",
    "brightYellow": "#efc11a",
    "brightBlue": "#1997c6",
    "brightMagenta": "#9b5953",
    "brightCyan": "#c8faf4",
    "brightWhite": "#f6f5fb",
    "background": "#1f1d45",
    "foreground": "#f8dcc0",
    "cursor": "#efbf38",
    "selection": "#706b4e",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Afterglow",
    "black": "#151515",
    "red": "#ac4142",
    "green": "#7e8e50",
    "yellow": "#e5b567",
    "blue": "#6c99bb",
    "magenta": "#9f4e85",
    "cyan": "#7dd6cf",
    "white": "#d0d0d0",
    "brightBlack": "#505050",
    "brightRed": "#ac4142",
    "brightGreen": "#7e8e50",
    "brightYellow": "#e5b567",
    "brightBlue": "#6c99bb",
    "brightMagenta": "#9f4e85",
    "brightCyan": "#7dd6cf",
    "brightWhite": "#f5f5f5",
    "background": "#212121",
    "foreground": "#d0d0d0",
    "cursor": "#d0d0d0",
    "selection": "#303030",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "yabatadesign",
          "link": "https://github.com/YabataDesign/afterglow-itermcolors"
        }
      ]
    }
  },
  {
    "name": "Alabaster",
    "black": "#000000",
    "red": "#aa3731",
    "green": "#448c27",
    "yellow": "#cb9000",
    "blue": "#325cc0",
    "magenta": "#7a3e9d",
    "cyan": "#0083b2",
    "white": "#f7f7f7",
    "brightBlack": "#777777",
    "brightRed": "#f05050",
    "brightGreen": "#60cb00",
    "brightYellow": "#ffbc5d",
    "brightBlue": "#007acc",
    "brightMagenta": "#e64ce6",
    "brightCyan": "#00aacb",
    "brightWhite": "#f7f7f7",
    "background": "#f7f7f7",
    "foreground": "#000000",
    "cursor": "#007acc",
    "selection": "#bfdbfe",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "AlienBlood",
    "black": "#112616",
    "red": "#7f2b27",
    "green": "#2f7e25",
    "yellow": "#717f24",
    "blue": "#2f6a7f",
    "magenta": "#47587f",
    "cyan": "#327f77",
    "white": "#647d75",
    "brightBlack": "#3c4812",
    "brightRed": "#e08009",
    "brightGreen": "#18e000",
    "brightYellow": "#bde000",
    "brightBlue": "#00aae0",
    "brightMagenta": "#0058e0",
    "brightCyan": "#00e0c4",
    "brightWhite": "#73fa91",
    "background": "#0f1610",
    "foreground": "#637d75",
    "cursor": "#73fa91",
    "selection": "#1d4125",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Andromeda",
    "black": "#000000",
    "red": "#cd3131",
    "green": "#05bc79",
    "yellow": "#e5e512",
    "blue": "#2472c8",
    "magenta": "#bc3fbc",
    "cyan": "#0fa8cd",
    "white": "#e5e5e5",
    "brightBlack": "#666666",
    "brightRed": "#cd3131",
    "brightGreen": "#05bc79",
    "brightYellow": "#e5e512",
    "brightBlue": "#2472c8",
    "brightMagenta": "#bc3fbc",
    "brightCyan": "#0fa8cd",
    "brightWhite": "#e5e5e5",
    "background": "#262a33",
    "foreground": "#e5e5e5",
    "cursor": "#f8f8f0",
    "selection": "#5a5c62",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "memije",
          "link": "https://github.com/memije"
        },
        {
          "name": "EliverLara",
          "link": "https://github.com/EliverLara/"
        }
      ]
    }
  },
  {
    "name": "Apple Classic",
    "black": "#000000",
    "red": "#c91b00",
    "green": "#00c200",
    "yellow": "#c7c400",
    "blue": "#0225c7",
    "magenta": "#ca30c7",
    "cyan": "#00c5c7",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#ff6e67",
    "brightGreen": "#5ffa68",
    "brightYellow": "#fffc67",
    "brightBlue": "#6871ff",
    "brightMagenta": "#ff77ff",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#2c2b2b",
    "foreground": "#d5a200",
    "cursor": "#c7c7c7",
    "selection": "#6b5b02",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "arcoiris",
    "black": "#333333",
    "red": "#da2700",
    "green": "#12c258",
    "yellow": "#ffc656",
    "blue": "#518bfc",
    "magenta": "#e37bd9",
    "cyan": "#63fad5",
    "white": "#bab2b2",
    "brightBlack": "#777777",
    "brightRed": "#ffb9b9",
    "brightGreen": "#e3f6aa",
    "brightYellow": "#ffddaa",
    "brightBlue": "#b3e8f3",
    "brightMagenta": "#cbbaf9",
    "brightCyan": "#bcffc7",
    "brightWhite": "#efefef",
    "background": "#201f1e",
    "foreground": "#eee4d9",
    "cursor": "#7a1c1c",
    "selection": "#25524a",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Argonaut",
    "black": "#232323",
    "red": "#ff000f",
    "green": "#8ce10b",
    "yellow": "#ffb900",
    "blue": "#008df8",
    "magenta": "#6d43a6",
    "cyan": "#00d8eb",
    "white": "#ffffff",
    "brightBlack": "#444444",
    "brightRed": "#ff2740",
    "brightGreen": "#abe15b",
    "brightYellow": "#ffd242",
    "brightBlue": "#0092ff",
    "brightMagenta": "#9a5feb",
    "brightCyan": "#67fff0",
    "brightWhite": "#ffffff",
    "background": "#0e1019",
    "foreground": "#fffaf4",
    "cursor": "#ff0018",
    "selection": "#002a3b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "effkay",
          "link": "https://github.com/effkay/iTerm-argonaut"
        }
      ]
    }
  },
  {
    "name": "Arthur",
    "black": "#3d352a",
    "red": "#cd5c5c",
    "green": "#86af80",
    "yellow": "#e8ae5b",
    "blue": "#6495ed",
    "magenta": "#deb887",
    "cyan": "#b0c4de",
    "white": "#bbaa99",
    "brightBlack": "#554444",
    "brightRed": "#cc5533",
    "brightGreen": "#88aa22",
    "brightYellow": "#ffa75d",
    "brightBlue": "#87ceeb",
    "brightMagenta": "#996600",
    "brightCyan": "#b0c4de",
    "brightWhite": "#ddccbb",
    "background": "#1c1c1c",
    "foreground": "#ddeedd",
    "cursor": "#e2bbef",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "baskerville",
          "link": "https://github.com/baskerville/iTerm-2-Color-Themes"
        }
      ]
    }
  },
  {
    "name": "AtelierSulphurpool",
    "black": "#202746",
    "red": "#c94922",
    "green": "#ac9739",
    "yellow": "#c08b30",
    "blue": "#3d8fd1",
    "magenta": "#6679cc",
    "cyan": "#22a2c9",
    "white": "#979db4",
    "brightBlack": "#6b7394",
    "brightRed": "#c76b29",
    "brightGreen": "#293256",
    "brightYellow": "#5e6687",
    "brightBlue": "#898ea4",
    "brightMagenta": "#dfe2f1",
    "brightCyan": "#9c637a",
    "brightWhite": "#f5f7ff",
    "background": "#202746",
    "foreground": "#979db4",
    "cursor": "#979db4",
    "selection": "#5e6687",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "atelierbram",
          "link": "http://atelierbram.github.io/syntax-highlighting/atelier-schemes/sulphurpool/"
        }
      ]
    }
  },
  {
    "name": "Atom",
    "black": "#000000",
    "red": "#fd5ff1",
    "green": "#87c38a",
    "yellow": "#ffd7b1",
    "blue": "#85befd",
    "magenta": "#b9b6fc",
    "cyan": "#85befd",
    "white": "#e0e0e0",
    "brightBlack": "#000000",
    "brightRed": "#fd5ff1",
    "brightGreen": "#94fa36",
    "brightYellow": "#f5ffa8",
    "brightBlue": "#96cbfe",
    "brightMagenta": "#b9b6fc",
    "brightCyan": "#85befd",
    "brightWhite": "#e0e0e0",
    "background": "#161719",
    "foreground": "#c5c8c6",
    "cursor": "#d0d0d0",
    "selection": "#444444",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "bahlo",
          "link": "https://github.com/bahlo/iterm-colors"
        }
      ]
    }
  },
  {
    "name": "AtomOneLight",
    "black": "#000000",
    "red": "#de3e35",
    "green": "#3f953a",
    "yellow": "#d2b67c",
    "blue": "#2f5af3",
    "magenta": "#950095",
    "cyan": "#3f953a",
    "white": "#bbbbbb",
    "brightBlack": "#000000",
    "brightRed": "#de3e35",
    "brightGreen": "#3f953a",
    "brightYellow": "#d2b67c",
    "brightBlue": "#2f5af3",
    "brightMagenta": "#a00095",
    "brightCyan": "#3f953a",
    "brightWhite": "#ffffff",
    "background": "#f9f9f9",
    "foreground": "#2a2c33",
    "cursor": "#bbbbbb",
    "selection": "#ededed",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "iamstarkov",
          "link": "https://github.com/iamstarkov"
        }
      ]
    }
  },
  {
    "name": "Aurora",
    "black": "#23262e",
    "red": "#f0266f",
    "green": "#8fd46d",
    "yellow": "#ffe66d",
    "blue": "#0321d7",
    "magenta": "#ee5d43",
    "cyan": "#03d6b8",
    "white": "#c74ded",
    "brightBlack": "#292e38",
    "brightRed": "#f92672",
    "brightGreen": "#8fd46d",
    "brightYellow": "#ffe66d",
    "brightBlue": "#03d6b8",
    "brightMagenta": "#ee5d43",
    "brightCyan": "#03d6b8",
    "brightWhite": "#c74ded",
    "background": "#23262e",
    "foreground": "#ffca28",
    "cursor": "#ee5d43",
    "selection": "#292e38",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "fcsmJS",
          "link": "https://github.com/fcsmJS/iTerm2-Color-Schemes"
        }
      ]
    }
  },
  {
    "name": "ayu",
    "black": "#000000",
    "red": "#ff3333",
    "green": "#b8cc52",
    "yellow": "#e7c547",
    "blue": "#36a3d9",
    "magenta": "#f07178",
    "cyan": "#95e6cb",
    "white": "#ffffff",
    "brightBlack": "#323232",
    "brightRed": "#ff6565",
    "brightGreen": "#eafe84",
    "brightYellow": "#fff779",
    "brightBlue": "#68d5ff",
    "brightMagenta": "#ffa3aa",
    "brightCyan": "#c7fffd",
    "brightWhite": "#ffffff",
    "background": "#0f1419",
    "foreground": "#e6e1cf",
    "cursor": "#f29718",
    "selection": "#253340",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "alebcay",
          "link": "https://github.com/alebcay"
        }
      ]
    }
  },
  {
    "name": "Ayu Mirage",
    "black": "#191e2a",
    "red": "#ed8274",
    "green": "#a6cc70",
    "yellow": "#fad07b",
    "blue": "#6dcbfa",
    "magenta": "#cfbafa",
    "cyan": "#90e1c6",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#f28779",
    "brightGreen": "#bae67e",
    "brightYellow": "#ffd580",
    "brightBlue": "#73d0ff",
    "brightMagenta": "#d4bfff",
    "brightCyan": "#95e6cb",
    "brightWhite": "#ffffff",
    "background": "#1f2430",
    "foreground": "#cbccc6",
    "cursor": "#ffcc66",
    "selection": "#33415e",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "ayu_light",
    "black": "#000000",
    "red": "#ff3333",
    "green": "#86b300",
    "yellow": "#f29718",
    "blue": "#41a6d9",
    "magenta": "#f07178",
    "cyan": "#4dbf99",
    "white": "#ffffff",
    "brightBlack": "#323232",
    "brightRed": "#ff6565",
    "brightGreen": "#b8e532",
    "brightYellow": "#ffc94a",
    "brightBlue": "#73d8ff",
    "brightMagenta": "#ffa3aa",
    "brightCyan": "#7ff1cb",
    "brightWhite": "#ffffff",
    "background": "#fafafa",
    "foreground": "#5c6773",
    "cursor": "#ff6a00",
    "selection": "#f0eee4",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "alebcay",
          "link": "https://github.com/alebcay"
        }
      ]
    }
  },
  {
    "name": "Banana Blueberry",
    "black": "#17141f",
    "red": "#ff6b7f",
    "green": "#00bd9c",
    "yellow": "#e6c62f",
    "blue": "#22e8df",
    "magenta": "#dc396a",
    "cyan": "#56b6c2",
    "white": "#f1f1f1",
    "brightBlack": "#495162",
    "brightRed": "#fe9ea1",
    "brightGreen": "#98c379",
    "brightYellow": "#f9e46b",
    "brightBlue": "#91fff4",
    "brightMagenta": "#da70d6",
    "brightCyan": "#bcf3ff",
    "brightWhite": "#ffffff",
    "background": "#191323",
    "foreground": "#cccccc",
    "cursor": "#e07d13",
    "selection": "#220525",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ReagentX",
          "link": "https://github.com/ReagentX"
        }
      ]
    }
  },
  {
    "name": "Batman",
    "black": "#1b1d1e",
    "red": "#e6dc44",
    "green": "#c8be46",
    "yellow": "#f4fd22",
    "blue": "#737174",
    "magenta": "#747271",
    "cyan": "#62605f",
    "white": "#c6c5bf",
    "brightBlack": "#505354",
    "brightRed": "#fff78e",
    "brightGreen": "#fff27d",
    "brightYellow": "#feed6c",
    "brightBlue": "#919495",
    "brightMagenta": "#9a9a9d",
    "brightCyan": "#a3a3a6",
    "brightWhite": "#dadbd6",
    "background": "#1b1d1e",
    "foreground": "#6f6f6f",
    "cursor": "#fcef0c",
    "selection": "#4d504c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "pyrophos",
          "link": "https://github.com/pyrophos"
        }
      ]
    }
  },
  {
    "name": "Belafonte Day",
    "black": "#20111b",
    "red": "#be100e",
    "green": "#858162",
    "yellow": "#eaa549",
    "blue": "#426a79",
    "magenta": "#97522c",
    "cyan": "#989a9c",
    "white": "#968c83",
    "brightBlack": "#5e5252",
    "brightRed": "#be100e",
    "brightGreen": "#858162",
    "brightYellow": "#eaa549",
    "brightBlue": "#426a79",
    "brightMagenta": "#97522c",
    "brightCyan": "#989a9c",
    "brightWhite": "#d5ccba",
    "background": "#d5ccba",
    "foreground": "#45373c",
    "cursor": "#45373c",
    "selection": "#968c83",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "idleberg",
          "link": "https://github.com/idleberg"
        }
      ]
    }
  },
  {
    "name": "Belafonte Night",
    "black": "#20111b",
    "red": "#be100e",
    "green": "#858162",
    "yellow": "#eaa549",
    "blue": "#426a79",
    "magenta": "#97522c",
    "cyan": "#989a9c",
    "white": "#968c83",
    "brightBlack": "#5e5252",
    "brightRed": "#be100e",
    "brightGreen": "#858162",
    "brightYellow": "#eaa549",
    "brightBlue": "#426a79",
    "brightMagenta": "#97522c",
    "brightCyan": "#989a9c",
    "brightWhite": "#d5ccba",
    "background": "#20111b",
    "foreground": "#968c83",
    "cursor": "#968c83",
    "selection": "#45373c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "idleberg",
          "link": "https://github.com/idleberg"
        }
      ]
    }
  },
  {
    "name": "BirdsOfParadise",
    "black": "#573d26",
    "red": "#be2d26",
    "green": "#6ba18a",
    "yellow": "#e99d2a",
    "blue": "#5a86ad",
    "magenta": "#ac80a6",
    "cyan": "#74a6ad",
    "white": "#e0dbb7",
    "brightBlack": "#9b6c4a",
    "brightRed": "#e84627",
    "brightGreen": "#95d8ba",
    "brightYellow": "#d0d150",
    "brightBlue": "#b8d3ed",
    "brightMagenta": "#d19ecb",
    "brightCyan": "#93cfd7",
    "brightWhite": "#fff9d5",
    "background": "#2a1f1d",
    "foreground": "#e0dbb7",
    "cursor": "#573d26",
    "selection": "#563c27",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Blazer",
    "black": "#000000",
    "red": "#b87a7a",
    "green": "#7ab87a",
    "yellow": "#b8b87a",
    "blue": "#7a7ab8",
    "magenta": "#b87ab8",
    "cyan": "#7ab8b8",
    "white": "#d9d9d9",
    "brightBlack": "#262626",
    "brightRed": "#dbbdbd",
    "brightGreen": "#bddbbd",
    "brightYellow": "#dbdbbd",
    "brightBlue": "#bdbddb",
    "brightMagenta": "#dbbddb",
    "brightCyan": "#bddbdb",
    "brightWhite": "#ffffff",
    "background": "#0d1926",
    "foreground": "#d9e6f2",
    "cursor": "#d9e6f2",
    "selection": "#c1ddff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Blue Matrix",
    "black": "#101116",
    "red": "#ff5680",
    "green": "#00ff9c",
    "yellow": "#fffc58",
    "blue": "#00b0ff",
    "magenta": "#d57bff",
    "cyan": "#76c1ff",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#ff6e67",
    "brightGreen": "#5ffa68",
    "brightYellow": "#fffc67",
    "brightBlue": "#6871ff",
    "brightMagenta": "#d682ec",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#101116",
    "foreground": "#00a2ff",
    "cursor": "#76ff9f",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ReagentX",
          "link": "https://github.com/ReagentX"
        }
      ]
    }
  },
  {
    "name": "BlueBerryPie",
    "black": "#0a4c62",
    "red": "#99246e",
    "green": "#5cb1b3",
    "yellow": "#eab9a8",
    "blue": "#90a5bd",
    "magenta": "#9d54a7",
    "cyan": "#7e83cc",
    "white": "#f0e8d6",
    "brightBlack": "#201637",
    "brightRed": "#c87272",
    "brightGreen": "#0a6c7e",
    "brightYellow": "#7a3188",
    "brightBlue": "#39173d",
    "brightMagenta": "#bc94b7",
    "brightCyan": "#5e6071",
    "brightWhite": "#0a6c7e",
    "background": "#1c0c28",
    "foreground": "#babab9",
    "cursor": "#fcfad6",
    "selection": "#606060",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "murmurlilia",
          "link": "https://www.instagram.com/the.julias"
        },
        {
          "name": "fitz123",
          "link": "https://github.com/fitz123"
        }
      ]
    }
  },
  {
    "name": "BlueDolphin",
    "black": "#292d3e",
    "red": "#ff8288",
    "green": "#b4e88d",
    "yellow": "#f4d69f",
    "blue": "#82aaff",
    "magenta": "#e9c1ff",
    "cyan": "#89ebff",
    "white": "#d0d0d0",
    "brightBlack": "#434758",
    "brightRed": "#ff8b92",
    "brightGreen": "#ddffa7",
    "brightYellow": "#ffe585",
    "brightBlue": "#9cc4ff",
    "brightMagenta": "#ddb0f6",
    "brightCyan": "#a3f7ff",
    "brightWhite": "#ffffff",
    "background": "#006984",
    "foreground": "#c5f2ff",
    "cursor": "#ffcc00",
    "selection": "#2baeca",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "BlulocoDark",
    "black": "#41444d",
    "red": "#fc2f52",
    "green": "#25a45c",
    "yellow": "#ff936a",
    "blue": "#3476ff",
    "magenta": "#7a82da",
    "cyan": "#4483aa",
    "white": "#cdd4e0",
    "brightBlack": "#8f9aae",
    "brightRed": "#ff6480",
    "brightGreen": "#3fc56b",
    "brightYellow": "#f9c859",
    "brightBlue": "#10b1fe",
    "brightMagenta": "#ff78f8",
    "brightCyan": "#5fb9bc",
    "brightWhite": "#ffffff",
    "background": "#282c34",
    "foreground": "#b9c0cb",
    "cursor": "#ffcc00",
    "selection": "#b9c0ca",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "BlulocoLight",
    "black": "#373a41",
    "red": "#d52753",
    "green": "#23974a",
    "yellow": "#df631c",
    "blue": "#275fe4",
    "magenta": "#823ff1",
    "cyan": "#27618d",
    "white": "#babbc2",
    "brightBlack": "#676a77",
    "brightRed": "#ff6480",
    "brightGreen": "#3cbc66",
    "brightYellow": "#c5a332",
    "brightBlue": "#0099e1",
    "brightMagenta": "#ce33c0",
    "brightCyan": "#6d93bb",
    "brightWhite": "#d3d3d3",
    "background": "#f9f9f9",
    "foreground": "#373a41",
    "cursor": "#f32759",
    "selection": "#daf0ff",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Borland",
    "black": "#4f4f4f",
    "red": "#ff6c60",
    "green": "#a8ff60",
    "yellow": "#ffffb6",
    "blue": "#96cbfe",
    "magenta": "#ff73fd",
    "cyan": "#c6c5fe",
    "white": "#eeeeee",
    "brightBlack": "#7c7c7c",
    "brightRed": "#ffb6b0",
    "brightGreen": "#ceffac",
    "brightYellow": "#ffffcc",
    "brightBlue": "#b5dcff",
    "brightMagenta": "#ff9cfe",
    "brightCyan": "#dfdffe",
    "brightWhite": "#ffffff",
    "background": "#0000a4",
    "foreground": "#ffff4e",
    "cursor": "#ffa560",
    "selection": "#a4a4a4",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "delip",
          "link": "https://gist.github.com/delip/9e16c606d9331d69d681"
        }
      ]
    }
  },
  {
    "name": "Breeze",
    "black": "#31363b",
    "red": "#ed1515",
    "green": "#11d116",
    "yellow": "#f67400",
    "blue": "#1d99f3",
    "magenta": "#9b59b6",
    "cyan": "#1abc9c",
    "white": "#eff0f1",
    "brightBlack": "#7f8c8d",
    "brightRed": "#c0392b",
    "brightGreen": "#1cdc9a",
    "brightYellow": "#fdbc4b",
    "brightBlue": "#3daee9",
    "brightMagenta": "#8e44ad",
    "brightCyan": "#16a085",
    "brightWhite": "#fcfcfc",
    "background": "#31363b",
    "foreground": "#eff0f1",
    "cursor": "#eff0f1",
    "selection": "#eff0f1",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "KDE",
          "link": "https://kde.org"
        },
        {
          "name": "nieltg",
          "link": "https://github.com/nieltg"
        }
      ]
    }
  },
  {
    "name": "Bright Lights",
    "black": "#191919",
    "red": "#ff355b",
    "green": "#b7e876",
    "yellow": "#ffc251",
    "blue": "#76d4ff",
    "magenta": "#ba76e7",
    "cyan": "#6cbfb5",
    "white": "#c2c8d7",
    "brightBlack": "#191919",
    "brightRed": "#ff355b",
    "brightGreen": "#b7e876",
    "brightYellow": "#ffc251",
    "brightBlue": "#76d5ff",
    "brightMagenta": "#ba76e7",
    "brightCyan": "#6cbfb5",
    "brightWhite": "#c2c8d7",
    "background": "#191919",
    "foreground": "#b3c9d7",
    "cursor": "#f34b00",
    "selection": "#b3c9d7",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "tw15egan",
          "link": "https://github.com/tw15egan"
        }
      ]
    }
  },
  {
    "name": "Broadcast",
    "black": "#000000",
    "red": "#da4939",
    "green": "#519f50",
    "yellow": "#ffd24a",
    "blue": "#6d9cbe",
    "magenta": "#d0d0ff",
    "cyan": "#6e9cbe",
    "white": "#ffffff",
    "brightBlack": "#323232",
    "brightRed": "#ff7b6b",
    "brightGreen": "#83d182",
    "brightYellow": "#ffff7c",
    "brightBlue": "#9fcef0",
    "brightMagenta": "#ffffff",
    "brightCyan": "#a0cef0",
    "brightWhite": "#ffffff",
    "background": "#2b2b2b",
    "foreground": "#e6e1dc",
    "cursor": "#ffffff",
    "selection": "#5a647e",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vinkla",
          "link": "https://github.com/vinkla/broadcast-theme"
        }
      ]
    }
  },
  {
    "name": "Brogrammer",
    "black": "#1f1f1f",
    "red": "#f81118",
    "green": "#2dc55e",
    "yellow": "#ecba0f",
    "blue": "#2a84d2",
    "magenta": "#4e5ab7",
    "cyan": "#1081d6",
    "white": "#d6dbe5",
    "brightBlack": "#d6dbe5",
    "brightRed": "#de352e",
    "brightGreen": "#1dd361",
    "brightYellow": "#f3bd09",
    "brightBlue": "#1081d6",
    "brightMagenta": "#5350b9",
    "brightCyan": "#0f7ddb",
    "brightWhite": "#ffffff",
    "background": "#131313",
    "foreground": "#d6dbe5",
    "cursor": "#b9b9b9",
    "selection": "#1f1f1f",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "bahlo",
          "link": "https://github.com/bahlo/iterm-colors"
        }
      ]
    }
  },
  {
    "name": "Bubbles",
    "background": "#161D38",
    "black": "#000000",
    "blue": "#589DF6",
    "brightBlack": "#555555",
    "brightBlue": "#589DF6",
    "brightCyan": "#3979BC",
    "brightGreen": "#35BB9A",
    "brightMagenta": "#E75699",
    "brightRed": "#FA8C8F",
    "brightWhite": "#FFFFFF",
    "brightYellow": "#FFFF55",
    "cursor": "#BBBBBB",
    "cyan": "#1F9EE7",
    "foreground": "#FFFFFF",
    "green": "#21B089",
    "magenta": "#944D95",
    "red": "#F9555F",
    "selection": "#B5D5FF",
    "white": "#BBBBBB",
    "yellow": "#FEF02A",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jos3s",
          "link": "https://github.com/jos3s"
        }
      ]
    }
  },
  {
    "name": "Builtin Dark",
    "black": "#000000",
    "red": "#bb0000",
    "green": "#00bb00",
    "yellow": "#bbbb00",
    "blue": "#0000bb",
    "magenta": "#bb00bb",
    "cyan": "#00bbbb",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#bbbbbb",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Builtin Light",
    "black": "#000000",
    "red": "#bb0000",
    "green": "#00bb00",
    "yellow": "#bbbb00",
    "blue": "#0000bb",
    "magenta": "#bb00bb",
    "cyan": "#00bbbb",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Builtin Pastel Dark",
    "black": "#4f4f4f",
    "red": "#ff6c60",
    "green": "#a8ff60",
    "yellow": "#ffffb6",
    "blue": "#96cbfe",
    "magenta": "#ff73fd",
    "cyan": "#c6c5fe",
    "white": "#eeeeee",
    "brightBlack": "#7c7c7c",
    "brightRed": "#ffb6b0",
    "brightGreen": "#ceffac",
    "brightYellow": "#ffffcc",
    "brightBlue": "#b5dcff",
    "brightMagenta": "#ff9cfe",
    "brightCyan": "#dfdffe",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#bbbbbb",
    "cursor": "#ffa560",
    "selection": "#363983",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Builtin Solarized Dark",
    "black": "#073642",
    "red": "#dc322f",
    "green": "#859900",
    "yellow": "#b58900",
    "blue": "#268bd2",
    "magenta": "#d33682",
    "cyan": "#2aa198",
    "white": "#eee8d5",
    "brightBlack": "#002b36",
    "brightRed": "#cb4b16",
    "brightGreen": "#586e75",
    "brightYellow": "#657b83",
    "brightBlue": "#839496",
    "brightMagenta": "#6c71c4",
    "brightCyan": "#93a1a1",
    "brightWhite": "#fdf6e3",
    "background": "#002b36",
    "foreground": "#839496",
    "cursor": "#839496",
    "selection": "#073642",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Solarized web site",
          "link": "http://ethanschoonover.com/solarized"
        }
      ]
    }
  },
  {
    "name": "Builtin Solarized Light",
    "black": "#073642",
    "red": "#dc322f",
    "green": "#859900",
    "yellow": "#b58900",
    "blue": "#268bd2",
    "magenta": "#d33682",
    "cyan": "#2aa198",
    "white": "#eee8d5",
    "brightBlack": "#002b36",
    "brightRed": "#cb4b16",
    "brightGreen": "#586e75",
    "brightYellow": "#657b83",
    "brightBlue": "#839496",
    "brightMagenta": "#6c71c4",
    "brightCyan": "#93a1a1",
    "brightWhite": "#fdf6e3",
    "background": "#fdf6e3",
    "foreground": "#657b83",
    "cursor": "#657b83",
    "selection": "#eee8d5",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "Solarized web site",
          "link": "http://ethanschoonover.com/solarized"
        }
      ]
    }
  },
  {
    "name": "Builtin Tango Dark",
    "black": "#000000",
    "red": "#cc0000",
    "green": "#4e9a06",
    "yellow": "#c4a000",
    "blue": "#3465a4",
    "magenta": "#75507b",
    "cyan": "#06989a",
    "white": "#d3d7cf",
    "brightBlack": "#555753",
    "brightRed": "#ef2929",
    "brightGreen": "#8ae234",
    "brightYellow": "#fce94f",
    "brightBlue": "#729fcf",
    "brightMagenta": "#ad7fa8",
    "brightCyan": "#34e2e2",
    "brightWhite": "#eeeeec",
    "background": "#000000",
    "foreground": "#ffffff",
    "cursor": "#ffffff",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Builtin Tango Light",
    "black": "#000000",
    "red": "#cc0000",
    "green": "#4e9a06",
    "yellow": "#c4a000",
    "blue": "#3465a4",
    "magenta": "#75507b",
    "cyan": "#06989a",
    "white": "#d3d7cf",
    "brightBlack": "#555753",
    "brightRed": "#ef2929",
    "brightGreen": "#8ae234",
    "brightYellow": "#fce94f",
    "brightBlue": "#729fcf",
    "brightMagenta": "#ad7fa8",
    "brightCyan": "#34e2e2",
    "brightWhite": "#eeeeec",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "C64",
    "black": "#090300",
    "red": "#883932",
    "green": "#55a049",
    "yellow": "#bfce72",
    "blue": "#40318d",
    "magenta": "#8b3f96",
    "cyan": "#67b6bd",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#883932",
    "brightGreen": "#55a049",
    "brightYellow": "#bfce72",
    "brightBlue": "#40318d",
    "brightMagenta": "#8b3f96",
    "brightCyan": "#67b6bd",
    "brightWhite": "#f7f7f7",
    "background": "#40318d",
    "foreground": "#7869c4",
    "cursor": "#7869c4",
    "selection": "#7869c4",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "idleberg",
          "link": "https://github.com/idleberg"
        }
      ]
    }
  },
  {
    "name": "Calamity",
    "black": "#2f2833",
    "red": "#fc644d",
    "green": "#a5f69c",
    "yellow": "#e9d7a5",
    "blue": "#3b79c7",
    "magenta": "#f92672",
    "cyan": "#74d3de",
    "white": "#d5ced9",
    "brightBlack": "#7e6c88",
    "brightRed": "#fc644d",
    "brightGreen": "#a5f69c",
    "brightYellow": "#e9d7a5",
    "brightBlue": "#3b79c7",
    "brightMagenta": "#f92672",
    "brightCyan": "#74d3de",
    "brightWhite": "#ffffff",
    "background": "#2f2833",
    "foreground": "#d5ced9",
    "cursor": "#d5ced9",
    "selection": "#7e6c88",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Pustur",
          "link": "https://github.com/Pustur"
        }
      ]
    }
  },
  {
    "name": "Catppuccin Frappe",
    "black": "#51576d",
    "red": "#e78284",
    "green": "#a6d189",
    "yellow": "#e5c890",
    "blue": "#8caaee",
    "magenta": "#f4b8e4",
    "cyan": "#81c8be",
    "white": "#b5bfe2",
    "brightBlack": "#626880",
    "brightRed": "#e78284",
    "brightGreen": "#a6d189",
    "brightYellow": "#e5c890",
    "brightBlue": "#8caaee",
    "brightMagenta": "#f4b8e4",
    "brightCyan": "#81c8be",
    "brightWhite": "#a5adce",
    "background": "#303446",
    "foreground": "#c6d0f5",
    "selection": "#626880",
    "cursor": "#f2d5cf",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Catppuccin Latte",
    "black": "#5c5f77",
    "red": "#d20f39",
    "green": "#40a02b",
    "yellow": "#df8e1d",
    "blue": "#1e66f5",
    "magenta": "#ea76cb",
    "cyan": "#179299",
    "white": "#acb0be",
    "brightBlack": "#6c6f85",
    "brightRed": "#d20f39",
    "brightGreen": "#40a02b",
    "brightYellow": "#df8e1d",
    "brightBlue": "#1e66f5",
    "brightMagenta": "#ea76cb",
    "brightCyan": "#179299",
    "brightWhite": "#bcc0cc",
    "background": "#eff1f5",
    "foreground": "#4c4f69",
    "selection": "#acb0be",
    "cursor": "#dc8a78",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Catppuccin Macchiato",
    "black": "#494d64",
    "red": "#ed8796",
    "green": "#a6da95",
    "yellow": "#eed49f",
    "blue": "#8aadf4",
    "magenta": "#f5bde6",
    "cyan": "#8bd5ca",
    "white": "#b8c0e0",
    "brightBlack": "#5b6078",
    "brightRed": "#ed8796",
    "brightGreen": "#a6da95",
    "brightYellow": "#eed49f",
    "brightBlue": "#8aadf4",
    "brightMagenta": "#f5bde6",
    "brightCyan": "#8bd5ca",
    "brightWhite": "#b8c0e0",
    "background": "#24273a",
    "foreground": "#cad3f5",
    "selection": "#5b6078",
    "cursor": "#f4dbd6",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Catppuccin Mocha",
    "black": "#45475a",
    "red": "#f38ba8",
    "green": "#a6e3a1",
    "yellow": "#f9e2af",
    "blue": "#89b4fa",
    "magenta": "#f5c2e7",
    "cyan": "#94e2d5",
    "white": "#bac2de",
    "brightBlack": "#585b70",
    "brightRed": "#f38ba8",
    "brightGreen": "#a6e3a1",
    "brightYellow": "#f9e2af",
    "brightBlue": "#89b4fa",
    "brightMagenta": "#f5c2e7",
    "brightCyan": "#94e2d5",
    "brightWhite": "#a6adc8",
    "background": "#1e1e2e",
    "foreground": "#cdd6f4",
    "selection": "#585b70",
    "cursor": "#f5e0dc",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "catppuccin-frappe",
    "black": "#51576d",
    "red": "#e78284",
    "green": "#a6d189",
    "yellow": "#e5c890",
    "blue": "#8caaee",
    "magenta": "#f4b8e4",
    "cyan": "#81c8be",
    "white": "#b5bfe2",
    "brightBlack": "#626880",
    "brightRed": "#e78284",
    "brightGreen": "#a6d189",
    "brightYellow": "#e5c890",
    "brightBlue": "#8caaee",
    "brightMagenta": "#f4b8e4",
    "brightCyan": "#81c8be",
    "brightWhite": "#a5adce",
    "background": "#303446",
    "foreground": "#c6d0f5",
    "cursor": "#f2d5cf",
    "selection": "#626880",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "catppuccin-latte",
    "black": "#5c5f77",
    "red": "#d20f39",
    "green": "#40a02b",
    "yellow": "#df8e1d",
    "blue": "#1e66f5",
    "magenta": "#ea76cb",
    "cyan": "#179299",
    "white": "#acb0be",
    "brightBlack": "#6c6f85",
    "brightRed": "#d20f39",
    "brightGreen": "#40a02b",
    "brightYellow": "#df8e1d",
    "brightBlue": "#1e66f5",
    "brightMagenta": "#ea76cb",
    "brightCyan": "#179299",
    "brightWhite": "#bcc0cc",
    "background": "#eff1f5",
    "foreground": "#4c4f69",
    "cursor": "#dc8a78",
    "selection": "#acb0be",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "catppuccin-macchiato",
    "black": "#494d64",
    "red": "#ed8796",
    "green": "#a6da95",
    "yellow": "#eed49f",
    "blue": "#8aadf4",
    "magenta": "#f5bde6",
    "cyan": "#8bd5ca",
    "white": "#b8c0e0",
    "brightBlack": "#5b6078",
    "brightRed": "#ed8796",
    "brightGreen": "#a6da95",
    "brightYellow": "#eed49f",
    "brightBlue": "#8aadf4",
    "brightMagenta": "#f5bde6",
    "brightCyan": "#8bd5ca",
    "brightWhite": "#a5adcb",
    "background": "#24273a",
    "foreground": "#cad3f5",
    "cursor": "#f4dbd6",
    "selection": "#5b6078",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "catppuccin-mocha",
    "black": "#45475a",
    "red": "#f38ba8",
    "green": "#a6e3a1",
    "yellow": "#f9e2af",
    "blue": "#89b4fa",
    "magenta": "#f5c2e7",
    "cyan": "#94e2d5",
    "white": "#bac2de",
    "brightBlack": "#585b70",
    "brightRed": "#f38ba8",
    "brightGreen": "#a6e3a1",
    "brightYellow": "#f9e2af",
    "brightBlue": "#89b4fa",
    "brightMagenta": "#f5c2e7",
    "brightCyan": "#94e2d5",
    "brightWhite": "#a6adc8",
    "background": "#1e1e2e",
    "foreground": "#cdd6f4",
    "cursor": "#f5e0dc",
    "selection": "#585b70",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "CGA",
    "black": "#000000",
    "red": "#aa0000",
    "green": "#00aa00",
    "yellow": "#aa5500",
    "blue": "#0000aa",
    "magenta": "#aa00aa",
    "cyan": "#00aaaa",
    "white": "#aaaaaa",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#aaaaaa",
    "cursor": "#b8b8b8",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Chalk",
    "black": "#7d8b8f",
    "red": "#b23a52",
    "green": "#789b6a",
    "yellow": "#b9ac4a",
    "blue": "#2a7fac",
    "magenta": "#bd4f5a",
    "cyan": "#44a799",
    "white": "#d2d8d9",
    "brightBlack": "#888888",
    "brightRed": "#f24840",
    "brightGreen": "#80c470",
    "brightYellow": "#ffeb62",
    "brightBlue": "#4196ff",
    "brightMagenta": "#fc5275",
    "brightCyan": "#53cdbd",
    "brightWhite": "#d2d8d9",
    "background": "#2b2d2e",
    "foreground": "#d2d8d9",
    "cursor": "#708284",
    "selection": "#e4e8ed",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "achalv",
          "link": "https://github.com/achalv/chalk"
        }
      ]
    }
  },
  {
    "name": "Chalkboard",
    "black": "#000000",
    "red": "#c37372",
    "green": "#72c373",
    "yellow": "#c2c372",
    "blue": "#7372c3",
    "magenta": "#c372c2",
    "cyan": "#72c2c3",
    "white": "#d9d9d9",
    "brightBlack": "#323232",
    "brightRed": "#dbaaaa",
    "brightGreen": "#aadbaa",
    "brightYellow": "#dadbaa",
    "brightBlue": "#aaaadb",
    "brightMagenta": "#dbaada",
    "brightCyan": "#aadadb",
    "brightWhite": "#ffffff",
    "background": "#29262f",
    "foreground": "#d9e6f2",
    "cursor": "#d9e6f2",
    "selection": "#073642",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "ChallengerDeep",
    "black": "#141228",
    "red": "#ff5458",
    "green": "#62d196",
    "yellow": "#ffb378",
    "blue": "#65b2ff",
    "magenta": "#906cff",
    "cyan": "#63f2f1",
    "white": "#a6b3cc",
    "brightBlack": "#565575",
    "brightRed": "#ff8080",
    "brightGreen": "#95ffa4",
    "brightYellow": "#ffe9aa",
    "brightBlue": "#91ddff",
    "brightMagenta": "#c991e1",
    "brightCyan": "#aaffe4",
    "brightWhite": "#cbe3e7",
    "background": "#1e1c31",
    "foreground": "#cbe1e7",
    "cursor": "#fbfcfc",
    "selection": "#cbe1e7",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "challenger-deep-theme",
          "link": "https://github.com/challenger-deep-theme/vim"
        },
        {
          "name": "eendroroy",
          "link": "https://github.com/eendroroy"
        }
      ]
    }
  },
  {
    "name": "Chester",
    "black": "#080200",
    "red": "#fa5e5b",
    "green": "#16c98d",
    "yellow": "#ffc83f",
    "blue": "#288ad6",
    "magenta": "#d34590",
    "cyan": "#28ddde",
    "white": "#e7e7e7",
    "brightBlack": "#6f6b68",
    "brightRed": "#fa5e5b",
    "brightGreen": "#16c98d",
    "brightYellow": "#feef6d",
    "brightBlue": "#278ad6",
    "brightMagenta": "#d34590",
    "brightCyan": "#27dede",
    "brightWhite": "#ffffff",
    "background": "#2c3643",
    "foreground": "#ffffff",
    "cursor": "#b4b1b1",
    "selection": "#67747c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "KH",
          "link": "https://github.com/spectralkh"
        }
      ]
    }
  },
  {
    "name": "Ciapre",
    "black": "#181818",
    "red": "#810009",
    "green": "#48513b",
    "yellow": "#cc8b3f",
    "blue": "#576d8c",
    "magenta": "#724d7c",
    "cyan": "#5c4f4b",
    "white": "#aea47f",
    "brightBlack": "#555555",
    "brightRed": "#ac3835",
    "brightGreen": "#a6a75d",
    "brightYellow": "#dcdf7c",
    "brightBlue": "#3097c6",
    "brightMagenta": "#d33061",
    "brightCyan": "#f3dbb2",
    "brightWhite": "#f4f4f4",
    "background": "#191c27",
    "foreground": "#aea47a",
    "cursor": "#92805b",
    "selection": "#172539",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "CLRS",
    "black": "#000000",
    "red": "#f8282a",
    "green": "#328a5d",
    "yellow": "#fa701d",
    "blue": "#135cd0",
    "magenta": "#9f00bd",
    "cyan": "#33c3c1",
    "white": "#b3b3b3",
    "brightBlack": "#555753",
    "brightRed": "#fb0416",
    "brightGreen": "#2cc631",
    "brightYellow": "#fdd727",
    "brightBlue": "#1670ff",
    "brightMagenta": "#e900b0",
    "brightCyan": "#3ad5ce",
    "brightWhite": "#eeeeec",
    "background": "#ffffff",
    "foreground": "#262626",
    "cursor": "#6fd3fc",
    "selection": "#6fd3fc",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "jasonlong",
          "link": "https://github.com/jasonlong/iterm-clrs"
        }
      ]
    }
  },
  {
    "name": "Cobalt Neon",
    "black": "#142631",
    "red": "#ff2320",
    "green": "#3ba5ff",
    "yellow": "#e9e75c",
    "blue": "#8ff586",
    "magenta": "#781aa0",
    "cyan": "#8ff586",
    "white": "#ba46b2",
    "brightBlack": "#fff688",
    "brightRed": "#d4312e",
    "brightGreen": "#8ff586",
    "brightYellow": "#e9f06d",
    "brightBlue": "#3c7dd2",
    "brightMagenta": "#8230a7",
    "brightCyan": "#6cbc67",
    "brightWhite": "#8ff586",
    "background": "#142838",
    "foreground": "#8ff586",
    "cursor": "#c4206f",
    "selection": "#094fb1",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vazquez",
          "link": "https://github.com/vazquez/cobalt-neon-iterm"
        }
      ]
    }
  },
  {
    "name": "Cobalt2",
    "black": "#000000",
    "red": "#ff0000",
    "green": "#38de21",
    "yellow": "#ffe50a",
    "blue": "#1460d2",
    "magenta": "#ff005d",
    "cyan": "#00bbbb",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#f40e17",
    "brightGreen": "#3bd01d",
    "brightYellow": "#edc809",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#6ae3fa",
    "brightWhite": "#ffffff",
    "background": "#132738",
    "foreground": "#ffffff",
    "cursor": "#f0cc09",
    "selection": "#18354f",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "wesbos",
          "link": "https://github.com/wesbos/Cobalt2-iterm"
        }
      ]
    }
  },
  {
    "name": "coffee_theme",
    "black": "#000000",
    "red": "#c91b00",
    "green": "#00c200",
    "yellow": "#c7c400",
    "blue": "#0225c7",
    "magenta": "#ca30c7",
    "cyan": "#00c5c7",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#ff6e67",
    "brightGreen": "#5ffa68",
    "brightYellow": "#fffc67",
    "brightBlue": "#6871ff",
    "brightMagenta": "#ff77ff",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#f5deb3",
    "foreground": "#000000",
    "cursor": "#c7c7c7",
    "selection": "#c1deff",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "cbitterfield",
          "link": "https://github.com/cbitterfield"
        }
      ]
    }
  },
  {
    "background": "#FFFFFF",
    "black": "#2E1742",
    "blue": "#0D6BAD",
    "brightBlack": "#462366",
    "brightBlue": "#008CCC",
    "brightCyan": "#46D1E0",
    "brightGreen": "#99C252",
    "brightMagenta": "#AF87FF",
    "brightRed": "#FF0000",
    "brightWhite": "#FFFFFF",
    "brightYellow": "#A39B46",
    "cursor": "#000000",
    "cyan": "#41C2D0",
    "foreground": "#051840",
    "green": "#77B01B",
    "name": "Contrast Light",
    "magenta": "#8700FF",
    "red": "#BF0000",
    "selection": "#B5D5FF",
    "white": "#E6E6E6",
    "yellow": "#857E39",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "background": "#010C18",
    "black": "#0B3B61",
    "blue": "#1376F9",
    "brightBlack": "#63686D",
    "brightBlue": "#388EFF",
    "brightCyan": "#FF6AD7",
    "brightGreen": "#74FFD8",
    "brightMagenta": "#AE81FF",
    "brightRed": "#FF54B0",
    "brightWhite": "#60FBBF",
    "brightYellow": "#FCF5AE",
    "cursor": "#38FF9D",
    "cyan": "#FF5ED4",
    "foreground": "#ECDEF4",
    "green": "#52FFD0",
    "name": "coolnight",
    "magenta": "#C792EA",
    "red": "#FF3A3A",
    "selection": "#38FF9C",
    "white": "#16FDA2",
    "yellow": "#FFF383",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "CrayonPonyFish",
    "black": "#2b1b1d",
    "red": "#91002b",
    "green": "#579524",
    "yellow": "#ab311b",
    "blue": "#8c87b0",
    "magenta": "#692f50",
    "cyan": "#e8a866",
    "white": "#68525a",
    "brightBlack": "#3d2b2e",
    "brightRed": "#c5255d",
    "brightGreen": "#8dff57",
    "brightYellow": "#c8381d",
    "brightBlue": "#cfc9ff",
    "brightMagenta": "#fc6cba",
    "brightCyan": "#ffceaf",
    "brightWhite": "#b0949d",
    "background": "#150707",
    "foreground": "#68525a",
    "cursor": "#68525a",
    "selection": "#2b1b1d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "background": "#1E1423",
    "black": "#0A0A14",
    "blue": "#5050E6",
    "brightBlack": "#363B54",
    "brightBlue": "#7AA2F7",
    "brightCyan": "#7DCFFF",
    "brightGreen": "#41A6B5",
    "brightMagenta": "#BB9AF7",
    "brightRed": "#F7768E",
    "brightWhite": "#ACB0D0",
    "brightYellow": "#E0AF68",
    "cursor": "#2DB9E6",
    "cyan": "#2DB9E6",
    "foreground": "#737DA0",
    "green": "#32CD87",
    "name": "Crystal Violet",
    "magenta": "#6E14EB",
    "red": "#E63232",
    "selection": "#5050E6",
    "white": "#D2D2D2",
    "yellow": "#EBA041",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "background": "#161C2B",
    "black": "#141D2B",
    "blue": "#2E6CFF",
    "brightBlack": "#767676",
    "brightBlue": "#5CB2FF",
    "brightCyan": "#5CECC6",
    "brightGreen": "#C5F467",
    "brightMagenta": "#CF8DFB",
    "brightRed": "#FF8484",
    "brightWhite": "#D5DAFF",
    "brightYellow": "#FFCC5C",
    "cursor": "#C5D1EB",
    "cyan": "#2DE2B2",
    "foreground": "#A4B1CD",
    "green": "#9FEF00",
    "name": "Cyber Cube",
    "magenta": "#9F00FF",
    "red": "#FF3E3E",
    "selection": "#C5D1EB",
    "white": "#D5E0FF",
    "yellow": "#FFAF00",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Cyberdyne",
    "black": "#080808",
    "red": "#ff8373",
    "green": "#00c172",
    "yellow": "#d2a700",
    "blue": "#0071cf",
    "magenta": "#ff90fe",
    "cyan": "#6bffdd",
    "white": "#f1f1f1",
    "brightBlack": "#2e2e2e",
    "brightRed": "#ffc4be",
    "brightGreen": "#d6fcba",
    "brightYellow": "#fffed5",
    "brightBlue": "#c2e3ff",
    "brightMagenta": "#ffb2fe",
    "brightCyan": "#e6e7fe",
    "brightWhite": "#ffffff",
    "background": "#151144",
    "foreground": "#00ff92",
    "cursor": "#00ff9c",
    "selection": "#454d96",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ReagentX",
          "link": "https://github.com/ReagentX"
        }
      ]
    }
  },
  {
    "name": "cyberpunk",
    "black": "#000000",
    "red": "#ff7092",
    "green": "#00fbac",
    "yellow": "#fffa6a",
    "blue": "#00bfff",
    "magenta": "#df95ff",
    "cyan": "#86cbfe",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#ff8aa4",
    "brightGreen": "#21f6bc",
    "brightYellow": "#fff787",
    "brightBlue": "#1bccfd",
    "brightMagenta": "#e6aefe",
    "brightCyan": "#99d6fc",
    "brightWhite": "#ffffff",
    "background": "#332a57",
    "foreground": "#e5e5e5",
    "cursor": "#21f6bc",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Murderlon",
          "link": "https://github.com/Murderlon/cyberpunk-iterm"
        }
      ]
    }
  },
  {
    "name": "CyberPunk2077",
    "background": "#272932",
    "black": "#272932",
    "blue": "#9381FF",
    "brightBlack": "#7b8097",
    "brightBlue": "#37EBF3",
    "brightCyan": "#37EBF3",
    "brightGreen": "#40FFE9",
    "brightMagenta": "#CB1DCD",
    "brightRed": "#C71515",
    "brightWhite": "#C1DEFF",
    "brightYellow": "#fff955",
    "cursor": "#FDF500",
    "cyan": "#00D0DB",
    "foreground": "#E455AE",
    "green": "#1AC5B0",
    "magenta": "#742D8B",
    "red": "#710000",
    "selection": "#742D8B",
    "white": "#D1C5C0",
    "yellow": "#FDF500",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Dark Pastel",
    "black": "#000000",
    "red": "#ff5555",
    "green": "#55ff55",
    "yellow": "#ffff55",
    "blue": "#5555ff",
    "magenta": "#ff55ff",
    "cyan": "#55ffff",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#ffffff",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Dark+",
    "black": "#000000",
    "red": "#cd3131",
    "green": "#0dbc79",
    "yellow": "#e5e510",
    "blue": "#2472c8",
    "magenta": "#bc3fbc",
    "cyan": "#11a8cd",
    "white": "#e5e5e5",
    "brightBlack": "#666666",
    "brightRed": "#f14c4c",
    "brightGreen": "#23d18b",
    "brightYellow": "#f5f543",
    "brightBlue": "#3b8eea",
    "brightMagenta": "#d670d6",
    "brightCyan": "#29b8db",
    "brightWhite": "#e5e5e5",
    "background": "#1e1e1e",
    "foreground": "#cccccc",
    "cursor": "#ffffff",
    "selection": "#3a3d41",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "darkermatrix",
    "black": "#091013",
    "red": "#002e18",
    "green": "#6fa64c",
    "yellow": "#595900",
    "blue": "#00cb6b",
    "magenta": "#412a4d",
    "cyan": "#125459",
    "white": "#002e19",
    "brightBlack": "#333333",
    "brightRed": "#00381d",
    "brightGreen": "#90d762",
    "brightYellow": "#e2e500",
    "brightBlue": "#00ff87",
    "brightMagenta": "#412a4d",
    "brightCyan": "#176c73",
    "brightWhite": "#00381e",
    "background": "#070c0e",
    "foreground": "#28380d",
    "cursor": "#373a26",
    "selection": "#0f191c",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "darkmatrix",
    "black": "#091013",
    "red": "#006536",
    "green": "#6fa64c",
    "yellow": "#7e8000",
    "blue": "#2c9a84",
    "magenta": "#452d53",
    "cyan": "#114d53",
    "white": "#006536",
    "brightBlack": "#333333",
    "brightRed": "#00733d",
    "brightGreen": "#90d762",
    "brightYellow": "#e2e500",
    "brightBlue": "#46d8b8",
    "brightMagenta": "#4a3059",
    "brightCyan": "#12545a",
    "brightWhite": "#006536",
    "background": "#070c0e",
    "foreground": "#3e5715",
    "cursor": "#9fa86e",
    "selection": "#0f191c",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Darkside",
    "black": "#000000",
    "red": "#e8341c",
    "green": "#68c256",
    "yellow": "#f2d42c",
    "blue": "#1c98e8",
    "magenta": "#8e69c9",
    "cyan": "#1c98e8",
    "white": "#bababa",
    "brightBlack": "#000000",
    "brightRed": "#e05a4f",
    "brightGreen": "#77b869",
    "brightYellow": "#efd64b",
    "brightBlue": "#387cd3",
    "brightMagenta": "#957bbe",
    "brightCyan": "#3d97e2",
    "brightWhite": "#bababa",
    "background": "#222324",
    "foreground": "#bababa",
    "cursor": "#bbbbbb",
    "selection": "#303333",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "bahlo",
          "link": "https://github.com/bahlo/iterm-colors"
        }
      ]
    }
  },
  {
    "name": "deep",
    "black": "#000000",
    "red": "#d70005",
    "green": "#1cd915",
    "yellow": "#d9bd26",
    "blue": "#5665ff",
    "magenta": "#b052da",
    "cyan": "#50d2da",
    "white": "#e0e0e0",
    "brightBlack": "#535353",
    "brightRed": "#fb0007",
    "brightGreen": "#22ff18",
    "brightYellow": "#fedc2b",
    "brightBlue": "#9fa9ff",
    "brightMagenta": "#e09aff",
    "brightCyan": "#8df9ff",
    "brightWhite": "#ffffff",
    "background": "#090909",
    "foreground": "#cdcdcd",
    "cursor": "#d0d0d0",
    "selection": "#780002",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ADoyle",
          "link": "https://github.com/adoyle-h"
        }
      ]
    }
  },
  {
    "name": "Desert",
    "black": "#4d4d4d",
    "red": "#ff2b2b",
    "green": "#98fb98",
    "yellow": "#f0e68c",
    "blue": "#cd853f",
    "magenta": "#ffdead",
    "cyan": "#ffa0a0",
    "white": "#f5deb3",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#87ceff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#ffd700",
    "brightWhite": "#ffffff",
    "background": "#333333",
    "foreground": "#ffffff",
    "cursor": "#00ff00",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "DimmedMonokai",
    "black": "#3a3d43",
    "red": "#be3f48",
    "green": "#879a3b",
    "yellow": "#c5a635",
    "blue": "#4f76a1",
    "magenta": "#855c8d",
    "cyan": "#578fa4",
    "white": "#b9bcba",
    "brightBlack": "#888987",
    "brightRed": "#fb001f",
    "brightGreen": "#0f722f",
    "brightYellow": "#c47033",
    "brightBlue": "#186de3",
    "brightMagenta": "#fb0067",
    "brightCyan": "#2e706d",
    "brightWhite": "#fdffb9",
    "background": "#1f1f1f",
    "foreground": "#b9bcba",
    "cursor": "#f83e19",
    "selection": "#2a2d32",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Django",
    "black": "#000000",
    "red": "#fd6209",
    "green": "#41a83e",
    "yellow": "#ffe862",
    "blue": "#245032",
    "magenta": "#f8f8f8",
    "cyan": "#9df39f",
    "white": "#ffffff",
    "brightBlack": "#323232",
    "brightRed": "#ff943b",
    "brightGreen": "#73da70",
    "brightYellow": "#ffff94",
    "brightBlue": "#568264",
    "brightMagenta": "#ffffff",
    "brightCyan": "#cfffd1",
    "brightWhite": "#ffffff",
    "background": "#0b2f20",
    "foreground": "#f8f8f8",
    "cursor": "#336442",
    "selection": "#245032",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Jannis Leidel",
          "link": "https://code.djangoproject.com/wiki/TextMate"
        },
        {
          "name": "threespot.com",
          "link": "https://threespot.com"
        }
      ]
    }
  },
  {
    "name": "DjangoRebornAgain",
    "black": "#000000",
    "red": "#fd6209",
    "green": "#41a83e",
    "yellow": "#ffe862",
    "blue": "#245032",
    "magenta": "#f8f8f8",
    "cyan": "#9df39f",
    "white": "#ffffff",
    "brightBlack": "#323232",
    "brightRed": "#ff943b",
    "brightGreen": "#73da70",
    "brightYellow": "#ffff94",
    "brightBlue": "#568264",
    "brightMagenta": "#ffffff",
    "brightCyan": "#cfffd1",
    "brightWhite": "#ffffff",
    "background": "#051f14",
    "foreground": "#dadedc",
    "cursor": "#ffcc00",
    "selection": "#203727",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "christopherscott",
          "link": "https://github.com/christopherscott/django-reborn"
        },
        {
          "name": "Jannis Leidel",
          "link": "https://code.djangoproject.com/wiki/TextMate"
        }
      ]
    }
  },
  {
    "name": "DjangoSmooth",
    "black": "#000000",
    "red": "#fd6209",
    "green": "#41a83e",
    "yellow": "#ffe862",
    "blue": "#989898",
    "magenta": "#f8f8f8",
    "cyan": "#9df39f",
    "white": "#e8e8e7",
    "brightBlack": "#323232",
    "brightRed": "#ff943b",
    "brightGreen": "#73da70",
    "brightYellow": "#ffff94",
    "brightBlue": "#cacaca",
    "brightMagenta": "#ffffff",
    "brightCyan": "#cfffd1",
    "brightWhite": "#ffffff",
    "background": "#245032",
    "foreground": "#f8f8f8",
    "cursor": "#336442",
    "selection": "#336442",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Jannis Leidel",
          "link": "https://code.djangoproject.com/wiki/TextMate"
        },
        {
          "name": "threespot.com",
          "link": "https://threespot.com"
        }
      ]
    }
  },
  {
    "name": "Doom Peacock",
    "black": "#1c1f24",
    "red": "#cb4b16",
    "green": "#26a6a6",
    "yellow": "#bcd42a",
    "blue": "#2a6cc6",
    "magenta": "#a9a1e1",
    "cyan": "#5699af",
    "white": "#ede0ce",
    "brightBlack": "#2b2a27",
    "brightRed": "#ff5d38",
    "brightGreen": "#98be65",
    "brightYellow": "#e6f972",
    "brightBlue": "#51afef",
    "brightMagenta": "#c678dd",
    "brightCyan": "#46d9ff",
    "brightWhite": "#dfdfdf",
    "background": "#2b2a27",
    "foreground": "#ede0ce",
    "cursor": "#9c9c9d",
    "selection": "#a60033",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Emacs Doom Peacock theme",
          "link": "https://github.com/hlissner/emacs-doom-themes"
        }
      ]
    }
  },
  {
    "name": "DoomOne",
    "black": "#000000",
    "red": "#ff6c6b",
    "green": "#98be65",
    "yellow": "#ecbe7b",
    "blue": "#a9a1e1",
    "magenta": "#c678dd",
    "cyan": "#51afef",
    "white": "#bbc2cf",
    "brightBlack": "#000000",
    "brightRed": "#ff6655",
    "brightGreen": "#99bb66",
    "brightYellow": "#ecbe7b",
    "brightBlue": "#a9a1e1",
    "brightMagenta": "#c678dd",
    "brightCyan": "#51afef",
    "brightWhite": "#bfbfbf",
    "background": "#282c34",
    "foreground": "#bbc2cf",
    "cursor": "#51afef",
    "selection": "#42444b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Emacs Doom default theme",
          "link": "https://github.com/hlissner/emacs-doom-themes"
        }
      ]
    }
  },
  {
    "name": "DotGov",
    "black": "#191919",
    "red": "#bf091d",
    "green": "#3d9751",
    "yellow": "#f6bb34",
    "blue": "#17b2e0",
    "magenta": "#7830b0",
    "cyan": "#8bd2ed",
    "white": "#ffffff",
    "brightBlack": "#191919",
    "brightRed": "#bf091d",
    "brightGreen": "#3d9751",
    "brightYellow": "#f6bb34",
    "brightBlue": "#17b2e0",
    "brightMagenta": "#7830b0",
    "brightCyan": "#8bd2ed",
    "brightWhite": "#ffffff",
    "background": "#262c35",
    "foreground": "#ebebeb",
    "cursor": "#d9002f",
    "selection": "#1a4080",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "U.S. Web Design Standards",
          "link": "https://standards.usa.gov/visual-style/"
        }
      ]
    }
  },
  {
    "name": "Dracula",
    "black": "#000000",
    "red": "#ff5555",
    "green": "#50fa7b",
    "yellow": "#f1fa8c",
    "blue": "#bd93f9",
    "magenta": "#ff79c6",
    "cyan": "#8be9fd",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#50fa7b",
    "brightYellow": "#f1fa8c",
    "brightBlue": "#bd93f9",
    "brightMagenta": "#ff79c6",
    "brightCyan": "#8be9fd",
    "brightWhite": "#ffffff",
    "background": "#1e1f29",
    "foreground": "#f8f8f2",
    "cursor": "#bbbbbb",
    "selection": "#44475a",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zenorocha",
          "link": "https://github.com/zenorocha/dracula-theme"
        }
      ]
    }
  },
  {
    "name": "Dracula+",
    "black": "#21222c",
    "red": "#ff5555",
    "green": "#50fa7b",
    "yellow": "#ffcb6b",
    "blue": "#82aaff",
    "magenta": "#c792ea",
    "cyan": "#8be9fd",
    "white": "#f8f8f2",
    "brightBlack": "#545454",
    "brightRed": "#ff6e6e",
    "brightGreen": "#69ff94",
    "brightYellow": "#ffcb6b",
    "brightBlue": "#d6acff",
    "brightMagenta": "#ff92df",
    "brightCyan": "#a4ffff",
    "brightWhite": "#f8f8f2",
    "background": "#212121",
    "foreground": "#f8f8f2",
    "cursor": "#eceff4",
    "selection": "#f8f8f2",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zenorocha",
          "link": "https://github.com/zenorocha/dracula-theme"
        }
      ]
    }
  },
  {
    "name": "DraculaPlus",
    "background": "#212121",
    "black": "#21222C",
    "blue": "#82aaff",
    "cyan": "#8BE9FD",
    "foreground": "#F8F8F2",
    "green": "#50FA7B",
    "magenta": "#c792ea",
    "red": "#FF5555",
    "white": "#F8F8F2",
    "yellow": "#ffcb6b",
    "brightBlack": "#545454",
    "brightBlue": "#D6ACFF",
    "brightCyan": "#A4FFFF",
    "brightGreen": "#69FF94",
    "brightMagenta": "#FF92DF",
    "brightRed": "#FF6E6E",
    "brightWhite": "#F8F8F2",
    "brightYellow": "#ffcb6b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jos3s",
          "link": "https://github.com/jos3s"
        }
      ]
    }
  },
  {
    "name": "duckbones",
    "black": "#0e101a",
    "red": "#e03600",
    "green": "#5dcd97",
    "yellow": "#e39500",
    "blue": "#00a3cb",
    "magenta": "#795ccc",
    "cyan": "#00a3cb",
    "white": "#ebefc0",
    "brightBlack": "#2b2f46",
    "brightRed": "#ff4821",
    "brightGreen": "#58db9e",
    "brightYellow": "#f6a100",
    "brightBlue": "#00b4e0",
    "brightMagenta": "#b3a1e6",
    "brightCyan": "#00b4e0",
    "brightWhite": "#b3b692",
    "background": "#0e101a",
    "foreground": "#ebefc0",
    "cursor": "#edf2c2",
    "selection": "#37382d",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Duotone Dark",
    "black": "#1f1d27",
    "red": "#d9393e",
    "green": "#2dcd73",
    "yellow": "#d9b76e",
    "blue": "#ffc284",
    "magenta": "#de8d40",
    "cyan": "#2488ff",
    "white": "#b7a1ff",
    "brightBlack": "#353147",
    "brightRed": "#d9393e",
    "brightGreen": "#2dcd73",
    "brightYellow": "#d9b76e",
    "brightBlue": "#ffc284",
    "brightMagenta": "#de8d40",
    "brightCyan": "#2488ff",
    "brightWhite": "#eae5ff",
    "background": "#1f1d27",
    "foreground": "#b7a1ff",
    "cursor": "#ff9839",
    "selection": "#353147",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "chibicode",
          "link": "http://chibicode.com"
        },
        {
          "name": "simurai",
          "link": "https://github.com/simurai"
        }
      ]
    }
  },
  {
    "name": "Earthsong",
    "black": "#121418",
    "red": "#c94234",
    "green": "#85c54c",
    "yellow": "#f5ae2e",
    "blue": "#1398b9",
    "magenta": "#d0633d",
    "cyan": "#509552",
    "white": "#e5c6aa",
    "brightBlack": "#675f54",
    "brightRed": "#ff645a",
    "brightGreen": "#98e036",
    "brightYellow": "#e0d561",
    "brightBlue": "#5fdaff",
    "brightMagenta": "#ff9269",
    "brightCyan": "#84f088",
    "brightWhite": "#f6f7ec",
    "background": "#292520",
    "foreground": "#e5c7a9",
    "cursor": "#f6f7ec",
    "selection": "#121418",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Elemental",
    "black": "#3c3c30",
    "red": "#98290f",
    "green": "#479a43",
    "yellow": "#7f7111",
    "blue": "#497f7d",
    "magenta": "#7f4e2f",
    "cyan": "#387f58",
    "white": "#807974",
    "brightBlack": "#555445",
    "brightRed": "#e0502a",
    "brightGreen": "#61e070",
    "brightYellow": "#d69927",
    "brightBlue": "#79d9d9",
    "brightMagenta": "#cd7c54",
    "brightCyan": "#59d599",
    "brightWhite": "#fff1e9",
    "background": "#22211d",
    "foreground": "#807a74",
    "cursor": "#facb80",
    "selection": "#413829",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Elementary",
    "black": "#242424",
    "red": "#d71c15",
    "green": "#5aa513",
    "yellow": "#fdb40c",
    "blue": "#063b8c",
    "magenta": "#e40038",
    "cyan": "#2595e1",
    "white": "#efefef",
    "brightBlack": "#4b4b4b",
    "brightRed": "#fc1c18",
    "brightGreen": "#6bc219",
    "brightYellow": "#fec80e",
    "brightBlue": "#0955ff",
    "brightMagenta": "#fb0050",
    "brightCyan": "#3ea8fc",
    "brightWhite": "#8c00ec",
    "background": "#181818",
    "foreground": "#efefef",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "elementary.io",
          "link": "https://elementary.io/"
        },
        {
          "name": "987poiuytrewq",
          "link": "https://github.com/987poiuytrewq"
        }
      ]
    }
  },
  {
    "name": "ENCOM",
    "black": "#000000",
    "red": "#9f0000",
    "green": "#008b00",
    "yellow": "#ffd000",
    "blue": "#0081ff",
    "magenta": "#bc00ca",
    "cyan": "#008b8b",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff0000",
    "brightGreen": "#00ee00",
    "brightYellow": "#ffff00",
    "brightBlue": "#0000ff",
    "brightMagenta": "#ff00ff",
    "brightCyan": "#00cdcd",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#00a595",
    "cursor": "#bbbbbb",
    "selection": "#00a48c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Josh Braun",
          "link": "http://wideaperture.net"
        }
      ]
    }
  },
  {
    "name": "Espresso",
    "black": "#353535",
    "red": "#d25252",
    "green": "#a5c261",
    "yellow": "#ffc66d",
    "blue": "#6c99bb",
    "magenta": "#d197d9",
    "cyan": "#bed6ff",
    "white": "#eeeeec",
    "brightBlack": "#535353",
    "brightRed": "#f00c0c",
    "brightGreen": "#c2e075",
    "brightYellow": "#e1e48b",
    "brightBlue": "#8ab7d9",
    "brightMagenta": "#efb5f7",
    "brightCyan": "#dcf4ff",
    "brightWhite": "#ffffff",
    "background": "#323232",
    "foreground": "#ffffff",
    "cursor": "#d6d6d6",
    "selection": "#5b5b5b",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Espresso Libre",
    "black": "#000000",
    "red": "#cc0000",
    "green": "#1a921c",
    "yellow": "#f0e53a",
    "blue": "#0066ff",
    "magenta": "#c5656b",
    "cyan": "#06989a",
    "white": "#d3d7cf",
    "brightBlack": "#555753",
    "brightRed": "#ef2929",
    "brightGreen": "#9aff87",
    "brightYellow": "#fffb5c",
    "brightBlue": "#43a8ed",
    "brightMagenta": "#ff818a",
    "brightCyan": "#34e2e2",
    "brightWhite": "#eeeeec",
    "background": "#2a211c",
    "foreground": "#b8a898",
    "cursor": "#ffffff",
    "selection": "#c3dcff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jurgemaister",
          "link": "https://github.com/jurgemaister/Espresso-Libre"
        }
      ]
    }
  },
  {
    "name": "Everblush",
    "black": "#232a2d",
    "red": "#e57474",
    "green": "#8ccf7e",
    "yellow": "#e5c76b",
    "blue": "#67b0e8",
    "magenta": "#c47fd5",
    "cyan": "#6cbfbf",
    "white": "#b3b9b8",
    "brightBlack": "#2d3437",
    "brightRed": "#ef7e7e",
    "brightGreen": "#96d988",
    "brightYellow": "#f4d67a",
    "brightBlue": "#71baf2",
    "brightMagenta": "#ce89df",
    "brightCyan": "#67cbe7",
    "brightWhite": "#bdc3c2",
    "background": "#141b1e",
    "foreground": "#dadada",
    "cursor": "#dadada",
    "selection": "#141b1e",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Fahrenheit",
    "black": "#1d1d1d",
    "red": "#cda074",
    "green": "#9e744d",
    "yellow": "#fecf75",
    "blue": "#720102",
    "magenta": "#734c4d",
    "cyan": "#979797",
    "white": "#ffffce",
    "brightBlack": "#000000",
    "brightRed": "#fecea0",
    "brightGreen": "#cc734d",
    "brightYellow": "#fd9f4d",
    "brightBlue": "#cb4a05",
    "brightMagenta": "#4e739f",
    "brightCyan": "#fed04d",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#ffffce",
    "cursor": "#bbbbbb",
    "selection": "#4e739f",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jonascarpay",
          "link": "https://github.com/jonascarpay"
        },
        {
          "name": "fcpg",
          "link": "https://github.com/fcpg"
        }
      ]
    }
  },
  {
    "name": "Fairyfloss",
    "black": "#040303",
    "red": "#f92672",
    "green": "#c2ffdf",
    "yellow": "#e6c000",
    "blue": "#c2ffdf",
    "magenta": "#ffb8d1",
    "cyan": "#c5a3ff",
    "white": "#f8f8f0",
    "brightBlack": "#6090cb",
    "brightRed": "#ff857f",
    "brightGreen": "#c2ffdf",
    "brightYellow": "#ffea00",
    "brightBlue": "#c2ffdf",
    "brightMagenta": "#ffb8d1",
    "brightCyan": "#c5a3ff",
    "brightWhite": "#f8f8f0",
    "background": "#5a5475",
    "foreground": "#f8f8f2",
    "cursor": "#f8f8f0",
    "selection": "#8077a8",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Fideloper",
    "black": "#292f33",
    "red": "#cb1e2d",
    "green": "#edb8ac",
    "yellow": "#b7ab9b",
    "blue": "#2e78c2",
    "magenta": "#c0236f",
    "cyan": "#309186",
    "white": "#eae3ce",
    "brightBlack": "#092028",
    "brightRed": "#d4605a",
    "brightGreen": "#d4605a",
    "brightYellow": "#a86671",
    "brightBlue": "#7c85c4",
    "brightMagenta": "#5c5db2",
    "brightCyan": "#819090",
    "brightWhite": "#fcf4df",
    "background": "#292f33",
    "foreground": "#dbdae0",
    "cursor": "#d4605a",
    "selection": "#efb8ac",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Fideloper",
          "link": "http://fideloper.com/"
        }
      ]
    }
  },
  {
    "name": "FirefoxDev",
    "black": "#002831",
    "red": "#e63853",
    "green": "#5eb83c",
    "yellow": "#a57706",
    "blue": "#359ddf",
    "magenta": "#d75cff",
    "cyan": "#4b73a2",
    "white": "#dcdcdc",
    "brightBlack": "#001e27",
    "brightRed": "#e1003f",
    "brightGreen": "#1d9000",
    "brightYellow": "#cd9409",
    "brightBlue": "#006fc0",
    "brightMagenta": "#a200da",
    "brightCyan": "#005794",
    "brightWhite": "#e2e2e2",
    "background": "#0e1011",
    "foreground": "#7c8fa4",
    "cursor": "#708284",
    "selection": "#163c61",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Or3stis",
          "link": "https://github.com/Or3stis"
        }
      ]
    }
  },
  {
    "name": "Firewatch",
    "black": "#585f6d",
    "red": "#d95360",
    "green": "#5ab977",
    "yellow": "#dfb563",
    "blue": "#4d89c4",
    "magenta": "#d55119",
    "cyan": "#44a8b6",
    "white": "#e6e5ff",
    "brightBlack": "#585f6d",
    "brightRed": "#d95360",
    "brightGreen": "#5ab977",
    "brightYellow": "#dfb563",
    "brightBlue": "#4c89c5",
    "brightMagenta": "#d55119",
    "brightCyan": "#44a8b6",
    "brightWhite": "#e6e5ff",
    "background": "#1e2027",
    "foreground": "#9ba2b2",
    "cursor": "#f6f7ec",
    "selection": "#2f363e",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Sebastian Szturo",
          "link": "https://github.com/SebastianSzturo"
        },
        {
          "name": "Ben Styles",
          "link": "https://github.com/leeds-ebooks"
        },
        {
          "name": "Firewatch game",
          "link": "http://www.firewatchgame.com/"
        }
      ]
    }
  },
  {
    "name": "FishTank",
    "black": "#03073c",
    "red": "#c6004a",
    "green": "#acf157",
    "yellow": "#fecd5e",
    "blue": "#525fb8",
    "magenta": "#986f82",
    "cyan": "#968763",
    "white": "#ecf0fc",
    "brightBlack": "#6c5b30",
    "brightRed": "#da4b8a",
    "brightGreen": "#dbffa9",
    "brightYellow": "#fee6a9",
    "brightBlue": "#b2befa",
    "brightMagenta": "#fda5cd",
    "brightCyan": "#a5bd86",
    "brightWhite": "#f6ffec",
    "background": "#232537",
    "foreground": "#ecf0fe",
    "cursor": "#fecd5e",
    "selection": "#fcf7e9",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Flat",
    "black": "#222d3f",
    "red": "#a82320",
    "green": "#32a548",
    "yellow": "#e58d11",
    "blue": "#3167ac",
    "magenta": "#781aa0",
    "cyan": "#2c9370",
    "white": "#b0b6ba",
    "brightBlack": "#212c3c",
    "brightRed": "#d4312e",
    "brightGreen": "#2d9440",
    "brightYellow": "#e5be0c",
    "brightBlue": "#3c7dd2",
    "brightMagenta": "#8230a7",
    "brightCyan": "#35b387",
    "brightWhite": "#e7eced",
    "background": "#002240",
    "foreground": "#2cc55d",
    "cursor": "#e5be0c",
    "selection": "#792b9c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ahmetsulek",
          "link": "https://github.com/ahmetsulek/flat-terminal"
        }
      ]
    }
  },
  {
    "name": "Flatland",
    "black": "#1d1d19",
    "red": "#f18339",
    "green": "#9fd364",
    "yellow": "#f4ef6d",
    "blue": "#5096be",
    "magenta": "#695abc",
    "cyan": "#d63865",
    "white": "#ffffff",
    "brightBlack": "#1d1d19",
    "brightRed": "#d22a24",
    "brightGreen": "#a7d42c",
    "brightYellow": "#ff8949",
    "brightBlue": "#61b9d0",
    "brightMagenta": "#695abc",
    "brightCyan": "#d63865",
    "brightWhite": "#ffffff",
    "background": "#1d1f21",
    "foreground": "#b8dbef",
    "cursor": "#708284",
    "selection": "#2b2a24",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "realchaseadams",
          "link": "http://www.snip2code.com/Snippet/148193/Flatland-color-scheme-for-iTerm2"
        }
      ]
    }
  },
  {
    "name": "Floraverse",
    "black": "#08002e",
    "red": "#64002c",
    "green": "#5d731a",
    "yellow": "#cd751c",
    "blue": "#1d6da1",
    "magenta": "#b7077e",
    "cyan": "#42a38c",
    "white": "#f3e0b8",
    "brightBlack": "#331e4d",
    "brightRed": "#d02063",
    "brightGreen": "#b4ce59",
    "brightYellow": "#fac357",
    "brightBlue": "#40a4cf",
    "brightMagenta": "#f12aae",
    "brightCyan": "#62caa8",
    "brightWhite": "#fff5db",
    "background": "#0e0d15",
    "foreground": "#dbd1b9",
    "cursor": "#bbbbbb",
    "selection": "#f3e0b8",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "papayakitty",
          "link": "http://floraverse.com/"
        }
      ]
    }
  },
  {
    "name": "ForestBlue",
    "black": "#333333",
    "red": "#f8818e",
    "green": "#92d3a2",
    "yellow": "#1a8e63",
    "blue": "#8ed0ce",
    "magenta": "#5e468c",
    "cyan": "#31658c",
    "white": "#e2d8cd",
    "brightBlack": "#3d3d3d",
    "brightRed": "#fb3d66",
    "brightGreen": "#6bb48d",
    "brightYellow": "#30c85a",
    "brightBlue": "#39a7a2",
    "brightMagenta": "#7e62b3",
    "brightCyan": "#6096bf",
    "brightWhite": "#e2d8cd",
    "background": "#051519",
    "foreground": "#e2d8cd",
    "cursor": "#9e9ecb",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "olkinn",
          "link": "https://github.com/olkinn/forest-blue-iTerm"
        }
      ]
    }
  },
  {
    "name": "Framer",
    "black": "#141414",
    "red": "#ff5555",
    "green": "#98ec65",
    "yellow": "#ffcc33",
    "blue": "#00aaff",
    "magenta": "#aa88ff",
    "cyan": "#88ddff",
    "white": "#cccccc",
    "brightBlack": "#414141",
    "brightRed": "#ff8888",
    "brightGreen": "#b6f292",
    "brightYellow": "#ffd966",
    "brightBlue": "#33bbff",
    "brightMagenta": "#cebbff",
    "brightCyan": "#bbecff",
    "brightWhite": "#ffffff",
    "background": "#111111",
    "foreground": "#777777",
    "cursor": "#fcdc08",
    "selection": "#666666",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "markogresak",
          "link": "https://github.com/markogresak"
        },
        {
          "name": "Framer",
          "link": "https://framer.com"
        }
      ]
    }
  },
  {
    "name": "FrontEndDelight",
    "black": "#242526",
    "red": "#f8511b",
    "green": "#565747",
    "yellow": "#fa771d",
    "blue": "#2c70b7",
    "magenta": "#f02e4f",
    "cyan": "#3ca1a6",
    "white": "#adadad",
    "brightBlack": "#5fac6d",
    "brightRed": "#f74319",
    "brightGreen": "#74ec4c",
    "brightYellow": "#fdc325",
    "brightBlue": "#3393ca",
    "brightMagenta": "#e75e4f",
    "brightCyan": "#4fbce6",
    "brightWhite": "#8c735b",
    "background": "#1b1c1d",
    "foreground": "#adadad",
    "cursor": "#cdcdcd",
    "selection": "#ea6154",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "FunForrest",
    "black": "#000000",
    "red": "#d6262b",
    "green": "#919c00",
    "yellow": "#be8a13",
    "blue": "#4699a3",
    "magenta": "#8d4331",
    "cyan": "#da8213",
    "white": "#ddc265",
    "brightBlack": "#7f6a55",
    "brightRed": "#e55a1c",
    "brightGreen": "#bfc65a",
    "brightYellow": "#ffcb1b",
    "brightBlue": "#7cc9cf",
    "brightMagenta": "#d26349",
    "brightCyan": "#e6a96b",
    "brightWhite": "#ffeaa3",
    "background": "#251200",
    "foreground": "#dec165",
    "cursor": "#e5591c",
    "selection": "#e5591c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Galaxy",
    "black": "#000000",
    "red": "#f9555f",
    "green": "#21b089",
    "yellow": "#fef02a",
    "blue": "#589df6",
    "magenta": "#944d95",
    "cyan": "#1f9ee7",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#fa8c8f",
    "brightGreen": "#35bb9a",
    "brightYellow": "#ffff55",
    "brightBlue": "#589df6",
    "brightMagenta": "#e75699",
    "brightCyan": "#3979bc",
    "brightWhite": "#ffffff",
    "background": "#1d2837",
    "foreground": "#ffffff",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jglovier",
          "link": "https://github.com/jglovier/galaxy-theme-iterm"
        }
      ]
    }
  },
  {
    "name": "Galizur",
    "black": "#223344",
    "red": "#aa1122",
    "green": "#33aa11",
    "yellow": "#ccaa22",
    "blue": "#2255cc",
    "magenta": "#7755aa",
    "cyan": "#22bbdd",
    "white": "#8899aa",
    "brightBlack": "#556677",
    "brightRed": "#ff1133",
    "brightGreen": "#33ff11",
    "brightYellow": "#ffdd33",
    "brightBlue": "#3377ff",
    "brightMagenta": "#aa77ff",
    "brightCyan": "#33ddff",
    "brightWhite": "#bbccdd",
    "background": "#071317",
    "foreground": "#ddeeff",
    "cursor": "#ddeeff",
    "selection": "#071317",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Raziel Anarki",
          "link": "https://github.com/razielanarki"
        }
      ]
    }
  },
  {
    "name": "Ganyu",
    "cursor": "#AC5487",
    "background": "#221b2f",
    "foreground": "#5055C2",
    "selection": "#d7c6a4",
    "black": "#12061B",
    "brightBlack": "#322a51",
    "blue": "#5256c3",
    "brightBlue": "#9aa8dd",
    "cyan": "#2aadb3",
    "brightCyan": "#7ce7d8",
    "green": "#c7e18d",
    "brightGreen": "#b4f42c",
    "magenta": "#ddb2ff",
    "brightMagenta": "#9681ed",
    "red": "#E06C75",
    "brightRed": "#a5313d",
    "white": "#ecebea",
    "brightWhite": "#f3f3f3",
    "yellow": "#f8b433",
    "brightYellow": "#f1d661",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "resyfer",
          "link": "https://github.com/resyfer"
        }
      ]
    }
  },
  {
    "name": "Github",
    "black": "#3e3e3e",
    "red": "#970b16",
    "green": "#07962a",
    "yellow": "#f8eec7",
    "blue": "#003e8a",
    "magenta": "#e94691",
    "cyan": "#89d1ec",
    "white": "#ffffff",
    "brightBlack": "#666666",
    "brightRed": "#de0000",
    "brightGreen": "#87d5a2",
    "brightYellow": "#f1d007",
    "brightBlue": "#2e6cba",
    "brightMagenta": "#ffa29f",
    "brightCyan": "#1cfafe",
    "brightWhite": "#ffffff",
    "background": "#f4f4f4",
    "foreground": "#3e3e3e",
    "cursor": "#3f3f3f",
    "selection": "#a9c1e2",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "Github",
          "link": "https://github.com/"
        }
      ]
    }
  },
  {
    "name": "GitHub Dark",
    "black": "#000000",
    "red": "#f78166",
    "green": "#56d364",
    "yellow": "#e3b341",
    "blue": "#6ca4f8",
    "magenta": "#db61a2",
    "cyan": "#2b7489",
    "white": "#ffffff",
    "brightBlack": "#4d4d4d",
    "brightRed": "#f78166",
    "brightGreen": "#56d364",
    "brightYellow": "#e3b341",
    "brightBlue": "#6ca4f8",
    "brightMagenta": "#db61a2",
    "brightCyan": "#2b7489",
    "brightWhite": "#ffffff",
    "background": "#101216",
    "foreground": "#8b949e",
    "cursor": "#c9d1d9",
    "selection": "#3b5070",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Glacier",
    "black": "#2e343c",
    "red": "#bd0f2f",
    "green": "#35a770",
    "yellow": "#fb9435",
    "blue": "#1f5872",
    "magenta": "#bd2523",
    "cyan": "#778397",
    "white": "#ffffff",
    "brightBlack": "#404a55",
    "brightRed": "#bd0f2f",
    "brightGreen": "#49e998",
    "brightYellow": "#fddf6e",
    "brightBlue": "#2a8bc1",
    "brightMagenta": "#ea4727",
    "brightCyan": "#a0b6d3",
    "brightWhite": "#ffffff",
    "background": "#0c1115",
    "foreground": "#ffffff",
    "cursor": "#6c6c6c",
    "selection": "#bd2523",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "bahlo",
          "link": "https://github.com/bahlo/iterm-colors"
        }
      ]
    }
  },
  {
    "name": "Glorious",
    "black": "#1e1e1e",
    "red": "#be0f17",
    "green": "#868715",
    "yellow": "#cc881a",
    "blue": "#16777a",
    "magenta": "#a04b73",
    "cyan": "#578e57",
    "white": "#978771",
    "brightBlack": "#7f7061",
    "brightRed": "#f73028",
    "brightGreen": "#d5d5d7",
    "brightYellow": "#f7b125",
    "brightBlue": "#4e917c",
    "brightMagenta": "#c77089",
    "brightCyan": "#7db669",
    "brightWhite": "#e6d4a3",
    "background": "#201d27",
    "foreground": "#c8c8c9",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "alex",
          "link": "https://github.com/AlexMailo"
        }
      ]
    }
  },
  {
    "name": "Grape",
    "black": "#2d283f",
    "red": "#ed2261",
    "green": "#1fa91b",
    "yellow": "#8ddc20",
    "blue": "#487df4",
    "magenta": "#8d35c9",
    "cyan": "#3bdeed",
    "white": "#9e9ea0",
    "brightBlack": "#59516a",
    "brightRed": "#f0729a",
    "brightGreen": "#53aa5e",
    "brightYellow": "#b2dc87",
    "brightBlue": "#a9bcec",
    "brightMagenta": "#ad81c2",
    "brightCyan": "#9de3eb",
    "brightWhite": "#a288f7",
    "background": "#171423",
    "foreground": "#9f9fa1",
    "cursor": "#a288f7",
    "selection": "#493d70",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Grass",
    "black": "#000000",
    "red": "#bb0000",
    "green": "#00bb00",
    "yellow": "#e7b000",
    "blue": "#0000a3",
    "magenta": "#950062",
    "cyan": "#00bbbb",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#bb0000",
    "brightGreen": "#00bb00",
    "brightYellow": "#e7b000",
    "brightBlue": "#0000bb",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#13773d",
    "foreground": "#fff0a5",
    "cursor": "#8c2800",
    "selection": "#b64926",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Grey-green",
    "black": "#000000",
    "red": "#fe1414",
    "green": "#74ff00",
    "yellow": "#f1ff01",
    "blue": "#00deff",
    "magenta": "#ff00f0",
    "cyan": "#00ffbc",
    "white": "#ffffff",
    "brightBlack": "#666666",
    "brightRed": "#ff3939",
    "brightGreen": "#00ff44",
    "brightYellow": "#ffd100",
    "brightBlue": "#00afff",
    "brightMagenta": "#ff008a",
    "brightCyan": "#00ffd3",
    "brightWhite": "#f5ecec",
    "background": "#002a1a",
    "foreground": "#ffffff",
    "cursor": "#fff400",
    "selection": "#517e50",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Gruvbox Light",
    "black": "#fbf1c7",
    "red": "#9d0006",
    "green": "#79740e",
    "yellow": "#b57614",
    "blue": "#076678",
    "magenta": "#8f3f71",
    "cyan": "#427b58",
    "white": "#3c3836",
    "brightBlack": "#9d8374",
    "brightRed": "#cc241d",
    "brightGreen": "#98971a",
    "brightYellow": "#d79921",
    "brightBlue": "#458588",
    "brightMagenta": "#b16186",
    "brightCyan": "#689d69",
    "brightWhite": "#7c6f64",
    "background": "#fbf1c7",
    "foreground": "#282828",
    "cursor": "#282828",
    "selection": "#d5c4a1",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "morhetz",
          "link": "https://github.com/morhetz"
        },
        {
          "name": "reynn",
          "link": "https://github.com/reynn"
        }
      ]
    }
  },
  {
    "name": "GruvboxDark",
    "black": "#282828",
    "red": "#cc241d",
    "green": "#98971a",
    "yellow": "#d79921",
    "blue": "#458588",
    "magenta": "#b16286",
    "cyan": "#689d6a",
    "white": "#a89984",
    "brightBlack": "#928374",
    "brightRed": "#fb4934",
    "brightGreen": "#b8bb26",
    "brightYellow": "#fabd2f",
    "brightBlue": "#83a598",
    "brightMagenta": "#d3869b",
    "brightCyan": "#8ec07c",
    "brightWhite": "#ebdbb2",
    "background": "#282828",
    "foreground": "#ebdbb2",
    "cursor": "#ebdbb2",
    "selection": "#665c54",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "GruvboxDarkHard",
    "black": "#1b1b1b",
    "red": "#cc241d",
    "green": "#98971a",
    "yellow": "#d79921",
    "blue": "#458588",
    "magenta": "#b16286",
    "cyan": "#689d6a",
    "white": "#a89984",
    "brightBlack": "#928374",
    "brightRed": "#fb4934",
    "brightGreen": "#b8bb26",
    "brightYellow": "#fabd2f",
    "brightBlue": "#83a598",
    "brightMagenta": "#d3869b",
    "brightCyan": "#8ec07c",
    "brightWhite": "#ebdbb2",
    "background": "#1b1b1b",
    "foreground": "#ebdbb2",
    "cursor": "#ebdbb2",
    "selection": "#665c54",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Guezwhoz",
    "black": "#080808",
    "red": "#ff5f5f",
    "green": "#87d7af",
    "yellow": "#d7d787",
    "blue": "#5fafd7",
    "magenta": "#afafff",
    "cyan": "#5fd7d7",
    "white": "#dadada",
    "brightBlack": "#8a8a8a",
    "brightRed": "#d75f5f",
    "brightGreen": "#afd7af",
    "brightYellow": "#d7d7af",
    "brightBlue": "#87afd7",
    "brightMagenta": "#afafd7",
    "brightCyan": "#87d7d7",
    "brightWhite": "#dadada",
    "background": "#1c1c1c",
    "foreground": "#d0d0d0",
    "cursor": "#eeeeee",
    "selection": "#005f5f",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Egor Lem",
          "link": "https://github.com/guesswhozzz/guezwhoz-iterm2-theme"
        }
      ]
    }
  },
  {
    "background": "#1F1F1E",
    "black": "#151507",
    "blue": "#839496",
    "brightBlack": "#1F1F1E",
    "brightBlue": "#839496",
    "brightCyan": "#93A1A1",
    "brightGreen": "#586E75",
    "brightMagenta": "#6C71C4",
    "brightRed": "#CB4B16",
    "brightWhite": "#FFFFFF",
    "brightYellow": "#657B83",
    "cursor": "#FFFFFF",
    "cyan": "#B0D1BA",
    "foreground": "#839496",
    "green": "#849900",
    "name": "h4rithd",
    "magenta": "#D33682",
    "red": "#C94B16",
    "selection": "#FFFFFF",
    "white": "#FFFFFF",
    "yellow": "#B58900",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "background": "#1E1E1E",
    "black": "#010100",
    "blue": "#3464A5",
    "brightBlack": "#545752",
    "brightBlue": "#729ECE",
    "brightCyan": "#35E2E3",
    "brightGreen": "#8BE235",
    "brightMagenta": "#AC7EA8",
    "brightRed": "#EE282B",
    "brightWhite": "#D3D7CF",
    "brightYellow": "#FDE94E",
    "cursor": "#FFFFFF",
    "cyan": "#06989A",
    "foreground": "#FFFEFF",
    "green": "#4E9B07",
    "name": "h4rithd.com",
    "magenta": "#75517A",
    "red": "#CC0000",
    "selection": "#FFFFFF",
    "white": "#D3D7CF",
    "yellow": "#C4A000",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Hacktober",
    "black": "#191918",
    "red": "#b34538",
    "green": "#587744",
    "yellow": "#d08949",
    "blue": "#206ec5",
    "magenta": "#864651",
    "cyan": "#ac9166",
    "white": "#f1eee7",
    "brightBlack": "#2c2b2a",
    "brightRed": "#b33323",
    "brightGreen": "#42824a",
    "brightYellow": "#c75a22",
    "brightBlue": "#5389c5",
    "brightMagenta": "#e795a5",
    "brightCyan": "#ebc587",
    "brightWhite": "#ffffff",
    "background": "#141414",
    "foreground": "#c9c9c9",
    "cursor": "#c9c9c9",
    "selection": "#141414",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Hardcore",
    "black": "#1b1d1e",
    "red": "#f92672",
    "green": "#a6e22e",
    "yellow": "#fd971f",
    "blue": "#66d9ef",
    "magenta": "#9e6ffe",
    "cyan": "#5e7175",
    "white": "#ccccc6",
    "brightBlack": "#505354",
    "brightRed": "#ff669d",
    "brightGreen": "#beed5f",
    "brightYellow": "#e6db74",
    "brightBlue": "#66d9ef",
    "brightMagenta": "#9e6ffe",
    "brightCyan": "#a3babf",
    "brightWhite": "#f8f8f2",
    "background": "#121212",
    "foreground": "#a0a0a0",
    "cursor": "#bbbbbb",
    "selection": "#453b39",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "hardcore",
          "link": "https://github.com/hardcore/iTerm-colors"
        }
      ]
    }
  },
  {
    "name": "Harper",
    "black": "#010101",
    "red": "#f8b63f",
    "green": "#7fb5e1",
    "yellow": "#d6da25",
    "blue": "#489e48",
    "magenta": "#b296c6",
    "cyan": "#f5bfd7",
    "white": "#a8a49d",
    "brightBlack": "#726e6a",
    "brightRed": "#f8b63f",
    "brightGreen": "#7fb5e1",
    "brightYellow": "#d6da25",
    "brightBlue": "#489e48",
    "brightMagenta": "#b296c6",
    "brightCyan": "#f5bfd7",
    "brightWhite": "#fefbea",
    "background": "#010101",
    "foreground": "#a8a49d",
    "cursor": "#a8a49d",
    "selection": "#5a5753",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "idleberg",
          "link": "https://github.com/idleberg/Harper-iTerm2"
        }
      ]
    }
  },
  {
    "name": "HaX0R_BLUE",
    "black": "#010921",
    "red": "#10b6ff",
    "green": "#10b6ff",
    "yellow": "#10b6ff",
    "blue": "#10b6ff",
    "magenta": "#10b6ff",
    "cyan": "#10b6ff",
    "white": "#fafafa",
    "brightBlack": "#080117",
    "brightRed": "#00b3f7",
    "brightGreen": "#00b3f7",
    "brightYellow": "#00b3f7",
    "brightBlue": "#00b3f7",
    "brightMagenta": "#00b3f7",
    "brightCyan": "#00b3f7",
    "brightWhite": "#fefefe",
    "background": "#010515",
    "foreground": "#11b7ff",
    "cursor": "#10b6ff",
    "selection": "#c1e4ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "HaX0R_GR33N",
    "black": "#001f0b",
    "red": "#15d00d",
    "green": "#15d00d",
    "yellow": "#15d00d",
    "blue": "#15d00d",
    "magenta": "#15d00d",
    "cyan": "#15d00d",
    "white": "#fafafa",
    "brightBlack": "#001510",
    "brightRed": "#19e20e",
    "brightGreen": "#19e20e",
    "brightYellow": "#19e20e",
    "brightBlue": "#19e20e",
    "brightMagenta": "#19e20e",
    "brightCyan": "#19e20e",
    "brightWhite": "#fefefe",
    "background": "#020f01",
    "foreground": "#16b10e",
    "cursor": "#15d00d",
    "selection": "#d4ffc1",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "HaX0R_R3D",
    "black": "#1f0000",
    "red": "#b00d0d",
    "green": "#b00d0d",
    "yellow": "#b00d0d",
    "blue": "#b00d0d",
    "magenta": "#b00d0d",
    "cyan": "#b00d0d",
    "white": "#fafafa",
    "brightBlack": "#150000",
    "brightRed": "#ff1111",
    "brightGreen": "#ff1010",
    "brightYellow": "#ff1010",
    "brightBlue": "#ff1010",
    "brightMagenta": "#ff1010",
    "brightCyan": "#ff1010",
    "brightWhite": "#fefefe",
    "background": "#200101",
    "foreground": "#b10e0e",
    "cursor": "#b00d0d",
    "selection": "#ebc1ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Highway",
    "black": "#000000",
    "red": "#d00e18",
    "green": "#138034",
    "yellow": "#ffcb3e",
    "blue": "#006bb3",
    "magenta": "#6b2775",
    "cyan": "#384564",
    "white": "#ededed",
    "brightBlack": "#5d504a",
    "brightRed": "#f07e18",
    "brightGreen": "#b1d130",
    "brightYellow": "#fff120",
    "brightBlue": "#4fc2fd",
    "brightMagenta": "#de0071",
    "brightCyan": "#5d504a",
    "brightWhite": "#ffffff",
    "background": "#222225",
    "foreground": "#ededed",
    "cursor": "#e0d9b9",
    "selection": "#384564",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Hipster Green",
    "black": "#000000",
    "red": "#b6214a",
    "green": "#00a600",
    "yellow": "#bfbf00",
    "blue": "#246eb2",
    "magenta": "#b200b2",
    "cyan": "#00a6b2",
    "white": "#bfbfbf",
    "brightBlack": "#666666",
    "brightRed": "#e50000",
    "brightGreen": "#86a93e",
    "brightYellow": "#e5e500",
    "brightBlue": "#0000ff",
    "brightMagenta": "#e500e5",
    "brightCyan": "#00e5e5",
    "brightWhite": "#e5e5e5",
    "background": "#100b05",
    "foreground": "#84c138",
    "cursor": "#23ff18",
    "selection": "#083905",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Unkulunkulu",
          "link": "https://github.com/Unkulunkulu"
        }
      ]
    }
  },
  {
    "name": "Hivacruz",
    "black": "#202746",
    "red": "#c94922",
    "green": "#ac9739",
    "yellow": "#c08b30",
    "blue": "#3d8fd1",
    "magenta": "#6679cc",
    "cyan": "#22a2c9",
    "white": "#979db4",
    "brightBlack": "#6b7394",
    "brightRed": "#c76b29",
    "brightGreen": "#73ad43",
    "brightYellow": "#5e6687",
    "brightBlue": "#898ea4",
    "brightMagenta": "#dfe2f1",
    "brightCyan": "#9c637a",
    "brightWhite": "#f5f7ff",
    "background": "#132638",
    "foreground": "#ede4e4",
    "cursor": "#979db4",
    "selection": "#5e6687",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Yann Defretin",
          "link": "https://github.com/kinoute/hivacruz-itermcolors"
        }
      ]
    }
  },
  {
    "name": "Homebrew",
    "black": "#000000",
    "red": "#990000",
    "green": "#00a600",
    "yellow": "#999900",
    "blue": "#0000b2",
    "magenta": "#b200b2",
    "cyan": "#00a6b2",
    "white": "#bfbfbf",
    "brightBlack": "#666666",
    "brightRed": "#e50000",
    "brightGreen": "#00d900",
    "brightYellow": "#e5e500",
    "brightBlue": "#0000ff",
    "brightMagenta": "#e500e5",
    "brightCyan": "#00e5e5",
    "brightWhite": "#e5e5e5",
    "background": "#000000",
    "foreground": "#00ff00",
    "cursor": "#23ff18",
    "selection": "#083905",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Hopscotch",
    "black": "#322931",
    "red": "#dd464c",
    "green": "#8fc13e",
    "yellow": "#fdcc59",
    "blue": "#1290bf",
    "magenta": "#c85e7c",
    "cyan": "#149b93",
    "white": "#b9b5b8",
    "brightBlack": "#797379",
    "brightRed": "#fd8b19",
    "brightGreen": "#433b42",
    "brightYellow": "#5c545b",
    "brightBlue": "#989498",
    "brightMagenta": "#d5d3d5",
    "brightCyan": "#b33508",
    "brightWhite": "#ffffff",
    "background": "#322931",
    "foreground": "#b9b5b8",
    "cursor": "#b9b5b8",
    "selection": "#5c545b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Jan T. Sott",
          "link": "https://github.com/idleberg/Hopscotch"
        }
      ]
    }
  },
  {
    "name": "Hopscotch.256",
    "black": "#322931",
    "red": "#dd464c",
    "green": "#8fc13e",
    "yellow": "#fdcc59",
    "blue": "#1290bf",
    "magenta": "#c85e7c",
    "cyan": "#149b93",
    "white": "#b9b5b8",
    "brightBlack": "#797379",
    "brightRed": "#dd464c",
    "brightGreen": "#8fc13e",
    "brightYellow": "#fdcc59",
    "brightBlue": "#1290bf",
    "brightMagenta": "#c85e7c",
    "brightCyan": "#149b93",
    "brightWhite": "#ffffff",
    "background": "#322931",
    "foreground": "#b9b5b8",
    "cursor": "#b9b5b8",
    "selection": "#5c545b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Jan T. Sott",
          "link": "https://github.com/idleberg/Hopscotch"
        }
      ]
    }
  },
  {
    "name": "Horizon",
    "black": "#0a0a0d",
    "red": "#E95678",
    "green": "#29D398",
    "yellow": "#FAB795",
    "blue": "#26BBD9",
    "magenta": "#EE64AC",
    "cyan": "#59E1E3",
    "white": "#e5e5e5",
    "brightBlack": "#848484",
    "brightRed": "#EC6A88",
    "brightGreen": "#3FDAA4",
    "brightYellow": "#FBC3A7",
    "brightBlue": "#3FC4DE",
    "brightMagenta": "#F075B5",
    "brightCyan": "#6BE4E6",
    "brightWhite": "#e5e5e5",
    "background": "#1c1e26",
    "foreground": "#bdc0c2",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "wafelack",
          "link": "https://github.com/wafelack"
        }
      ]
    }
  },
  {
    "name": "Hurtado",
    "black": "#575757",
    "red": "#ff1b00",
    "green": "#a5e055",
    "yellow": "#fbe74a",
    "blue": "#496487",
    "magenta": "#fd5ff1",
    "cyan": "#86e9fe",
    "white": "#cbcccb",
    "brightBlack": "#262626",
    "brightRed": "#d51d00",
    "brightGreen": "#a5df55",
    "brightYellow": "#fbe84a",
    "brightBlue": "#89beff",
    "brightMagenta": "#c001c1",
    "brightCyan": "#86eafe",
    "brightWhite": "#dbdbdb",
    "background": "#000000",
    "foreground": "#dbdbdb",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "juanghurtado",
          "link": "https://github.com/juanghurtado/dotfiles"
        }
      ]
    }
  },
  {
    "name": "Hybrid",
    "black": "#2a2e33",
    "red": "#b84d51",
    "green": "#b3bf5a",
    "yellow": "#e4b55e",
    "blue": "#6e90b0",
    "magenta": "#a17eac",
    "cyan": "#7fbfb4",
    "white": "#b5b9b6",
    "brightBlack": "#1d1f22",
    "brightRed": "#8d2e32",
    "brightGreen": "#798431",
    "brightYellow": "#e58a50",
    "brightBlue": "#4b6b88",
    "brightMagenta": "#6e5079",
    "brightCyan": "#4d7b74",
    "brightWhite": "#5a626a",
    "background": "#161719",
    "foreground": "#b7bcba",
    "cursor": "#b7bcba",
    "selection": "#1e1f22",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "luan",
          "link": "https://gist.github.com/luan/6362811"
        }
      ]
    }
  },
  {
    "background": "#000000",
    "black": "#000000",
    "blue": "#0066FF",
    "brightBlack": "#808080",
    "brightBlue": "#0066FF",
    "brightCyan": "#00FFFF",
    "brightGreen": "#33FF00",
    "brightMagenta": "#CC00FF",
    "brightRed": "#FE0100",
    "brightWhite": "#FFFFFF",
    "brightYellow": "#FEFF00",
    "cursor": "#FFFFFF",
    "cyan": "#00FFFF",
    "foreground": "#FFFFFF",
    "green": "#33FF00",
    "name": "Hyper",
    "magenta": "#CC00FF",
    "red": "#FE0100",
    "selection": "#F81CE5",
    "white": "#D0D0D0",
    "yellow": "#FEFF00",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "shivang",
          "link": "https://github.com/ShivangMathur1"
        }
      ]
    }
  },
  {
    "name": "iceberg-dark",
    "black": "#1e2132",
    "red": "#e27878",
    "green": "#b4be82",
    "yellow": "#e2a478",
    "blue": "#84a0c6",
    "magenta": "#a093c7",
    "cyan": "#89b8c2",
    "white": "#c6c8d1",
    "brightBlack": "#6b7089",
    "brightRed": "#e98989",
    "brightGreen": "#c0ca8e",
    "brightYellow": "#e9b189",
    "brightBlue": "#91acd1",
    "brightMagenta": "#ada0d3",
    "brightCyan": "#95c4ce",
    "brightWhite": "#d2d4de",
    "background": "#161821",
    "foreground": "#c6c8d1",
    "cursor": "#c6c8d1",
    "selection": "#c6c8d1",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "cocopon",
          "link": "https://github.com/cocopon/iceberg.vim"
        },
        {
          "name": "pbnj",
          "link": "https://github.com/pbnj"
        }
      ]
    }
  },
  {
    "name": "iceberg-light",
    "black": "#dcdfe7",
    "red": "#cc517a",
    "green": "#668e3d",
    "yellow": "#c57339",
    "blue": "#2d539e",
    "magenta": "#7759b4",
    "cyan": "#3f83a6",
    "white": "#33374c",
    "brightBlack": "#8389a3",
    "brightRed": "#cc3768",
    "brightGreen": "#598030",
    "brightYellow": "#b6662d",
    "brightBlue": "#22478e",
    "brightMagenta": "#6845ad",
    "brightCyan": "#327698",
    "brightWhite": "#262a3f",
    "background": "#e8e9ec",
    "foreground": "#33374c",
    "cursor": "#33374c",
    "selection": "#33374c",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "cocopon",
          "link": "https://github.com/cocopon/iceberg.vim"
        },
        {
          "name": "pbnj",
          "link": "https://github.com/pbnj"
        }
      ]
    }
  },
  {
    "name": "IC_Green_PPL",
    "black": "#014401",
    "red": "#ff2736",
    "green": "#41a638",
    "yellow": "#76a831",
    "blue": "#2ec3b9",
    "magenta": "#50a096",
    "cyan": "#3ca078",
    "white": "#e6fef2",
    "brightBlack": "#035c03",
    "brightRed": "#b4fa5c",
    "brightGreen": "#aefb86",
    "brightYellow": "#dafa87",
    "brightBlue": "#2efaeb",
    "brightMagenta": "#50fafa",
    "brightCyan": "#3cfac8",
    "brightWhite": "#e0f1dc",
    "background": "#2c2c2c",
    "foreground": "#e0f1dc",
    "cursor": "#47fa6b",
    "selection": "#116b41",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "IC_Orange_PPL",
    "black": "#000000",
    "red": "#c13900",
    "green": "#a4a900",
    "yellow": "#caaf00",
    "blue": "#bd6d00",
    "magenta": "#fc5e00",
    "cyan": "#f79500",
    "white": "#ffc88a",
    "brightBlack": "#6a4f2a",
    "brightRed": "#ff8c68",
    "brightGreen": "#f6ff40",
    "brightYellow": "#ffe36e",
    "brightBlue": "#ffbe55",
    "brightMagenta": "#fc874f",
    "brightCyan": "#c69752",
    "brightWhite": "#fafaff",
    "background": "#262626",
    "foreground": "#ffcb83",
    "cursor": "#fc531d",
    "selection": "#c14020",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "idea",
    "black": "#adadad",
    "red": "#fc5256",
    "green": "#98b61c",
    "yellow": "#ccb444",
    "blue": "#437ee7",
    "magenta": "#9d74b0",
    "cyan": "#248887",
    "white": "#181818",
    "brightBlack": "#ffffff",
    "brightRed": "#fc7072",
    "brightGreen": "#98b61c",
    "brightYellow": "#ffff0b",
    "brightBlue": "#6c9ced",
    "brightMagenta": "#fc7eff",
    "brightCyan": "#248887",
    "brightWhite": "#181818",
    "background": "#202020",
    "foreground": "#adadad",
    "cursor": "#bbbbbb",
    "selection": "#44475a",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "idleToes",
    "black": "#323232",
    "red": "#d25252",
    "green": "#7fe173",
    "yellow": "#ffc66d",
    "blue": "#4099ff",
    "magenta": "#f680ff",
    "cyan": "#bed6ff",
    "white": "#eeeeec",
    "brightBlack": "#535353",
    "brightRed": "#f07070",
    "brightGreen": "#9dff91",
    "brightYellow": "#ffe48b",
    "brightBlue": "#5eb7f7",
    "brightMagenta": "#ff9dff",
    "brightCyan": "#dcf4ff",
    "brightWhite": "#ffffff",
    "background": "#323232",
    "foreground": "#ffffff",
    "cursor": "#d6d6d6",
    "selection": "#5b5b5b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "idleFingers",
          "link": "http://www.idlefingers.co.uk/"
        }
      ]
    }
  },
  {
    "name": "IR_Black",
    "black": "#4f4f4f",
    "red": "#fa6c60",
    "green": "#a8ff60",
    "yellow": "#fffeb7",
    "blue": "#96cafe",
    "magenta": "#fa73fd",
    "cyan": "#c6c5fe",
    "white": "#efedef",
    "brightBlack": "#7b7b7b",
    "brightRed": "#fcb6b0",
    "brightGreen": "#cfffab",
    "brightYellow": "#ffffcc",
    "brightBlue": "#b5dcff",
    "brightMagenta": "#fb9cfe",
    "brightCyan": "#e0e0fe",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#f1f1f1",
    "cursor": "#808080",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "meqif",
          "link": "https://gist.github.com/meqif/1238378"
        }
      ]
    }
  },
  {
    "name": "iTerm2 Dark Background",
    "black": "#000000",
    "red": "#c91b00",
    "green": "#00c200",
    "yellow": "#c7c400",
    "blue": "#0225c7",
    "magenta": "#ca30c7",
    "cyan": "#00c5c7",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#ff6e67",
    "brightGreen": "#5ffa68",
    "brightYellow": "#fffc67",
    "brightBlue": "#6871ff",
    "brightMagenta": "#ff77ff",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#c7c7c7",
    "cursor": "#c7c7c7",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Default",
    "black": "#000000",
    "red": "#c91b00",
    "green": "#00c200",
    "yellow": "#c7c400",
    "blue": "#2225c4",
    "magenta": "#ca30c7",
    "cyan": "#00c5c7",
    "white": "#ffffff",
    "brightBlack": "#686868",
    "brightRed": "#ff6e67",
    "brightGreen": "#5ffa68",
    "brightYellow": "#fffc67",
    "brightBlue": "#6871ff",
    "brightMagenta": "#ff77ff",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#ffffff",
    "cursor": "#e5e5e5",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Light Background",
    "black": "#000000",
    "red": "#c91b00",
    "green": "#00c200",
    "yellow": "#c7c400",
    "blue": "#0225c7",
    "magenta": "#ca30c7",
    "cyan": "#00c5c7",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#ff6e67",
    "brightGreen": "#5ffa68",
    "brightYellow": "#fffc67",
    "brightBlue": "#6871ff",
    "brightMagenta": "#ff77ff",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#c1deff",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Pastel Dark Background",
    "black": "#626262",
    "red": "#ff8373",
    "green": "#b4fb73",
    "yellow": "#fffdc3",
    "blue": "#a5d5fe",
    "magenta": "#ff90fe",
    "cyan": "#d1d1fe",
    "white": "#f1f1f1",
    "brightBlack": "#8f8f8f",
    "brightRed": "#ffc4be",
    "brightGreen": "#d6fcba",
    "brightYellow": "#fffed5",
    "brightBlue": "#c2e3ff",
    "brightMagenta": "#ffb2fe",
    "brightCyan": "#e6e6fe",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#c7c7c7",
    "cursor": "#ffb473",
    "selection": "#454d96",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Smoooooth",
    "black": "#14191e",
    "red": "#b43c2a",
    "green": "#00c200",
    "yellow": "#c7c400",
    "blue": "#2744c7",
    "magenta": "#c040be",
    "cyan": "#00c5c7",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#dd7975",
    "brightGreen": "#58e790",
    "brightYellow": "#ece100",
    "brightBlue": "#a7abf2",
    "brightMagenta": "#e17ee1",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#15191f",
    "foreground": "#dcdcdc",
    "cursor": "#ffffff",
    "selection": "#b3d7ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Solarized Dark",
    "black": "#073642",
    "red": "#dc322f",
    "green": "#859900",
    "yellow": "#b58900",
    "blue": "#268bd2",
    "magenta": "#d33682",
    "cyan": "#2aa198",
    "white": "#eee8d5",
    "brightBlack": "#002b36",
    "brightRed": "#cb4b16",
    "brightGreen": "#586e75",
    "brightYellow": "#657b83",
    "brightBlue": "#839496",
    "brightMagenta": "#6c71c4",
    "brightCyan": "#93a1a1",
    "brightWhite": "#fdf6e3",
    "background": "#002b36",
    "foreground": "#839496",
    "cursor": "#839496",
    "selection": "#073642",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Solarized Light",
    "black": "#073642",
    "red": "#dc322f",
    "green": "#859900",
    "yellow": "#b58900",
    "blue": "#268bd2",
    "magenta": "#d33682",
    "cyan": "#2aa198",
    "white": "#eee8d5",
    "brightBlack": "#002b36",
    "brightRed": "#cb4b16",
    "brightGreen": "#586e75",
    "brightYellow": "#657b83",
    "brightBlue": "#839496",
    "brightMagenta": "#6c71c4",
    "brightCyan": "#93a1a1",
    "brightWhite": "#fdf6e3",
    "background": "#fdf6e3",
    "foreground": "#657b83",
    "cursor": "#657b83",
    "selection": "#eee8d5",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Tango Dark",
    "black": "#000000",
    "red": "#d81e00",
    "green": "#5ea702",
    "yellow": "#cfae00",
    "blue": "#427ab3",
    "magenta": "#89658e",
    "cyan": "#00a7aa",
    "white": "#dbded8",
    "brightBlack": "#686a66",
    "brightRed": "#f54235",
    "brightGreen": "#99e343",
    "brightYellow": "#fdeb61",
    "brightBlue": "#84b0d8",
    "brightMagenta": "#bc94b7",
    "brightCyan": "#37e6e8",
    "brightWhite": "#f1f1f0",
    "background": "#000000",
    "foreground": "#ffffff",
    "cursor": "#ffffff",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "iTerm2 Tango Light",
    "black": "#000000",
    "red": "#d81e00",
    "green": "#5ea702",
    "yellow": "#cfae00",
    "blue": "#427ab3",
    "magenta": "#89658e",
    "cyan": "#00a7aa",
    "white": "#dbded8",
    "brightBlack": "#686a66",
    "brightRed": "#f54235",
    "brightGreen": "#99e343",
    "brightYellow": "#fdeb61",
    "brightBlue": "#84b0d8",
    "brightMagenta": "#bc94b7",
    "brightCyan": "#37e6e8",
    "brightWhite": "#f1f1f0",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#c1deff",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Jackie Brown",
    "black": "#2c1d16",
    "red": "#ef5734",
    "green": "#2baf2b",
    "yellow": "#bebf00",
    "blue": "#246eb2",
    "magenta": "#d05ec1",
    "cyan": "#00acee",
    "white": "#bfbfbf",
    "brightBlack": "#666666",
    "brightRed": "#e50000",
    "brightGreen": "#86a93e",
    "brightYellow": "#e5e500",
    "brightBlue": "#0000ff",
    "brightMagenta": "#e500e5",
    "brightCyan": "#00e5e5",
    "brightWhite": "#e5e5e5",
    "background": "#2c1d16",
    "foreground": "#ffcc2f",
    "cursor": "#23ff18",
    "selection": "#af8d21",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Unkulunkulu",
          "link": "https://github.com/Unkulunkulu"
        }
      ]
    }
  },
  {
    "name": "Japanesque",
    "black": "#343935",
    "red": "#cf3f61",
    "green": "#7bb75b",
    "yellow": "#e9b32a",
    "blue": "#4c9ad4",
    "magenta": "#a57fc4",
    "cyan": "#389aad",
    "white": "#fafaf6",
    "brightBlack": "#595b59",
    "brightRed": "#d18fa6",
    "brightGreen": "#767f2c",
    "brightYellow": "#78592f",
    "brightBlue": "#135979",
    "brightMagenta": "#604291",
    "brightCyan": "#76bbca",
    "brightWhite": "#b2b5ae",
    "background": "#1e1e1e",
    "foreground": "#f7f6ec",
    "cursor": "#edcf4f",
    "selection": "#175877",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "aereal",
          "link": "https://github.com/aereal/dotfiles/blob/master/colors/Japanesque/Japanesque.itermcolors"
        }
      ]
    }
  },
  {
    "name": "Jellybeans",
    "black": "#929292",
    "red": "#e27373",
    "green": "#94b979",
    "yellow": "#ffba7b",
    "blue": "#97bedc",
    "magenta": "#e1c0fa",
    "cyan": "#00988e",
    "white": "#dedede",
    "brightBlack": "#bdbdbd",
    "brightRed": "#ffa1a1",
    "brightGreen": "#bddeab",
    "brightYellow": "#ffdca0",
    "brightBlue": "#b1d8f6",
    "brightMagenta": "#fbdaff",
    "brightCyan": "#1ab2a8",
    "brightWhite": "#ffffff",
    "background": "#121212",
    "foreground": "#dedede",
    "cursor": "#ffa560",
    "selection": "#474e91",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "qtpi",
          "link": "https://github.com/qtpi/Jellybeans.itermcolors"
        }
      ]
    }
  },
  {
    "name": "JetBrains Darcula",
    "black": "#000000",
    "red": "#fa5355",
    "green": "#126e00",
    "yellow": "#c2c300",
    "blue": "#4581eb",
    "magenta": "#fa54ff",
    "cyan": "#33c2c1",
    "white": "#adadad",
    "brightBlack": "#555555",
    "brightRed": "#fb7172",
    "brightGreen": "#67ff4f",
    "brightYellow": "#ffff00",
    "brightBlue": "#6d9df1",
    "brightMagenta": "#fb82ff",
    "brightCyan": "#60d3d1",
    "brightWhite": "#eeeeee",
    "background": "#202020",
    "foreground": "#adadad",
    "cursor": "#ffffff",
    "selection": "#1a3272",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vitstr",
          "link": "https://github.com/vitstr"
        }
      ]
    }
  },
  {
    "name": "jubi",
    "black": "#3b3750",
    "red": "#cf7b98",
    "green": "#90a94b",
    "yellow": "#6ebfc0",
    "blue": "#576ea6",
    "magenta": "#bc4f68",
    "cyan": "#75a7d2",
    "white": "#c3d3de",
    "brightBlack": "#a874ce",
    "brightRed": "#de90ab",
    "brightGreen": "#bcdd61",
    "brightYellow": "#87e9ea",
    "brightBlue": "#8c9fcd",
    "brightMagenta": "#e16c87",
    "brightCyan": "#b7c9ef",
    "brightWhite": "#d5e5f1",
    "background": "#262b33",
    "foreground": "#c3d3de",
    "cursor": "#c3d3de",
    "selection": "#5b5184",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Julia Tretel",
          "link": "https://github.com/jutretel"
        }
      ]
    }
  },
  {
    "name": "Juicy Colors",
    "cursor": "#FFFFFF",
    "selection": "#FFFFFF",
    "background": "#292a24",
    "foreground": "#CCCCCC",
    "black": "#292a24",
    "blue": "#209DE5",
    "cyan": "#00D2FF",
    "green": "#68D644",
    "magenta": "#AF80FF",
    "red": "#FF6249",
    "white": "#CCCCCC",
    "yellow": "#FCC223",
    "brightBlack": "#808080",
    "brightBlue": "#209DE5",
    "brightCyan": "#00D2FF",
    "brightGreen": "#68D644",
    "brightMagenta": "#AF80FF",
    "brightRed": "#FF6249",
    "brightWhite": "#F2F2F2",
    "brightYellow": "#FCC223",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Kanagawa",
    "cursor": "#DCD7BA",
    "selection": "#2A2A37",
    "background": "#1F1F28",
    "foreground": "#DCD7BA",
    "black": "#1F1F28",
    "blue": "#658594",
    "cyan": "#9CABCA",
    "green": "#76946A",
    "magenta": "#957FB8",
    "red": "#E82424",
    "white": "#DCD7BA",
    "yellow": "#FF9E3B",
    "brightBlack": "#2A2A37",
    "brightBlue": "#7FB4CA",
    "brightCyan": "#A3D4D5",
    "brightGreen": "#98BB6C",
    "brightMagenta": "#D27E99",
    "brightRed": "#FF5D62",
    "brightWhite": "#DCD7BA",
    "brightYellow": "#E6C384",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "kanagawabones",
    "black": "#1f1f28",
    "red": "#e46a78",
    "green": "#98bc6d",
    "yellow": "#e5c283",
    "blue": "#7eb3c9",
    "magenta": "#957fb8",
    "cyan": "#7eb3c9",
    "white": "#ddd8bb",
    "brightBlack": "#3c3c51",
    "brightRed": "#ec818c",
    "brightGreen": "#9ec967",
    "brightYellow": "#f1c982",
    "brightBlue": "#7bc2df",
    "brightMagenta": "#a98fd2",
    "brightCyan": "#7bc2df",
    "brightWhite": "#a8a48d",
    "background": "#1f1f28",
    "foreground": "#ddd8bb",
    "cursor": "#e6e0c2",
    "selection": "#49473e",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Kibble",
    "black": "#4d4d4d",
    "red": "#c70031",
    "green": "#29cf13",
    "yellow": "#d8e30e",
    "blue": "#3449d1",
    "magenta": "#8400ff",
    "cyan": "#0798ab",
    "white": "#e2d1e3",
    "brightBlack": "#5a5a5a",
    "brightRed": "#f01578",
    "brightGreen": "#6ce05c",
    "brightYellow": "#f3f79e",
    "brightBlue": "#97a4f7",
    "brightMagenta": "#c495f0",
    "brightCyan": "#68f2e0",
    "brightWhite": "#ffffff",
    "background": "#0e100a",
    "foreground": "#f7f7f7",
    "cursor": "#9fda9c",
    "selection": "#9ba787",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Kolorit",
    "black": "#1d1a1e",
    "red": "#ff5b82",
    "green": "#47d7a1",
    "yellow": "#e8e562",
    "blue": "#5db4ee",
    "magenta": "#da6cda",
    "cyan": "#57e9eb",
    "white": "#ededed",
    "brightBlack": "#1d1a1e",
    "brightRed": "#ff5b82",
    "brightGreen": "#47d7a1",
    "brightYellow": "#e8e562",
    "brightBlue": "#5db4ee",
    "brightMagenta": "#da6cda",
    "brightCyan": "#57e9eb",
    "brightWhite": "#ededed",
    "background": "#1d1a1e",
    "foreground": "#efecec",
    "cursor": "#c7c7c7",
    "selection": "#e1925c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "thomaspaulmann",
          "link": "https://github.com/thomaspaulmann"
        }
      ]
    }
  },
  {
    "name": "Konsolas",
    "black": "#000000",
    "red": "#aa1717",
    "green": "#18b218",
    "yellow": "#ebae1f",
    "blue": "#2323a5",
    "magenta": "#ad1edc",
    "cyan": "#42b0c8",
    "white": "#c8c1c1",
    "brightBlack": "#7b716e",
    "brightRed": "#ff4141",
    "brightGreen": "#5fff5f",
    "brightYellow": "#ffff55",
    "brightBlue": "#4b4bff",
    "brightMagenta": "#ff54ff",
    "brightCyan": "#69ffff",
    "brightWhite": "#ffffff",
    "background": "#060606",
    "foreground": "#c8c1c1",
    "cursor": "#c8c1c1",
    "selection": "#060606",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Lab Fox",
    "black": "#2e2e2e",
    "red": "#fc6d26",
    "green": "#3eb383",
    "yellow": "#fca121",
    "blue": "#db3b21",
    "magenta": "#380d75",
    "cyan": "#6e49cb",
    "white": "#ffffff",
    "brightBlack": "#464646",
    "brightRed": "#ff6517",
    "brightGreen": "#53eaa8",
    "brightYellow": "#fca013",
    "brightBlue": "#db501f",
    "brightMagenta": "#441090",
    "brightCyan": "#7d53e7",
    "brightWhite": "#ffffff",
    "background": "#2e2e2e",
    "foreground": "#ffffff",
    "cursor": "#7f7f7f",
    "selection": "#cb392e",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "theatlasroom",
          "link": "https://github.com/theatlasroom"
        },
        {
          "name": "Gitlab design system",
          "link": "https://design.gitlab.com"
        }
      ]
    }
  },
  {
    "name": "Laser",
    "black": "#626262",
    "red": "#ff8373",
    "green": "#b4fb73",
    "yellow": "#09b4bd",
    "blue": "#fed300",
    "magenta": "#ff90fe",
    "cyan": "#d1d1fe",
    "white": "#f1f1f1",
    "brightBlack": "#8f8f8f",
    "brightRed": "#ffc4be",
    "brightGreen": "#d6fcba",
    "brightYellow": "#fffed5",
    "brightBlue": "#f92883",
    "brightMagenta": "#ffb2fe",
    "brightCyan": "#e6e7fe",
    "brightWhite": "#ffffff",
    "background": "#030d18",
    "foreground": "#f106e3",
    "cursor": "#00ff9c",
    "selection": "#2e206a",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ReagentX",
          "link": "https://github.com/ReagentX"
        }
      ]
    }
  },
  {
    "name": "Later This Evening",
    "black": "#2b2b2b",
    "red": "#d45a60",
    "green": "#afba67",
    "yellow": "#e5d289",
    "blue": "#a0bad6",
    "magenta": "#c092d6",
    "cyan": "#91bfb7",
    "white": "#3c3d3d",
    "brightBlack": "#454747",
    "brightRed": "#d3232f",
    "brightGreen": "#aabb39",
    "brightYellow": "#e5be39",
    "brightBlue": "#6699d6",
    "brightMagenta": "#ab53d6",
    "brightCyan": "#5fc0ae",
    "brightWhite": "#c1c2c2",
    "background": "#222222",
    "foreground": "#959595",
    "cursor": "#424242",
    "selection": "#424242",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vilhalmer",
          "link": "https://github.com/vilhalmer/System/tree/master/terminal-themes"
        }
      ]
    }
  },
  {
    "name": "Lavandula",
    "black": "#230046",
    "red": "#7d1625",
    "green": "#337e6f",
    "yellow": "#7f6f49",
    "blue": "#4f4a7f",
    "magenta": "#5a3f7f",
    "cyan": "#58777f",
    "white": "#736e7d",
    "brightBlack": "#372d46",
    "brightRed": "#e05167",
    "brightGreen": "#52e0c4",
    "brightYellow": "#e0c386",
    "brightBlue": "#8e87e0",
    "brightMagenta": "#a776e0",
    "brightCyan": "#9ad4e0",
    "brightWhite": "#8c91fa",
    "background": "#050014",
    "foreground": "#736e7d",
    "cursor": "#8c91fa",
    "selection": "#37323c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "LiquidCarbon",
    "black": "#000000",
    "red": "#ff3030",
    "green": "#559a70",
    "yellow": "#ccac00",
    "blue": "#0099cc",
    "magenta": "#cc69c8",
    "cyan": "#7ac4cc",
    "white": "#bccccc",
    "brightBlack": "#000000",
    "brightRed": "#ff3030",
    "brightGreen": "#559a70",
    "brightYellow": "#ccac00",
    "brightBlue": "#0099cc",
    "brightMagenta": "#cc69c8",
    "brightCyan": "#7ac4cc",
    "brightWhite": "#bccccc",
    "background": "#303030",
    "foreground": "#afc2c2",
    "cursor": "#ffffff",
    "selection": "#7dbeff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "markcho",
          "link": "https://github.com/markcho/iTerm2_LiquidCarbon"
        }
      ]
    }
  },
  {
    "name": "LiquidCarbonTransparent",
    "black": "#000000",
    "red": "#ff3030",
    "green": "#559a70",
    "yellow": "#ccac00",
    "blue": "#0099cc",
    "magenta": "#cc69c8",
    "cyan": "#7ac4cc",
    "white": "#bccccc",
    "brightBlack": "#000000",
    "brightRed": "#ff3030",
    "brightGreen": "#559a70",
    "brightYellow": "#ccac00",
    "brightBlue": "#0099cc",
    "brightMagenta": "#cc69c8",
    "brightCyan": "#7ac4cc",
    "brightWhite": "#bccccc",
    "background": "#000000",
    "foreground": "#afc2c2",
    "cursor": "#ffffff",
    "selection": "#7dbeff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "markcho",
          "link": "https://github.com/markcho/iTerm2_LiquidCarbon"
        }
      ]
    }
  },
  {
    "name": "LiquidCarbonTransparentInverse",
    "black": "#bccccd",
    "red": "#ff3030",
    "green": "#559a70",
    "yellow": "#ccac00",
    "blue": "#0099cc",
    "magenta": "#cc69c8",
    "cyan": "#7ac4cc",
    "white": "#000000",
    "brightBlack": "#ffffff",
    "brightRed": "#ff3030",
    "brightGreen": "#559a70",
    "brightYellow": "#ccac00",
    "brightBlue": "#0099cc",
    "brightMagenta": "#cc69c8",
    "brightCyan": "#7ac4cc",
    "brightWhite": "#000000",
    "background": "#000000",
    "foreground": "#afc2c2",
    "cursor": "#ffffff",
    "selection": "#7dbeff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "markcho",
          "link": "https://github.com/markcho/iTerm2_LiquidCarbon"
        }
      ]
    }
  },
  {
    "name": "lovelace",
    "black": "#282a36",
    "red": "#f37f97",
    "green": "#5adecd",
    "yellow": "#f2a272",
    "blue": "#8897f4",
    "magenta": "#c574dd",
    "cyan": "#79e6f3",
    "white": "#fdfdfd",
    "brightBlack": "#414458",
    "brightRed": "#ff4971",
    "brightGreen": "#18e3c8",
    "brightYellow": "#ff8037",
    "brightBlue": "#556fff",
    "brightMagenta": "#b043d1",
    "brightCyan": "#3fdcee",
    "brightWhite": "#bebec1",
    "background": "#1d1f28",
    "foreground": "#fdfdfd",
    "cursor": "#c574dd",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "nalanbar",
          "link": "https://github.com/nalanbar"
        },
        {
          "name": "elenapan",
          "link": "https://github.com/elenapan"
        }
      ]
    }
  },
  {
    "name": "Man Page",
    "black": "#000000",
    "red": "#cc0000",
    "green": "#00a600",
    "yellow": "#999900",
    "blue": "#0000b2",
    "magenta": "#b200b2",
    "cyan": "#00a6b2",
    "white": "#cccccc",
    "brightBlack": "#666666",
    "brightRed": "#e50000",
    "brightGreen": "#00d900",
    "brightYellow": "#e5e500",
    "brightBlue": "#0000ff",
    "brightMagenta": "#e500e5",
    "brightCyan": "#00e5e5",
    "brightWhite": "#e5e5e5",
    "background": "#fef49c",
    "foreground": "#000000",
    "cursor": "#7f7f7f",
    "selection": "#a4c9cd",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Mariana",
    "black": "#000000",
    "red": "#ec5f66",
    "green": "#99c794",
    "yellow": "#f9ae58",
    "blue": "#6699cc",
    "magenta": "#c695c6",
    "cyan": "#5fb4b4",
    "white": "#f7f7f7",
    "brightBlack": "#333333",
    "brightRed": "#f97b58",
    "brightGreen": "#acd1a8",
    "brightYellow": "#fac761",
    "brightBlue": "#85add6",
    "brightMagenta": "#d8b6d8",
    "brightCyan": "#82c4c4",
    "brightWhite": "#ffffff",
    "background": "#343d46",
    "foreground": "#d8dee9",
    "cursor": "#fcbb6a",
    "selection": "#4e5a65",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Material",
    "black": "#212121",
    "red": "#b7141f",
    "green": "#457b24",
    "yellow": "#f6981e",
    "blue": "#134eb2",
    "magenta": "#560088",
    "cyan": "#0e717c",
    "white": "#efefef",
    "brightBlack": "#424242",
    "brightRed": "#e83b3f",
    "brightGreen": "#7aba3a",
    "brightYellow": "#ffea2e",
    "brightBlue": "#54a4f3",
    "brightMagenta": "#aa4dbc",
    "brightCyan": "#26bbd1",
    "brightWhite": "#d9d9d9",
    "background": "#eaeaea",
    "foreground": "#232322",
    "cursor": "#16afca",
    "selection": "#c2c2c2",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "stoeffel",
          "link": "https://github.com/stoeffel/material-iterm"
        }
      ]
    }
  },
  {
    "name": "MaterialDark",
    "black": "#212121",
    "red": "#b7141f",
    "green": "#457b24",
    "yellow": "#f6981e",
    "blue": "#134eb2",
    "magenta": "#560088",
    "cyan": "#0e717c",
    "white": "#efefef",
    "brightBlack": "#424242",
    "brightRed": "#e83b3f",
    "brightGreen": "#7aba3a",
    "brightYellow": "#ffea2e",
    "brightBlue": "#54a4f3",
    "brightMagenta": "#aa4dbc",
    "brightCyan": "#26bbd1",
    "brightWhite": "#d9d9d9",
    "background": "#232322",
    "foreground": "#e5e5e5",
    "cursor": "#16afca",
    "selection": "#dfdfdf",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "stoeffel",
          "link": "https://github.com/stoeffel/material-iterm"
        }
      ]
    }
  },
  {
    "name": "MaterialDarker",
    "black": "#000000",
    "red": "#ff5370",
    "green": "#c3e88d",
    "yellow": "#ffcb6b",
    "blue": "#82aaff",
    "magenta": "#c792ea",
    "cyan": "#89ddff",
    "white": "#ffffff",
    "brightBlack": "#545454",
    "brightRed": "#ff5370",
    "brightGreen": "#c3e88d",
    "brightYellow": "#ffcb6b",
    "brightBlue": "#82aaff",
    "brightMagenta": "#c792ea",
    "brightCyan": "#89ddff",
    "brightWhite": "#ffffff",
    "background": "#212121",
    "foreground": "#eeffff",
    "cursor": "#ffffff",
    "selection": "#eeffff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jos3s",
          "link": "https://github.com/jos3s"
        }
      ]
    }
  },
  {
    "name": "MaterialDesignColors",
    "black": "#435b67",
    "red": "#fc3841",
    "green": "#5cf19e",
    "yellow": "#fed032",
    "blue": "#37b6ff",
    "magenta": "#fc226e",
    "cyan": "#59ffd1",
    "white": "#ffffff",
    "brightBlack": "#a1b0b8",
    "brightRed": "#fc746d",
    "brightGreen": "#adf7be",
    "brightYellow": "#fee16c",
    "brightBlue": "#70cfff",
    "brightMagenta": "#fc669b",
    "brightCyan": "#9affe6",
    "brightWhite": "#ffffff",
    "background": "#1d262a",
    "foreground": "#e7ebed",
    "cursor": "#eaeaea",
    "selection": "#4e6a78",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "MaterialOcean",
    "black": "#546e7a",
    "red": "#ff5370",
    "green": "#c3e88d",
    "yellow": "#ffcb6b",
    "blue": "#82aaff",
    "magenta": "#c792ea",
    "cyan": "#89ddff",
    "white": "#ffffff",
    "brightBlack": "#546e7a",
    "brightRed": "#ff5370",
    "brightGreen": "#c3e88d",
    "brightYellow": "#ffcb6b",
    "brightBlue": "#82aaff",
    "brightMagenta": "#c792ea",
    "brightCyan": "#89ddff",
    "brightWhite": "#ffffff",
    "background": "#0f111a",
    "foreground": "#8f93a2",
    "cursor": "#ffcc00",
    "selection": "#1f2233",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "kaicataldo",
          "link": "https://github.com/kaicataldo/material.vim/blob/master/terminal-colors/iterm2/material-ocean.itermcolors"
        },
        {
          "name": "fr3fou",
          "link": "https://github.com/fr3fou"
        }
      ]
    }
  },
  {
    "name": "Mathias",
    "black": "#000000",
    "red": "#e52222",
    "green": "#a6e32d",
    "yellow": "#fc951e",
    "blue": "#c48dff",
    "magenta": "#fa2573",
    "cyan": "#67d9f0",
    "white": "#f2f2f2",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#bbbbbb",
    "cursor": "#bbbbbb",
    "selection": "#555555",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "mathiasbynens",
          "link": "https://github.com/mathiasbynens/dotfiles"
        }
      ]
    }
  },
  {
    "name": "matrix",
    "black": "#0f191c",
    "red": "#23755a",
    "green": "#82d967",
    "yellow": "#ffd700",
    "blue": "#3f5242",
    "magenta": "#409931",
    "cyan": "#50b45a",
    "white": "#507350",
    "brightBlack": "#688060",
    "brightRed": "#2fc079",
    "brightGreen": "#90d762",
    "brightYellow": "#faff00",
    "brightBlue": "#4f7e7e",
    "brightMagenta": "#11ff25",
    "brightCyan": "#c1ff8a",
    "brightWhite": "#678c61",
    "background": "#0f191c",
    "foreground": "#426644",
    "cursor": "#384545",
    "selection": "#18282e",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Medallion",
    "black": "#000000",
    "red": "#b64c00",
    "green": "#7c8b16",
    "yellow": "#d3bd26",
    "blue": "#616bb0",
    "magenta": "#8c5a90",
    "cyan": "#916c25",
    "white": "#cac29a",
    "brightBlack": "#5e5219",
    "brightRed": "#ff9149",
    "brightGreen": "#b2ca3b",
    "brightYellow": "#ffe54a",
    "brightBlue": "#acb8ff",
    "brightMagenta": "#ffa0ff",
    "brightCyan": "#ffbc51",
    "brightWhite": "#fed698",
    "background": "#1d1908",
    "foreground": "#cac296",
    "cursor": "#d3ba30",
    "selection": "#626dac",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "midnight-in-mojave",
    "black": "#1e1e1e",
    "red": "#ff453a",
    "green": "#32d74b",
    "yellow": "#ffd60a",
    "blue": "#0a84ff",
    "magenta": "#bf5af2",
    "cyan": "#5ac8fa",
    "white": "#ffffff",
    "brightBlack": "#1e1e1e",
    "brightRed": "#ff453a",
    "brightGreen": "#32d74b",
    "brightYellow": "#ffd60a",
    "brightBlue": "#0a84ff",
    "brightMagenta": "#bf5af2",
    "brightCyan": "#5ac8fa",
    "brightWhite": "#ffffff",
    "background": "#1e1e1e",
    "foreground": "#ffffff",
    "cursor": "#32d74b",
    "selection": "#4a504d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "OberstKrueger",
          "link": "https://github.com/oberstkrueger"
        },
        {
          "name": "Human Interface Guidelines",
          "link": "https://developer.apple.com/design/human-interface-guidelines/macos/overview/themes/"
        }
      ]
    }
  },
  {
    "name": "Mirage",
    "black": "#011627",
    "red": "#ff9999",
    "green": "#85cc95",
    "yellow": "#ffd700",
    "blue": "#7fb5ff",
    "magenta": "#ddb3ff",
    "cyan": "#21c7a8",
    "white": "#ffffff",
    "brightBlack": "#575656",
    "brightRed": "#ff9999",
    "brightGreen": "#85cc95",
    "brightYellow": "#ffd700",
    "brightBlue": "#7fb5ff",
    "brightMagenta": "#ddb3ff",
    "brightCyan": "#85cc95",
    "brightWhite": "#ffffff",
    "background": "#1b2738",
    "foreground": "#a6b2c0",
    "cursor": "#ddb3ff",
    "selection": "#273951",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Tristan Remy",
          "link": "https://github.com/tristanremy/mirage"
        },
        {
          "name": "Gomah",
          "link": "https://github.com/Gomah/mirage-iterm"
        }
      ]
    }
  },
  {
    "name": "Misterioso",
    "black": "#000000",
    "red": "#ff4242",
    "green": "#74af68",
    "yellow": "#ffad29",
    "blue": "#338f86",
    "magenta": "#9414e6",
    "cyan": "#23d7d7",
    "white": "#e1e1e0",
    "brightBlack": "#555555",
    "brightRed": "#ff3242",
    "brightGreen": "#74cd68",
    "brightYellow": "#ffb929",
    "brightBlue": "#23d7d7",
    "brightMagenta": "#ff37ff",
    "brightCyan": "#00ede1",
    "brightWhite": "#ffffff",
    "background": "#2d3743",
    "foreground": "#e1e1e0",
    "cursor": "#000000",
    "selection": "#2d37ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "flooose",
          "link": "https://github.com/flooose/misterioso-iterm2"
        }
      ]
    }
  },
  {
    "name": "Molokai",
    "black": "#121212",
    "red": "#fa2573",
    "green": "#98e123",
    "yellow": "#dfd460",
    "blue": "#1080d0",
    "magenta": "#8700ff",
    "cyan": "#43a8d0",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#f6669d",
    "brightGreen": "#b1e05f",
    "brightYellow": "#fff26d",
    "brightBlue": "#00afff",
    "brightMagenta": "#af87ff",
    "brightCyan": "#51ceff",
    "brightWhite": "#ffffff",
    "background": "#121212",
    "foreground": "#bbbbbb",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "tomasr",
          "link": "https://github.com/tomasr/molokai"
        }
      ]
    }
  },
  {
    "name": "MonaLisa",
    "black": "#351b0e",
    "red": "#9b291c",
    "green": "#636232",
    "yellow": "#c36e28",
    "blue": "#515c5d",
    "magenta": "#9b1d29",
    "cyan": "#588056",
    "white": "#f7d75c",
    "brightBlack": "#874228",
    "brightRed": "#ff4331",
    "brightGreen": "#b4b264",
    "brightYellow": "#ff9566",
    "brightBlue": "#9eb2b4",
    "brightMagenta": "#ff5b6a",
    "brightCyan": "#8acd8f",
    "brightWhite": "#ffe598",
    "background": "#120b0d",
    "foreground": "#f7d66a",
    "cursor": "#c46c32",
    "selection": "#f7d66a",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Monokai Cmder",
    "cursor": "#ffffff",
    "selection": "#cccc81",
    "background": "#272822",
    "foreground": "#cacaca",
    "black": "#272822",
    "red": "#a70334",
    "green": "#74aa04",
    "yellow": "#b6b649",
    "blue": "#01549e",
    "magenta": "#89569c",
    "cyan": "#1a83a6",
    "white": "#cacaca",
    "brightBlack": "#7c7c7c",
    "brightRed": "#f3044b",
    "brightGreen": "#8dd006",
    "brightYellow": "#cccc81",
    "brightBlue": "#0383f5",
    "brightMagenta": "#a87db8",
    "brightCyan": "#58c2e5",
    "brightWhite": "#ffffff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vdurante",
          "link": "https://github.com/vdurante/windows-terminal-monokai-cmder"
        }
      ]
    }
  },
  {
    "name": "Monokai Pro",
    "background": "#403e41",
    "black": "#403e41",
    "blue": "#fc9867",
    "brightBlack": "#727072",
    "brightBlue": "#fc9867",
    "brightCyan": "#78dce8",
    "brightGreen": "#a9dc76",
    "brightMagenta": "#ab9df2",
    "brightRed": "#ff6188",
    "brightWhite": "#fcfcfa",
    "brightYellow": "#ffd866",
    "cursor": "#fcfcfa",
    "cyan": "#78dce8",
    "foreground": "#fcfcfa",
    "green": "#a9dc76",
    "magenta": "#ab9df2",
    "red": "#ff6188",
    "selection": "#fcfcfa",
    "white": "#fcfcfa",
    "yellow": "#ffd866",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "monokai",
          "link": "https://monokai.pro"
        }
      ]
    }
  },
  {
    "name": "Monokai Pro (Filter Octagon)",
    "black": "#000000",
    "red": "#d81e00",
    "green": "#5ea702",
    "yellow": "#cfae00",
    "blue": "#427ab3",
    "magenta": "#89658e",
    "cyan": "#00a7aa",
    "white": "#dbded8",
    "brightBlack": "#686a66",
    "brightRed": "#f54235",
    "brightGreen": "#99e343",
    "brightYellow": "#fdeb61",
    "brightBlue": "#84b0d8",
    "brightMagenta": "#bc94b7",
    "brightCyan": "#37e6e8",
    "brightWhite": "#f1f1f0",
    "background": "#282a3a",
    "foreground": "#eaf2f1",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "monokai",
          "link": "https://monokai.pro"
        }
      ]
    }
  },
  {
    "name": "Monokai Pro (Filter Ristretto)",
    "background": "#2C2525",
    "black": "#403838",
    "blue": "#F38D70",
    "brightBlack": "#72696A",
    "brightBlue": "#F38D70",
    "brightCyan": "#85DACC",
    "brightGreen": "#ADDA78",
    "brightMagenta": "#A8A9EB",
    "brightRed": "#FD6883",
    "brightWhite": "#FFF1F3",
    "brightYellow": "#F9CC6C",
    "cursor": "#FFF1F3",
    "cyan": "#85DACC",
    "foreground": "#FFF1F3",
    "green": "#ADDA78",
    "magenta": "#A8A9EB",
    "red": "#FD6883",
    "selection": "#C3B7B8",
    "white": "#FFF1F3",
    "yellow": "#F9CC6C",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Monokai Remastered",
    "black": "#1a1a1a",
    "red": "#f4005f",
    "green": "#98e024",
    "yellow": "#fd971f",
    "blue": "#9d65ff",
    "magenta": "#f4005f",
    "cyan": "#58d1eb",
    "white": "#c4c5b5",
    "brightBlack": "#625e4c",
    "brightRed": "#f4005f",
    "brightGreen": "#98e024",
    "brightYellow": "#e0d561",
    "brightBlue": "#9d65ff",
    "brightMagenta": "#f4005f",
    "brightCyan": "#58d1eb",
    "brightWhite": "#f6f6ef",
    "background": "#0c0c0c",
    "foreground": "#d9d9d9",
    "cursor": "#fc971f",
    "selection": "#343434",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Monokai Soda",
    "black": "#1a1a1a",
    "red": "#f4005f",
    "green": "#98e024",
    "yellow": "#fa8419",
    "blue": "#9d65ff",
    "magenta": "#f4005f",
    "cyan": "#58d1eb",
    "white": "#c4c5b5",
    "brightBlack": "#625e4c",
    "brightRed": "#f4005f",
    "brightGreen": "#98e024",
    "brightYellow": "#e0d561",
    "brightBlue": "#9d65ff",
    "brightMagenta": "#f4005f",
    "brightCyan": "#58d1eb",
    "brightWhite": "#f6f6ef",
    "background": "#1a1a1a",
    "foreground": "#c4c5b5",
    "cursor": "#f6f7ec",
    "selection": "#343434",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "deepsweet",
          "link": "https://github.com/deepsweet/Monokai-Soda-iTerm"
        }
      ]
    }
  },
  {
    "name": "Monokai Vivid",
    "black": "#121212",
    "red": "#fa2934",
    "green": "#98e123",
    "yellow": "#fff30a",
    "blue": "#0443ff",
    "magenta": "#f800f8",
    "cyan": "#01b6ed",
    "white": "#ffffff",
    "brightBlack": "#838383",
    "brightRed": "#f6669d",
    "brightGreen": "#b1e05f",
    "brightYellow": "#fff26d",
    "brightBlue": "#0443ff",
    "brightMagenta": "#f200f6",
    "brightCyan": "#51ceff",
    "brightWhite": "#ffffff",
    "background": "#121212",
    "foreground": "#f9f9f9",
    "cursor": "#fb0007",
    "selection": "#ffffff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vitalymak",
          "link": "https://github.com/vitalymak/iTerm2-Color-Schemes"
        }
      ]
    }
  },
  {
    "name": "Moonlight II",
    "black": "#191a2a",
    "red": "#ff757f",
    "green": "#c3e88d",
    "yellow": "#ffc777",
    "blue": "#82aaff",
    "magenta": "#c099ff",
    "cyan": "#86e1fc",
    "white": "#c8d3f5",
    "brightBlack": "#828bb8",
    "brightRed": "#ff757f",
    "brightGreen": "#c3e88d",
    "brightYellow": "#ffc777",
    "brightBlue": "#82aaff",
    "brightMagenta": "#c099ff",
    "brightCyan": "#86e1fc",
    "brightWhite": "#c8d3f5",
    "background": "#222436",
    "foreground": "#c8d3f5",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "atomiks",
          "link": "https://github.com/atomiks"
        }
      ]
    }
  },
  {
    "name": "N0tch2k",
    "black": "#383838",
    "red": "#a95551",
    "green": "#666666",
    "yellow": "#a98051",
    "blue": "#657d3e",
    "magenta": "#767676",
    "cyan": "#c9c9c9",
    "white": "#d0b8a3",
    "brightBlack": "#474747",
    "brightRed": "#a97775",
    "brightGreen": "#8c8c8c",
    "brightYellow": "#a99175",
    "brightBlue": "#98bd5e",
    "brightMagenta": "#a3a3a3",
    "brightCyan": "#dcdcdc",
    "brightWhite": "#d8c8bb",
    "background": "#222222",
    "foreground": "#a0a0a0",
    "cursor": "#aa9175",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "baskerville",
          "link": "https://github.com/baskerville/iTerm-2-Color-Themes"
        }
      ]
    }
  },
  {
    "name": "neobones_dark",
    "black": "#0f191f",
    "red": "#de6e7c",
    "green": "#90ff6b",
    "yellow": "#b77e64",
    "blue": "#8190d4",
    "magenta": "#b279a7",
    "cyan": "#66a5ad",
    "white": "#c6d5cf",
    "brightBlack": "#263945",
    "brightRed": "#e8838f",
    "brightGreen": "#a0ff85",
    "brightYellow": "#d68c67",
    "brightBlue": "#92a0e2",
    "brightMagenta": "#cf86c1",
    "brightCyan": "#65b8c1",
    "brightWhite": "#98a39e",
    "background": "#0f191f",
    "foreground": "#c6d5cf",
    "cursor": "#ceddd7",
    "selection": "#3a3e3d",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "neobones_light",
    "black": "#e5ede6",
    "red": "#a8334c",
    "green": "#567a30",
    "yellow": "#944927",
    "blue": "#286486",
    "magenta": "#88507d",
    "cyan": "#3b8992",
    "white": "#202e18",
    "brightBlack": "#b3c6b6",
    "brightRed": "#94253e",
    "brightGreen": "#3f5a22",
    "brightYellow": "#803d1c",
    "brightBlue": "#1d5573",
    "brightMagenta": "#7b3b70",
    "brightCyan": "#2b747c",
    "brightWhite": "#415934",
    "background": "#e5ede6",
    "foreground": "#202e18",
    "cursor": "#202e18",
    "selection": "#ade48c",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Neon",
    "black": "#000000",
    "red": "#ff3045",
    "green": "#5ffa74",
    "yellow": "#fffc7e",
    "blue": "#0208cb",
    "magenta": "#f924e7",
    "cyan": "#00fffc",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#ff5a5a",
    "brightGreen": "#75ff88",
    "brightYellow": "#fffd96",
    "brightBlue": "#3c40cb",
    "brightMagenta": "#f15be5",
    "brightCyan": "#88fffe",
    "brightWhite": "#ffffff",
    "background": "#14161a",
    "foreground": "#00fffc",
    "cursor": "#c7c7c7",
    "selection": "#0013ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Neopolitan",
    "black": "#000000",
    "red": "#800000",
    "green": "#61ce3c",
    "yellow": "#fbde2d",
    "blue": "#253b76",
    "magenta": "#ff0080",
    "cyan": "#8da6ce",
    "white": "#f8f8f8",
    "brightBlack": "#000000",
    "brightRed": "#800000",
    "brightGreen": "#61ce3c",
    "brightYellow": "#fbde2d",
    "brightBlue": "#253b76",
    "brightMagenta": "#ff0080",
    "brightCyan": "#8da6ce",
    "brightWhite": "#f8f8f8",
    "background": "#271f19",
    "foreground": "#ffffff",
    "cursor": "#ffffff",
    "selection": "#253b76",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "daytonn",
          "link": "https://github.com/daytonn/iTerm2-Color-Schemes"
        }
      ]
    }
  },
  {
    "name": "Neutron",
    "black": "#23252b",
    "red": "#b54036",
    "green": "#5ab977",
    "yellow": "#deb566",
    "blue": "#6a7c93",
    "magenta": "#a4799d",
    "cyan": "#3f94a8",
    "white": "#e6e8ef",
    "brightBlack": "#23252b",
    "brightRed": "#b54036",
    "brightGreen": "#5ab977",
    "brightYellow": "#deb566",
    "brightBlue": "#6a7c93",
    "brightMagenta": "#a4799d",
    "brightCyan": "#3f94a8",
    "brightWhite": "#ebedf2",
    "background": "#1c1e22",
    "foreground": "#e6e8ef",
    "cursor": "#f6f7ec",
    "selection": "#2f363e",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Ch4s3",
          "link": "https://github.com/Ch4s3/iTerm2-Neutron"
        }
      ]
    }
  },
  {
    "name": "Night Owlish Light",
    "black": "#011627",
    "red": "#d3423e",
    "green": "#2aa298",
    "yellow": "#daaa01",
    "blue": "#4876d6",
    "magenta": "#403f53",
    "cyan": "#08916a",
    "white": "#7a8181",
    "brightBlack": "#7a8181",
    "brightRed": "#f76e6e",
    "brightGreen": "#49d0c5",
    "brightYellow": "#dac26b",
    "brightBlue": "#5ca7e4",
    "brightMagenta": "#697098",
    "brightCyan": "#00c990",
    "brightWhite": "#989fb1",
    "background": "#ffffff",
    "foreground": "#403f53",
    "cursor": "#403f53",
    "selection": "#f2f2f2",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "praveenpuglia",
          "link": "https://github.com/praveenpuglia"
        },
        {
          "name": "sdras",
          "link": "https://github.com/sdras"
        }
      ]
    }
  },
  {
    "name": "NightLion v1",
    "black": "#4c4c4c",
    "red": "#bb0000",
    "green": "#5fde8f",
    "yellow": "#f3f167",
    "blue": "#276bd8",
    "magenta": "#bb00bb",
    "cyan": "#00dadf",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#bbbbbb",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Curvve Media",
          "link": "http://www.curvve.com/blog/category/themes/"
        }
      ]
    }
  },
  {
    "name": "NightLion v2",
    "black": "#4c4c4c",
    "red": "#bb0000",
    "green": "#04f623",
    "yellow": "#f3f167",
    "blue": "#64d0f0",
    "magenta": "#ce6fdb",
    "cyan": "#00dadf",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#7df71d",
    "brightYellow": "#ffff55",
    "brightBlue": "#62cbe8",
    "brightMagenta": "#ff9bf5",
    "brightCyan": "#00ccd8",
    "brightWhite": "#ffffff",
    "background": "#171717",
    "foreground": "#bbbbbb",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Curvve Media",
          "link": "http://www.curvve.com/blog/category/themes/"
        }
      ]
    }
  },
  {
    "name": "niji",
    "black": "#333333",
    "red": "#d23e08",
    "green": "#54ca74",
    "yellow": "#fff700",
    "blue": "#2ab9ff",
    "magenta": "#ff50da",
    "cyan": "#1ef9f5",
    "white": "#ddd0c4",
    "brightBlack": "#515151",
    "brightRed": "#ffb7b7",
    "brightGreen": "#c1ffae",
    "brightYellow": "#fcffb8",
    "brightBlue": "#8efff3",
    "brightMagenta": "#ffa2ed",
    "brightCyan": "#bcffc7",
    "brightWhite": "#ffffff",
    "background": "#141515",
    "foreground": "#ffffff",
    "cursor": "#ffc663",
    "selection": "#515151",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Nocturnal Winter",
    "black": "#4d4d4d",
    "red": "#f12d52",
    "green": "#09cd7e",
    "yellow": "#f5f17a",
    "blue": "#3182e0",
    "magenta": "#ff2b6d",
    "cyan": "#09c87a",
    "white": "#fcfcfc",
    "brightBlack": "#808080",
    "brightRed": "#f16d86",
    "brightGreen": "#0ae78d",
    "brightYellow": "#fffc67",
    "brightBlue": "#6096ff",
    "brightMagenta": "#ff78a2",
    "brightCyan": "#0ae78d",
    "brightWhite": "#ffffff",
    "background": "#0d0d17",
    "foreground": "#e6e5e5",
    "cursor": "#e6e5e5",
    "selection": "#adbdd0",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Shriram Balaji",
          "link": "https://github.com/Shriram-Balaji"
        }
      ]
    }
  },
  {
    "name": "nord",
    "black": "#3b4252",
    "red": "#bf616a",
    "green": "#a3be8c",
    "yellow": "#ebcb8b",
    "blue": "#81a1c1",
    "magenta": "#b48ead",
    "cyan": "#88c0d0",
    "white": "#e5e9f0",
    "brightBlack": "#4c566a",
    "brightRed": "#bf616a",
    "brightGreen": "#a3be8c",
    "brightYellow": "#ebcb8b",
    "brightBlue": "#81a1c1",
    "brightMagenta": "#b48ead",
    "brightCyan": "#8fbcbb",
    "brightWhite": "#eceff4",
    "background": "#2e3440",
    "foreground": "#d8dee9",
    "cursor": "#eceff4",
    "selection": "#eceff4",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Teraskull",
          "link": "https://github.com/Teraskull"
        }
      ]
    }
  },
  {
    "name": "nord-light",
    "black": "#3b4252",
    "red": "#bf616a",
    "green": "#a3be8c",
    "yellow": "#ebcb8b",
    "blue": "#81a1c1",
    "magenta": "#b48ead",
    "cyan": "#88c0d0",
    "white": "#d8dee9",
    "brightBlack": "#4c566a",
    "brightRed": "#bf616a",
    "brightGreen": "#a3be8c",
    "brightYellow": "#ebcb8b",
    "brightBlue": "#81a1c1",
    "brightMagenta": "#b48ead",
    "brightCyan": "#8fbcbb",
    "brightWhite": "#eceff4",
    "background": "#e5e9f0",
    "foreground": "#414858",
    "cursor": "#88c0d0",
    "selection": "#d8dee9",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Novel",
    "black": "#000000",
    "red": "#cc0000",
    "green": "#009600",
    "yellow": "#d06b00",
    "blue": "#0000cc",
    "magenta": "#cc00cc",
    "cyan": "#0087cc",
    "white": "#cccccc",
    "brightBlack": "#808080",
    "brightRed": "#cc0000",
    "brightGreen": "#009600",
    "brightYellow": "#d06b00",
    "brightBlue": "#0000cc",
    "brightMagenta": "#cc00cc",
    "brightCyan": "#0087cc",
    "brightWhite": "#ffffff",
    "background": "#dfdbc3",
    "foreground": "#3b2322",
    "cursor": "#73635a",
    "selection": "#a4a390",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Obsidian",
    "black": "#000000",
    "red": "#a60001",
    "green": "#00bb00",
    "yellow": "#fecd22",
    "blue": "#3a9bdb",
    "magenta": "#bb00bb",
    "cyan": "#00bbbb",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#ff0003",
    "brightGreen": "#93c863",
    "brightYellow": "#fef874",
    "brightBlue": "#a1d7ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#283033",
    "foreground": "#cdcdcd",
    "cursor": "#c0cad0",
    "selection": "#3e4c4f",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Ocean",
    "black": "#000000",
    "red": "#990000",
    "green": "#00a600",
    "yellow": "#999900",
    "blue": "#0000b2",
    "magenta": "#b200b2",
    "cyan": "#00a6b2",
    "white": "#bfbfbf",
    "brightBlack": "#666666",
    "brightRed": "#e50000",
    "brightGreen": "#00d900",
    "brightYellow": "#e5e500",
    "brightBlue": "#0000ff",
    "brightMagenta": "#e500e5",
    "brightCyan": "#00e5e5",
    "brightWhite": "#e5e5e5",
    "background": "#224fbc",
    "foreground": "#ffffff",
    "cursor": "#7f7f7f",
    "selection": "#216dff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Oceanic-Next",
    "black": "#121c21",
    "red": "#e44754",
    "green": "#89bd82",
    "yellow": "#f7bd51",
    "blue": "#5486c0",
    "magenta": "#b77eb8",
    "cyan": "#50a5a4",
    "white": "#ffffff",
    "brightBlack": "#52606b",
    "brightRed": "#e44754",
    "brightGreen": "#89bd82",
    "brightYellow": "#f7bd51",
    "brightBlue": "#5486c0",
    "brightMagenta": "#b77eb8",
    "brightCyan": "#50a5a4",
    "brightWhite": "#ffffff",
    "background": "#121b21",
    "foreground": "#b3b8c3",
    "cursor": "#b3b8c3",
    "selection": "#3e4953",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "OceanicMaterial",
    "black": "#000000",
    "red": "#ee2b2a",
    "green": "#40a33f",
    "yellow": "#ffea2e",
    "blue": "#1e80f0",
    "magenta": "#8800a0",
    "cyan": "#16afca",
    "white": "#a4a4a4",
    "brightBlack": "#777777",
    "brightRed": "#dc5c60",
    "brightGreen": "#70be71",
    "brightYellow": "#fff163",
    "brightBlue": "#54a4f3",
    "brightMagenta": "#aa4dbc",
    "brightCyan": "#42c7da",
    "brightWhite": "#ffffff",
    "background": "#1c262b",
    "foreground": "#c2c8d7",
    "cursor": "#b3b8c3",
    "selection": "#6dc2b8",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "rahulpatel",
          "link": "https://github.com/rahulpatel"
        }
      ]
    }
  },
  {
    "name": "Ollie",
    "black": "#000000",
    "red": "#ac2e31",
    "green": "#31ac61",
    "yellow": "#ac4300",
    "blue": "#2d57ac",
    "magenta": "#b08528",
    "cyan": "#1fa6ac",
    "white": "#8a8eac",
    "brightBlack": "#5b3725",
    "brightRed": "#ff3d48",
    "brightGreen": "#3bff99",
    "brightYellow": "#ff5e1e",
    "brightBlue": "#4488ff",
    "brightMagenta": "#ffc21d",
    "brightCyan": "#1ffaff",
    "brightWhite": "#5b6ea7",
    "background": "#222125",
    "foreground": "#8a8dae",
    "cursor": "#5b6ea7",
    "selection": "#1e3a66",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "OneDark",
    "black": "#1e2127",
    "red": "#e06c75",
    "green": "#98c379",
    "yellow": "#d19a66",
    "blue": "#61afef",
    "magenta": "#c678dd",
    "cyan": "#56b6c2",
    "white": "#abb2bf",
    "brightBlack": "#5c6370",
    "brightRed": "#e06c75",
    "brightGreen": "#98c379",
    "brightYellow": "#d19a66",
    "brightBlue": "#61afef",
    "brightMagenta": "#c678dd",
    "brightCyan": "#56b6c2",
    "brightWhite": "#ffffff",
    "background": "#1e2127",
    "foreground": "#abb2bf",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "azrikahar",
          "link": "https://github.com/azrikahar"
        }
      ]
    }
  },
  {
    "name": "OneHalfDark",
    "black": "#282c34",
    "red": "#e06c75",
    "green": "#98c379",
    "yellow": "#e5c07b",
    "blue": "#61afef",
    "magenta": "#c678dd",
    "cyan": "#56b6c2",
    "white": "#dcdfe4",
    "brightBlack": "#282c34",
    "brightRed": "#e06c75",
    "brightGreen": "#98c379",
    "brightYellow": "#e5c07b",
    "brightBlue": "#61afef",
    "brightMagenta": "#c678dd",
    "brightCyan": "#56b6c2",
    "brightWhite": "#dcdfe4",
    "background": "#282c34",
    "foreground": "#dcdfe4",
    "cursor": "#a3b3cc",
    "selection": "#474e5d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "sonph",
          "link": "https://github.com/sonph"
        }
      ]
    }
  },
  {
    "name": "OneHalfLight",
    "black": "#383a42",
    "red": "#e45649",
    "green": "#50a14f",
    "yellow": "#c18401",
    "blue": "#0184bc",
    "magenta": "#a626a4",
    "cyan": "#0997b3",
    "white": "#fafafa",
    "brightBlack": "#4f525e",
    "brightRed": "#e06c75",
    "brightGreen": "#98c379",
    "brightYellow": "#e5c07b",
    "brightBlue": "#61afef",
    "brightMagenta": "#c678dd",
    "brightCyan": "#56b6c2",
    "brightWhite": "#ffffff",
    "background": "#fafafa",
    "foreground": "#383a42",
    "cursor": "#bfceff",
    "selection": "#bfceff",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "sonph",
          "link": "https://github.com/sonph"
        }
      ]
    }
  },
  {
    "name": "OneStar",
    "black": "#000000",
    "red": "#d13b3b",
    "green": "#0dbc79",
    "yellow": "#dfdf44",
    "blue": "#2472c8",
    "magenta": "#c42cc4",
    "cyan": "#33a0bb",
    "white": "#f1f1f1",
    "brightBlack": "#666666",
    "brightRed": "#fa4b4b",
    "brightGreen": "#23d18b",
    "brightYellow": "#fcfc5c",
    "brightBlue": "#3b8eea",
    "brightMagenta": "#d861d8",
    "brightCyan": "#29b8db",
    "brightWhite": "#fafafa",
    "background": "#0e0e0e",
    "foreground": "#e4e4e4",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jos3s",
          "link": "https://github.com/jos3s"
        }
      ]
    }
  },
  {
    "name": "Operator Mono Dark",
    "black": "#5a5a5a",
    "red": "#ca372d",
    "green": "#4d7b3a",
    "yellow": "#d4d697",
    "blue": "#4387cf",
    "magenta": "#b86cb4",
    "cyan": "#72d5c6",
    "white": "#ced4cd",
    "brightBlack": "#9a9b99",
    "brightRed": "#c37d62",
    "brightGreen": "#83d0a2",
    "brightYellow": "#fdfdc5",
    "brightBlue": "#89d3f6",
    "brightMagenta": "#ff2c7a",
    "brightCyan": "#82eada",
    "brightWhite": "#fdfdf6",
    "background": "#191919",
    "foreground": "#c3cac2",
    "cursor": "#fcdc08",
    "selection": "#19273b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vharadkou",
          "link": "https://github.com/vharadkou/OperatorMonoDarkTheme"
        },
        {
          "name": "dreamyguy",
          "link": "https://github.com/dreamyguy/iterm-theme-operator-mono-dark"
        }
      ]
    }
  },
  {
    "name": "Overnight Slumber",
    "black": "#0a1222",
    "red": "#ffa7c4",
    "green": "#85cc95",
    "yellow": "#ffcb8b",
    "blue": "#8dabe1",
    "magenta": "#c792eb",
    "cyan": "#78ccf0",
    "white": "#ffffff",
    "brightBlack": "#575656",
    "brightRed": "#ffa7c4",
    "brightGreen": "#85cc95",
    "brightYellow": "#ffcb8b",
    "brightBlue": "#8dabe1",
    "brightMagenta": "#c792eb",
    "brightCyan": "#ffa7c4",
    "brightWhite": "#ffffff",
    "background": "#0e1729",
    "foreground": "#ced2d6",
    "cursor": "#ffa7c4",
    "selection": "#1f2b41",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Cristian Velasquez Ramos",
          "link": "https://github.com/cevr/overnight"
        },
        {
          "name": "Gomah",
          "link": "https://github.com/Gomah/overnight-slumber-iterm"
        }
      ]
    }
  },
  {
    "name": "PaleNightHC",
    "black": "#000000",
    "red": "#f07178",
    "green": "#c3e88d",
    "yellow": "#ffcb6b",
    "blue": "#82aaff",
    "magenta": "#c792ea",
    "cyan": "#89ddff",
    "white": "#ffffff",
    "brightBlack": "#666666",
    "brightRed": "#f6a9ae",
    "brightGreen": "#dbf1ba",
    "brightYellow": "#ffdfa6",
    "brightBlue": "#b4ccff",
    "brightMagenta": "#ddbdf2",
    "brightCyan": "#b8eaff",
    "brightWhite": "#999999",
    "background": "#3e4251",
    "foreground": "#cccccc",
    "cursor": "#ffcb6b",
    "selection": "#717cb4",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Mattia Astorino",
          "link": "https://github.com/equinusocio"
        },
        {
          "name": "Kasper",
          "link": "https://github.com/Kasper-Liu"
        }
      ]
    }
  },
  {
    "name": "Pandora",
    "black": "#000000",
    "red": "#ff4242",
    "green": "#74af68",
    "yellow": "#ffad29",
    "blue": "#338f86",
    "magenta": "#9414e6",
    "cyan": "#23d7d7",
    "white": "#e2e2e2",
    "brightBlack": "#3f5648",
    "brightRed": "#ff3242",
    "brightGreen": "#74cd68",
    "brightYellow": "#ffb929",
    "brightBlue": "#23d7d7",
    "brightMagenta": "#ff37ff",
    "brightCyan": "#00ede1",
    "brightWhite": "#ffffff",
    "background": "#141e43",
    "foreground": "#e1e1e1",
    "cursor": "#43d58e",
    "selection": "#2d37ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "milosmatic",
          "link": "https://github.com/milosmatic/Pandora-iterm"
        }
      ]
    }
  },
  {
    "name": "Paraiso Dark",
    "black": "#2f1e2e",
    "red": "#ef6155",
    "green": "#48b685",
    "yellow": "#fec418",
    "blue": "#06b6ef",
    "magenta": "#815ba4",
    "cyan": "#5bc4bf",
    "white": "#a39e9b",
    "brightBlack": "#776e71",
    "brightRed": "#ef6155",
    "brightGreen": "#48b685",
    "brightYellow": "#fec418",
    "brightBlue": "#06b6ef",
    "brightMagenta": "#815ba4",
    "brightCyan": "#5bc4bf",
    "brightWhite": "#e7e9db",
    "background": "#2f1e2e",
    "foreground": "#a39e9b",
    "cursor": "#a39e9b",
    "selection": "#4f424c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "idleberg",
          "link": "https://github.com/idleberg"
        }
      ]
    }
  },
  {
    "name": "PaulMillr",
    "black": "#2a2a2a",
    "red": "#ff0000",
    "green": "#79ff0f",
    "yellow": "#e7bf00",
    "blue": "#396bd7",
    "magenta": "#b449be",
    "cyan": "#66ccff",
    "white": "#bbbbbb",
    "brightBlack": "#666666",
    "brightRed": "#ff0080",
    "brightGreen": "#66ff66",
    "brightYellow": "#f3d64e",
    "brightBlue": "#709aed",
    "brightMagenta": "#db67e6",
    "brightCyan": "#7adff2",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#f2f2f2",
    "cursor": "#4d4d4d",
    "selection": "#414141",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "paulmillr",
          "link": "https://github.com/paulmillr/dotfiles/tree/master/terminal"
        }
      ]
    }
  },
  {
    "name": "PencilDark",
    "black": "#212121",
    "red": "#c30771",
    "green": "#10a778",
    "yellow": "#a89c14",
    "blue": "#008ec4",
    "magenta": "#523c79",
    "cyan": "#20a5ba",
    "white": "#d9d9d9",
    "brightBlack": "#424242",
    "brightRed": "#fb007a",
    "brightGreen": "#5fd7af",
    "brightYellow": "#f3e430",
    "brightBlue": "#20bbfc",
    "brightMagenta": "#6855de",
    "brightCyan": "#4fb8cc",
    "brightWhite": "#f1f1f1",
    "background": "#212121",
    "foreground": "#f1f1f1",
    "cursor": "#20bbfc",
    "selection": "#b6d6fd",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "mattly",
          "link": "https://github.com/mattly/iterm-colors-pencil"
        }
      ]
    }
  },
  {
    "name": "PencilLight",
    "black": "#212121",
    "red": "#c30771",
    "green": "#10a778",
    "yellow": "#a89c14",
    "blue": "#008ec4",
    "magenta": "#523c79",
    "cyan": "#20a5ba",
    "white": "#d9d9d9",
    "brightBlack": "#424242",
    "brightRed": "#fb007a",
    "brightGreen": "#5fd7af",
    "brightYellow": "#f3e430",
    "brightBlue": "#20bbfc",
    "brightMagenta": "#6855de",
    "brightCyan": "#4fb8cc",
    "brightWhite": "#f1f1f1",
    "background": "#f1f1f1",
    "foreground": "#424242",
    "cursor": "#20bbfc",
    "selection": "#b6d6fd",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "mattly",
          "link": "https://github.com/mattly/iterm-colors-pencil"
        }
      ]
    }
  },
  {
    "name": "Peppermint",
    "black": "#353535",
    "red": "#e74669",
    "green": "#89d287",
    "yellow": "#dab853",
    "blue": "#449fd0",
    "magenta": "#da62dc",
    "cyan": "#65aaaf",
    "white": "#b4b4b4",
    "brightBlack": "#535353",
    "brightRed": "#e4859b",
    "brightGreen": "#a3cca2",
    "brightYellow": "#e1e487",
    "brightBlue": "#6fbce2",
    "brightMagenta": "#e586e7",
    "brightCyan": "#96dcdb",
    "brightWhite": "#dfdfdf",
    "background": "#000000",
    "foreground": "#c8c8c8",
    "cursor": "#bbbbbb",
    "selection": "#e6e6e6",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Piatto Light",
    "black": "#414141",
    "red": "#b23771",
    "green": "#66781e",
    "yellow": "#cd6f34",
    "blue": "#3c5ea8",
    "magenta": "#a454b2",
    "cyan": "#66781e",
    "white": "#ffffff",
    "brightBlack": "#3f3f3f",
    "brightRed": "#db3365",
    "brightGreen": "#829429",
    "brightYellow": "#cd6f34",
    "brightBlue": "#3c5ea8",
    "brightMagenta": "#a454b2",
    "brightCyan": "#829429",
    "brightWhite": "#f2f2f2",
    "background": "#ffffff",
    "foreground": "#414141",
    "cursor": "#5e77c8",
    "selection": "#706b4e",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "kovv",
          "link": "https://github.com/kovv"
        }
      ]
    }
  },
  {
    "name": "Pnevma",
    "black": "#2f2e2d",
    "red": "#a36666",
    "green": "#90a57d",
    "yellow": "#d7af87",
    "blue": "#7fa5bd",
    "magenta": "#c79ec4",
    "cyan": "#8adbb4",
    "white": "#d0d0d0",
    "brightBlack": "#4a4845",
    "brightRed": "#d78787",
    "brightGreen": "#afbea2",
    "brightYellow": "#e4c9af",
    "brightBlue": "#a1bdce",
    "brightMagenta": "#d7beda",
    "brightCyan": "#b1e7dd",
    "brightWhite": "#efefef",
    "background": "#1c1c1c",
    "foreground": "#d0d0d0",
    "cursor": "#e4c9af",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "baskerville",
          "link": "https://github.com/baskerville/iTerm-2-Color-Themes"
        }
      ]
    }
  },
  {
    "name": "Popping and Locking",
    "black": "#1d2021",
    "red": "#cc241d",
    "green": "#98971a",
    "yellow": "#d79921",
    "blue": "#458588",
    "magenta": "#b16286",
    "cyan": "#689d6a",
    "white": "#a89984",
    "brightBlack": "#928374",
    "brightRed": "#f42c3e",
    "brightGreen": "#b8bb26",
    "brightYellow": "#fabd2f",
    "brightBlue": "#99c6ca",
    "brightMagenta": "#d3869b",
    "brightCyan": "#7ec16e",
    "brightWhite": "#ebdbb2",
    "background": "#181921",
    "foreground": "#ebdbb2",
    "cursor": "#c7c7c7",
    "selection": "#ebdbb2",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Hedinn Eiriksson",
          "link": "https://github.com/hedinne"
        },
        {
          "name": "didierbroska",
          "link": "https://github.com/didierbroska"
        }
      ]
    }
  },
  {
    "name": "primary",
    "black": "#000000",
    "red": "#db4437",
    "green": "#0f9d58",
    "yellow": "#f4b400",
    "blue": "#4285f4",
    "magenta": "#db4437",
    "cyan": "#4285f4",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#db4437",
    "brightGreen": "#0f9d58",
    "brightYellow": "#f4b400",
    "brightBlue": "#4285f4",
    "brightMagenta": "#4285f4",
    "brightCyan": "#0f9d58",
    "brightWhite": "#ffffff",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#656565",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "jayanthkoushik",
          "link": "https://github.com/jayanthkoushik"
        },
        {
          "name": "google",
          "link": "https://github.com/google/vim-colorscheme-primary"
        }
      ]
    }
  },
  {
    "name": "Primer",
    "black": "#000000",
    "red": "#ea4a5a",
    "green": "#34d058",
    "yellow": "#ffdf5d",
    "blue": "#2188ff",
    "magenta": "#8a63d2",
    "cyan": "#15e2e2",
    "white": "#ecf0f1",
    "brightBlack": "#4f5861",
    "brightRed": "#fdaeb7",
    "brightGreen": "#bef5cb",
    "brightYellow": "#fff5b1",
    "brightBlue": "#c8e1ff",
    "brightMagenta": "#d1bcf9",
    "brightCyan": "#a2ecec",
    "brightWhite": "#ffffff",
    "background": "#1a2b3c",
    "foreground": "#ffffff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Pro",
    "black": "#000000",
    "red": "#990000",
    "green": "#00a600",
    "yellow": "#999900",
    "blue": "#2009db",
    "magenta": "#b200b2",
    "cyan": "#00a6b2",
    "white": "#bfbfbf",
    "brightBlack": "#666666",
    "brightRed": "#e50000",
    "brightGreen": "#00d900",
    "brightYellow": "#e5e500",
    "brightBlue": "#0000ff",
    "brightMagenta": "#e500e5",
    "brightCyan": "#00e5e5",
    "brightWhite": "#e5e5e5",
    "background": "#000000",
    "foreground": "#f2f2f2",
    "cursor": "#4d4d4d",
    "selection": "#414141",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Pro Light",
    "black": "#000000",
    "red": "#e5492b",
    "green": "#50d148",
    "yellow": "#c6c440",
    "blue": "#3b75ff",
    "magenta": "#ed66e8",
    "cyan": "#4ed2de",
    "white": "#dcdcdc",
    "brightBlack": "#9f9f9f",
    "brightRed": "#ff6640",
    "brightGreen": "#61ef57",
    "brightYellow": "#f2f156",
    "brightBlue": "#0082ff",
    "brightMagenta": "#ff7eff",
    "brightCyan": "#61f7f8",
    "brightWhite": "#f2f2f2",
    "background": "#ffffff",
    "foreground": "#191919",
    "cursor": "#4d4d4d",
    "selection": "#c1ddff",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "crowsonkb",
          "link": "https://github.com/crowsonkb"
        },
        {
          "name": "iterm_schemer",
          "link": "https://github.com/crowsonkb/iterm_schemer"
        }
      ]
    }
  },
  {
    "name": "Purple Rain",
    "black": "#000000",
    "red": "#ff260e",
    "green": "#9be205",
    "yellow": "#ffc400",
    "blue": "#00a2fa",
    "magenta": "#815bb5",
    "cyan": "#00deef",
    "white": "#ffffff",
    "brightBlack": "#565656",
    "brightRed": "#ff4250",
    "brightGreen": "#b8e36e",
    "brightYellow": "#ffd852",
    "brightBlue": "#00a6ff",
    "brightMagenta": "#ac7bf0",
    "brightCyan": "#74fdf3",
    "brightWhite": "#ffffff",
    "background": "#21084a",
    "foreground": "#fffbf6",
    "cursor": "#ff271d",
    "selection": "#287691",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "msorre2",
          "link": "https://github.com/msorre2"
        }
      ]
    }
  },
  {
    "name": "purplepeter",
    "black": "#0a0520",
    "red": "#ff796d",
    "green": "#99b481",
    "yellow": "#efdfac",
    "blue": "#66d9ef",
    "magenta": "#e78fcd",
    "cyan": "#ba8cff",
    "white": "#ffba81",
    "brightBlack": "#100b23",
    "brightRed": "#f99f92",
    "brightGreen": "#b4be8f",
    "brightYellow": "#f2e9bf",
    "brightBlue": "#79daed",
    "brightMagenta": "#ba91d4",
    "brightCyan": "#a0a0d6",
    "brightWhite": "#b9aed3",
    "background": "#2a1a4a",
    "foreground": "#ece7fa",
    "cursor": "#c7c7c7",
    "selection": "#8689c2",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "DeChamp",
          "link": "https://github.com/dechamp"
        }
      ]
    }
  },
  {
    "background": "#000027",
    "black": "#000000",
    "blue": "#054663",
    "brightBlack": "#626262",
    "brightBlue": "#457693",
    "brightCyan": "#00586C",
    "brightGreen": "#55CE55",
    "brightMagenta": "#934593",
    "brightRed": "#D8624E",
    "brightWhite": "#D8D8D8",
    "brightYellow": "#FFA700",
    "cursor": "#D8D8D8",
    "cyan": "#00485C",
    "foreground": "#D8D8D8",
    "green": "#157E15",
    "name": "QB64 Super Dark Blue",
    "magenta": "#631563",
    "red": "#98220E",
    "selection": "#00586C",
    "white": "#989898",
    "yellow": "#808000",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jmmv",
          "link": "https://github.com/jmmv"
        }
      ]
    }
  },
  {
    "name": "Rapture",
    "black": "#000000",
    "red": "#fc644d",
    "green": "#7afde1",
    "yellow": "#fff09b",
    "blue": "#6c9bf5",
    "magenta": "#ff4fa1",
    "cyan": "#64e0ff",
    "white": "#c0c9e5",
    "brightBlack": "#304b66",
    "brightRed": "#fc644d",
    "brightGreen": "#7afde1",
    "brightYellow": "#fff09b",
    "brightBlue": "#6c9bf5",
    "brightMagenta": "#ff4fa1",
    "brightCyan": "#64e0ff",
    "brightWhite": "#ffffff",
    "background": "#111e2a",
    "foreground": "#c0c9e5",
    "cursor": "#ffffff",
    "selection": "#304b66",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Pustur",
          "link": "https://github.com/Pustur"
        }
      ]
    }
  },
  {
    "name": "Raycast_Dark",
    "black": "#000000",
    "red": "#ff5360",
    "green": "#59d499",
    "yellow": "#ffc531",
    "blue": "#56c2ff",
    "magenta": "#cf2f98",
    "cyan": "#52eee5",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#ff6363",
    "brightGreen": "#59d499",
    "brightYellow": "#ffc531",
    "brightBlue": "#56c2ff",
    "brightMagenta": "#cf2f98",
    "brightCyan": "#52eee5",
    "brightWhite": "#ffffff",
    "background": "#1a1a1a",
    "foreground": "#ffffff",
    "cursor": "#cccccc",
    "selection": "#333333",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "thomaspaulmann",
          "link": "https://github.com/thomaspaulmann"
        },
        {
          "name": "itsnwa",
          "link": "https://github.com/itsnwa"
        }
      ]
    }
  },
  {
    "name": "Raycast_Light",
    "black": "#000000",
    "red": "#b12424",
    "green": "#006b4f",
    "yellow": "#f8a300",
    "blue": "#138af2",
    "magenta": "#9a1b6e",
    "cyan": "#3eb8bf",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#b12424",
    "brightGreen": "#006b4f",
    "brightYellow": "#f8a300",
    "brightBlue": "#138af2",
    "brightMagenta": "#9a1b6e",
    "brightCyan": "#3eb8bf",
    "brightWhite": "#ffffff",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#e5e5e5",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "thomaspaulmann",
          "link": "https://github.com/thomaspaulmann"
        },
        {
          "name": "itsnwa",
          "link": "https://github.com/itsnwa"
        }
      ]
    }
  },
  {
    "name": "rebecca",
    "black": "#12131e",
    "red": "#dd7755",
    "green": "#04dbb5",
    "yellow": "#f2e7b7",
    "blue": "#7aa5ff",
    "magenta": "#bf9cf9",
    "cyan": "#56d3c2",
    "white": "#e4e3e9",
    "brightBlack": "#666699",
    "brightRed": "#ff92cd",
    "brightGreen": "#01eac0",
    "brightYellow": "#fffca8",
    "brightBlue": "#69c0fa",
    "brightMagenta": "#c17ff8",
    "brightCyan": "#8bfde1",
    "brightWhite": "#f4f2f9",
    "background": "#292a44",
    "foreground": "#e8e6ed",
    "cursor": "#b89bf9",
    "selection": "#663399",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "vic",
          "link": "https://github.com/vic"
        }
      ]
    }
  },
  {
    "name": "Red Alert",
    "black": "#000000",
    "red": "#d62e4e",
    "green": "#71be6b",
    "yellow": "#beb86b",
    "blue": "#489bee",
    "magenta": "#e979d7",
    "cyan": "#6bbeb8",
    "white": "#d6d6d6",
    "brightBlack": "#262626",
    "brightRed": "#e02553",
    "brightGreen": "#aff08c",
    "brightYellow": "#dfddb7",
    "brightBlue": "#65aaf1",
    "brightMagenta": "#ddb7df",
    "brightCyan": "#b7dfdd",
    "brightWhite": "#ffffff",
    "background": "#762423",
    "foreground": "#ffffff",
    "cursor": "#ffffff",
    "selection": "#073642",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Red Planet",
    "black": "#202020",
    "red": "#8c3432",
    "green": "#728271",
    "yellow": "#e8bf6a",
    "blue": "#69819e",
    "magenta": "#896492",
    "cyan": "#5b8390",
    "white": "#b9aa99",
    "brightBlack": "#676767",
    "brightRed": "#b55242",
    "brightGreen": "#869985",
    "brightYellow": "#ebeb91",
    "brightBlue": "#60827e",
    "brightMagenta": "#de4974",
    "brightCyan": "#38add8",
    "brightWhite": "#d6bfb8",
    "background": "#222222",
    "foreground": "#c2b790",
    "cursor": "#c2b790",
    "selection": "#1b324a",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ibrokemypie",
          "link": "https://github.com/ibrokemypie"
        },
        {
          "name": "eliquious",
          "link": "https://github.com/eliquious"
        }
      ]
    }
  },
  {
    "name": "Red Sands",
    "black": "#000000",
    "red": "#ff3f00",
    "green": "#00bb00",
    "yellow": "#e7b000",
    "blue": "#0072ff",
    "magenta": "#bb00bb",
    "cyan": "#00bbbb",
    "white": "#bbbbbb",
    "brightBlack": "#555555",
    "brightRed": "#bb0000",
    "brightGreen": "#00bb00",
    "brightYellow": "#e7b000",
    "brightBlue": "#0072ae",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#7a251e",
    "foreground": "#d7c9a7",
    "cursor": "#ffffff",
    "selection": "#a4a390",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Relaxed",
    "black": "#151515",
    "red": "#bc5653",
    "green": "#909d63",
    "yellow": "#ebc17a",
    "blue": "#6a8799",
    "magenta": "#b06698",
    "cyan": "#c9dfff",
    "white": "#d9d9d9",
    "brightBlack": "#636363",
    "brightRed": "#bc5653",
    "brightGreen": "#a0ac77",
    "brightYellow": "#ebc17a",
    "brightBlue": "#7eaac7",
    "brightMagenta": "#b06698",
    "brightCyan": "#acbbd0",
    "brightWhite": "#f7f7f7",
    "background": "#353a44",
    "foreground": "#d9d9d9",
    "cursor": "#d9d9d9",
    "selection": "#6a7985",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Retro",
    "black": "#13a10e",
    "red": "#13a10e",
    "green": "#13a10e",
    "yellow": "#13a10e",
    "blue": "#13a10e",
    "magenta": "#13a10e",
    "cyan": "#13a10e",
    "white": "#13a10e",
    "brightBlack": "#16ba10",
    "brightRed": "#16ba10",
    "brightGreen": "#16ba10",
    "brightYellow": "#16ba10",
    "brightBlue": "#16ba10",
    "brightMagenta": "#16ba10",
    "brightCyan": "#16ba10",
    "brightWhite": "#16ba10",
    "background": "#000000",
    "foreground": "#13a10e",
    "cursor": "#13a10e",
    "selection": "#ffffff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Retrowave",
    "background": "#070825",
    "foreground": "#46BDFF",
    "cyan": "#df81fc",
    "brightYellow": "#ffffff",
    "brightBlack": "#FF16B0",
    "brightGreen": "#fcee54",
    "green": "#929292",
    "brightRed": "#f85353",
    "brightWhite": "#ffffff",
    "blue": "#46BDFF",
    "brightBlue": "#46BDFF",
    "brightCyan": "#ff901f",
    "brightMagenta": "#FF92DF",
    "magenta": "#FF92DF",
    "red": "#FF16B0",
    "white": "#FFFFFF",
    "black": "#181A1F",
    "yellow": "#fcee54",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Chrissy LeMaire",
          "link": "https://github.com/potatoqualitee"
        }
      ]
    }
  },
  {
    "name": "Rippedcasts",
    "black": "#000000",
    "red": "#cdaf95",
    "green": "#a8ff60",
    "yellow": "#bfbb1f",
    "blue": "#75a5b0",
    "magenta": "#ff73fd",
    "cyan": "#5a647e",
    "white": "#bfbfbf",
    "brightBlack": "#666666",
    "brightRed": "#eecbad",
    "brightGreen": "#bcee68",
    "brightYellow": "#e5e500",
    "brightBlue": "#86bdc9",
    "brightMagenta": "#e500e5",
    "brightCyan": "#8c9bc4",
    "brightWhite": "#e5e5e5",
    "background": "#2b2b2b",
    "foreground": "#ffffff",
    "cursor": "#7f7f7f",
    "selection": "#5a647e",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "mdw123",
          "link": "https://github.com/mdw123/rippedcasts"
        }
      ]
    }
  },
  {
    "name": "Rose Pine",
    "black": "#706e86",
    "red": "#eb6f92",
    "green": "#9ccfd8",
    "yellow": "#f6c177",
    "blue": "#31748f",
    "magenta": "#c4a7e7",
    "cyan": "#ebbcba",
    "white": "#e0def4",
    "brightBlack": "#706e86",
    "brightRed": "#eb6f92",
    "brightGreen": "#9ccfd8",
    "brightYellow": "#f6c177",
    "brightBlue": "#31748f",
    "brightMagenta": "#c4a7e7",
    "brightCyan": "#ebbcba",
    "brightWhite": "#e0def4",
    "background": "#191724",
    "foreground": "#e0def4",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "rose-pine",
    "black": "#26233a",
    "red": "#eb6f92",
    "green": "#9ccfd8",
    "yellow": "#f6c177",
    "blue": "#31748f",
    "magenta": "#c4a7e7",
    "cyan": "#ebbcba",
    "white": "#e0def4",
    "brightBlack": "#6e6a86",
    "brightRed": "#eb6f92",
    "brightGreen": "#9ccfd8",
    "brightYellow": "#f6c177",
    "brightBlue": "#31748f",
    "brightMagenta": "#c4a7e7",
    "brightCyan": "#ebbcba",
    "brightWhite": "#e0def4",
    "background": "#191724",
    "foreground": "#e0def4",
    "cursor": "#e0def4",
    "selection": "#191724",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "rose-pine-dawn",
    "black": "#f2e9e1",
    "red": "#b4637a",
    "green": "#56949f",
    "yellow": "#ea9d34",
    "blue": "#286983",
    "magenta": "#907aa9",
    "cyan": "#d7827e",
    "white": "#575279",
    "brightBlack": "#9893a5",
    "brightRed": "#b4637a",
    "brightGreen": "#56949f",
    "brightYellow": "#ea9d34",
    "brightBlue": "#286983",
    "brightMagenta": "#907aa9",
    "brightCyan": "#d7827e",
    "brightWhite": "#575279",
    "background": "#faf4ed",
    "foreground": "#575279",
    "cursor": "#575279",
    "selection": "#faf4ed",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "rose-pine-moon",
    "black": "#393552",
    "red": "#eb6f92",
    "green": "#9ccfd8",
    "yellow": "#f6c177",
    "blue": "#3e8fb0",
    "magenta": "#c4a7e7",
    "cyan": "#ea9a97",
    "white": "#e0def4",
    "brightBlack": "#6e6a86",
    "brightRed": "#eb6f92",
    "brightGreen": "#9ccfd8",
    "brightYellow": "#f6c177",
    "brightBlue": "#3e8fb0",
    "brightMagenta": "#c4a7e7",
    "brightCyan": "#ea9a97",
    "brightWhite": "#e0def4",
    "background": "#232136",
    "foreground": "#e0def4",
    "cursor": "#e0def4",
    "selection": "#232136",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Rouge 2",
    "black": "#5d5d6b",
    "red": "#c6797e",
    "green": "#969e92",
    "yellow": "#dbcdab",
    "blue": "#6e94b9",
    "magenta": "#4c4e78",
    "cyan": "#8ab6c1",
    "white": "#e8e8ea",
    "brightBlack": "#616274",
    "brightRed": "#c6797e",
    "brightGreen": "#e6dcc4",
    "brightYellow": "#e6dcc4",
    "brightBlue": "#98b3cd",
    "brightMagenta": "#8283a1",
    "brightCyan": "#abcbd3",
    "brightWhite": "#e8e8ea",
    "background": "#17182b",
    "foreground": "#a2a3aa",
    "cursor": "#969e92",
    "selection": "#5d5d6b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Josef Aidt",
          "link": "https://github.com/josefaidt/rouge-theme"
        },
        {
          "name": "Sam Rose",
          "link": "https://github.com/samrose3"
        }
      ]
    }
  },
  {
    "name": "Royal",
    "black": "#241f2b",
    "red": "#91284c",
    "green": "#23801c",
    "yellow": "#b49d27",
    "blue": "#6580b0",
    "magenta": "#674d96",
    "cyan": "#8aaabe",
    "white": "#524966",
    "brightBlack": "#312d3d",
    "brightRed": "#d5356c",
    "brightGreen": "#2cd946",
    "brightYellow": "#fde83b",
    "brightBlue": "#90baf9",
    "brightMagenta": "#a479e3",
    "brightCyan": "#acd4eb",
    "brightWhite": "#9e8cbd",
    "background": "#100815",
    "foreground": "#514968",
    "cursor": "#524966",
    "selection": "#1f1d2b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Ryuuko",
    "black": "#2c3941",
    "red": "#865f5b",
    "green": "#66907d",
    "yellow": "#b1a990",
    "blue": "#6a8e95",
    "magenta": "#b18a73",
    "cyan": "#88b2ac",
    "white": "#ececec",
    "brightBlack": "#5d7079",
    "brightRed": "#865f5b",
    "brightGreen": "#66907d",
    "brightYellow": "#b1a990",
    "brightBlue": "#6a8e95",
    "brightMagenta": "#b18a73",
    "brightCyan": "#88b2ac",
    "brightWhite": "#ececec",
    "background": "#2c3941",
    "foreground": "#ececec",
    "cursor": "#ececec",
    "selection": "#002831",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "dylanaraps",
          "link": "https://github.com/dylanaraps"
        },
        {
          "name": "iandrewt",
          "link": "https://github.com/iandrewt"
        }
      ]
    }
  },
  {
    "name": "Sakura",
    "black": "#000000",
    "red": "#d52370",
    "green": "#41af1a",
    "yellow": "#bc7053",
    "blue": "#6964ab",
    "magenta": "#c71fbf",
    "cyan": "#939393",
    "white": "#998eac",
    "brightBlack": "#786d69",
    "brightRed": "#f41d99",
    "brightGreen": "#22e529",
    "brightYellow": "#f59574",
    "brightBlue": "#9892f1",
    "brightMagenta": "#e90cdd",
    "brightCyan": "#eeeeee",
    "brightWhite": "#cbb6ff",
    "background": "#18131e",
    "foreground": "#dd7bdc",
    "cursor": "#ff65fd",
    "selection": "#c05cbf",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "0xN0ri",
          "link": "https://github.com/0xN0ri"
        },
        {
          "name": "zdj",
          "link": "https://github.com/zdj"
        }
      ]
    }
  },
  {
    "name": "Scarlet Protocol",
    "black": "#101116",
    "red": "#ff0051",
    "green": "#00dc84",
    "yellow": "#faf945",
    "blue": "#0271b6",
    "magenta": "#ca30c7",
    "cyan": "#00c5c7",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#ff6e67",
    "brightGreen": "#5ffa68",
    "brightYellow": "#fffc67",
    "brightBlue": "#6871ff",
    "brightMagenta": "#bd35ec",
    "brightCyan": "#60fdff",
    "brightWhite": "#ffffff",
    "background": "#1c153d",
    "foreground": "#e41951",
    "cursor": "#76ff9f",
    "selection": "#c1deff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ReagentX",
          "link": "https://github.com/ReagentX"
        }
      ]
    }
  },
  {
    "name": "Seafoam Pastel",
    "black": "#757575",
    "red": "#825d4d",
    "green": "#728c62",
    "yellow": "#ada16d",
    "blue": "#4d7b82",
    "magenta": "#8a7267",
    "cyan": "#729494",
    "white": "#e0e0e0",
    "brightBlack": "#8a8a8a",
    "brightRed": "#cf937a",
    "brightGreen": "#98d9aa",
    "brightYellow": "#fae79d",
    "brightBlue": "#7ac3cf",
    "brightMagenta": "#d6b2a1",
    "brightCyan": "#ade0e0",
    "brightWhite": "#e0e0e0",
    "background": "#243435",
    "foreground": "#d4e7d4",
    "cursor": "#57647a",
    "selection": "#ffffff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "SeaShells",
    "black": "#17384c",
    "red": "#d15123",
    "green": "#027c9b",
    "yellow": "#fca02f",
    "blue": "#1e4950",
    "magenta": "#68d4f1",
    "cyan": "#50a3b5",
    "white": "#deb88d",
    "brightBlack": "#434b53",
    "brightRed": "#d48678",
    "brightGreen": "#628d98",
    "brightYellow": "#fdd39f",
    "brightBlue": "#1bbcdd",
    "brightMagenta": "#bbe3ee",
    "brightCyan": "#87acb4",
    "brightWhite": "#fee4ce",
    "background": "#09141b",
    "foreground": "#deb88d",
    "cursor": "#fca02f",
    "selection": "#1e4962",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "seoulbones_dark",
    "black": "#4b4b4b",
    "red": "#e388a3",
    "green": "#98bd99",
    "yellow": "#ffdf9b",
    "blue": "#97bdde",
    "magenta": "#a5a6c5",
    "cyan": "#6fbdbe",
    "white": "#dddddd",
    "brightBlack": "#6c6465",
    "brightRed": "#eb99b1",
    "brightGreen": "#8fcd92",
    "brightYellow": "#ffe5b3",
    "brightBlue": "#a2c8e9",
    "brightMagenta": "#b2b3da",
    "brightCyan": "#6bcacb",
    "brightWhite": "#a8a8a8",
    "background": "#4b4b4b",
    "foreground": "#dddddd",
    "cursor": "#e2e2e2",
    "selection": "#777777",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "seoulbones_light",
    "black": "#e2e2e2",
    "red": "#dc5284",
    "green": "#628562",
    "yellow": "#c48562",
    "blue": "#0084a3",
    "magenta": "#896788",
    "cyan": "#008586",
    "white": "#555555",
    "brightBlack": "#bfbabb",
    "brightRed": "#be3c6d",
    "brightGreen": "#487249",
    "brightYellow": "#a76b48",
    "brightBlue": "#006f89",
    "brightMagenta": "#7f4c7e",
    "brightCyan": "#006f70",
    "brightWhite": "#777777",
    "background": "#e2e2e2",
    "foreground": "#555555",
    "cursor": "#555555",
    "selection": "#cccccc",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Serendipity Midnight",
    "background": "#1C1E2D",
    "foreground": "#DEE0EF",
    "cursor": "#6B6D7C",
    "selection": "#2C2E3D",
    "black": "#232534",
    "brightBlack": "#8D8F9E",
    "blue": "#5BA2D0",
    "brightBlue": "#5BA2D0",
    "cyan": "#94B8FF",
    "brightCyan": "#94B8FF",
    "magenta": "#A78BFA",
    "brightMagenta": "#A78BFA",
    "white": "#DEE0EF",
    "brightWhite": "#DEE0EF",
    "green": "#9CCFD8",
    "brightGreen": "#9CCFD8",
    "red": "#EE8679",
    "brightRed": "#EE8679",
    "yellow": "#F8D2C9",
    "brightYellow": "#F8D2C9",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Michael Andreuzza",
          "link": "https://github.com/michael-andreuzza"
        },
        {
          "name": "Chaphasilor",
          "link": "https://github.com/Chaphasilor"
        }
      ]
    }
  },
  {
    "name": "Serendipity Morning",
    "background": "#FFFAF3",
    "foreground": "#575279",
    "cursor": "#9893A5",
    "selection": "#F4EFEA",
    "black": "#F2E9DE",
    "brightBlack": "#6E6A86",
    "blue": "#3788BE",
    "brightBlue": "#3788BE",
    "cyan": "#7397DE",
    "brightCyan": "#7397DE",
    "magenta": "#886CDB",
    "brightMagenta": "#886CDB",
    "white": "#575279",
    "brightWhite": "#575279",
    "green": "#77AAB3",
    "brightGreen": "#77AAB3",
    "red": "#D26A5D",
    "brightRed": "#D26A5D",
    "yellow": "#C8A299",
    "brightYellow": "#C8A299",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "Michael Andreuzza",
          "link": "https://github.com/michael-andreuzza"
        },
        {
          "name": "Chaphasilor",
          "link": "https://github.com/Chaphasilor"
        }
      ]
    }
  },
  {
    "name": "Serendipity Sunset",
    "background": "#272938",
    "foreground": "#DEE0EF",
    "cursor": "#8D8F9E",
    "selection": "#313342",
    "black": "#363847",
    "brightBlack": "#6B6D7C",
    "blue": "#709BBD",
    "brightBlue": "#709BBD",
    "cyan": "#A0B6E8",
    "brightCyan": "#A0B6E8",
    "magenta": "#A392DC",
    "brightMagenta": "#A392DC",
    "white": "#DEE0EF",
    "brightWhite": "#DEE0EF",
    "green": "#AAC9D4",
    "brightGreen": "#AAC9D4",
    "red": "#D1918F",
    "brightRed": "#D1918F",
    "yellow": "#EDD5D6",
    "brightYellow": "#EDD5D6",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Michael Andreuzza",
          "link": "https://github.com/michael-andreuzza"
        },
        {
          "name": "Chaphasilor",
          "link": "https://github.com/Chaphasilor"
        }
      ]
    }
  },
  {
    "name": "Seti",
    "black": "#323232",
    "red": "#c22832",
    "green": "#8ec43d",
    "yellow": "#e0c64f",
    "blue": "#43a5d5",
    "magenta": "#8b57b5",
    "cyan": "#8ec43d",
    "white": "#eeeeee",
    "brightBlack": "#323232",
    "brightRed": "#c22832",
    "brightGreen": "#8ec43d",
    "brightYellow": "#e0c64f",
    "brightBlue": "#43a5d5",
    "brightMagenta": "#8b57b5",
    "brightCyan": "#8ec43d",
    "brightWhite": "#ffffff",
    "background": "#111213",
    "foreground": "#cacecd",
    "cursor": "#e3bf21",
    "selection": "#303233",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "jesseweed",
          "link": "https://github.com/jesseweed/seti-syntax/"
        },
        {
          "name": "philduffy",
          "link": "https://github.com/willmanduffy/seti-iterm"
        }
      ]
    }
  },
  {
    "name": "shades-of-purple",
    "black": "#000000",
    "red": "#d90429",
    "green": "#3ad900",
    "yellow": "#ffe700",
    "blue": "#6943ff",
    "magenta": "#ff2c70",
    "cyan": "#00c5c7",
    "white": "#c7c7c7",
    "brightBlack": "#686868",
    "brightRed": "#f92a1c",
    "brightGreen": "#43d426",
    "brightYellow": "#f1d000",
    "brightBlue": "#6871ff",
    "brightMagenta": "#ff77ff",
    "brightCyan": "#79e8fb",
    "brightWhite": "#ffffff",
    "background": "#1e1d40",
    "foreground": "#ffffff",
    "cursor": "#fad000",
    "selection": "#b362ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ahmadawais",
          "link": "https://github.com/ahmadawais/shades-of-purple-iterm2"
        },
        {
          "name": "fr3fou",
          "link": "https://github.com/fr3fou"
        }
      ]
    }
  },
  {
    "name": "Shaman",
    "black": "#012026",
    "red": "#b2302d",
    "green": "#00a941",
    "yellow": "#5e8baa",
    "blue": "#449a86",
    "magenta": "#00599d",
    "cyan": "#5d7e19",
    "white": "#405555",
    "brightBlack": "#384451",
    "brightRed": "#ff4242",
    "brightGreen": "#2aea5e",
    "brightYellow": "#8ed4fd",
    "brightBlue": "#61d5ba",
    "brightMagenta": "#1298ff",
    "brightCyan": "#98d028",
    "brightWhite": "#58fbd6",
    "background": "#001015",
    "foreground": "#405555",
    "cursor": "#4afcd6",
    "selection": "#415555",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Slate",
    "black": "#222222",
    "red": "#e2a8bf",
    "green": "#81d778",
    "yellow": "#c4c9c0",
    "blue": "#264b49",
    "magenta": "#a481d3",
    "cyan": "#15ab9c",
    "white": "#02c5e0",
    "brightBlack": "#ffffff",
    "brightRed": "#ffcdd9",
    "brightGreen": "#beffa8",
    "brightYellow": "#d0ccca",
    "brightBlue": "#7ab0d2",
    "brightMagenta": "#c5a7d9",
    "brightCyan": "#8cdfe0",
    "brightWhite": "#e0e0e0",
    "background": "#222222",
    "foreground": "#35b1d2",
    "cursor": "#87d3c4",
    "selection": "#0f3754",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "deneshshan",
          "link": "https://github.com/deneshshan"
        }
      ]
    }
  },
  {
    "name": "SleepyHollow",
    "black": "#572100",
    "red": "#ba3934",
    "green": "#91773f",
    "yellow": "#b55600",
    "blue": "#5f63b4",
    "magenta": "#a17c7b",
    "cyan": "#8faea9",
    "white": "#af9a91",
    "brightBlack": "#4e4b61",
    "brightRed": "#d9443f",
    "brightGreen": "#d6b04e",
    "brightYellow": "#f66813",
    "brightBlue": "#8086ef",
    "brightMagenta": "#e2c2bb",
    "brightCyan": "#a4dce7",
    "brightWhite": "#d2c7a9",
    "background": "#121214",
    "foreground": "#af9a91",
    "cursor": "#af9a91",
    "selection": "#575256",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Smyck",
    "black": "#000000",
    "red": "#b84131",
    "green": "#7da900",
    "yellow": "#c4a500",
    "blue": "#62a3c4",
    "magenta": "#ba8acc",
    "cyan": "#207383",
    "white": "#a1a1a1",
    "brightBlack": "#7a7a7a",
    "brightRed": "#d6837c",
    "brightGreen": "#c4f137",
    "brightYellow": "#fee14d",
    "brightBlue": "#8dcff0",
    "brightMagenta": "#f79aff",
    "brightCyan": "#6ad9cf",
    "brightWhite": "#f7f7f7",
    "background": "#1b1b1b",
    "foreground": "#f7f7f7",
    "cursor": "#bbbbbb",
    "selection": "#207483",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "hukl",
          "link": "https://github.com/hukl/Smyck-Color-Scheme"
        }
      ]
    }
  },
  {
    "name": "Snazzy",
    "black": "#000000",
    "red": "#fc4346",
    "green": "#50fb7c",
    "yellow": "#f0fb8c",
    "blue": "#49baff",
    "magenta": "#fc4cb4",
    "cyan": "#8be9fe",
    "white": "#ededec",
    "brightBlack": "#555555",
    "brightRed": "#fc4346",
    "brightGreen": "#50fb7c",
    "brightYellow": "#f0fb8c",
    "brightBlue": "#49baff",
    "brightMagenta": "#fc4cb4",
    "brightCyan": "#8be9fe",
    "brightWhite": "#ededec",
    "background": "#1e1f29",
    "foreground": "#ebece6",
    "cursor": "#e4e4e4",
    "selection": "#81aec6",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "SoftServer",
    "black": "#000000",
    "red": "#a2686a",
    "green": "#9aa56a",
    "yellow": "#a3906a",
    "blue": "#6b8fa3",
    "magenta": "#6a71a3",
    "cyan": "#6ba58f",
    "white": "#99a3a2",
    "brightBlack": "#666c6c",
    "brightRed": "#dd5c60",
    "brightGreen": "#bfdf55",
    "brightYellow": "#deb360",
    "brightBlue": "#62b1df",
    "brightMagenta": "#606edf",
    "brightCyan": "#64e39c",
    "brightWhite": "#d2e0de",
    "background": "#242626",
    "foreground": "#99a3a2",
    "cursor": "#d2e0de",
    "selection": "#7f8786",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Solarized Darcula",
    "black": "#25292a",
    "red": "#f24840",
    "green": "#629655",
    "yellow": "#b68800",
    "blue": "#2075c7",
    "magenta": "#797fd4",
    "cyan": "#15968d",
    "white": "#d2d8d9",
    "brightBlack": "#25292a",
    "brightRed": "#f24840",
    "brightGreen": "#629655",
    "brightYellow": "#b68800",
    "brightBlue": "#2075c7",
    "brightMagenta": "#797fd4",
    "brightCyan": "#15968d",
    "brightWhite": "#d2d8d9",
    "background": "#3d3f41",
    "foreground": "#d2d8d9",
    "cursor": "#708284",
    "selection": "#214283",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "@rickhanlonii",
          "link": "https://github.com/rickhanlonii"
        }
      ]
    }
  },
  {
    "name": "Solarized Dark - Patched",
    "black": "#002831",
    "red": "#d11c24",
    "green": "#738a05",
    "yellow": "#a57706",
    "blue": "#2176c7",
    "magenta": "#c61c6f",
    "cyan": "#259286",
    "white": "#eae3cb",
    "brightBlack": "#475b62",
    "brightRed": "#bd3613",
    "brightGreen": "#475b62",
    "brightYellow": "#536870",
    "brightBlue": "#708284",
    "brightMagenta": "#5956ba",
    "brightCyan": "#819090",
    "brightWhite": "#fcf4dc",
    "background": "#001e27",
    "foreground": "#708284",
    "cursor": "#708284",
    "selection": "#002831",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Solarized Dark Higher Contrast",
    "black": "#002831",
    "red": "#d11c24",
    "green": "#6cbe6c",
    "yellow": "#a57706",
    "blue": "#2176c7",
    "magenta": "#c61c6f",
    "cyan": "#259286",
    "white": "#eae3cb",
    "brightBlack": "#006488",
    "brightRed": "#f5163b",
    "brightGreen": "#51ef84",
    "brightYellow": "#b27e28",
    "brightBlue": "#178ec8",
    "brightMagenta": "#e24d8e",
    "brightCyan": "#00b39e",
    "brightWhite": "#fcf4dc",
    "background": "#001e27",
    "foreground": "#9cc2c3",
    "cursor": "#f34b00",
    "selection": "#003748",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "heisters",
          "link": "https://gist.github.com/heisters/1015503"
        }
      ]
    }
  },
  {
    "name": "Sonoran Gothic",
    "foreground": "#EAF4DE",
    "background": "#241F17",
    "cursor": "#EAF4DE",
    "black": "#867F6E",
    "red": "#EB6f6f",
    "green": "#669C50",
    "yellow": "#F2D696",
    "blue": "#227B4d",
    "magenta": "#A5ABDA",
    "cyan": "#E18F62",
    "white": "#EAF4DE",
    "brightBlack": "#867F6E",
    "brightRed": "#EB6f6f",
    "brightGreen": "#669C50",
    "brightYellow": "#F2D696",
    "brightBlue": "#227B4D",
    "brightMagenta": "#A5ABDA",
    "brightCyan": "#E18F62",
    "brightWhite": "#EAF4DE",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "d-mckee",
          "link": "https://github.com/d-mckee"
        }
      ]
    }
  },
  {
    "name": "Sonoran Sunrise",
    "foreground": "#61543E",
    "background": "#F9FAE3",
    "cursor": "#61543E",
    "selection": "#a4f017",
    "black": "#F9FAE3",
    "red": "#EB6f6f",
    "green": "#669C50",
    "yellow": "#F2C55C",
    "blue": "#227B4D",
    "magenta": "#7189D9",
    "cyan": "#E07941",
    "white": "#665E4B",
    "brightBlack": "#F9FAE3",
    "brightRed": "#EB6f6f",
    "brightGreen": "#669C50",
    "brightYellow": "#F2C55C",
    "brightBlue": "#227B4D",
    "brightMagenta": "#7189D9",
    "brightCyan": "#E07941",
    "brightWhite": "#665E4B",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "d-mckee",
          "link": "https://github.com/d-mckee"
        }
      ]
    }
  },
  {
    "name": "Spacedust",
    "black": "#6e5346",
    "red": "#e35b00",
    "green": "#5cab96",
    "yellow": "#e3cd7b",
    "blue": "#0f548b",
    "magenta": "#e35b00",
    "cyan": "#06afc7",
    "white": "#f0f1ce",
    "brightBlack": "#684c31",
    "brightRed": "#ff8a3a",
    "brightGreen": "#aecab8",
    "brightYellow": "#ffc878",
    "brightBlue": "#67a0ce",
    "brightMagenta": "#ff8a3a",
    "brightCyan": "#83a7b4",
    "brightWhite": "#fefff1",
    "background": "#0a1e24",
    "foreground": "#ecf0c1",
    "cursor": "#708284",
    "selection": "#0a385c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "mhallendal",
          "link": "https://github.com/mhallendal/spacedust-theme"
        },
        {
          "name": "Couto",
          "link": "https://github.com/Couto"
        }
      ]
    }
  },
  {
    "name": "SpaceGray",
    "black": "#000000",
    "red": "#b04b57",
    "green": "#87b379",
    "yellow": "#e5c179",
    "blue": "#7d8fa4",
    "magenta": "#a47996",
    "cyan": "#85a7a5",
    "white": "#b3b8c3",
    "brightBlack": "#000000",
    "brightRed": "#b04b57",
    "brightGreen": "#87b379",
    "brightYellow": "#e5c179",
    "brightBlue": "#7d8fa4",
    "brightMagenta": "#a47996",
    "brightCyan": "#85a7a5",
    "brightWhite": "#ffffff",
    "background": "#20242d",
    "foreground": "#b3b8c3",
    "cursor": "#b3b8c3",
    "selection": "#16181e",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ryentzer",
          "link": "https://github.com/ryentzer/SpaceGray-iTerm"
        }
      ]
    }
  },
  {
    "name": "SpaceGray Eighties",
    "black": "#15171c",
    "red": "#ec5f67",
    "green": "#81a764",
    "yellow": "#fec254",
    "blue": "#5486c0",
    "magenta": "#bf83c1",
    "cyan": "#57c2c1",
    "white": "#efece7",
    "brightBlack": "#555555",
    "brightRed": "#ff6973",
    "brightGreen": "#93d493",
    "brightYellow": "#ffd256",
    "brightBlue": "#4d84d1",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#83e9e4",
    "brightWhite": "#ffffff",
    "background": "#222222",
    "foreground": "#bdbaae",
    "cursor": "#bbbbbb",
    "selection": "#272e35",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "mhkeller",
          "link": "https://github.com/mhkeller/spacegray-eighties-iterm"
        }
      ]
    }
  },
  {
    "name": "SpaceGray Eighties Dull",
    "black": "#15171c",
    "red": "#b24a56",
    "green": "#92b477",
    "yellow": "#c6735a",
    "blue": "#7c8fa5",
    "magenta": "#a5789e",
    "cyan": "#80cdcb",
    "white": "#b3b8c3",
    "brightBlack": "#555555",
    "brightRed": "#ec5f67",
    "brightGreen": "#89e986",
    "brightYellow": "#fec254",
    "brightBlue": "#5486c0",
    "brightMagenta": "#bf83c1",
    "brightCyan": "#58c2c1",
    "brightWhite": "#ffffff",
    "background": "#222222",
    "foreground": "#c9c6bc",
    "cursor": "#bbbbbb",
    "selection": "#272e36",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "mhkeller",
          "link": "https://github.com/mhkeller/spacegray-eighties-iterm"
        }
      ]
    }
  },
  {
    "name": "Spiderman",
    "black": "#1b1d1e",
    "red": "#e60813",
    "green": "#e22928",
    "yellow": "#e24756",
    "blue": "#2c3fff",
    "magenta": "#2435db",
    "cyan": "#3256ff",
    "white": "#fffef6",
    "brightBlack": "#505354",
    "brightRed": "#ff0325",
    "brightGreen": "#ff3338",
    "brightYellow": "#fe3a35",
    "brightBlue": "#1d50ff",
    "brightMagenta": "#747cff",
    "brightCyan": "#6184ff",
    "brightWhite": "#fffff9",
    "background": "#1b1d1e",
    "foreground": "#e3e3e3",
    "cursor": "#2c3fff",
    "selection": "#070e50",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "pyrophos",
          "link": "https://github.com/pyrophos"
        }
      ]
    }
  },
  {
    "name": "Spring",
    "black": "#000000",
    "red": "#ff4d83",
    "green": "#1f8c3b",
    "yellow": "#1fc95b",
    "blue": "#1dd3ee",
    "magenta": "#8959a8",
    "cyan": "#3e999f",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#ff0021",
    "brightGreen": "#1fc231",
    "brightYellow": "#d5b807",
    "brightBlue": "#15a9fd",
    "brightMagenta": "#8959a8",
    "brightCyan": "#3e999f",
    "brightWhite": "#ffffff",
    "background": "#ffffff",
    "foreground": "#4d4d4c",
    "cursor": "#4d4d4c",
    "selection": "#d6d6d6",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "t3chnoboy",
          "link": "https://github.com/t3chnoboy/spring-iTerm"
        }
      ]
    }
  },
  {
    "name": "Square",
    "black": "#050505",
    "red": "#e9897c",
    "green": "#b6377d",
    "yellow": "#ecebbe",
    "blue": "#a9cdeb",
    "magenta": "#75507b",
    "cyan": "#c9caec",
    "white": "#f2f2f2",
    "brightBlack": "#141414",
    "brightRed": "#f99286",
    "brightGreen": "#c3f786",
    "brightYellow": "#fcfbcc",
    "brightBlue": "#b6defb",
    "brightMagenta": "#ad7fa8",
    "brightCyan": "#d7d9fc",
    "brightWhite": "#e2e2e2",
    "background": "#1a1a1a",
    "foreground": "#acacab",
    "cursor": "#fcfbcc",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "baskerville",
          "link": "https://github.com/baskerville/iTerm-2-Color-Themes"
        }
      ]
    }
  },
  {
    "name": "Sublette",
    "black": "#253045",
    "red": "#ee5577",
    "green": "#55ee77",
    "yellow": "#ffdd88",
    "blue": "#5588ff",
    "magenta": "#ff77cc",
    "cyan": "#44eeee",
    "white": "#f5f5da",
    "brightBlack": "#405570",
    "brightRed": "#ee6655",
    "brightGreen": "#99ee77",
    "brightYellow": "#ffff77",
    "brightBlue": "#77bbff",
    "brightMagenta": "#aa88ff",
    "brightCyan": "#55ffbb",
    "brightWhite": "#ffffee",
    "background": "#202535",
    "foreground": "#ccced0",
    "cursor": "#ccced0",
    "selection": "#ccced0",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "sublee",
          "link": "https://github.com/sublee"
        }
      ]
    }
  },
  {
    "name": "Subliminal",
    "black": "#7f7f7f",
    "red": "#e15a60",
    "green": "#a9cfa4",
    "yellow": "#ffe2a9",
    "blue": "#6699cc",
    "magenta": "#f1a5ab",
    "cyan": "#5fb3b3",
    "white": "#d4d4d4",
    "brightBlack": "#7f7f7f",
    "brightRed": "#e15a60",
    "brightGreen": "#a9cfa4",
    "brightYellow": "#ffe2a9",
    "brightBlue": "#6699cc",
    "brightMagenta": "#f1a5ab",
    "brightCyan": "#5fb3b3",
    "brightWhite": "#d4d4d4",
    "background": "#282c35",
    "foreground": "#d4d4d4",
    "cursor": "#c7c7c7",
    "selection": "#484e5b",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "gdsrosa",
          "link": "https://github.com/gdsrosa/subliminal-itermcolors"
        }
      ]
    }
  },
  {
    "name": "Sundried",
    "black": "#302b2a",
    "red": "#a7463d",
    "green": "#587744",
    "yellow": "#9d602a",
    "blue": "#485b98",
    "magenta": "#864651",
    "cyan": "#9c814f",
    "white": "#c9c9c9",
    "brightBlack": "#4d4e48",
    "brightRed": "#aa000c",
    "brightGreen": "#128c21",
    "brightYellow": "#fc6a21",
    "brightBlue": "#7999f7",
    "brightMagenta": "#fd8aa1",
    "brightCyan": "#fad484",
    "brightWhite": "#ffffff",
    "background": "#1a1818",
    "foreground": "#c9c9c9",
    "cursor": "#ffffff",
    "selection": "#302b2a",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Symfonic",
    "black": "#000000",
    "red": "#dc322f",
    "green": "#56db3a",
    "yellow": "#ff8400",
    "blue": "#0084d4",
    "magenta": "#b729d9",
    "cyan": "#ccccff",
    "white": "#ffffff",
    "brightBlack": "#1b1d21",
    "brightRed": "#dc322f",
    "brightGreen": "#56db3a",
    "brightYellow": "#ff8400",
    "brightBlue": "#0084d4",
    "brightMagenta": "#b729d9",
    "brightCyan": "#ccccff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#ffffff",
    "cursor": "#dc322f",
    "selection": "#073642",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Symfony",
          "link": "http://symfony.com/doc/current/book/index.html"
        }
      ]
    }
  },
  {
    "name": "synthwave",
    "black": "#000000",
    "red": "#f6188f",
    "green": "#1ebb2b",
    "yellow": "#fdf834",
    "blue": "#2186ec",
    "magenta": "#f85a21",
    "cyan": "#12c3e2",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#f841a0",
    "brightGreen": "#25c141",
    "brightYellow": "#fdf454",
    "brightBlue": "#2f9ded",
    "brightMagenta": "#f97137",
    "brightCyan": "#19cde6",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#dad9c7",
    "cursor": "#19cde6",
    "selection": "#19cde6",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "brettstil",
          "link": "https://github.com/brettstil/"
        }
      ]
    }
  },
  {
    "name": "synthwave-everything",
    "black": "#fefefe",
    "red": "#f97e72",
    "green": "#72f1b8",
    "yellow": "#fede5d",
    "blue": "#6d77b3",
    "magenta": "#c792ea",
    "cyan": "#f772e0",
    "white": "#fefefe",
    "brightBlack": "#fefefe",
    "brightRed": "#f88414",
    "brightGreen": "#72f1b8",
    "brightYellow": "#fff951",
    "brightBlue": "#36f9f6",
    "brightMagenta": "#e1acff",
    "brightCyan": "#f92aad",
    "brightWhite": "#fefefe",
    "background": "#2a2139",
    "foreground": "#f0eff1",
    "cursor": "#72f1b8",
    "selection": "#181521",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "smithbm2316",
          "link": "https://github.com/smithbm2316"
        },
        {
          "name": "robb0wen",
          "link": "https://github.com/robb0wen"
        }
      ]
    }
  },
  {
    "name": "SynthwaveAlpha",
    "black": "#241b30",
    "red": "#e60a70",
    "green": "#00986c",
    "yellow": "#adad3e",
    "blue": "#6e29ad",
    "magenta": "#b300ad",
    "cyan": "#00b0b1",
    "white": "#b9b1bc",
    "brightBlack": "#7f7094",
    "brightRed": "#e60a70",
    "brightGreen": "#0ae4a4",
    "brightYellow": "#f9f972",
    "brightBlue": "#aa54f9",
    "brightMagenta": "#ff00f6",
    "brightCyan": "#00fbfd",
    "brightWhite": "#f2f2e3",
    "background": "#241b30",
    "foreground": "#f2f2e3",
    "cursor": "#f2f2e3",
    "selection": "#6e29ad",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Tango Adapted",
    "black": "#000000",
    "red": "#ff0000",
    "green": "#59d600",
    "yellow": "#f0cb00",
    "blue": "#00a2ff",
    "magenta": "#c17ecc",
    "cyan": "#00d0d6",
    "white": "#e6ebe1",
    "brightBlack": "#8f928b",
    "brightRed": "#ff0013",
    "brightGreen": "#93ff00",
    "brightYellow": "#fff121",
    "brightBlue": "#88c9ff",
    "brightMagenta": "#e9a7e1",
    "brightCyan": "#00feff",
    "brightWhite": "#f6f6f4",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#c1deff",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "crowsonkb",
          "link": "https://github.com/crowsonkb"
        },
        {
          "name": "iterm_schemer",
          "link": "https://github.com/crowsonkb/iterm_schemer"
        }
      ]
    }
  },
  {
    "name": "Tango Half Adapted",
    "black": "#000000",
    "red": "#ff0000",
    "green": "#4cc300",
    "yellow": "#e2c000",
    "blue": "#008ef6",
    "magenta": "#a96cb3",
    "cyan": "#00bdc3",
    "white": "#e0e5db",
    "brightBlack": "#797d76",
    "brightRed": "#ff0013",
    "brightGreen": "#8af600",
    "brightYellow": "#ffec00",
    "brightBlue": "#76bfff",
    "brightMagenta": "#d898d1",
    "brightCyan": "#00f6fa",
    "brightWhite": "#f4f4f2",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#000000",
    "selection": "#c1deff",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "crowsonkb",
          "link": "https://github.com/crowsonkb"
        },
        {
          "name": "iterm_schemer",
          "link": "https://github.com/crowsonkb/iterm_schemer"
        }
      ]
    }
  },
  {
    "name": "Teerb",
    "black": "#1c1c1c",
    "red": "#d68686",
    "green": "#aed686",
    "yellow": "#d7af87",
    "blue": "#86aed6",
    "magenta": "#d6aed6",
    "cyan": "#8adbb4",
    "white": "#d0d0d0",
    "brightBlack": "#1c1c1c",
    "brightRed": "#d68686",
    "brightGreen": "#aed686",
    "brightYellow": "#e4c9af",
    "brightBlue": "#86aed6",
    "brightMagenta": "#d6aed6",
    "brightCyan": "#b1e7dd",
    "brightWhite": "#efefef",
    "background": "#262626",
    "foreground": "#d0d0d0",
    "cursor": "#e4c9af",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Teerb",
          "link": "https://gist.github.com/teerb/1360453"
        }
      ]
    }
  },
  {
    "name": "Terminal Basic",
    "black": "#000000",
    "red": "#990000",
    "green": "#00a600",
    "yellow": "#999900",
    "blue": "#0000b2",
    "magenta": "#b200b2",
    "cyan": "#00a6b2",
    "white": "#bfbfbf",
    "brightBlack": "#666666",
    "brightRed": "#e50000",
    "brightGreen": "#00d900",
    "brightYellow": "#e5e500",
    "brightBlue": "#0000ff",
    "brightMagenta": "#e500e5",
    "brightCyan": "#00e5e5",
    "brightWhite": "#e5e5e5",
    "background": "#ffffff",
    "foreground": "#000000",
    "cursor": "#7f7f7f",
    "selection": "#a4c9ff",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Thayer Bright",
    "black": "#1b1d1e",
    "red": "#f92672",
    "green": "#4df840",
    "yellow": "#f4fd22",
    "blue": "#2757d6",
    "magenta": "#8c54fe",
    "cyan": "#38c8b5",
    "white": "#ccccc6",
    "brightBlack": "#505354",
    "brightRed": "#ff5995",
    "brightGreen": "#b6e354",
    "brightYellow": "#feed6c",
    "brightBlue": "#3f78ff",
    "brightMagenta": "#9e6ffe",
    "brightCyan": "#23cfd5",
    "brightWhite": "#f8f8f2",
    "background": "#1b1d1e",
    "foreground": "#f8f8f8",
    "cursor": "#fc971f",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "t3chnoboy",
          "link": "https://github.com/t3chnoboy/thayer-bright-iTerm"
        }
      ]
    }
  },
  {
    "name": "The Hulk",
    "black": "#1b1d1e",
    "red": "#269d1b",
    "green": "#13ce30",
    "yellow": "#63e457",
    "blue": "#2525f5",
    "magenta": "#641f74",
    "cyan": "#378ca9",
    "white": "#d9d8d1",
    "brightBlack": "#505354",
    "brightRed": "#8dff2a",
    "brightGreen": "#48ff77",
    "brightYellow": "#3afe16",
    "brightBlue": "#506b95",
    "brightMagenta": "#72589d",
    "brightCyan": "#4085a6",
    "brightWhite": "#e5e6e1",
    "background": "#1b1d1e",
    "foreground": "#b5b5b5",
    "cursor": "#16b61b",
    "selection": "#4d504c",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "pyrophos",
          "link": "https://github.com/pyrophos"
        }
      ]
    }
  },
  {
    "name": "Tinacious Design (Dark)",
    "black": "#1d1d26",
    "red": "#ff3399",
    "green": "#00d364",
    "yellow": "#ffcc66",
    "blue": "#00cbff",
    "magenta": "#cc66ff",
    "cyan": "#00ceca",
    "white": "#cbcbf0",
    "brightBlack": "#636667",
    "brightRed": "#ff2f92",
    "brightGreen": "#00d364",
    "brightYellow": "#ffd479",
    "brightBlue": "#00cbff",
    "brightMagenta": "#d783ff",
    "brightCyan": "#00d5d4",
    "brightWhite": "#d5d6f3",
    "background": "#1d1d26",
    "foreground": "#cbcbf0",
    "cursor": "#cbcbf0",
    "selection": "#ff3399",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Tina Holly",
          "link": "https://tinaciousdesign.com"
        }
      ]
    }
  },
  {
    "name": "Tinacious Design (Light)",
    "black": "#1d1d26",
    "red": "#ff3399",
    "green": "#00d364",
    "yellow": "#ffcc66",
    "blue": "#00cbff",
    "magenta": "#cc66ff",
    "cyan": "#00ceca",
    "white": "#cbcbf0",
    "brightBlack": "#636667",
    "brightRed": "#ff2f92",
    "brightGreen": "#00d364",
    "brightYellow": "#ffd479",
    "brightBlue": "#00cbff",
    "brightMagenta": "#d783ff",
    "brightCyan": "#00d5d4",
    "brightWhite": "#d5d6f3",
    "background": "#f8f8ff",
    "foreground": "#1d1d26",
    "cursor": "#cbcbf0",
    "selection": "#ff3399",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "Tina Holly",
          "link": "https://tinaciousdesign.com"
        }
      ]
    }
  },
  {
    "name": "TokyoNight",
    "black": "#363b54",
    "red": "#f7768e",
    "green": "#41a6b5",
    "yellow": "#e0af68",
    "blue": "#7aa2f7",
    "magenta": "#bb9af7",
    "cyan": "#7dcfff",
    "white": "#787c99",
    "brightBlack": "#363b54",
    "brightRed": "#f7768e",
    "brightGreen": "#41a6b5",
    "brightYellow": "#e0af68",
    "brightBlue": "#7aa2f7",
    "brightMagenta": "#bb9af7",
    "brightCyan": "#7dcfff",
    "brightWhite": "#acb0d0",
    "background": "#16161e",
    "foreground": "#787c99",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "tokyonight",
    "black": "#15161e",
    "red": "#f7768e",
    "green": "#9ece6a",
    "yellow": "#e0af68",
    "blue": "#7aa2f7",
    "magenta": "#bb9af7",
    "cyan": "#7dcfff",
    "white": "#a9b1d6",
    "brightBlack": "#414868",
    "brightRed": "#f7768e",
    "brightGreen": "#9ece6a",
    "brightYellow": "#e0af68",
    "brightBlue": "#7aa2f7",
    "brightMagenta": "#bb9af7",
    "brightCyan": "#7dcfff",
    "brightWhite": "#c0caf5",
    "background": "#1a1b26",
    "foreground": "#c0caf5",
    "cursor": "#c0caf5",
    "selection": "#33467c",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "tokyonight-day",
    "black": "#e9e9ed",
    "red": "#f52a65",
    "green": "#587539",
    "yellow": "#8c6c3e",
    "blue": "#2e7de9",
    "magenta": "#9854f1",
    "cyan": "#007197",
    "white": "#6172b0",
    "brightBlack": "#a1a6c5",
    "brightRed": "#f52a65",
    "brightGreen": "#587539",
    "brightYellow": "#8c6c3e",
    "brightBlue": "#2e7de9",
    "brightMagenta": "#9854f1",
    "brightCyan": "#007197",
    "brightWhite": "#3760bf",
    "background": "#e1e2e7",
    "foreground": "#3760bf",
    "cursor": "#3760bf",
    "selection": "#99a7df",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "tokyonight-storm",
    "black": "#1d202f",
    "red": "#f7768e",
    "green": "#9ece6a",
    "yellow": "#e0af68",
    "blue": "#7aa2f7",
    "magenta": "#bb9af7",
    "cyan": "#7dcfff",
    "white": "#a9b1d6",
    "brightBlack": "#414868",
    "brightRed": "#f7768e",
    "brightGreen": "#9ece6a",
    "brightYellow": "#e0af68",
    "brightBlue": "#7aa2f7",
    "brightMagenta": "#bb9af7",
    "brightCyan": "#7dcfff",
    "brightWhite": "#c0caf5",
    "background": "#24283b",
    "foreground": "#c0caf5",
    "cursor": "#c0caf5",
    "selection": "#364a82",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "TokyoNightLight",
    "black": "#0f0f14",
    "red": "#8c4351",
    "green": "#33635c",
    "yellow": "#8f5e15",
    "blue": "#34548a",
    "magenta": "#5a4a78",
    "cyan": "#0f4b6e",
    "white": "#828594",
    "brightBlack": "#0f0f14",
    "brightRed": "#8c4351",
    "brightGreen": "#33635c",
    "brightYellow": "#8f5e15",
    "brightBlue": "#34548a",
    "brightMagenta": "#5a4a78",
    "brightCyan": "#0f4b6e",
    "brightWhite": "#828594",
    "background": "#cbccd1",
    "foreground": "#4c505e",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "TokyoNightStorm",
    "black": "#3b4261",
    "red": "#f7768e",
    "green": "#73daca",
    "yellow": "#e0af68",
    "blue": "#7aa2f7",
    "magenta": "#bb9af7",
    "cyan": "#7dcfff",
    "white": "#7982a9",
    "brightBlack": "#3b4261",
    "brightRed": "#f7768e",
    "brightGreen": "#73daca",
    "brightYellow": "#e0af68",
    "brightBlue": "#7aa2f7",
    "brightMagenta": "#bb9af7",
    "brightCyan": "#7dcfff",
    "brightWhite": "#a9b1d6",
    "background": "#1f2335",
    "foreground": "#7982a9",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Tomorrow",
    "black": "#e0e0e0",
    "red": "#c82829",
    "green": "#718c00",
    "yellow": "#eab700",
    "blue": "#4271ae",
    "magenta": "#8959a8",
    "cyan": "#3e999f",
    "white": "#282a2e",
    "brightBlack": "#d6d6d6",
    "brightRed": "#c82829",
    "brightGreen": "#718c00",
    "brightYellow": "#eab700",
    "brightBlue": "#4271ae",
    "brightMagenta": "#8959a8",
    "brightCyan": "#3e999f",
    "brightWhite": "#1d1f21",
    "background": "#ffffff",
    "foreground": "#4d4d4c",
    "cursor": "#4d4d4c",
    "selection": "#d6d6d6",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "tinted-theming",
          "link": "https://github.com/tinted-theming/base16-schemes/blob/main/tomorrow.yaml"
        }
      ]
    }
  },
  {
    "name": "Tomorrow Night",
    "black": "#282a2e",
    "red": "#cc6666",
    "green": "#b5bd68",
    "yellow": "#f0c674",
    "blue": "#81a2be",
    "magenta": "#b294bb",
    "cyan": "#8abeb7",
    "white": "#e0e0e0",
    "brightBlack": "#373b41",
    "brightRed": "#cc6666",
    "brightGreen": "#b5bd68",
    "brightYellow": "#f0c674",
    "brightBlue": "#81a2be",
    "brightMagenta": "#b294bb",
    "brightCyan": "#8abeb7",
    "brightWhite": "#ffffff",
    "background": "#1d1f21",
    "foreground": "#c5c8c6",
    "cursor": "#c5c8c6",
    "selection": "#373b41",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "tinted-theming",
          "link": "https://github.com/tinted-theming/base16-schemes/blob/main/tomorrow-night.yaml"
        }
      ]
    }
  },
  {
    "name": "Tomorrow Night Blue",
    "black": "#000000",
    "red": "#ff9da4",
    "green": "#d1f1a9",
    "yellow": "#ffeead",
    "blue": "#bbdaff",
    "magenta": "#ebbbff",
    "cyan": "#99ffff",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#ff9da4",
    "brightGreen": "#d1f1a9",
    "brightYellow": "#ffeead",
    "brightBlue": "#bbdaff",
    "brightMagenta": "#ebbbff",
    "brightCyan": "#99ffff",
    "brightWhite": "#ffffff",
    "background": "#002451",
    "foreground": "#ffffff",
    "cursor": "#ffffff",
    "selection": "#003f8e",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Tomorrow Night Bright",
    "black": "#000000",
    "red": "#d54e53",
    "green": "#b9ca4a",
    "yellow": "#e7c547",
    "blue": "#7aa6da",
    "magenta": "#c397d8",
    "cyan": "#70c0b1",
    "white": "#ffffff",
    "brightBlack": "#000000",
    "brightRed": "#d54e53",
    "brightGreen": "#b9ca4a",
    "brightYellow": "#e7c547",
    "brightBlue": "#7aa6da",
    "brightMagenta": "#c397d8",
    "brightCyan": "#70c0b1",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#eaeaea",
    "cursor": "#eaeaea",
    "selection": "#424242",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Tomorrow Night Burns",
    "black": "#252525",
    "red": "#832e31",
    "green": "#a63c40",
    "yellow": "#d3494e",
    "blue": "#fc595f",
    "magenta": "#df9395",
    "cyan": "#ba8586",
    "white": "#f5f5f5",
    "brightBlack": "#5d6f71",
    "brightRed": "#832e31",
    "brightGreen": "#a63c40",
    "brightYellow": "#d2494e",
    "brightBlue": "#fc595f",
    "brightMagenta": "#df9395",
    "brightCyan": "#ba8586",
    "brightWhite": "#f5f5f5",
    "background": "#151515",
    "foreground": "#a1b0b8",
    "cursor": "#ff443e",
    "selection": "#b0bec5",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ashwinv11",
          "link": "https://github.com/ashwinv11/"
        }
      ]
    }
  },
  {
    "name": "Tomorrow Night Eighties",
    "black": "#393939",
    "red": "#f2777a",
    "green": "#99cc99",
    "yellow": "#ffcc66",
    "blue": "#6699cc",
    "magenta": "#cc99cc",
    "cyan": "#66cccc",
    "white": "#e0e0e0",
    "brightBlack": "#515151",
    "brightRed": "#f2777a",
    "brightGreen": "#99cc99",
    "brightYellow": "#ffcc66",
    "brightBlue": "#6699cc",
    "brightMagenta": "#cc99cc",
    "brightCyan": "#66cccc",
    "brightWhite": "#ffffff",
    "background": "#2d2d2d",
    "foreground": "#cccccc",
    "cursor": "#cccccc",
    "selection": "#515151",
    "meta": {
      "isDark": true,
      "credits": {
        "name": "tinted-theming",
        "link": "https://github.com/tinted-theming/base16-schemes/blob/main/tomorrow-night-eighties.yaml"
      }
    }
  },
  {
    "name": "ToyChest",
    "black": "#2c3f58",
    "red": "#be2d26",
    "green": "#1a9172",
    "yellow": "#db8e27",
    "blue": "#325d96",
    "magenta": "#8a5edc",
    "cyan": "#35a08f",
    "white": "#23d183",
    "brightBlack": "#336889",
    "brightRed": "#dd5944",
    "brightGreen": "#31d07b",
    "brightYellow": "#e7d84b",
    "brightBlue": "#34a6da",
    "brightMagenta": "#ae6bdc",
    "brightCyan": "#42c3ae",
    "brightWhite": "#d5d5d5",
    "background": "#24364b",
    "foreground": "#31d07b",
    "cursor": "#d5d5d5",
    "selection": "#5f217a",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Treehouse",
    "black": "#321300",
    "red": "#b2270e",
    "green": "#44a900",
    "yellow": "#aa820c",
    "blue": "#58859a",
    "magenta": "#97363d",
    "cyan": "#b25a1e",
    "white": "#786b53",
    "brightBlack": "#433626",
    "brightRed": "#ed5d20",
    "brightGreen": "#55f238",
    "brightYellow": "#f2b732",
    "brightBlue": "#85cfed",
    "brightMagenta": "#e14c5a",
    "brightCyan": "#f07d14",
    "brightWhite": "#ffc800",
    "background": "#191919",
    "foreground": "#786b53",
    "cursor": "#fac814",
    "selection": "#786b53",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Twilight",
    "black": "#141414",
    "red": "#c06d44",
    "green": "#afb97a",
    "yellow": "#c2a86c",
    "blue": "#44474a",
    "magenta": "#b4be7c",
    "cyan": "#778385",
    "white": "#ffffd4",
    "brightBlack": "#262626",
    "brightRed": "#de7c4c",
    "brightGreen": "#ccd88c",
    "brightYellow": "#e2c47e",
    "brightBlue": "#5a5e62",
    "brightMagenta": "#d0dc8e",
    "brightCyan": "#8a989b",
    "brightWhite": "#ffffd4",
    "background": "#141414",
    "foreground": "#ffffd4",
    "cursor": "#ffffff",
    "selection": "#313131",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "stefri",
          "link": "https://gist.github.com/stefri/1183140"
        }
      ]
    }
  },
  {
    "name": "Ubuntu",
    "black": "#2e3436",
    "red": "#cc0000",
    "green": "#4e9a06",
    "yellow": "#c4a000",
    "blue": "#3465a4",
    "magenta": "#75507b",
    "cyan": "#06989a",
    "white": "#d3d7cf",
    "brightBlack": "#555753",
    "brightRed": "#ef2929",
    "brightGreen": "#8ae234",
    "brightYellow": "#fce94f",
    "brightBlue": "#729fcf",
    "brightMagenta": "#ad7fa8",
    "brightCyan": "#34e2e2",
    "brightWhite": "#eeeeec",
    "background": "#300a24",
    "foreground": "#eeeeec",
    "cursor": "#bbbbbb",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Maximus",
          "link": "http://superuser.com/questions/497240/ubuntu-purple-terminal-colors-in-conemu"
        },
        {
          "name": "stepin",
          "link": "https://github.com/stepin"
        }
      ]
    }
  },
  {
    "name": "UltraDark",
    "black": "#000000",
    "red": "#f07178",
    "green": "#c3e88d",
    "yellow": "#ffcb6b",
    "blue": "#82aaff",
    "magenta": "#c792ea",
    "cyan": "#89ddff",
    "white": "#cccccc",
    "brightBlack": "#333333",
    "brightRed": "#f6a9ae",
    "brightGreen": "#dbf1ba",
    "brightYellow": "#ffdfa6",
    "brightBlue": "#b4ccff",
    "brightMagenta": "#ddbdf2",
    "brightCyan": "#b8eaff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#ffffff",
    "cursor": "#fefefe",
    "selection": "#222222",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "UltraViolent",
    "black": "#242728",
    "red": "#ff0090",
    "green": "#b6ff00",
    "yellow": "#fff727",
    "blue": "#47e0fb",
    "magenta": "#d731ff",
    "cyan": "#0effbb",
    "white": "#e1e1e1",
    "brightBlack": "#636667",
    "brightRed": "#fb58b4",
    "brightGreen": "#deff8c",
    "brightYellow": "#ebe087",
    "brightBlue": "#7fecff",
    "brightMagenta": "#e681ff",
    "brightCyan": "#69fcd3",
    "brightWhite": "#f9f9f5",
    "background": "#242728",
    "foreground": "#c1c1c1",
    "cursor": "#c1c1c1",
    "selection": "#574c49",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "UnderTheSea",
    "black": "#022026",
    "red": "#b2302d",
    "green": "#00a941",
    "yellow": "#59819c",
    "blue": "#459a86",
    "magenta": "#00599d",
    "cyan": "#5d7e19",
    "white": "#405555",
    "brightBlack": "#384451",
    "brightRed": "#ff4242",
    "brightGreen": "#2aea5e",
    "brightYellow": "#8ed4fd",
    "brightBlue": "#61d5ba",
    "brightMagenta": "#1298ff",
    "brightCyan": "#98d028",
    "brightWhite": "#58fbd6",
    "background": "#011116",
    "foreground": "#ffffff",
    "cursor": "#4afcd6",
    "selection": "#415555",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "peterpme",
          "link": "https://github.com/peterpme"
        }
      ]
    }
  },
  {
    "background": "#202020",
    "black": "#808080",
    "blue": "#65AEF7",
    "brightBlack": "#808080",
    "brightBlue": "#569CD6",
    "brightCyan": "#9CDCFE",
    "brightGreen": "#B5CEA8",
    "brightMagenta": "#AE81FF",
    "brightRed": "#D16969",
    "brightWhite": "#FFFFFF",
    "brightYellow": "#DCDCAA",
    "cursor": "#F8F8F0",
    "cyan": "#9CDCFE",
    "foreground": "#F8F8F2",
    "green": "#608B4E",
    "name": "Unholy",
    "magenta": "#AE81FF",
    "red": "#D16969",
    "selection": "#616161",
    "white": "#FFFFFF",
    "yellow": "#FDD877",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Unikitty",
    "black": "#0c0c0c",
    "red": "#a80f20",
    "green": "#bafc8b",
    "yellow": "#eedf4b",
    "blue": "#145fcd",
    "magenta": "#ff36a2",
    "cyan": "#6bd1bc",
    "white": "#e2d7e1",
    "brightBlack": "#434343",
    "brightRed": "#d91329",
    "brightGreen": "#d3ffaf",
    "brightYellow": "#ffef50",
    "brightBlue": "#0075ea",
    "brightMagenta": "#fdd5e5",
    "brightCyan": "#79ecd5",
    "brightWhite": "#fff3fe",
    "background": "#ff8cd9",
    "foreground": "#0b0b0b",
    "cursor": "#bafc8b",
    "selection": "#3ea9fe",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "jakebathman",
          "link": "https://github.com/jakebathman"
        }
      ]
    }
  },
  {
    "name": "Urple",
    "black": "#000000",
    "red": "#b0425b",
    "green": "#37a415",
    "yellow": "#ad5c42",
    "blue": "#564d9b",
    "magenta": "#6c3ca1",
    "cyan": "#808080",
    "white": "#87799c",
    "brightBlack": "#5d3225",
    "brightRed": "#ff6388",
    "brightGreen": "#29e620",
    "brightYellow": "#f08161",
    "brightBlue": "#867aed",
    "brightMagenta": "#a05eee",
    "brightCyan": "#eaeaea",
    "brightWhite": "#bfa3ff",
    "background": "#1b1b23",
    "foreground": "#877a9b",
    "cursor": "#a063eb",
    "selection": "#a063eb",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "zdj",
          "link": "https://github.com/zdj/themes/tree/master/iterm2"
        }
      ]
    }
  },
  {
    "name": "Vaughn",
    "black": "#25234f",
    "red": "#705050",
    "green": "#60b48a",
    "yellow": "#dfaf8f",
    "blue": "#5555ff",
    "magenta": "#f08cc3",
    "cyan": "#8cd0d3",
    "white": "#709080",
    "brightBlack": "#709080",
    "brightRed": "#dca3a3",
    "brightGreen": "#60b48a",
    "brightYellow": "#f0dfaf",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ec93d3",
    "brightCyan": "#93e0e3",
    "brightWhite": "#ffffff",
    "background": "#25234f",
    "foreground": "#dcdccc",
    "cursor": "#ff5555",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "VibrantInk",
    "black": "#878787",
    "red": "#ff6600",
    "green": "#ccff04",
    "yellow": "#ffcc00",
    "blue": "#44b4cc",
    "magenta": "#9933cc",
    "cyan": "#44b4cc",
    "white": "#f5f5f5",
    "brightBlack": "#555555",
    "brightRed": "#ff0000",
    "brightGreen": "#00ff00",
    "brightYellow": "#ffff00",
    "brightBlue": "#0000ff",
    "brightMagenta": "#ff00ff",
    "brightCyan": "#00ffff",
    "brightWhite": "#e5e5e5",
    "background": "#000000",
    "foreground": "#ffffff",
    "cursor": "#ffffff",
    "selection": "#b5d5ff",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "asanghi",
          "link": "https://github.com/asanghi/vibrantinklion"
        }
      ]
    }
  },
  {
    "name": "vimbones",
    "black": "#f0f0ca",
    "red": "#a8334c",
    "green": "#4f6c31",
    "yellow": "#944927",
    "blue": "#286486",
    "magenta": "#88507d",
    "cyan": "#3b8992",
    "white": "#353535",
    "brightBlack": "#c6c6a3",
    "brightRed": "#94253e",
    "brightGreen": "#3f5a22",
    "brightYellow": "#803d1c",
    "brightBlue": "#1d5573",
    "brightMagenta": "#7b3b70",
    "brightCyan": "#2b747c",
    "brightWhite": "#5c5c5c",
    "background": "#f0f0ca",
    "foreground": "#353535",
    "cursor": "#353535",
    "selection": "#d7d7d7",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Violet Dark",
    "black": "#56595c",
    "red": "#c94c22",
    "green": "#85981c",
    "yellow": "#b4881d",
    "blue": "#2e8bce",
    "magenta": "#d13a82",
    "cyan": "#32a198",
    "white": "#c9c6bd",
    "brightBlack": "#45484b",
    "brightRed": "#bd3613",
    "brightGreen": "#738a04",
    "brightYellow": "#a57705",
    "brightBlue": "#2176c7",
    "brightMagenta": "#c61c6f",
    "brightCyan": "#259286",
    "brightWhite": "#c9c6bd",
    "background": "#1c1d1f",
    "foreground": "#708284",
    "cursor": "#708284",
    "selection": "#595ab7",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "ashfinal",
          "link": "https://github.com/ashfinal/vim-colors-violet"
        }
      ]
    }
  },
  {
    "name": "Violet Light",
    "black": "#56595c",
    "red": "#c94c22",
    "green": "#85981c",
    "yellow": "#b4881d",
    "blue": "#2e8bce",
    "magenta": "#d13a82",
    "cyan": "#32a198",
    "white": "#d3d0c9",
    "brightBlack": "#45484b",
    "brightRed": "#bd3613",
    "brightGreen": "#738a04",
    "brightYellow": "#a57705",
    "brightBlue": "#2176c7",
    "brightMagenta": "#c61c6f",
    "brightCyan": "#259286",
    "brightWhite": "#c9c6bd",
    "background": "#fcf4dc",
    "foreground": "#536870",
    "cursor": "#536870",
    "selection": "#595ab7",
    "meta": {
      "isDark": false,
      "credits": [
        {
          "name": "ashfinal",
          "link": "https://github.com/ashfinal/vim-colors-violet"
        }
      ]
    }
  },
  {
    "name": "WarmNeon",
    "black": "#000000",
    "red": "#e24346",
    "green": "#39b13a",
    "yellow": "#dae145",
    "blue": "#4261c5",
    "magenta": "#f920fb",
    "cyan": "#2abbd4",
    "white": "#d0b8a3",
    "brightBlack": "#fefcfc",
    "brightRed": "#e97071",
    "brightGreen": "#9cc090",
    "brightYellow": "#ddda7a",
    "brightBlue": "#7b91d6",
    "brightMagenta": "#f674ba",
    "brightCyan": "#5ed1e5",
    "brightWhite": "#d8c8bb",
    "background": "#404040",
    "foreground": "#afdab6",
    "cursor": "#30ff24",
    "selection": "#b0ad21",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "PyCharm",
          "link": "http://www.jetbrains.com/pycharm/"
        },
        {
          "name": "firewut",
          "link": "https://github.com/firewut"
        }
      ]
    }
  },
  {
    "name": "Wez",
    "black": "#000000",
    "red": "#cc5555",
    "green": "#55cc55",
    "yellow": "#cdcd55",
    "blue": "#5555cc",
    "magenta": "#cc55cc",
    "cyan": "#7acaca",
    "white": "#cccccc",
    "brightBlack": "#555555",
    "brightRed": "#ff5555",
    "brightGreen": "#55ff55",
    "brightYellow": "#ffff55",
    "brightBlue": "#5555ff",
    "brightMagenta": "#ff55ff",
    "brightCyan": "#55ffff",
    "brightWhite": "#ffffff",
    "background": "#000000",
    "foreground": "#b3b3b3",
    "cursor": "#53ae71",
    "selection": "#4d52f8",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "wez",
          "link": "https://gist.github.com/wez/850268/"
        }
      ]
    }
  },
  {
    "name": "Whimsy",
    "black": "#535178",
    "red": "#ef6487",
    "green": "#5eca89",
    "yellow": "#fdd877",
    "blue": "#65aef7",
    "magenta": "#aa7ff0",
    "cyan": "#43c1be",
    "white": "#ffffff",
    "brightBlack": "#535178",
    "brightRed": "#ef6487",
    "brightGreen": "#5eca89",
    "brightYellow": "#fdd877",
    "brightBlue": "#65aef7",
    "brightMagenta": "#aa7ff0",
    "brightCyan": "#43c1be",
    "brightWhite": "#ffffff",
    "background": "#29283b",
    "foreground": "#b3b0d6",
    "cursor": "#b3b0d6",
    "selection": "#3d3c58",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Rod",
          "link": "https://github.com/rod"
        }
      ]
    }
  },
  {
    "name": "WildCherry",
    "black": "#000507",
    "red": "#d94085",
    "green": "#2ab250",
    "yellow": "#ffd16f",
    "blue": "#883cdc",
    "magenta": "#ececec",
    "cyan": "#c1b8b7",
    "white": "#fff8de",
    "brightBlack": "#009cc9",
    "brightRed": "#da6bac",
    "brightGreen": "#f4dca5",
    "brightYellow": "#eac066",
    "brightBlue": "#308cba",
    "brightMagenta": "#ae636b",
    "brightCyan": "#ff919d",
    "brightWhite": "#e4838d",
    "background": "#1f1726",
    "foreground": "#dafaff",
    "cursor": "#dd00ff",
    "selection": "#002831",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "mashaal",
          "link": "https://github.com/mashaal/wild-cherry"
        }
      ]
    }
  },
  {
    "name": "wilmersdorf",
    "black": "#34373e",
    "red": "#e06383",
    "green": "#7ebebd",
    "yellow": "#cccccc",
    "blue": "#a6c1e0",
    "magenta": "#e1c1ee",
    "cyan": "#5b94ab",
    "white": "#ababab",
    "brightBlack": "#434750",
    "brightRed": "#fa7193",
    "brightGreen": "#8fd7d6",
    "brightYellow": "#d1dfff",
    "brightBlue": "#b2cff0",
    "brightMagenta": "#efccfd",
    "brightCyan": "#69abc5",
    "brightWhite": "#d3d3d3",
    "background": "#282b33",
    "foreground": "#c6c6c6",
    "cursor": "#7ebebd",
    "selection": "#1f2024",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "Wombat",
    "black": "#000000",
    "red": "#ff615a",
    "green": "#b1e969",
    "yellow": "#ebd99c",
    "blue": "#5da9f6",
    "magenta": "#e86aff",
    "cyan": "#82fff7",
    "white": "#dedacf",
    "brightBlack": "#313131",
    "brightRed": "#f58c80",
    "brightGreen": "#ddf88f",
    "brightYellow": "#eee5b2",
    "brightBlue": "#a5c7ff",
    "brightMagenta": "#ddaaff",
    "brightCyan": "#b7fff9",
    "brightWhite": "#ffffff",
    "background": "#171717",
    "foreground": "#dedacf",
    "cursor": "#bbbbbb",
    "selection": "#453b39",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "djoyner",
          "link": "https://github.com/djoyner/iTerm2-wombat"
        }
      ]
    }
  },
  {
    "name": "Wryan",
    "black": "#333333",
    "red": "#8c4665",
    "green": "#287373",
    "yellow": "#7c7c99",
    "blue": "#395573",
    "magenta": "#5e468c",
    "cyan": "#31658c",
    "white": "#899ca1",
    "brightBlack": "#3d3d3d",
    "brightRed": "#bf4d80",
    "brightGreen": "#53a6a6",
    "brightYellow": "#9e9ecb",
    "brightBlue": "#477ab3",
    "brightMagenta": "#7e62b3",
    "brightCyan": "#6096bf",
    "brightWhite": "#c0c0c0",
    "background": "#101010",
    "foreground": "#999993",
    "cursor": "#9e9ecb",
    "selection": "#4d4d4d",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "baskerville",
          "link": "https://github.com/baskerville/iTerm-2-Color-Themes"
        }
      ]
    }
  },
  {
    "name": "zenbones",
    "black": "#f0edec",
    "red": "#a8334c",
    "green": "#4f6c31",
    "yellow": "#944927",
    "blue": "#286486",
    "magenta": "#88507d",
    "cyan": "#3b8992",
    "white": "#2c363c",
    "brightBlack": "#cfc1ba",
    "brightRed": "#94253e",
    "brightGreen": "#3f5a22",
    "brightYellow": "#803d1c",
    "brightBlue": "#1d5573",
    "brightMagenta": "#7b3b70",
    "brightCyan": "#2b747c",
    "brightWhite": "#4f5e68",
    "background": "#f0edec",
    "foreground": "#2c363c",
    "cursor": "#2c363c",
    "selection": "#cbd9e3",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "zenbones_dark",
    "black": "#1c1917",
    "red": "#de6e7c",
    "green": "#819b69",
    "yellow": "#b77e64",
    "blue": "#6099c0",
    "magenta": "#b279a7",
    "cyan": "#66a5ad",
    "white": "#b4bdc3",
    "brightBlack": "#403833",
    "brightRed": "#e8838f",
    "brightGreen": "#8bae68",
    "brightYellow": "#d68c67",
    "brightBlue": "#61abda",
    "brightMagenta": "#cf86c1",
    "brightCyan": "#65b8c1",
    "brightWhite": "#888f94",
    "background": "#1c1917",
    "foreground": "#b4bdc3",
    "cursor": "#c4cacf",
    "selection": "#3d4042",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "zenbones_light",
    "black": "#f0edec",
    "red": "#a8334c",
    "green": "#4f6c31",
    "yellow": "#944927",
    "blue": "#286486",
    "magenta": "#88507d",
    "cyan": "#3b8992",
    "white": "#2c363c",
    "brightBlack": "#cfc1ba",
    "brightRed": "#94253e",
    "brightGreen": "#3f5a22",
    "brightYellow": "#803d1c",
    "brightBlue": "#1d5573",
    "brightMagenta": "#7b3b70",
    "brightCyan": "#2b747c",
    "brightWhite": "#4f5e68",
    "background": "#f0edec",
    "foreground": "#2c363c",
    "cursor": "#2c363c",
    "selection": "#cbd9e3",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "name": "Zenburn",
    "black": "#4d4d4d",
    "red": "#705050",
    "green": "#60b48a",
    "yellow": "#f0dfaf",
    "blue": "#506070",
    "magenta": "#dc8cc3",
    "cyan": "#8cd0d3",
    "white": "#dcdccc",
    "brightBlack": "#709080",
    "brightRed": "#dca3a3",
    "brightGreen": "#c3bf9f",
    "brightYellow": "#e0cf9f",
    "brightBlue": "#94bff3",
    "brightMagenta": "#ec93d3",
    "brightCyan": "#93e0e3",
    "brightWhite": "#ffffff",
    "background": "#3f3f3f",
    "foreground": "#dcdccc",
    "cursor": "#73635a",
    "selection": "#21322f",
    "meta": {
      "isDark": true,
      "credits": [
        {
          "name": "Zenburn",
          "link": "http://sunaku.github.io/zenburn-terminal-color-scheme.html"
        }
      ]
    }
  },
  {
    "name": "zenburned",
    "black": "#404040",
    "red": "#e3716e",
    "green": "#819b69",
    "yellow": "#b77e64",
    "blue": "#6099c0",
    "magenta": "#b279a7",
    "cyan": "#66a5ad",
    "white": "#f0e4cf",
    "brightBlack": "#625a5b",
    "brightRed": "#ec8685",
    "brightGreen": "#8bae68",
    "brightYellow": "#d68c67",
    "brightBlue": "#61abda",
    "brightMagenta": "#cf86c1",
    "brightCyan": "#65b8c1",
    "brightWhite": "#c0ab86",
    "background": "#404040",
    "foreground": "#f0e4cf",
    "cursor": "#f3eadb",
    "selection": "#746956",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "zenwritten_dark",
    "black": "#191919",
    "red": "#de6e7c",
    "green": "#819b69",
    "yellow": "#b77e64",
    "blue": "#6099c0",
    "magenta": "#b279a7",
    "cyan": "#66a5ad",
    "white": "#bbbbbb",
    "brightBlack": "#3d3839",
    "brightRed": "#e8838f",
    "brightGreen": "#8bae68",
    "brightYellow": "#d68c67",
    "brightBlue": "#61abda",
    "brightMagenta": "#cf86c1",
    "brightCyan": "#65b8c1",
    "brightWhite": "#8e8e8e",
    "background": "#191919",
    "foreground": "#bbbbbb",
    "cursor": "#c9c9c9",
    "selection": "#404040",
    "meta": {
      "isDark": true,
      "credits": null
    }
  },
  {
    "name": "zenwritten_light",
    "black": "#eeeeee",
    "red": "#a8334c",
    "green": "#4f6c31",
    "yellow": "#944927",
    "blue": "#286486",
    "magenta": "#88507d",
    "cyan": "#3b8992",
    "white": "#353535",
    "brightBlack": "#c6c3c3",
    "brightRed": "#94253e",
    "brightGreen": "#3f5a22",
    "brightYellow": "#803d1c",
    "brightBlue": "#1d5573",
    "brightMagenta": "#7b3b70",
    "brightCyan": "#2b747c",
    "brightWhite": "#5c5c5c",
    "background": "#eeeeee",
    "foreground": "#353535",
    "cursor": "#353535",
    "selection": "#d7d7d7",
    "meta": {
      "isDark": false,
      "credits": null
    }
  },
  {
    "background": "#01001D",
    "black": "#0C0C0C",
    "blue": "#3E31F5",
    "brightBlack": "#686868",
    "brightBlue": "#737CFF",
    "brightCyan": "#7FFFFF",
    "brightGreen": "#6BFF6B",
    "brightMagenta": "#FF70FF",
    "brightRed": "#FF6E6E",
    "brightWhite": "#FFFFFF",
    "brightYellow": "#FFFF6B",
    "cursor": "#FFFFFF",
    "cyan": "#13D4D4",
    "foreground": "#FFFFFF",
    "green": "#21C221",
    "name": "Zeonica",
    "magenta": "#D918B9",
    "red": "#CC2929",
    "selection": "#242272",
    "white": "#B2B2B2",
    "yellow": "#D6C315",
    "meta": {
      "isDark": true,
      "credits": null
    }
  }
]



================================================
FILE: THEMES.md
================================================
# Themes

* `3024 Day`
* `3024 Night`
* `Aardvark Blue`
* `Abernathy`
* `Adventure`
* `AdventureTime`
* `Afterglow`
* `Alabaster`
* `AlienBlood`
* `Andromeda`
* `Apple Classic`
* `arcoiris`
* `Argonaut`
* `Arthur`
* `AtelierSulphurpool`
* `Atom`
* `AtomOneLight`
* `Aurora`
* `ayu`
* `Ayu Mirage`
* `ayu_light`
* `Banana Blueberry`
* `Batman`
* `Belafonte Day`
* `Belafonte Night`
* `BirdsOfParadise`
* `Blazer`
* `Blue Matrix`
* `BlueBerryPie`
* `BlueDolphin`
* `BlulocoDark`
* `BlulocoLight`
* `Borland`
* `Breeze`
* `Bright Lights`
* `Broadcast`
* `Brogrammer`
* `Bubbles`
* `Builtin Dark`
* `Builtin Light`
* `Builtin Pastel Dark`
* `Builtin Solarized Dark`
* `Builtin Solarized Light`
* `Builtin Tango Dark`
* `Builtin Tango Light`
* `C64`
* `Calamity`
* `Catppuccin Frappe`
* `Catppuccin Latte`
* `Catppuccin Macchiato`
* `Catppuccin Mocha`
* `catppuccin-frappe`
* `catppuccin-latte`
* `catppuccin-macchiato`
* `catppuccin-mocha`
* `CGA`
* `Chalk`
* `Chalkboard`
* `ChallengerDeep`
* `Chester`
* `Ciapre`
* `CLRS`
* `Cobalt Neon`
* `Cobalt2`
* `coffee_theme`
* `Contrast Light`
* `coolnight`
* `CrayonPonyFish`
* `Crystal Violet`
* `Cyber Cube`
* `Cyberdyne`
* `cyberpunk`
* `CyberPunk2077`
* `Dark Pastel`
* `Dark+`
* `darkermatrix`
* `darkmatrix`
* `Darkside`
* `deep`
* `Desert`
* `DimmedMonokai`
* `Django`
* `DjangoRebornAgain`
* `DjangoSmooth`
* `Doom Peacock`
* `DoomOne`
* `DotGov`
* `Dracula`
* `Dracula+`
* `DraculaPlus`
* `duckbones`
* `Duotone Dark`
* `Earthsong`
* `Elemental`
* `Elementary`
* `ENCOM`
* `Espresso`
* `Espresso Libre`
* `Everblush`
* `Fahrenheit`
* `Fairyfloss`
* `Fideloper`
* `FirefoxDev`
* `Firewatch`
* `FishTank`
* `Flat`
* `Flatland`
* `Floraverse`
* `ForestBlue`
* `Framer`
* `FrontEndDelight`
* `FunForrest`
* `Galaxy`
* `Galizur`
* `Ganyu`
* `Github`
* `GitHub Dark`
* `Glacier`
* `Glorious`
* `Grape`
* `Grass`
* `Grey-green`
* `Gruvbox Light`
* `GruvboxDark`
* `GruvboxDarkHard`
* `Guezwhoz`
* `h4rithd`
* `h4rithd.com`
* `Hacktober`
* `Hardcore`
* `Harper`
* `HaX0R_BLUE`
* `HaX0R_GR33N`
* `HaX0R_R3D`
* `Highway`
* `Hipster Green`
* `Hivacruz`
* `Homebrew`
* `Hopscotch`
* `Hopscotch.256`
* `Horizon`
* `Hurtado`
* `Hybrid`
* `Hyper`
* `IC_Green_PPL`
* `IC_Orange_PPL`
* `iceberg-dark`
* `iceberg-light`
* `idea`
* `idleToes`
* `IR_Black`
* `iTerm2 Dark Background`
* `iTerm2 Default`
* `iTerm2 Light Background`
* `iTerm2 Pastel Dark Background`
* `iTerm2 Smoooooth`
* `iTerm2 Solarized Dark`
* `iTerm2 Solarized Light`
* `iTerm2 Tango Dark`
* `iTerm2 Tango Light`
* `Jackie Brown`
* `Japanesque`
* `Jellybeans`
* `JetBrains Darcula`
* `jubi`
* `Juicy Colors`
* `Kanagawa`
* `kanagawabones`
* `Kibble`
* `Kolorit`
* `Konsolas`
* `Lab Fox`
* `Laser`
* `Later This Evening`
* `Lavandula`
* `LiquidCarbon`
* `LiquidCarbonTransparent`
* `LiquidCarbonTransparentInverse`
* `lovelace`
* `Man Page`
* `Mariana`
* `Material`
* `MaterialDark`
* `MaterialDarker`
* `MaterialDesignColors`
* `MaterialOcean`
* `Mathias`
* `matrix`
* `Medallion`
* `midnight-in-mojave`
* `Mirage`
* `Misterioso`
* `Molokai`
* `MonaLisa`
* `Monokai Cmder`
* `Monokai Pro`
* `Monokai Pro (Filter Octagon)`
* `Monokai Pro (Filter Ristretto)`
* `Monokai Remastered`
* `Monokai Soda`
* `Monokai Vivid`
* `Moonlight II`
* `N0tch2k`
* `neobones_dark`
* `neobones_light`
* `Neon`
* `Neopolitan`
* `Neutron`
* `Night Owlish Light`
* `NightLion v1`
* `NightLion v2`
* `niji`
* `Nocturnal Winter`
* `nord`
* `nord-light`
* `Novel`
* `Obsidian`
* `Ocean`
* `Oceanic-Next`
* `OceanicMaterial`
* `Ollie`
* `OneDark`
* `OneHalfDark`
* `OneHalfLight`
* `OneStar`
* `Operator Mono Dark`
* `Overnight Slumber`
* `PaleNightHC`
* `Pandora`
* `Paraiso Dark`
* `PaulMillr`
* `PencilDark`
* `PencilLight`
* `Peppermint`
* `Piatto Light`
* `Pnevma`
* `Popping and Locking`
* `primary`
* `Primer`
* `Pro`
* `Pro Light`
* `Purple Rain`
* `purplepeter`
* `QB64 Super Dark Blue`
* `Rapture`
* `Raycast_Dark`
* `Raycast_Light`
* `rebecca`
* `Red Alert`
* `Red Planet`
* `Red Sands`
* `Relaxed`
* `Retro`
* `Retrowave`
* `Rippedcasts`
* `Rose Pine`
* `rose-pine`
* `rose-pine-dawn`
* `rose-pine-moon`
* `Rouge 2`
* `Royal`
* `Ryuuko`
* `Sakura`
* `Scarlet Protocol`
* `Seafoam Pastel`
* `SeaShells`
* `seoulbones_dark`
* `seoulbones_light`
* `Serendipity Midnight`
* `Serendipity Morning`
* `Serendipity Sunset`
* `Seti`
* `shades-of-purple`
* `Shaman`
* `Slate`
* `SleepyHollow`
* `Smyck`
* `Snazzy`
* `SoftServer`
* `Solarized Darcula`
* `Solarized Dark - Patched`
* `Solarized Dark Higher Contrast`
* `Sonoran Gothic`
* `Sonoran Sunrise`
* `Spacedust`
* `SpaceGray`
* `SpaceGray Eighties`
* `SpaceGray Eighties Dull`
* `Spiderman`
* `Spring`
* `Square`
* `Sublette`
* `Subliminal`
* `Sundried`
* `Symfonic`
* `synthwave`
* `synthwave-everything`
* `SynthwaveAlpha`
* `Tango Adapted`
* `Tango Half Adapted`
* `Teerb`
* `Terminal Basic`
* `Thayer Bright`
* `The Hulk`
* `Tinacious Design (Dark)`
* `Tinacious Design (Light)`
* `TokyoNight`
* `tokyonight`
* `tokyonight-day`
* `tokyonight-storm`
* `TokyoNightLight`
* `TokyoNightStorm`
* `Tomorrow`
* `Tomorrow Night`
* `Tomorrow Night Blue`
* `Tomorrow Night Bright`
* `Tomorrow Night Burns`
* `Tomorrow Night Eighties`
* `ToyChest`
* `Treehouse`
* `Twilight`
* `Ubuntu`
* `UltraDark`
* `UltraViolent`
* `UnderTheSea`
* `Unholy`
* `Unikitty`
* `Urple`
* `Vaughn`
* `VibrantInk`
* `vimbones`
* `Violet Dark`
* `Violet Light`
* `WarmNeon`
* `Wez`
* `Whimsy`
* `WildCherry`
* `wilmersdorf`
* `Wombat`
* `Wryan`
* `zenbones`
* `zenbones_dark`
* `zenbones_light`
* `Zenburn`
* `zenburned`
* `zenwritten_dark`
* `zenwritten_light`
* `Zeonica`



================================================
FILE: themes_test.go
================================================
package main

import (
	"errors"
	"reflect"
	"sort"
	"testing"
)

func TestFindAllThemes(t *testing.T) {
	themes, err := sortedThemeNames()
	if err != nil {
		t.Fatal(err)
	}
	expect := 348
	if l := len(themes); l != expect {
		t.Errorf("expected to load %d themes, got %d", expect, l)
	}
}

func TestFindTheme(t *testing.T) {
	tests := []struct {
		tname string
		theme string
		err   error
	}{
		{
			tname: "exact match",
			theme: "Catppuccin Latte",
			err:   nil,
		},
		{
			tname: "match found",
			theme: "caTppuccin ltt",
			err:   ThemeNotFoundError{"caTppuccin ltt", []string{"Catppuccin Latte"}},
		},
		{
			tname: "no match found",
			theme: "stArf1sh",
			err:   ThemeNotFoundError{"stArf1sh", []string{}},
		},
		{
			tname: "single char",
			theme: "s",
			err:   ThemeNotFoundError{"s", []string{}},
		},
		{
			tname: "empty string",
			theme: "",
			err:   ThemeNotFoundError{"", []string{}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tname, func(t *testing.T) {
			_, err := findTheme(tc.theme)
			if tc.err != nil {
				if err == nil {
					t.Fatal("expected an error:", tc.err)
				}
				// check we got the right error
				var perr ThemeNotFoundError
				if !errors.As(err, &perr) {
					t.Fatal(err)
				}
				gotErr := err.(ThemeNotFoundError)
				wantErr := tc.err.(ThemeNotFoundError)
				// check suggestions
				sort.Strings(gotErr.Suggestions)
				sort.Strings(wantErr.Suggestions)
				if !reflect.DeepEqual(gotErr.Suggestions, wantErr.Suggestions) {
					t.Fatalf("got != want. got: %v, want: %v", err, tc.err)
				}
				// check names
				if !reflect.DeepEqual(gotErr.Theme, wantErr.Theme) {
					t.Fatalf("got != want. got: %v, want: %v", err, tc.err)
				}
			}
			if err != nil && tc.err == nil {
				t.Fatal("unexpected error:", err)
			}
		})
	}
}



================================================
FILE: tty.go
================================================
// Package vhs tty.go spawns the ttyd process.
// It runs on the specified port and is generally meant to run in the background
// so that other processes (go-rod) can connect to the tty.
//
// xterm.js is used for rendering the terminal and can be adjusted using the Set command.
//
// Set FontFamily "DejaVu Sans Mono"
// Set FontSize 12
// Set Padding 50
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
)

// randomPort returns a random port number that is not in use.
func randomPort() int {
	addr, _ := net.Listen("tcp", ":0") //nolint:gosec
	_ = addr.Close()
	return addr.Addr().(*net.TCPAddr).Port
}

// buildTtyCmd builds the ttyd exec.Command on the given port.
func buildTtyCmd(port int, shell Shell) *exec.Cmd {
	args := []string{
		fmt.Sprintf("--port=%d", port),
		"--interface", "127.0.0.1",
		"-t", "rendererType=canvas",
		"-t", "disableResizeOverlay=true",
		"-t", "enableSixel=true",
		"-t", "customGlyphs=true",
		"--once", // will allow one connection and exit
		"--writable",
	}

	args = append(args, shell.Command...)

	cmd := exec.Command("ttyd", args...)
	if shell.Env != nil {
		cmd.Env = append(shell.Env, os.Environ()...)
	}
	return cmd
}



================================================
FILE: tty_unix.go
================================================
//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris
// +build darwin dragonfly freebsd linux netbsd openbsd solaris

package main

const defaultShell = bash



================================================
FILE: tty_windows.go
================================================
//go:build windows
// +build windows

package main

var defaultShell = cmdexe



================================================
FILE: vhs.go
================================================
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// VHS is the object that controls the setup.
type VHS struct {
	Options      *Options
	Errors       []error
	Page         *rod.Page
	browser      *rod.Browser
	TextCanvas   *rod.Element
	CursorCanvas *rod.Element
	mutex        *sync.Mutex
	started      bool
	recording    bool
	tty          *exec.Cmd
	totalFrames  int
	close        func() error
}

// Options is the set of options for the setup.
type Options struct {
	Shell         Shell
	FontFamily    string
	FontSize      int
	LetterSpacing float64
	LineHeight    float64
	TypingSpeed   time.Duration
	Theme         Theme
	Test          TestOptions
	Video         VideoOptions
	LoopOffset    float64
	WaitTimeout   time.Duration
	WaitPattern   *regexp.Regexp
	CursorBlink   bool
	Screenshot    ScreenshotOptions
	Style         StyleOptions
}

const (
	defaultFontSize      = 22
	defaultTypingSpeed   = 50 * time.Millisecond
	defaultLineHeight    = 1.0
	defaultLetterSpacing = 1.0
	fontsSeparator       = ","
	defaultCursorBlink   = true
	defaultWaitTimeout   = 15 * time.Second
)

var defaultWaitPattern = regexp.MustCompile(">$")

var defaultFontFamily = withSymbolsFallback(strings.Join([]string{
	"JetBrains Mono",
	"DejaVu Sans Mono",
	"Menlo",
	"Bitstream Vera Sans Mono",
	"Inconsolata",
	"Roboto Mono",
	"Hack",
	"Consolas",
	"ui-monospace",
	"monospace",
}, fontsSeparator))

var symbolsFallback = []string{
	"Apple Symbols",
}

func withSymbolsFallback(font string) string {
	return font + fontsSeparator + strings.Join(symbolsFallback, fontsSeparator)
}

// DefaultVHSOptions returns the default set of options to use for the setup function.
func DefaultVHSOptions() Options {
	style := DefaultStyleOptions()
	video := DefaultVideoOptions()
	video.Style = style
	screenshot := NewScreenshotOptions(video.Input, style)

	return Options{
		FontFamily:    defaultFontFamily,
		FontSize:      defaultFontSize,
		LetterSpacing: defaultLetterSpacing,
		LineHeight:    defaultLineHeight,
		TypingSpeed:   defaultTypingSpeed,
		Shell:         Shells[defaultShell],
		Theme:         DefaultTheme,
		CursorBlink:   defaultCursorBlink,
		Video:         video,
		Screenshot:    screenshot,
		WaitTimeout:   defaultWaitTimeout,
		WaitPattern:   defaultWaitPattern,
	}
}

// New sets up ttyd and go-rod for recording frames.
func New() VHS {
	mu := &sync.Mutex{}
	opts := DefaultVHSOptions()
	return VHS{
		Options:   &opts,
		recording: true,
		mutex:     mu,
	}
}

// Start starts ttyd, browser and everything else needed to create the gif.
func (vhs *VHS) Start() error {
	vhs.mutex.Lock()
	defer vhs.mutex.Unlock()

	if vhs.started {
		return fmt.Errorf("vhs is already started")
	}

	port := randomPort()
	vhs.tty = buildTtyCmd(port, vhs.Options.Shell)
	if err := vhs.tty.Start(); err != nil {
		return fmt.Errorf("could not start tty: %w", err)
	}

	path, _ := launcher.LookPath()
	enableNoSandbox := os.Getenv("VHS_NO_SANDBOX") != ""
	u, err := launcher.New().Leakless(false).Bin(path).NoSandbox(enableNoSandbox).Launch()
	if err != nil {
		return fmt.Errorf("could not launch browser: %w", err)
	}
	browser := rod.New().ControlURL(u).MustConnect()
	page, err := browser.Page(proto.TargetCreateTarget{URL: fmt.Sprintf("http://localhost:%d", port)})
	if err != nil {
		return fmt.Errorf("could not open ttyd: %w", err)
	}

	vhs.browser = browser
	vhs.Page = page
	vhs.close = vhs.browser.Close
	vhs.started = true
	return nil
}

// Setup sets up the VHS instance and performs the necessary actions to reflect
// the options that are default and set by the user.
func (vhs *VHS) Setup() {
	// Set Viewport to the correct size, accounting for the padding that will be
	// added during the render.
	padding := vhs.Options.Video.Style.Padding
	margin := 0
	if vhs.Options.Video.Style.MarginFill != "" {
		margin = vhs.Options.Video.Style.Margin
	}
	bar := 0
	if vhs.Options.Video.Style.WindowBar != "" {
		bar = vhs.Options.Video.Style.WindowBarSize
	}
	width := vhs.Options.Video.Style.Width - double(padding) - double(margin)
	height := vhs.Options.Video.Style.Height - double(padding) - double(margin) - bar
	vhs.Page = vhs.Page.MustSetViewport(width, height, 0, false)

	// Find xterm.js canvases for the text and cursor layer for recording.
	vhs.TextCanvas, _ = vhs.Page.Element("canvas.xterm-text-layer")
	vhs.CursorCanvas, _ = vhs.Page.Element("canvas.xterm-cursor-layer")

	// Apply options to the terminal
	// By this point the setting commands have been executed, so the `opts` struct is up to date.
	vhs.Page.MustEval(fmt.Sprintf("() => { term.options = { fontSize: %d, fontFamily: '%s', letterSpacing: %f, lineHeight: %f, theme: %s, cursorBlink: %t } }",
		vhs.Options.FontSize, vhs.Options.FontFamily, vhs.Options.LetterSpacing,
		vhs.Options.LineHeight, vhs.Options.Theme.String(), vhs.Options.CursorBlink))

	// Fit the terminal into the window
	vhs.Page.MustEval("term.fit")

	_ = os.RemoveAll(vhs.Options.Video.Input)
	_ = os.MkdirAll(vhs.Options.Video.Input, 0o750)
}

const cleanupWaitTime = 100 * time.Millisecond

// Terminate cleans up a VHS instance and terminates the go-rod browser and ttyd
// processes.
//
//nolint:wrapcheck
func (vhs *VHS) terminate() error {
	// Give some time for any commands executed (such as `rm`) to finish.
	//
	// If a user runs a long running command, they must sleep for the required time
	// to finish.
	time.Sleep(cleanupWaitTime)

	// Tear down the processes we started.
	vhs.browser.MustClose()
	return vhs.tty.Process.Kill()
}

// Cleanup individual frames.
//
//nolint:wrapcheck
func (vhs *VHS) Cleanup() error {
	err := os.RemoveAll(vhs.Options.Video.Input)
	if err != nil {
		return err
	}
	return os.RemoveAll(vhs.Options.Screenshot.input)
}

// Render starts rendering the individual frames into a video.
func (vhs *VHS) Render() error {
	// Apply Loop Offset by modifying frame sequence
	if err := vhs.ApplyLoopOffset(); err != nil {
		return err
	}

	// Generate the video(s) with the frames.
	var cmds []*exec.Cmd
	cmds = append(cmds, MakeGIF(vhs.Options.Video))
	cmds = append(cmds, MakeMP4(vhs.Options.Video))
	cmds = append(cmds, MakeWebM(vhs.Options.Video))
	cmds = append(cmds, MakeScreenshots(vhs.Options.Screenshot)...)

	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			log.Println(string(out))
		}
	}

	return nil
}

// ApplyLoopOffset by modifying frame sequence.
func (vhs *VHS) ApplyLoopOffset() error {
	if vhs.totalFrames <= 0 {
		return errors.New("no frames")
	}

	loopOffsetPercentage := vhs.Options.LoopOffset

	// Calculate # of frames to offset from LoopOffset percentage
	loopOffsetFrames := int(math.Ceil(loopOffsetPercentage / 100.0 * float64(vhs.totalFrames)))

	// Take care of overflow and keep track of exact offsetPercentage
	loopOffsetFrames = loopOffsetFrames % vhs.totalFrames

	// No operation if nothing to offset
	if loopOffsetFrames <= 0 {
		return nil
	}

	// Move all frames in [offsetStart, offsetEnd] to end of frame sequence
	offsetStart := vhs.Options.Video.StartingFrame
	offsetEnd := loopOffsetFrames

	// New starting frame will be the next frame after offsetEnd
	vhs.Options.Video.StartingFrame = offsetEnd + 1

	// Rename all text and cursor frame files in the range concurrently
	errCh := make(chan error)
	doneCh := make(chan bool)
	var wg sync.WaitGroup

	for counter := offsetStart; counter <= offsetEnd; counter++ {
		wg.Add(1)
		go func(frameNum int) {
			defer wg.Done()
			offsetFrameNum := frameNum + vhs.totalFrames
			if err := os.Rename(
				filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(cursorFrameFormat, frameNum)),
				filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(cursorFrameFormat, offsetFrameNum)),
			); err != nil {
				errCh <- fmt.Errorf("error applying offset to cursor frame: %w", err)
			}
		}(counter)

		wg.Add(1)
		go func(frameNum int) {
			defer wg.Done()
			offsetFrameNum := frameNum + vhs.totalFrames
			if err := os.Rename(
				filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(textFrameFormat, frameNum)),
				filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(textFrameFormat, offsetFrameNum)),
			); err != nil {
				errCh <- fmt.Errorf("error applying offset to text frame: %w", err)
			}
		}(counter)
	}

	go func() {
		wg.Wait()
		close(doneCh)
	}()

	select {
	case <-doneCh:
		return nil
	case err := <-errCh:
		// Bail out in case of an error while renaming
		return err
	}
}

const quality = 1.0

// Record begins the goroutine which captures images from the xterm.js canvases.
func (vhs *VHS) Record(ctx context.Context) <-chan error {
	ch := make(chan error)
	interval := time.Second / time.Duration(vhs.Options.Video.Framerate)

	//nolint: mnd
	go func() {
		counter := 0
		start := time.Now()
		for {
			select {
			case <-ctx.Done():
				_ = vhs.terminate()

				// Save total # of frames for offset calculation
				vhs.totalFrames = counter

				// Signal caller that we're done recording.
				close(ch)
				return

			case <-time.After(interval - time.Since(start)):
				// record last attempt
				start = time.Now()

				if !vhs.recording {
					continue
				}
				if vhs.Page == nil {
					continue
				}

				cursor, cursorErr := vhs.CursorCanvas.CanvasToImage("image/png", quality)
				text, textErr := vhs.TextCanvas.CanvasToImage("image/png", quality)
				if textErr != nil || cursorErr != nil {
					ch <- fmt.Errorf("error: %v, %v", textErr, cursorErr)
					continue
				}

				counter++
				if err := os.WriteFile(
					filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(cursorFrameFormat, counter)),
					cursor,
					0o600,
				); err != nil {
					ch <- fmt.Errorf("error writing cursor frame: %w", err)
					continue
				}
				if err := os.WriteFile(
					filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(textFrameFormat, counter)),
					text,
					0o600,
				); err != nil {
					ch <- fmt.Errorf("error writing text frame: %w", err)
					continue
				}

				// Capture current frame and disable frame capturing
				if vhs.Options.Screenshot.frameCapture {
					vhs.Options.Screenshot.makeScreenshot(counter)
				}
			}
		}
	}()

	return ch
}

// ResumeRecording indicates to VHS that the recording should be resumed.
func (vhs *VHS) ResumeRecording() {
	vhs.mutex.Lock()
	defer vhs.mutex.Unlock()

	vhs.recording = true
}

// PauseRecording indicates to VHS that the recording should be paused.
func (vhs *VHS) PauseRecording() {
	vhs.mutex.Lock()
	defer vhs.mutex.Unlock()

	vhs.recording = false
}

// ScreenshotNextFrame indicates to VHS that screenshot of next frame must be taken.
func (vhs *VHS) ScreenshotNextFrame(path string) {
	vhs.mutex.Lock()
	defer vhs.mutex.Unlock()

	vhs.Options.Screenshot.enableFrameCapture(path)
}



================================================
FILE: video.go
================================================
// Package vhs video.go spawns the ffmpeg process to convert the frames,
// collected by go-rod's  screenshots into the input folder, to a GIF, WebM,
// MP4.
//
// MakeGIF takes several options to modify the behaviour of the ffmpeg process,
// which can be configured through the Set command.
//
// Set MaxColors 256
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	textFrameFormat   = "frame-text-%05d.png"
	cursorFrameFormat = "frame-cursor-%05d.png"
)

const (
	mp4  = ".mp4"
	webm = ".webm"
	gif  = ".gif"
)

// randomDir returns a random temporary directory to be used for storing frames
// from screenshots of the terminal.
func randomDir() string {
	tmp, err := os.MkdirTemp(os.TempDir(), "vhs")
	if err != nil {
		log.Printf("Error creating temporary directory: %v", err)
	}
	return tmp
}

// VideoOutputs is a mapping from file type to file path for all video outputs
// of VHS.
type VideoOutputs struct {
	GIF    string
	WebM   string
	MP4    string
	Frames string
}

// VideoOptions is the set of options for converting frames to a GIF.
type VideoOptions struct {
	Framerate     int
	PlaybackSpeed float64
	Input         string
	MaxColors     int
	Output        VideoOutputs
	StartingFrame int
	Style         *StyleOptions
}

const (
	defaultFramerate     = 50
	defaultStartingFrame = 1
)

// DefaultVideoOptions is the set of default options for converting frames
// to a GIF, which are used if they are not overridden.
func DefaultVideoOptions() VideoOptions {
	return VideoOptions{
		Framerate:     defaultFramerate,
		Input:         randomDir(),
		MaxColors:     defaultMaxColors,
		Output:        VideoOutputs{GIF: "", WebM: "", MP4: "", Frames: ""},
		PlaybackSpeed: defaultPlaybackSpeed,
		StartingFrame: defaultStartingFrame,
	}
}

func marginFillIsColor(marginFill string) bool {
	return strings.HasPrefix(marginFill, "#")
}

// makeMedia takes a list of images (as frames) and converts them to a GIF/WebM/MP4.
func makeMedia(opts VideoOptions, targetFile string) *exec.Cmd {
	if targetFile == "" {
		return nil
	}

	log.Println(GrayStyle.Render("Creating " + targetFile + "..."))
	ensureDir(targetFile)

	//nolint:gosec
	return exec.Command(
		"ffmpeg",
		buildFFopts(opts, targetFile)...,
	)
}

// ensureDir ensures that the file path of the output can be created by
// creating all the necessary nested folders.
func ensureDir(output string) {
	err := os.MkdirAll(filepath.Dir(output), 0o750)
	if err != nil {
		fmt.Println(ErrorStyle.Render("Unable to create output directory: "), output)
	}
}

// buildFFopts assembles an ffmpeg command from some VideoOptions.
func buildFFopts(opts VideoOptions, targetFile string) []string {
	var args []string
	streamCounter := 2

	streamBuilder := NewStreamBuilder(streamCounter, opts.Input, opts.Style)

	// Input frame options, used no matter what
	// Stream 0: text frames
	// Stream 1: cursor frames
	streamBuilder.args = append(streamBuilder.args,
		"-y",
		"-r", fmt.Sprint(opts.Framerate),
		"-start_number", fmt.Sprint(opts.StartingFrame),
		"-i", filepath.Join(opts.Input, textFrameFormat),
		"-r", fmt.Sprint(opts.Framerate),
		"-start_number", fmt.Sprint(opts.StartingFrame),
		"-i", filepath.Join(opts.Input, cursorFrameFormat),
	)

	streamBuilder = streamBuilder.
		WithMargin().
		WithBar().
		WithCorner()

	filterBuilder := NewVideoFilterBuilder(&opts).
		WithWindowBar(streamBuilder.barStream).
		WithBorderRadius(streamBuilder.cornerStream).
		WithMarginFill(streamBuilder.marginStream)

	// Format-specific options
	switch filepath.Ext(targetFile) {
	case gif:
		filterBuilder = filterBuilder.WithGIF()
	case webm:
		streamBuilder = streamBuilder.WithWebm()
	case mp4:
		streamBuilder = streamBuilder.WithMP4()
	}

	args = append(args, streamBuilder.Build()...)
	args = append(args, filterBuilder.Build()...)
	args = append(args, targetFile)

	return args
}

// MakeGIF takes a list of images (as frames) and converts them to a GIF.
func MakeGIF(opts VideoOptions) *exec.Cmd {
	return makeMedia(opts, opts.Output.GIF)
}

// MakeWebM takes a list of images (as frames) and converts them to a WebM.
func MakeWebM(opts VideoOptions) *exec.Cmd {
	return makeMedia(opts, opts.Output.WebM)
}

// MakeMP4 takes a list of images (as frames) and converts them to an MP4.
func MakeMP4(opts VideoOptions) *exec.Cmd {
	return makeMedia(opts, opts.Output.MP4)
}



================================================
FILE: .golangci.yml
================================================
version: "2"
run:
  tests: false
linters:
  enable:
    - bodyclose
    - exhaustive
    - goconst
    - godot
    - gomoddirectives
    - goprintffuncname
    - gosec
    - misspell
    - nakedret
    - nestif
    - nilerr
    - noctx
    - nolintlint
    - prealloc
    - revive
    - rowserrcheck
    - sqlclosecheck
    - tparallel
    - unconvert
    - unparam
    - whitespace
    - wrapcheck
  exclusions:
    rules:
      - text: '(slog|log)\.\w+'
        linters:
          - noctx
    generated: lax
    presets:
      - common-false-positives
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
formatters:
  enable:
    - gofumpt
    - goimports
  exclusions:
    generated: lax



================================================
FILE: .goreleaser.yml
================================================
version: 2

includes:
  - from_url:
      url: charmbracelet/meta/main/goreleaser-vhs.yaml

variables:
  main: "."
  description: "A tool for recording terminal GIFs"
  github_url: "https://github.com/charmbracelet/vhs"
  maintainer: "Maas Lalani <maas@charm.sh>"
  brew_commit_author_name: "Maas Lalani"
  brew_commit_author_email: "maas@charm.sh"



================================================
FILE: examples/README.md
================================================
# Examples

### Gum

Example of recording a demo of [Gum](https://github.com/charmbracelet/gum)
with VHS.

#### Gum File

<img alt="gum file demo with VHS" src="./gum/file.gif" width="600" />

```
Output file.gif

Type "gum file ./src"
Sleep 1s
Enter
Sleep 2s
Down@500ms 4
Up@500ms 1
Sleep 1s
Enter
Sleep 1s
Down@500ms 4
Sleep 1s
Up@500ms 2
Sleep 2s
```

#### Gum Pager

<img alt="gum pager demo with VHS" src="./gum/pager.gif" width="600" />

```
Output pager.gif

Set Padding 20
Set FontSize 16
Set Height 600

Type "gum pager < ~/src/gum/README.md --border normal"
Sleep 1s
Enter
Sleep 2s
Down@25ms 40
Sleep 1s
Up@25ms 30
Sleep 1s
Down@25ms 20
Sleep 3s
```

#### Gum Table

<img alt="gum table demo with VHS" src="./gum/table.gif" width="600" />

```
Output table.gif

Type "gum table < superhero.csv -w 2,12,5,6,6,8,4,20 --height 10"
Enter
Sleep 1s
Down@200ms 10
Sleep 1s
Down@200ms 10
Sleep 1s
Up@200ms 10
Sleep 1s
Enter
Sleep 3s
```

### GitHub CLI

Examples recorded with VHS for the GitHub CLI (`gh`):

#### Issues

<img alt="Simple gh issue demo" src="./gh-cli/gh-issue.gif" width="600" />


```
Output gh-issue.gif

Type "gh issue list"
Sleep 500ms
Enter 1
Sleep 4s

Ctrl+L
Sleep 500ms

Type "gh issue view 19"
Sleep 500ms
Enter

Sleep 5s
```

#### Pull Requests

<img alt="Simple gh pr demo" src="./gh-cli/gh-pr.gif" width="600" />

```
Output gh-pr.gif

Type "gh pr list --state all"
Sleep 500ms
Enter

Sleep 5s
```

### Bubble Tea

Examples recorded with VHS for Bubble Tea.

* [GIFS Renders](https://github.com/charmbracelet/bubbletea/tree/master/examples)
* [Tape Files](./bubbletea)

### jqp

Example of recording a demo of [`jqp`](https://github.com/noahgorstein/jqp)
with VHS.

<img alt="Simple jqp demo with VHS" src="./jqp/jqp.gif" width="600" />

### Glow

Example of recording a demo of [Glow](https://github.com/charmbracelet/glow)
with VHS.

#### Glow Simple

<img alt="Simple glow demo with VHS" src="./glow/glow-simple.gif" width="600" />

```
Output glow-simple.ascii
Output glow-simple.gif

Set Width 1000
Set Height 1000

Type "glow"
Enter
Sleep 1s
Enter
Sleep 1s
Escape
Sleep 1s
Type "q"
Sleep 1s
```

#### Glow

<img alt="Glow demo with VHS" src="./glow/vhs-glow.gif" />

```
Output vhs-glow.gif
Output glow.ascii

Set Width 1600
Set Height 1040

Sleep 1s

Type "glow"

Sleep 100ms

Enter

Sleep 1s

Hide
Tab
Type "/artichoke"
Enter
Down 2
Show

Sleep 0.5s

Down 20

Hide
Escape
Type "l"
Down 5
Show

Sleep 1s
Up@400ms 5

Hide
Type "/ulysses"
Enter
Show

Sleep 0.5s

Down@200ms 20

Hide
Escape
Type "/"
Show

Sleep 0.5s

Type@500ms "todo"
Sleep 1

Hide
Escape
Type "/ulysses"
Enter
Show

Sleep 0.5s

Type@750ms "????"

Hide
Escape
Type "/artichoke"
Enter
Type "m"
Ctrl+A
Right 4
Show

Sleep 1s
Type@250ms "Tasty "
Sleep 1s

Hide
Escape
Down 5
Type "m"
Ctrl+U
Show

Sleep 1s
Type@150ms "Your new internet thing"
Sleep 3s

Hide
Ctrl+C
Show
```



================================================
FILE: examples/demo.tape
================================================
# VHS documentation
#
# Output:
#   Output <path>.gif               Create a GIF output at the given <path>
#   Output <path>.mp4               Create an MP4 output at the given <path>
#   Output <path>.webm              Create a WebM output at the given <path>
#
# Require:
#   Require <string>                Ensure a program is on the $PATH to proceed
#
# Settings:
#   Set FontSize <number>           Set the font size of the terminal
#   Set FontFamily <string>         Set the font family of the terminal
#   Set Height <number>             Set the height of the terminal
#   Set Width <number>              Set the width of the terminal
#   Set LetterSpacing <float>       Set the font letter spacing (tracking)
#   Set LineHeight <float>          Set the font line height
#   Set LoopOffset <float>%         Set the starting frame offset for the GIF loop
#   Set Theme <json|string>         Set the theme of the terminal
#   Set Padding <number>            Set the padding of the terminal
#   Set Framerate <number>          Set the framerate of the recording
#   Set PlaybackSpeed <float>       Set the playback speed of the recording
#   Set MarginFill <file|#000000>   Set the file or color the margin will be filled with.
#   Set Margin <number>             Set the size of the margin. Has no effect if MarginFill isn't set.
#   Set BorderRadius <number>       Set terminal border radius, in pixels.
#   Set WindowBar <string>          Set window bar type. (one of: Rings, RingsRight, Colorful, ColorfulRight)
#   Set WindowBarSize <number>      Set window bar size, in pixels. Default is 40.
#   Set TypingSpeed <time>          Set the typing speed of the terminal. Default is 50ms.
#
# Sleep:
#   Sleep <time>                    Sleep for a set amount of <time> in seconds
#
# Type:
#   Type[@<time>] "<characters>"    Type <characters> into the terminal with a
#                                   <time> delay between each character
#
# Keys:
#   Escape[@<time>] [number]        Press the Escape key
#   Backspace[@<time>] [number]     Press the Backspace key
#   Delete[@<time>] [number]        Press the Delete key
#   Insert[@<time>] [number]        Press the Insert key
#   Down[@<time>] [number]          Press the Down key
#   Enter[@<time>] [number]         Press the Enter key
#   Space[@<time>] [number]         Press the Space key
#   Tab[@<time>] [number]           Press the Tab key
#   Left[@<time>] [number]          Press the Left Arrow key
#   Right[@<time>] [number]         Press the Right Arrow key
#   Up[@<time>] [number]            Press the Up Arrow key
#   Down[@<time>] [number]          Press the Down Arrow key
#   PageUp[@<time>] [number]        Press the Page Up key
#   PageDown[@<time>] [number]      Press the Page Down key
#   Ctrl+<key>                      Press the Control key + <key> (e.g. Ctrl+C)
#
# Display:
#   Hide                            Hide the subsequent commands from the output
#   Show                            Show the subsequent commands in the output

Output examples/demo.gif

Require echo

Set Shell "bash"
Set FontSize 32
Set Width 1200
Set Height 600

Type "echo 'Welcome to VHS!'" Sleep 500ms  Enter

Sleep 5s



================================================
FILE: examples/demo.webm
================================================
[Binary file]


================================================
FILE: examples/meta.tape
================================================
Output examples/meta.webm
Output examples/meta.mp4

Set Width 1920
Set Height 1080
Set FontSize 32
Set Framerate 30
Set Theme { "brightGreen": "#00D787", "brightYellow": "#FE5F86", "yellow": "#FFFFFF", "brightBlue": "#875FFF" }

Hide
Type "cp examples/welcome.tape cassette.tape && clear" Enter
Show

Type "vhs < cassette.tape" Sleep 0.5 Enter

Sleep 30s

Hide
Type "rm cassette.tape" Enter



================================================
FILE: examples/screenshot.tape
================================================
Output examples/screenshot.gif

Set FontSize 32

Type "echo 'Hello world'"
Enter
Sleep 500ms

Screenshot examples/hello_world.png

Type "echo 'See your screenshot: examples/hello_world.png'"
Enter
Sleep 1.5s



================================================
FILE: examples/vhs-promo.webm
================================================
[Binary file]


================================================
FILE: examples/welcome.tape
================================================
# Render the output GIF to demo.gif
Output examples/welcome.gif
Output examples/frames/

# Set up a 1200x600 frame with 46px font size.
Set FontSize 46
Set Height 600
Set Width 1200
Set TypingSpeed 40ms

Type "Welcome to VHS!"
Sleep 0.5s
Ctrl+C
Sleep 0.5s

Type "A tool for writing GIFs as code."
Sleep 0.5s
Left 14
Sleep 0.5s
Type " terminal"
Sleep 1s
Ctrl+E
Sleep 0.5s
Ctrl+U
Sleep 0.5s

Type 'echo "Demo your CLIs and TUIs."'
Sleep 0.5s
Enter
Sleep 0.5s

Type "Let's take it for a spin"
Left 5

Sleep 0.5s
Ctrl+U
Sleep 0.5s
Type "gum"

Sleep 0.5s
Ctrl+E
Sleep 0.5s

Type " -s line -- sleep 2.5"
Sleep 0.5s
Enter

Sleep 3s

Type "clear"

Sleep 0.5s

Enter



================================================
FILE: examples/bubbletea/altscreen-toggle.tape
================================================
Output examples/bubbletea/altscreen-toggle.gif

Hide
Type "go build -o altscreen-toggle ."
Enter
Type "clear"
Enter
Show

Type "./altscreen-toggle"
Enter
Sleep 0.5
Space@0.5 4

Type "q"
Sleep 1

Hide
Type "rm ./altscreen-toggle"
Enter



================================================
FILE: examples/bubbletea/chat.tape
================================================
Output examples/bubbletea/chat.gif

Hide
Type "go build -o chat ."
Enter
Type "clear"
Enter
Show

Type "./chat"
Enter
Sleep 0.5
Type "Hello, Chat Room" Sleep .25
Enter
Sleep 0.5
Type "!!!" Sleep .25
Enter
Sleep 1

Hide
Ctrl+C
Type "rm chat"
Enter



================================================
FILE: examples/bubbletea/composable-views.tape
================================================
Output examples/bubbletea/composable-views.gif

Hide
Type "go build -o views ."
Enter
Type "clear"
Enter
Show

Type "./views"
Enter
Sleep 0.5
Tab@1 4
Sleep 0.5
Type "n"
Tab
Sleep 0.5
Type@250ms "nnnn"
Sleep 1

Hide
Ctrl+C
Type "rm views"
Enter



================================================
FILE: examples/bubbletea/credit-card-form.tape
================================================
Output examples/bubbletea/credit-card-form.gif

Hide
Type "go build -o credit-card ."
Enter
Type "clear"
Enter
Show

Type "./credit-card"
Enter
Sleep 0.5

Type "1234 5678 9012 3456"
Sleep .3 Tab Sleep .3
Type "12/34"
Sleep .3 Tab Sleep .3
Type "123"
Sleep 1

Hide
Ctrl+C
Type "rm credit-card"
Enter



================================================
FILE: examples/bubbletea/debounce.tape
================================================
Output examples/bubbletea/debounce.gif

Hide
Type "go build -o debounce ."
Enter
Type "clear"
Enter
Show

Type "./debounce"
Enter
Sleep 0.5

Space@250ms 10
Sleep 1

Hide
Ctrl+C
Type "rm debounce"
Enter



================================================
FILE: examples/bubbletea/exec.tape
================================================
Output examples/bubbletea/exec.gif

Hide
Type "go build -o exec ."
Enter
Type "clear"
Enter
Show

Type "EDITOR=nano ./exec"
Enter
Sleep 0.5

Type@0.5 "aaaa"
Sleep 1

Type@0.5 "e"
Type "Hello, EDITOR!"
Sleep 1
Ctrl+X
Sleep 0.5
Type "n"
Sleep 1

Hide
Type "q"
Type "rm exec"
Enter



================================================
FILE: examples/bubbletea/fullscreen.tape
================================================
Output examples/bubbletea/fullscreen.gif

Hide
Type "go build -o fullscreen ."
Enter
Type "clear"
Enter
Show

Type "./fullscreen"
Sleep 0.5
Enter

Sleep 4

Hide
Type "rm fullscreen"
Enter



================================================
FILE: examples/bubbletea/glamour.tape
================================================
Output examples/bubbletea/glamour.gif
Set Height 750
Set FontSize 16

Hide
Type "go build -o glamour ."
Enter
Type "clear"
Enter
Show

Type "./glamour"
Enter
Sleep 1

Down@10ms 25

Sleep 1

Hide
Type "q"
Type "rm glamour"
Enter
Show



================================================
FILE: examples/bubbletea/help.tape
================================================
Output examples/bubbletea/help.gif

Hide
Type "go build -o help ."
Enter
Type "clear"
Enter
Show

Type "./help"
Enter
Sleep 0.5

Type@1 "?"

Up@0.5
Down@0.5
Left@0.5
Right@0.5

Type@1 "?"

Type "q"

Sleep 1

Hide
Type "rm help"
Enter



================================================
FILE: examples/bubbletea/http.tape
================================================
Output examples/bubbletea/http.gif

Hide
Type "go build -o http ."
Enter
Type "clear"
Enter
Show

Type "./http"
Enter
Sleep 2

Hide
Ctrl+C
Type "rm http"
Enter



================================================
FILE: examples/bubbletea/list-default.tape
================================================
Output examples/bubbletea/list-default.gif
Set FontSize 16

Hide
Type "go build -o list-default ."
Enter
Type "clear"
Enter
Show

Type "./list-default"
Enter
Sleep 0.5

Down@250ms 3
Right@250ms 3

Type "/"
Sleep 0.5

Type "nutel"
Enter
Sleep 0.5
Type "?"
Sleep 0.5
Type "?"
Sleep 0.5
Escape@250ms 2

Hide
Ctrl+C
Type "rm list-default"
Enter



================================================
FILE: examples/bubbletea/list-fancy.tape
================================================
Output examples/bubbletea/list-fancy.gif
Set FontSize 14

Hide
Type "go build -o list-fancy ."
Enter
Type "clear"
Enter
Show

Type "./list-fancy"
Enter
Sleep 0.5

Down@250ms 3
Enter
Sleep 0.5
Type "x"
Sleep 0.5
Type "?"
Sleep 0.5
Type@150ms "aaaa"
Type@150ms "xxxx"

Hide
Ctrl+C
Type "rm list-fancy"
Enter



================================================
FILE: examples/bubbletea/list-simple.tape
================================================
Output examples/bubbletea/list-simple.gif
Set FontSize 18

Hide
Type "go build -o list-simple ."
Enter
Type "clear"
Enter
Show

Type "./list-simple"
Enter
Sleep 0.5

Down@250ms 3
Enter
Sleep 1

Hide
Ctrl+C
Type "rm list-simple"
Enter



================================================
FILE: examples/bubbletea/package-manager.tape
================================================
Output examples/bubbletea/package-manager.gif

Hide
Type "go build -o package-manager ."
Enter
Type "clear"
Enter
Show

Type "./package-manager"
Enter
Sleep 0.5

Sleep 10

Hide
Ctrl+C
Type "rm package-manager"
Enter
Show



================================================
FILE: examples/bubbletea/pager.tape
================================================
Output examples/bubbletea/pager.gif
Set FontSize 16

Hide
Type "go build -o pager ."
Enter
Type "clear"
Enter
Show

Type "./pager"
Enter
Sleep 0.5

Down@25ms 20

Hide
Type "q"
Type "rm pager"
Enter



================================================
FILE: examples/bubbletea/paginator.tape
================================================
Output examples/bubbletea/paginator.gif
Set FontSize 12
Set Padding 36

Hide
Type "go build -o paginator ."
Enter
Type "clear"
Enter
Show

Type "./paginator"
Enter
Sleep 1

Right@250ms 10
Sleep 1
Left@250ms 10
Sleep 1

Hide
Ctrl+C
Type "rm paginator"
Enter



================================================
FILE: examples/bubbletea/pipe.tape
================================================
Output examples/bubbletea/pipe.gif

Hide
Type "go build -o pipe . && clear"
Enter
Show

Type "echo 'Hello' | ./pipe"
Enter
Sleep 1

Type ", world!"
Sleep 0.5
Enter
Sleep 1

Hide
Ctrl+C
Type "rm pipe"
Enter



================================================
FILE: examples/bubbletea/progress-animated.tape
================================================
Output examples/bubbletea/progress-animated.gif

Hide
Type "go build -o progress-animated ."
Enter
Type "clear"
Enter
Show

Type "./progress-animated"
Enter
Sleep 1

Sleep 5

Hide
Ctrl+C
Type "rm progress-animated"
Enter
Show



================================================
FILE: examples/bubbletea/progress-static.tape
================================================
Output examples/bubbletea/progress-static.gif

Hide
Type "go build -o progress-static ."
Enter
Type "clear"
Enter
Show

Type "./progress-static"
Enter

Sleep 5

Hide
Ctrl+C
Type "rm progress-static"
Enter



================================================
FILE: examples/bubbletea/realtime.tape
================================================
Output examples/bubbletea/realtime.gif

Hide
Type "go build -o realtime ."
Enter
Type "clear"
Enter
Show

Type "./realtime"
Enter
Sleep 0.5

Sleep 2
Space # Exit
Sleep 1

Hide
Ctrl+C
Type "rm realtime"
Enter



================================================
FILE: examples/bubbletea/result.tape
================================================
Output examples/bubbletea/result.gif

Hide
Type "go build -o result ."
Enter
Type "clear"
Enter
Show

Type "./result"
Enter
Sleep 0.5

Down@250ms 2
Up@250ms 2
Enter
Sleep 1

Hide
Ctrl+C
Type "rm result"
Enter



================================================
FILE: examples/bubbletea/send-msg.tape
================================================
Output examples/bubbletea/send-msg.gif

Hide
Type "go build -o send-msg ."
Enter
Type "clear"
Enter
Show

Type "./send-msg"
Enter
Sleep 3
Space
Sleep 1

Hide
Ctrl+C
Type "rm send-msg"
Enter



================================================
FILE: examples/bubbletea/sequence.tape
================================================
Output examples/bubbletea/sequence.gif

Hide
Type "go build -o sequence ."
Enter
Type "clear"
Enter
Show

Type "./sequence"
Enter

Sleep 3

Hide
Ctrl+C
Type "rm sequence"
Enter



================================================
FILE: examples/bubbletea/simple.tape
================================================
Output examples/bubbletea/simple.gif

Hide
Type "go build -o simple ."
Enter
Type "clear"
Enter
Show

Type "./simple"
Enter
Sleep 0.5

Sleep 3

Hide
Ctrl+C
Type "rm simple"
Enter



================================================
FILE: examples/bubbletea/spinner.tape
================================================
Output examples/bubbletea/spinner.gif

Hide
Type "go build -o spinner ."
Enter
Type "clear"
Enter
Show

Type "./spinner"
Enter
Sleep 0.5

Sleep 3
Type "q"
Sleep 0.5

Hide
Ctrl+C
Type "rm spinner"
Enter



================================================
FILE: examples/bubbletea/spinners.tape
================================================
Output examples/bubbletea/spinners.gif

Hide
Type "go build -o spinners ."
Enter
Type "clear"
Enter
Show

Type "./spinners"
Enter
Sleep 3
Right@1 5
Sleep 1

Hide
Ctrl+C
Type "rm spinners"
Enter



================================================
FILE: examples/bubbletea/split-editors.tape
================================================
Output examples/bubbletea/split-editors.gif
Set FontSize 16

Hide
Type "go build -o split-editors ."
Enter
Type "clear"
Enter
Show

Type "./split-editors"
Enter
Sleep 1

Type "Hello, there!"
Sleep 0.5
Tab
Sleep 0.5
Type "Hi!"
Sleep 0.5
Enter
Type "How are you?"
Sleep 0.5
Tab
Sleep 0.5
Ctrl+U
Sleep 0.5
Type "I'm good! Thanks for asking :)"
Sleep .5
Enter
Sleep 0.5
Ctrl+N
Sleep 0.5
Tab@250ms 2
Type "Hello, world!"
Sleep 1

Hide
Escape
Type "rm split-editors"
Enter



================================================
FILE: examples/bubbletea/stopwatch.tape
================================================
Output examples/bubbletea/stopwatch.gif

Hide
Type "go build -o stopwatch ."
Enter
Type "clear"
Enter
Show

Type "./stopwatch"
Enter
Sleep 0.5

Sleep 1
Type "s"
Sleep 0.5
Type "r"
Sleep 0.5
Type "s"
Sleep 2
Type "q"
Sleep 0.5

Hide
Ctrl+C
Type "rm stopwatch"
Enter
Show



================================================
FILE: examples/bubbletea/table.tape
================================================
Output examples/bubbletea/table.gif

Hide
Type "go build -o table ."
Enter
Type "clear"
Enter
Show

Type "./table"
Enter
Sleep 0.5

Down@250ms 4
Sleep 1
Enter
Sleep 1

Hide
Ctrl+C
Type "rm table"
Enter



================================================
FILE: examples/bubbletea/tabs.tape
================================================
Output examples/bubbletea/tabs.gif

Hide
Type "go build -o tabs ."
Enter
Type "clear"
Enter
Show

Type "./tabs"
Enter
Sleep 0.5

Right@0.5 5
Left@0.5 5
Sleep 1

Hide
Ctrl+C
Type "rm tabs"
Enter



================================================
FILE: examples/bubbletea/textarea.tape
================================================
Output examples/bubbletea/textarea.gif

Hide
Type "go build -o textarea ."
Enter
Type "clear"
Enter
Show

Type "./textarea"
Enter
Sleep 0.5

Type "Makin' my way downtown"
Sleep 250ms
Enter
Type "Walking fast, faces pass"
Sleep 250ms
Enter
Type "And I'm homebound"
Sleep 1
Ctrl+C
Sleep 1

Hide
Type "rm textarea"
Enter



================================================
FILE: examples/bubbletea/textinput.tape
================================================
Output examples/bubbletea/textinput.gif

Hide
Type "go build -o textinput ."
Enter
Type "clear"
Enter
Show

Type "./textinput"
Enter
Sleep 0.5

Type "Ponyta"
Sleep 0.5
Left@100ms 2
Type "(lalala)"
Sleep 1

Hide
Ctrl+C
Type "rm textinput"
Enter



================================================
FILE: examples/bubbletea/textinputs.tape
================================================
Output examples/bubbletea/textinputs.gif

Hide
Type "go build -o textinputs ."
Enter
Type "clear"
Enter
Show

Type "./textinputs"
Enter
Sleep 0.5

Type "qt314"
Sleep 0.5
Tab
Sleep 0.5
Ctrl+R
Sleep 0.5
Type "pi@cute.com"
Sleep 0.5
Ctrl+R
Tab
Sleep 0.5
Type "password"

Hide
Ctrl+C
Type "rm textinputs"
Enter



================================================
FILE: examples/bubbletea/timer.tape
================================================
Output examples/bubbletea/timer.gif

Hide
Type "go build -o timer ."
Enter
Type "clear"
Enter
Show

Type "./timer"
Sleep 0.5
Enter
Sleep 0.5
Type "s"
Sleep 0.5
Type "s"
Sleep 2

Hide
Ctrl+C
Type "rm timer"
Enter



================================================
FILE: examples/bubbletea/tui-daemon-combo.tape
================================================
Output examples/bubbletea/tui-daemon-combo.gif

Hide
Type "go build -o tui-daemon-combo ."
Enter
Type "clear"
Enter
Show

Type "./tui-daemon-combo"
Enter
Sleep 0.5

Sleep 3
Space
Sleep 1

Hide
Ctrl+C
Type "rm tui-daemon-combo"
Enter



================================================
FILE: examples/bubbletea/views.tape
================================================
Output examples/bubbletea/views.gif

Hide
Type "go build -o views ."
Enter
Type "clear"
Enter
Show

Type "./views"
Enter
Sleep 1

Down@0.5 2
Sleep 0.5
Enter
Sleep 3

Hide
Ctrl+C
Type "rm views"
Enter



================================================
FILE: examples/cli-ui/README.md
================================================
# CLI UI

### Format

<img width="600" src="./format.gif" />

```
Output examples/cli-ui/format.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type 'puts CLI::UI.fmt "{{red:Red}} {{green:Green}}"'
Sleep .5
Enter
Sleep 5
```

### Nested Frames

<img width="600" src="./nested-frames.gif" />

```
Output examples/cli-ui/nested-frames.gif

Set FontSize 32

Set Width 2000
Set Height 750

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI::Frame.open('Frame 1') do"
Enter
Type "  CLI::UI::Frame.open('Frame 2') { puts 'inside frame 2' }"
Enter
Type "  puts 'inside frame 1'"
Enter
Type "end"

Sleep 1

Enter

Sleep 3
```

### Progress
<img width="600" src="./progress.gif" />

```
Output examples/cli-ui/progress.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI::Progress.progress { |bar| 100.times { sleep 0.02; bar.tick } }"
Sleep .5
Enter
Sleep 5
```

### Spinner
<img width="600" src="./spinner.gif" />

```
Output examples/cli-ui/spinner.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI::Spinner.spin('Spinning...') { sleep 3 }"
Sleep .5
Enter
Sleep 5
```

### Status Widget
<img width="600" src="./status-widget.gif" />

```
Output examples/cli-ui/status-widget.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type 'CLI::UI::Spinner.spin("Building: {{@widget/status:1:2:3:4}}") { |spinner| sleep 3 }'
Sleep .5
Enter
Sleep 5
```

### Symbols
<img width="600" src="./symbols.gif" />

```
Output examples/cli-ui/symbols.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type 'puts CLI::UI.fmt "{{*}} {{v}} {{?}} {{x}}"'
Sleep .5
Enter
Sleep 5
```

### Text Prompt
<img width="600" src="./text-prompt.gif" />

```
Output examples/cli-ui/text-prompt.ascii
Output examples/cli-ui/text-prompt.gif

Set FontSize 32

Set Width 2200
Set Height 500

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI.ask('Is CLI UI Awesome?', default: 'It is great!')"
Sleep .5
Enter
Sleep 1
Type "I love it!"
Sleep 1
Enter
Sleep 3
```



================================================
FILE: examples/cli-ui/format.tape
================================================
Output examples/cli-ui/format.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type 'puts CLI::UI.fmt "{{red:Red}} {{green:Green}}"'
Sleep .5
Enter
Sleep 5



================================================
FILE: examples/cli-ui/Gemfile
================================================
source "https://rubygems.org"
gem 'cli-ui'



================================================
FILE: examples/cli-ui/interactive-prompt.tape
================================================
Output examples/cli-ui/interactive-prompt.gif

Set FontSize 32

Set Width 2200
Set Height 500

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI.ask('What do you use?', options: %w(rails go ruby python))"
Sleep .5
Enter
Sleep 1

Down@.5 3
Sleep 1
Up@.5 2
Sleep 1

Enter

Sleep 3



================================================
FILE: examples/cli-ui/nested-frames.tape
================================================
Output examples/cli-ui/nested-frames.gif

Set FontSize 32

Set Width 2000
Set Height 750

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI::Frame.open('Frame 1') do"
Enter
Type "  CLI::UI::Frame.open('Frame 2') { puts 'inside frame 2' }"
Enter
Type "  puts 'inside frame 1'"
Enter
Type "end"

Sleep 1

Enter

Sleep 3



================================================
FILE: examples/cli-ui/progress.tape
================================================
Output examples/cli-ui/progress.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI::Progress.progress { |bar| 100.times { sleep 0.02; bar.tick } }"
Sleep .5
Enter
Sleep 5



================================================
FILE: examples/cli-ui/spinner.tape
================================================
Output examples/cli-ui/spinner.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI::Spinner.spin('Spinning...') { sleep 3 }"
Sleep .5
Enter
Sleep 5



================================================
FILE: examples/cli-ui/status-widget.tape
================================================
Output examples/cli-ui/status-widget.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type 'CLI::UI::Spinner.spin("Building: {{@widget/status:1:2:3:4}}") { |spinner| sleep 3 }'
Sleep .5
Enter
Sleep 5



================================================
FILE: examples/cli-ui/symbols.tape
================================================
Output examples/cli-ui/symbols.gif

Set FontSize 32

Set Width 2200
Set Height 400

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type 'puts CLI::UI.fmt "{{*}} {{v}} {{?}} {{x}}"'
Sleep .5
Enter
Sleep 5



================================================
FILE: examples/cli-ui/text-prompt.ascii
================================================
[Binary file]


================================================
FILE: examples/cli-ui/text-prompt.tape
================================================
Output examples/cli-ui/text-prompt.ascii
Output examples/cli-ui/text-prompt.gif

Set FontSize 32

Set Width 2200
Set Height 500

Hide
Type "irb --noautocomplete"
Enter
Type "require 'cli/ui'"
Enter
Type "CLI::UI::StdoutRouter.enable"
Enter
Ctrl+L
Show

Type "CLI::UI.ask('Is CLI UI Awesome?', default: 'It is great!')"
Sleep .5
Enter
Sleep 1
Type "I love it!"
Sleep 1
Enter
Sleep 3



================================================
FILE: examples/commands/README.md
================================================
# Commands

### Arrow

<img width="600" src="./arrow.gif" />

```
Output examples/commands/arrow.gif
Set FontSize 42
Set Height 225

Type "Navigate around"
Sleep .25
Left 10
Sleep 1
Right@50ms 10
Sleep 1
```

### Backspace

<img width="600" src="./backspace.gif" />

```
Output examples/commands/backspace.gif
Set FontSize 42
Set Height 225

Type@50ms "Delete anything..."
Backspace 18
Sleep 1
```

### Comment

<img width="600" src="./comment.gif" />

```
Output examples/commands/comment.gif
Set Height 500
Set Width 1000

# This is a comment.
# These are ignored by the parser so you can write whatever you want!

# Quickly comment out a command you don't need.
# Type "Hello, world!"

Sleep 1
```

### Ctrl

<img width="600" src="./ctrl.gif" />

```
Output examples/commands/ctrl.gif
Set FontSize 42
Set Height 225

Sleep 1
Ctrl+R
Sleep 1
```

### Enter

<img width="600" src="./enter.gif" />

```
Output examples/commands/enter.gif
Set FontSize 42
Set Height 350

Sleep 1
Enter@.5 2
Sleep 1
```

### Hide

<img width="600" src="./hide.gif" />

```
Output examples/commands/hide.gif

Set FontSize 42
Set Height 300

Hide
Type "You won't see this being typed." Ctrl+C
Show
Type "You will see this being typed."

Sleep 2
```

### Show

<img width="600" src="./show.gif" />

```
Output examples/commands/show.gif

Hide
Type "export HIDDEN=wow"
Enter
Ctrl+L
Show

Type "echo $HIDDEN"
Enter
Sleep 1
```

### Space

<img width="600" src="./space.gif" />

```
Output examples/commands/space.gif
Set FontSize 42
Set Height 225

Sleep .25
Space 10
Sleep 1
```

### Tab

<img width="600" src="./tab.gif" />

```
Output examples/commands/tab.gif
Set FontSize 42
Set Height 300

Type "cd ."
Sleep 0.5s
Tab@0.5s 2
Sleep 1s
```

### Type

<img width="600" src="./type.gif" />

```
Output examples/commands/type.gif
Set FontSize 42
Set Height 225

Sleep 1

# Type something
Type "Whatever you want"

Sleep 1 Ctrl+U  Sleep 1

# Type something really slowly!
Type@500ms "Slow down there, partner."

Sleep 1
```




================================================
FILE: examples/commands/alt.tape
================================================
Output examples/commands/alt.gif
Set FontSize 42
Set Height 225

Sleep 1

Alt+.

Sleep 1



================================================
FILE: examples/commands/arrow.tape
================================================
Output examples/commands/arrow.gif
Set FontSize 42
Set Height 225

Type "Navigate around"
Sleep .25
Left 10
Sleep 1
Right@50ms 10
Sleep 1



================================================
FILE: examples/commands/backspace.tape
================================================
Output examples/commands/backspace.gif
Set FontSize 42
Set Height 225

Type@50ms "Delete anything..."
Backspace 18
Sleep 1



================================================
FILE: examples/commands/clipboard.tape
================================================
Output examples/commands/clipboard.gif

Set FontSize 42
Set Height 225

Copy "https://github.com/charmbracelet"
Type "open "
Sleep 500ms
Paste
Sleep 3s



================================================
FILE: examples/commands/comment.tape
================================================
Output examples/commands/comment.gif
Set Height 500
Set Width 1000

# This is a comment.
# These are ignored by the parser so you can write whatever you want!

# Quickly comment out a command you don't need.
# Type "Hello, world!"

Sleep 1



================================================
FILE: examples/commands/ctrl.tape
================================================
Output examples/commands/ctrl.gif
Set FontSize 42
Set Height 225

Sleep 1

Ctrl+R

Sleep 1



================================================
FILE: examples/commands/enter.tape
================================================
Output examples/commands/enter.gif
Set FontSize 42
Set Height 350

Sleep 1
Enter@.5 2
Sleep 1



================================================
FILE: examples/commands/hide.tape
================================================
Output examples/commands/hide.gif

Set FontSize 42
Set Height 300

Hide
Type "You won't see this being typed." Ctrl+C
Show
Type "You will see this being typed."

Sleep 2



================================================
FILE: examples/commands/show.tape
================================================
Output examples/commands/show.gif

Hide
Type "export HIDDEN=wow"
Enter
Ctrl+L
Show

Type "echo $HIDDEN"
Enter
Sleep 1



================================================
FILE: examples/commands/space.tape
================================================
Output examples/commands/space.gif
Set FontSize 42
Set Height 225

Sleep .25
Space 10
Sleep 1



================================================
FILE: examples/commands/tab.tape
================================================
Output examples/commands/tab.gif
Set FontSize 42
Set Height 300

Type "cd ."
Sleep 0.5s
Tab@0.5s 2
Shift+Tab
Sleep 1s



================================================
FILE: examples/commands/type.tape
================================================
Output examples/commands/type.gif
Set FontSize 42
Set Height 225

Sleep 1

# Type something
Type "Whatever you want"

Sleep 1 Ctrl+U  Sleep 1

# Type something really slowly!
Type@500ms "Slow down there, partner."

Sleep 1



================================================
FILE: examples/decorations/decorations.tape
================================================
Output examples/decorations/decorations.gif

Set FontSize 28
Set Width 1200
Set Height 800
Set Padding 30

Set Margin 80
Set MarginFill "#674EFF"
Set WindowBar Colorful
Set WindowBarSize 40
Set BorderRadius 8

Type "I can't believe it's not butter."
Sleep 2s


================================================
FILE: examples/errors/dimensions.tape
================================================
Set Height 100
Set Width 100
Set Padding 100

Output demo.gif

Type "This will fail because the padding is too large for the width and height"



================================================
FILE: examples/errors/parser.tape
================================================
Set Foo Bar

Foo

Type Enter

Bar Backspace@

foo



================================================
FILE: examples/errors/require.tape
================================================
Output out.gif

Require foo
Require bar

Type "foo" Enter



================================================
FILE: examples/fixtures/all.tape
================================================
# All Commands

# Output:
Output examples/fixtures/all.gif
Output examples/fixtures/all.mp4
Output examples/fixtures/all.webm

# Settings:
Set Shell "fish"
Set FontSize 22
Set FontFamily "DejaVu Sans Mono"
Set Height 600
Set Width 1200
Set LetterSpacing 1
Set LineHeight 1.2
Set Theme { "name": "Whimsy", "black": "#535178", "red": "#ef6487", "green": "#5eca89", "yellow": "#fdd877", "blue": "#65aef7", "purple": "#aa7ff0", "cyan": "#43c1be", "white": "#ffffff", "brightBlack": "#535178", "brightRed": "#ef6487", "brightGreen": "#5eca89", "brightYellow": "#fdd877", "brightBlue": "#65aef7", "brightPurple": "#aa7ff0", "brightCyan": "#43c1be", "brightWhite": "#ffffff", "background": "#29283b", "foreground": "#b3b0d6", "selectionBackground": "#3d3c58", "cursorColor": "#b3b0d6" }
Set Theme "Catppuccin Mocha"
Set Padding 50
Set Framerate 60
Set PlaybackSpeed 2
Set TypingSpeed .1
Set LoopOffset 60.4
Set LoopOffset 20.99%
Set CursorBlink false

# Sleep:
Sleep 1
Sleep 500ms
Sleep .5
Sleep 0.5

# Type:
Type@.5 "All"
Type@500ms "All"
Type "Double Quote"
Type '"Single" Quote'
Type `"Backtick" 'Quote'`

# Keys:
Backspace
Backspace 2
Backspace@1 3

Delete
Delete 2
Delete@1 3

Insert
Insert 2
Insert@1 3

Down
Down 2
Down@1 3

PageDown
PageDown 2
PageDown@1 3

Enter
Enter 2
Enter@1 3

Space
Space 2
Space@1 3

Tab
Tab 2
Tab@1 3

Left
Left 2
Left@1 3

Right
Right 2
Right@1 3

Up
Up 2
Up@1 3

PageUp
PageUp 2
PageUp@1 3

Down
Down 2
Down@1 3

# Control:
Ctrl+C
Ctrl+L
Ctrl+R

# Alt:
Alt+.
Alt+L
Alt+i

# Display:
Hide
Show



================================================
FILE: examples/gh-cli/README.md
================================================
# GitHub CLI

### GitHub PR List

<img width="600" src="./gh-pr.gif" />

```
Output examples/gh-cli/gh-pr.gif

Type "gh pr list --state all"
Sleep 500ms
Enter

Sleep 5s
```

### GitHub Issue List

<img width="600" src="./gh-issue.gif" />

```
Output examples/gh-cli/gh-issue.gif

Type "gh issue list"
Sleep 500ms
Enter 1
Sleep 4s

Ctrl+L
Sleep 500ms

Type "gh issue view 19"
Sleep 500ms
Enter

Sleep 5s
```



================================================
FILE: examples/gh-cli/gh-issue.tape
================================================
Output examples/gh-cli/gh-issue.gif

Type "gh issue list"
Sleep 500ms
Enter 1
Sleep 4s

Ctrl+L
Sleep 500ms

Type "gh issue view 19"
Sleep 500ms
Enter

Sleep 5s



================================================
FILE: examples/gh-cli/gh-pr.tape
================================================
Output examples/gh-cli/gh-pr.gif

Type "gh pr list --state all"
Sleep 500ms
Enter

Sleep 5s



================================================
FILE: examples/glow/README.md
================================================
# Glow

### Glow Simple

<img width="600" src="./glow-simple.gif" />

```
Output examples/glow/glow-simple.ascii
Output examples/glow/glow-simple.gif

Set Width 1000
Set Height 1050

Type "glow"
Enter
Sleep 1s
Enter
Sleep 1s
Escape
Sleep 1s
Type "q"
Sleep 1s
```

### Glow Full

<img width="600" src="./vhs-glow.gif" />

```
Output examples/glow/vhs-glow.gif
Output examples/glow/glow.ascii

Set Width 1600
Set Height 1040

Sleep 1s

Type "glow"

Sleep 100ms

Enter

Sleep 1s

Hide
Tab
Type "/artichoke"
Enter
Down 2
Show

Sleep 0.5s

Down 20

Hide
Escape
Type "l"
Down 5
Show

Sleep 1s
Up@400ms 5

Hide
Type "/ulysses"
Enter
Show

Sleep 0.5s

Down@200ms 20

Hide
Escape
Type "/"
Show

Sleep 0.5s

Type@500ms "todo"
Sleep 1

Hide
Escape
Type "/ulysses"
Enter
Show

Sleep 0.5s

Type@750ms "????"

Hide
Escape
Type "/artichoke"
Enter
Type "m"
Ctrl+A
Right 4
Show

Sleep 1s
Type@250ms "Tasty "
Sleep 1s

Hide
Escape
Down 5
Type "m"
Ctrl+U
Show

Sleep 1s
Type@150ms "Your new internet thing"
Sleep 3s

Hide
Ctrl+C
Show  
```



================================================
FILE: examples/glow/CarrotCake.md
================================================
# Carrot Cake

Carrot cake is delicious. And, it takes only 20 minutes to make!

Here is the recipe:

 * Carrots
 * Cake

 Tada!



================================================
FILE: examples/glow/glow-edit.tape
================================================
Output glow-edit.gif
Set FontSize 22

Sleep .5s
Type "glow"
Enter
Sleep 1.5s
Enter
Sleep 1s
Type "e"
Sleep 1s
Type@100ms "jjjjjjjo"
Sleep 0.5s
Type " * Love"
Sleep 1s
Escape
Sleep 1s
Type@300ms ":wq"
Sleep 1s
Enter
Sleep 2s
Type "c"
Sleep 4s





================================================
FILE: examples/glow/glow-simple.ascii
================================================
[Binary file]


================================================
FILE: examples/glow/glow-simple.tape
================================================
Output examples/glow/glow-simple.ascii
Output examples/glow/glow-simple.gif

Set Width 1000
Set Height 1050

Type "glow"
Enter
Sleep 1s
Enter
Sleep 1s
Escape
Sleep 1s
Type "q"
Sleep 1s



================================================
FILE: examples/glow/glow.ascii
================================================
>





























────────────────────────────────────────────────────────────────────────────────
> glow





























────────────────────────────────────────────────────────────────────────────────
> glow





























────────────────────────────────────────────────────────────────────────────────
> glow





























────────────────────────────────────────────────────────────────────────────────

    Glow

   9 local │ 14 stashed │ 3 news

 │ CarrotCake.md
 │ 2 days ago

   StewedPeaches.md
   2 days ago

   notes/Currywurst.md
   2 days ago

   notes/Käsewurst.md
   2 days ago

   notes/Spätzle.md
   2 days ago

   notes/Weißwurst.md
   2 days ago

   to-do/Okonomiyaki.md
   2 days ago

   ••

   tab section • h/l ←/→ page • / find • s stash • q quit • ? more

────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning

  1. Carrots
  2. Celery
  3. Tacos
    • Soft
    • Hard
  4. Cucumber

  ## Things to eat today

────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning

  1. Carrots
  2. Celery
  3. Tacos
    • Soft
    • Hard
  4. Cucumber

  ## Things to eat today

────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning

  1. Carrots
  2. Celery
  3. Tacos
    • Soft
    • Hard
  4. Cucumber

  ## Things to eat today

────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


    Glow

   9 local │ 14 stashed │ 3 news

   • 牛油果 🥑
   04 Sep 2022 17:04 UTC

   • Hello from Glow
────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


    Glow

   9 local │ 14 stashed │ 3 news

   • 牛油果 🥑
   04 Sep 2022 17:04 UTC

   • Hello from Glow
────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


    Glow

   9 local │ 14 stashed │ 3 news

 │ • 牛油果 🥑
 │ 04 Sep 2022 17:04 UTC

   • Hello from Glow
────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


   Find: ulysses

   1 stashed

 │ • Ulysses by James Joyce
 │ 04 Sep 2022 17:11 UTC


────────────────────────────────────────────────────────────────────────────────

   Glamour

  A casual introduction. 你好世界!

  ## Let’s talk about artichokes

  The artichoke is mentioned as a garden plant in the 8th century BC by Homer and Hesiod. The naturally
  occurring variant of the artichoke, the cardoon, which is native to the Mediterranean area, also has
  records of use as a food among the ancient Greeks and Romans. Pliny the Elder mentioned growing of carduus
  in Carthage and Cordoba.

  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained
  and hued like pale oak.
────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
  │ He holds him with a skinny hand,
  │ ‘There was a ship,’ quoth he.
  │ ‘Hold off! unhand me, grey-beard loon!’
  │ An artichoke, dropt he.

  --Samuel Taylor Coleridge, The Rime of the Ancient Mariner https://poetryfoundation.org/poems/43997/

  ## Other foods worth mentioning


  Ulysses

  by James Joyce

  Stately, plump Buck Mulligan came from the stairhead, bearing a bowl of lather on which a mirror and a
  razor lay crossed. A yellow dressinggown, ungirdled, was sustained gently behind him on the mild morning
  air. He held the bowl aloft and intoned:

  —Introibo ad altare Dei.

  Halted, he peered down the dark winding stairs and called out coarsely:

  "Come up, Kinch! Come up, you fearful jesuit!"

  Solemnly he came forward and mounted the round gunrest. He faced about and blessed gravely thrice the
  tower, the surrounding land and the awaking mountains. Then, catching sight of Stephen Dedalus, he bent
  towards him and made rapid crosses in the air, gurgling in his throat and shaking his head. Stephen
  Dedalus, displeased and sleepy, leaned his arms on the top of the staircase and looked coldly at the
  shaking gurgling face that blessed him, equine in its length, and at the light untonsured hair, grained

────────────────────────────────────────────────────────────────────────────────
> glow





























────────────────────────────────────────────────────────────────────────────────



================================================
FILE: examples/glow/glow.tape
================================================
Output vhs-glow.gif
Output glow.ascii

Set Framerate 40
Set Width 1600
Set Height 1040

Sleep 1s

Type "glow"
Sleep 100ms
Enter

Sleep 1s

Hide
Sleep 5s
Show

Hide
Type "/artichoke"
Enter
Sleep 2s
Down 2
Show

Sleep 0.5s

Down 20

Hide
Escape
Type "l"
Down 5
Show

Sleep 1s
Up@400ms 5

Hide
Type "/ulysses"
Enter
Sleep 2s
Show

Sleep 0.5s

Down@200ms 20

Hide
Escape
Type "/"
Show

Sleep 0.5s

Type@500ms "Readme"
Sleep 1
Enter
Sleep 1
Type "s"
Sleep 1
Enter
Sleep 2

Hide
Escape
Type "/ulysses"
Enter
Sleep 2s
Show

Sleep 0.5s

Type@750ms "????"

Hide
Sleep 1s
Escape
Sleep 1s
Type "/artichoke"
Enter
Sleep 2s
Type "m"
Ctrl+A
Right 4
Show

Sleep 1s
Type@250ms "Tasty "
Sleep 1s

Hide
Escape
Type "a"
Sleep 1
Show

Type "j"
Sleep 1
Type "k"
Sleep 1
Enter
Sleep 2
Escape

Sleep 1
Tab
Sleep 1
Type@200ms "jjjjjj"
Sleep 1
Enter
Sleep 2

Hide
Escape
Escape
Type "G"
Type "m"
Ctrl+U
Show

Sleep 1s
Type@150ms "Your new internet thing"
Sleep 3s

Hide
Ctrl+C
Show



================================================
FILE: examples/glow/NiHao.md
================================================
# 你好



================================================
FILE: examples/glow/StewedPeaches.md
================================================
# Stewed Peaches



================================================
FILE: examples/glow/notes/Currywurst.md
================================================
# Currywurst



================================================
FILE: examples/glow/notes/Kasewurst.md
================================================
# Käsewurst



================================================
FILE: examples/glow/notes/Spatzle.md
================================================
# Spätzle



================================================
FILE: examples/glow/notes/Weibwurst.md
================================================
# Weißwurst



================================================
FILE: examples/glow/to-do/Okonomiyaki.md
================================================
# Okonomiyaki



================================================
FILE: examples/glow/to-do/Takoyaki.md
================================================
# Takoyaki



================================================
FILE: examples/gum/README.md
================================================
# Gum

### File

<img width="600" src="file.gif" />

```
Output examples/gum/file.gif

Type "gum file ./src"
Sleep 0.5s
Enter
Sleep 0.5s
Down@250ms 4
Up@250ms 1
Sleep 0.5s
Enter
Sleep 0.5s
Down@250ms 4
Sleep 0.5s
Up@250ms 2
Sleep 1s
```

### Pager

<img width="600" src="pager.gif" />

```
Output examples/gum/pager.gif

Set Padding 32
Set FontSize 16
Set Height 600

Type "gum pager < ~/src/gum/README.md --border normal"
Sleep 0.5s
Enter
Sleep 1s
Down@15ms 40
Sleep 0.5s
Up@15ms 30
Sleep 0.5s
Down@15ms 20
Sleep 2s
```

### Table

<img width="600" src="pager.gif" />

```
Output examples/gum/table.gif

Type "gum table < superhero.csv -w 2,12,5,6,6,8,4,20 --height 10"
Enter
Sleep 0.5s
Down 10
Sleep 0.5s
Down 10
Sleep 0.5s
Up 10
Sleep 0.5s
Enter
Sleep 2s
```



================================================
FILE: examples/gum/file.tape
================================================
Output examples/gum/file.gif

Type "gum file ./src"
Sleep 0.5s
Enter
Sleep 0.5s
Down@250ms 4
Up@250ms 1
Sleep 0.5s
Enter
Sleep 0.5s
Down@250ms 4
Sleep 0.5s
Up@250ms 2
Sleep 1s



================================================
FILE: examples/gum/pager.tape
================================================
Output examples/gum/pager.gif

Set Padding 32
Set FontSize 16
Set Height 600

Type "gum pager < ~/src/gum/README.md --border normal"
Sleep 0.5s
Enter
Sleep 1s
Down@15ms 40
Sleep 0.5s
Up@15ms 30
Sleep 0.5s
Down@15ms 20
Sleep 2s



================================================
FILE: examples/gum/superhero.csv
================================================
ID,Name,Gender,Eye color,Race,Hair color,Height,Publisher,Skin color,Alignment,Weight
0,A-Bomb,Male,yellow,Human,No Hair,203,Marvel Comics,-,good,441
1,Abe Sapien,Male,blue,Icthyo Sapien,No Hair,191,Dark Horse Comics,blue,good,65
2,Abin Sur,Male,blue,Ungaran,No Hair,185,DC Comics,red,good,90
3,Abomination,Male,green,Human / Radiation,No Hair,203,Marvel Comics,-,bad,441
4,Abraxas,Male,blue,Cosmic Entity,Black,-99,Marvel Comics,-,bad,-99
5,Absorbing Man,Male,blue,Human,No Hair,193,Marvel Comics,-,bad,122
6,Adam Monroe,Male,blue,-,Blond,-99,NBC - Heroes,-,good,-99
7,Adam Strange,Male,blue,Human,Blond,185,DC Comics,-,good,88
8,Agent 13,Female,blue,-,Blond,173,Marvel Comics,-,good,61
9,Agent Bob,Male,brown,Human,Brown,178,Marvel Comics,-,good,81
10,Agent Zero,Male,-,-,-,191,Marvel Comics,-,good,104
11,Air-Walker,Male,blue,-,White,188,Marvel Comics,-,bad,108
12,Ajax,Male,brown,Cyborg,Black,193,Marvel Comics,-,bad,90
13,Alan Scott,Male,blue,-,Blond,180,DC Comics,-,good,90
14,Alex Mercer,Male,-,Human,-,-99,Wildstorm,-,bad,-99
15,Alex Woolsly,Male,-,-,-,-99,NBC - Heroes,-,good,-99
16,Alfred Pennyworth,Male,blue,Human,Black,178,DC Comics,-,good,72
17,Alien,Male,-,Xenomorph XX121,No Hair,244,Dark Horse Comics,black,bad,169
18,Allan Quatermain,Male,-,-,-,-99,Wildstorm,-,good,-99
19,Amazo,Male,red,Android,-,257,DC Comics,-,bad,173
20,Ammo,Male,brown,Human,Black,188,Marvel Comics,-,bad,101
21,Ando Masahashi,Male,-,-,-,-99,NBC - Heroes,-,good,-99
22,Angel,Male,blue,-,Blond,183,Marvel Comics,-,good,68
23,Angel,Male,-,Vampire,-,-99,Dark Horse Comics,-,good,-99
24,Angel Dust,Female,yellow,Mutant,Black,165,Marvel Comics,-,good,57
25,Angel Salvadore,Female,brown,-,Black,163,Marvel Comics,-,good,54
26,Angela,Female,-,-,-,-99,Image Comics,-,bad,-99
27,Animal Man,Male,blue,Human,Blond,183,DC Comics,-,good,83
28,Annihilus,Male,green,-,No Hair,180,Marvel Comics,-,bad,90
29,Ant-Man,Male,blue,Human,Blond,211,Marvel Comics,-,good,122
30,Ant-Man II,Male,blue,Human,Blond,183,Marvel Comics,-,good,86
31,Anti-Monitor,Male,yellow,God / Eternal,No Hair,61,DC Comics,-,bad,-99
32,Anti-Spawn,Male,-,-,-,-99,Image Comics,-,bad,-99
33,Anti-Venom,Male,blue,Symbiote,Blond,229,Marvel Comics,-,-,358
34,Apocalypse,Male,red,Mutant,Black,213,Marvel Comics,grey,bad,135
35,Aquababy,Male,blue,-,Blond,-99,DC Comics,-,good,-99
36,Aqualad,Male,blue,Atlantean,Black,178,DC Comics,-,good,106
37,Aquaman,Male,blue,Atlantean,Blond,185,DC Comics,-,good,146
38,Arachne,Female,blue,Human,Blond,175,Marvel Comics,-,good,63
39,Archangel,Male,blue,Mutant,Blond,183,Marvel Comics,blue,good,68
40,Arclight,Female,violet,-,Purple,173,Marvel Comics,-,bad,57
41,Ardina,Female,white,Alien,Orange,193,Marvel Comics,gold,good,98
42,Ares,Male,brown,-,Brown,185,Marvel Comics,-,good,270
43,Ariel,Female,purple,-,Pink,165,Marvel Comics,-,good,59
44,Armor,Female,black,-,Black,163,Marvel Comics,-,good,50
45,Arsenal,Male,-,Human,-,-99,DC Comics,-,good,-99
46,Astro Boy,Male,brown,-,Black,-99,,-,good,-99
47,Atlas,Male,brown,Mutant,Red,183,Marvel Comics,-,good,101
48,Atlas,Male,blue,God / Eternal,Brown,198,DC Comics,-,bad,126
49,Atom,Male,blue,-,Red,178,DC Comics,-,good,68
50,Atom,Male,-,-,-,-99,DC Comics,-,good,-99
51,Atom Girl,Female,black,-,Black,168,DC Comics,-,good,54
52,Atom II,Male,brown,Human,Auburn,183,DC Comics,-,good,81
53,Atom III,Male,-,-,Red,-99,DC Comics,-,good,-99
54,Atom IV,Male,brown,-,Black,-99,DC Comics,-,good,72
55,Aurora,Female,blue,Mutant,Black,180,Marvel Comics,-,good,63
56,Azazel,Male,yellow,Neyaphem,Black,183,Marvel Comics,red,bad,67
57,Azrael,Male,brown,Human,Black,-99,DC Comics,-,good,-99
58,Aztar,Male,-,-,-,-99,DC Comics,-,good,-99
59,Bane,Male,-,Human,-,203,DC Comics,-,bad,180
60,Banshee,Male,green,Human,Strawberry Blond,183,Marvel Comics,-,good,77
61,Bantam,Male,brown,-,Black,165,Marvel Comics,-,good,54
62,Batgirl,Female,-,-,-,-99,DC Comics,-,good,-99
63,Batgirl,Female,green,Human,Red,170,DC Comics,-,good,57
64,Batgirl III,Female,-,-,-,-99,DC Comics,-,good,-99
65,Batgirl IV,Female,green,Human,Black,165,DC Comics,-,good,52
66,Batgirl V,Female,-,-,-,-99,DC Comics,-,good,-99
67,Batgirl VI,Female,blue,-,Blond,168,DC Comics,-,good,61
68,Batman,Male,blue,Human,black,188,DC Comics,-,good,95
69,Batman,Male,blue,Human,Black,178,DC Comics,-,good,77
70,Batman II,Male,blue,Human,Black,178,DC Comics,-,good,79
71,Battlestar,Male,brown,-,Black,198,Marvel Comics,-,good,133
72,Batwoman V,Female,green,Human,Red,178,DC Comics,-,good,-99
73,Beak,Male,black,-,White,175,Marvel Comics,-,good,63
74,Beast,Male,blue,Mutant,Blue,180,Marvel Comics,blue,good,181
75,Beast Boy,Male,green,Human,Green,173,DC Comics,green,good,68
76,Beetle,Male,-,-,-,-99,Marvel Comics,-,bad,-99
77,Ben 10,Male,-,-,-,-99,DC Comics,-,good,-99
78,Beta Ray Bill,Male,-,-,No Hair,201,Marvel Comics,-,good,216
79,Beyonder,Male,-,God / Eternal,-,-99,Marvel Comics,-,good,-99
80,Big Barda,Female,blue,New God,Black,188,DC Comics,-,bad,135
81,Big Daddy,Male,-,-,-,-99,Icon Comics,-,good,-99
82,Big Man,Male,blue,-,Brown,165,Marvel Comics,-,bad,71
83,Bill Harken,Male,-,Alpha,-,-99,SyFy,-,good,-99
84,Billy Kincaid,Male,-,-,-,-99,Image Comics,-,bad,-99
85,Binary,Female,blue,-,Blond,180,Marvel Comics,-,good,54
86,Bionic Woman,Female,blue,Cyborg,Black,-99,,-,good,-99
87,Bird-Brain,-,-,-,-,-99,Marvel Comics,-,good,-99
88,Bird-Man,Male,-,Human,-,-99,Marvel Comics,-,bad,-99
89,Bird-Man II,Male,-,Human,-,-99,Marvel Comics,-,bad,-99
90,Birdman,Male,-,God / Eternal,-,-99,Hanna-Barbera,-,good,-99
91,Bishop,Male,brown,Mutant,No Hair,198,Marvel Comics,-,good,124
92,Bizarro,Male,black,Bizarro,Black,191,DC Comics,white,neutral,155
93,Black Abbott,Male,red,-,Black,-99,Marvel Comics,-,bad,-99
94,Black Adam,Male,brown,-,Black,191,DC Comics,-,bad,113
95,Black Bolt,Male,blue,Inhuman,Black,188,Marvel Comics,-,good,95
96,Black Canary,Female,blue,Human,Blond,165,DC Comics,-,good,58
97,Black Canary,Female,blue,Metahuman,Blond,170,DC Comics,-,good,59
98,Black Cat,Female,green,Human,Blond,178,Marvel Comics,-,good,54
99,Black Flash,Male,-,God / Eternal,-,-99,DC Comics,-,neutral,-99
100,Black Goliath,Male,-,-,-,-99,Marvel Comics,-,good,-99
101,Black Knight III,Male,brown,Human,Brown,183,Marvel Comics,-,good,86
102,Black Lightning,Male,brown,-,No Hair,185,DC Comics,-,good,90
103,Black Mamba,Female,green,-,Black,170,Marvel Comics,-,bad,52
104,Black Manta,Male,black,Human,No Hair,188,DC Comics,-,bad,92
105,Black Panther,Male,brown,Human,Black,183,Marvel Comics,-,good,90
106,Black Widow,Female,green,Human,Auburn,170,Marvel Comics,-,good,59
107,Black Widow II,Female,blue,-,Blond,170,Marvel Comics,-,good,61
108,Blackout,Male,red,Demon,White,191,Marvel Comics,white,bad,104
109,Blackwing,Male,blue,-,Black,185,Marvel Comics,-,bad,86
110,Blackwulf,Male,red,Alien,White,188,Marvel Comics,-,-,88
111,Blade,Male,brown,Vampire,Black,188,Marvel Comics,-,good,97
112,Blaquesmith,-,black,-,No Hair,-99,Marvel Comics,-,good,-99
113,Bling!,Female,-,-,-,168,Marvel Comics,-,good,68
114,Blink,Female,green,Mutant,Magenta,165,Marvel Comics,pink,good,56
115,Blizzard,Male,-,-,-,-99,Marvel Comics,-,bad,-9



================================================
FILE: examples/gum/table.tape
================================================
Output examples/gum/table.gif

Type "gum table < superhero.csv -w 2,12,5,6,6,8,4,20 --height 10"
Enter
Sleep 0.5s
Down 10
Sleep 0.5s
Down 10
Sleep 0.5s
Up 10
Sleep 0.5s
Enter
Sleep 2s



================================================
FILE: examples/gum/src/id_rsa
================================================
-----BEGIN OPENSSH PRIVATE KEY-----
Lorem ipsum dolor sit amet, officia
excepteur ex fugiat reprehenderit enim
labore culpa sint ad nisi Lorem pariatur
mollit ex esse exercitation amet. Nisi anim
cupidatat excepteur officia. Reprehenderit
nostrud nostrud ipsum Lorem est aliquip
amet voluptate voluptate dolor minim nulla
est proident. Nostrud officia pariatur ut
officia. Sit irure elit esse ea nulla sunt
ex occaecat reprehenderit commodo officia
dolor Lorem duis laboris cupidatat officia
voluptate. Culpa proident adipisicing id
nulla nisi laboris ex in Lorem sunt duis
officia eiusmod. Aliqua reprehenderit
commodo ex non excepteur duis sunt velit
enim. Voluptate laboris sint cupidatat
ullamco ut ea consectetur et est culpa et
Lorem ipsum dolor sit amet, officia
excepteur ex fugiat reprehenderit enim
labore culpa sint ad nisi Lorem pariatur
mollit ex esse exercitation amet. Nisi anim
cupidatat excepteur officia. Reprehenderit
nostrud nostrud ipsum Lorem est aliquip
amet voluptate voluptate dolor minim nulla
est proident. Nostrud officia pariatur ut
officia. Sit irure elit esse ea nulla sunt
ex occaecat reprehenderit commodo officia
dolor Lorem duis laboris cupidatat officia
voluptate. Culpa proident adipisicing id
nulla nisi laboris ex in Lorem sunt duis
officia eiusmod. Aliqua reprehenderit
commodo ex non excepteur duis sunt velit
enim. Voluptate laboris sint cupidatat
ullamco ut ea consectetur et est culpa et
-----END OPENSSH PRIVATE KEY-----



================================================
FILE: examples/gum/src/id_rsa.pub
================================================
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAILiaVloJZCKCsZcYnslysVnInqwgIlEgBp1LvOktoGjP maas@lalani.dev



================================================
FILE: examples/gum/src/super_secret_message.txt
================================================
Hello!



================================================
FILE: examples/gum/src/lipgloss/README.md
================================================
Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.



================================================
FILE: examples/gum/src/lipgloss/align.go
================================================
// Package lipgloss is an example package.
package lipgloss

// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.



================================================
FILE: examples/gum/src/lipgloss/borders.go
================================================
package lipgloss

// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.



================================================
FILE: examples/gum/src/lipgloss/colors.go
================================================
package lipgloss

// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim
// labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi
// anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem
// est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud
// officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat
// reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia
// voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt
// duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt
// velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est
// culpa et culpa duis.



================================================
FILE: examples/gum/src/lipgloss/join.go
================================================
package lipgloss

// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim
// labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet.
// Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum
// Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident.
// Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex
// occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat
// officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem
// sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis
// sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur
// et est culpa et culpa duis. Lorem ipsum dolor sit amet, officia excepteur ex
// fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex
// esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit
// nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim
// nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea
// nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris
// cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris
// ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non
// excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea
// consectetur et est culpa et culpa duis.



================================================
FILE: examples/gum/src/lipgloss/style.go
================================================
package lipgloss

// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.
// Lorem ipsum dolor sit amet, officia excepteur ex fugiat reprehenderit enim labore culpa sint ad nisi Lorem pariatur mollit ex esse exercitation amet. Nisi anim cupidatat excepteur officia. Reprehenderit nostrud nostrud ipsum Lorem est aliquip amet voluptate voluptate dolor minim nulla est proident. Nostrud officia pariatur ut officia. Sit irure elit esse ea nulla sunt ex occaecat reprehenderit commodo officia dolor Lorem duis laboris cupidatat officia voluptate. Culpa proident adipisicing id nulla nisi laboris ex in Lorem sunt duis officia eiusmod. Aliqua reprehenderit commodo ex non excepteur duis sunt velit enim. Voluptate laboris sint cupidatat ullamco ut ea consectetur et est culpa et culpa duis.



================================================
FILE: examples/jqp/README.md
================================================
# JQP

<img width="600" src="./jqp.gif" />

```
Output examples/jqp/jqp.gif
Set Width 2400
Set Height 1600

Hide
Type "curl https://dummyjson.com/products | jqp"
Enter
Sleep 1
Show

Sleep 1

Type@.2'[ .products[] | select(.category=="smartphones") ]'
Sleep 1
Enter

Sleep 1
Tab

Sleep 1
Down@25ms 20

Sleep .5
Down@25ms 20

Tab

Sleep .5
Down@25ms 30

Sleep 1
Ctrl+S

Sleep 3

Escape

Sleep 3
```



================================================
FILE: examples/jqp/jqp.tape
================================================
Output examples/jqp/jqp.gif
Set Width 2400
Set Height 1600

Hide
Type "curl https://dummyjson.com/products | jqp"
Enter
Sleep 1
Show

Sleep 1

Type@.2'[ .products[] | select(.category=="smartphones") ]'
Sleep 1
Enter

Sleep 1
Tab

Sleep 1
Down@25ms 20

Sleep .5
Down@25ms 20

Tab

Sleep .5
Down@25ms 30

Sleep 1
Ctrl+S

Sleep 3

Escape

Sleep 3



================================================
FILE: examples/neofetch/README.md
================================================
# Neofetch

<img width="600" src="neofetch.gif" />

```
# Source code for the VHS neofetch example.
#
# To run:
#
#     vhs < neofetch.tape

Output examples/neofetch/neofetch.gif
Output examples/neofetch/neofetch.mp4
Output examples/neofetch/neofetch.webm
Output examples/neofetch/frames/

Set TypingSpeed 75ms
Set FontSize 22
Set Width 1300
Set Height 650

Type "neofetch"

Sleep 500ms

Enter

Sleep 2s

Type "Welcome to VHS!"

Sleep 1

Space

Type "A tool for generating terminal GIFs from code."

Sleep 5s
```



================================================
FILE: examples/neofetch/colorize-ascii.go
================================================
// Package neofetch is an example package.
//
//nolint:unused
package neofetch

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

//go:embed vhs.ascii
var art string

func main() {
	lipgloss.SetColorProfile(termenv.TrueColor)

	var (
		b      strings.Builder
		lines  = strings.Split(art, "\n")
		colors = []string{"#AD92FF", "#9D7CFF", "#906BFF", "#8056FF"}
		step   = len(lines) / len(colors)
	)

	for i, l := range lines {
		n := clamp(0, len(colors)-1, i/step)
		b.WriteString(colorize(colors[n], l))
		b.WriteRune('\n')
	}

	fmt.Print(b.String())
}

func colorize(c, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render(s)
}

func clamp(v, low, high int) int {
	if high < low {
		low, high = high, low
	}
	return min(high, max(low, v))
}



================================================
FILE: examples/neofetch/neofetch.tape
================================================
# Source code for the VHS neofetch example.
#
# To run:
#
#     vhs < neofetch.tape

Output examples/neofetch/neofetch.gif
Output examples/neofetch/neofetch.mp4
Output examples/neofetch/neofetch.webm
Output examples/neofetch/frames/

Set TypingSpeed 75ms
Set FontSize 22
Set Width 1300
Set Height 650

Type "neofetch"

Sleep 500ms

Enter

Sleep 2s

Type "Welcome to VHS!"

Sleep 1

Space

Type "A tool for generating terminal GIFs from code."

Sleep 5s



================================================
FILE: examples/neofetch/neofetch.webm
================================================
[Binary file]


================================================
FILE: examples/neofetch/vhs-color.ascii
================================================
[38;2;173;146;255m     .--.   .--.   .-.   ,.-.     ,.-s-.[0m
[38;2;173;146;255m ,p#G*""TG#Gf""*GG#"""@###"""$#p#GW""^""%G#,[0m
[38;2;173;146;255m{GGG      Gp     G     GG     GG^         "G#[0m
[38;2;157;124;255m@GGG[     G     ]G     GG     Gf     N     @G[0m
[38;2;157;124;255m'GGGG     G     #G     GG     Gb     %b    #G[0m
[38;2;157;124;255m GGGG     @     GG            GG       "$GGf[0m
[38;2;144;107;255m ]GGG#    '    lGG            GGGN,      `@#,[0m
[38;2;144;107;255m  GGGG         GGG     NN     GG#**Wp      @G[0m
[38;2;144;107;255m  @GGGb       !GGG     GG     Gf    'G     !G[[0m
[38;2;128;86;255m  'GGGG       #GGG     GG     Gb     `     $G`[0m
[38;2;128;86;255m   @GGGb     iGGGG     GG     GGb        ,#G"[0m
[38;2;128;86;255m    @GGGG###G#@GGGG###GGGG###GGGGG######G#"[0m
[38;2;128;86;255m     `"%N>"     "%NW" `"%NW"   "*%NlN*"`[0m



================================================
FILE: examples/neofetch/vhs.ascii
================================================
     .--.   .--.   .-.   ,.-.     ,.-s-.
 ,p#G*""TG#Gf""*GG#"""@###"""$#p#GW""^""%G#,
{GGG      Gp     G     GG     GG^         "G#
@GGG[     G     ]G     GG     Gf     N     @G
'GGGG     G     #G     GG     Gb     %b    #G
 GGGG     @     GG            GG       "$GGf
 ]GGG#    '    lGG            GGGN,      `@#,
  GGGG         GGG     NN     GG#**Wp      @G
  @GGGb       !GGG     GG     Gf    'G     !G[
  'GGGG       #GGG     GG     Gb     `     $G`
   @GGGb     iGGGG     GG     GGb        ,#G"
    @GGGG###G#@GGGG###GGGG###GGGGG######G#"
     `"%N>"     "%NW" `"%NW"   "*%NlN*"`


================================================
FILE: examples/neofetch/vhs.conf
================================================
print_info () {
    prin
    prin "$(color 5)charmbracelet/vhs"
    prin
    prin "$(color 2)OS" "Video Home System"
    prin "$(color 2)Packages" "(2) tree-sitter-vhs, vhs-action"
    prin "$(color 2)Shell" "bash 5.2"
    prin "$(color 2)Resolution" "1200x600"
    info "Theme" theme
    info "Icons" icons
    prin "$(color 2)Terminal" "xterm.js"
    prin "$(color 2)Font" "JetBrains Mono"
    prin "$(color 2)Format" "Graphics Interchange"

    info cols
}

image_source="$(cat ~/.config/neofetch/vhs-color.ascii)"
gap=-18



================================================
FILE: examples/publish/cassette.tape
================================================
Output output.gif

Type "Hello from https://vhs.charm.sh!"

Sleep 1s



================================================
FILE: examples/publish/publish.tape
================================================
Output publish.gif
Set FontSize 20

Type 'vhs cassette.tape --publish'
Sleep 0.5s
Enter
Sleep 10s



================================================
FILE: examples/settings/README.md
================================================
# Settings

### Width

<img width="600" src="./width.gif" />


```
Output examples/settings/width.gif

Set Height 200
Set Width 475

Type "I'm a little teapot"

Sleep 1s
```

### Height

<img width="600" src="./height.gif" />

```
Output examples/settings/height.gif

Set Height 1000
Set Width 1000
Set FontSize 50

Type "I'm a big teapot"

Sleep 1s
```

### Font Family

<img width="600" src="./set-font-family.gif" />

```
Output examples/settings/set-font-family.gif

Set FontSize 42
Set Height 225
Set FontFamily "Monoflow"

Type "One moment please..."

Sleep 0.5s
```

### Font Size

<img width="600" src="./set-font-size-10.gif" />
<img width="600" src="./set-font-size-20.gif" />
<img width="600" src="./set-font-size-40.gif" />

```
Output examples/settings/set-font-size-10.gif

Set Height 225

Set FontSize 10

Type "Super Mushroom!!!"

Sleep 1
```

### Letter Spacing

<img width="600" src="./set-letter-spacing.gif" />

```
Output examples/settings/set-letter-spacing.gif
Set FontSize 42
Set Height 225
Set LetterSpacing 20

Type "Smooooooooooooth"

Sleep 2
```

### Line Height

<img width="600" src="./set-line-height.gif" />

```
Output examples/settings/set-line-height.gif
Set Height 400
Set FontSize 32
Set LineHeight 1.8

Type "Stay far away!"
Sleep .5
Enter
Sleep 1
```

### Padding

<img width="600" src="./set-padding.gif" />

```
Output examples/settings/set-padding.gif
Set FontSize 32
Set Height 150
Set Padding 0

Type "I'm so edgy!"
Sleep 1
```

### Margins

<img width="600" src="./set-margin.gif">

```
Output "examples/settings/set-margin.gif"
Set FontSize 20
Set Width 600
Set Height 300
Set Padding 20

# You can also use an image:
# Set MarginFill "path/to/image.png"
Set MarginFill "#79B8C3"
Set Margin 20

Type "I'm on top of an image!"
Sleep 2s
```


### Window Bars

<img width="600" src="./set-bar.gif">

```
Output "examples/settings/set-bar.gif"
Set FontSize 25
Set Width 600
Set Height 300
Set Padding 20

Set WindowBar Colorful
Set WindowBarSize 40

Type "I have a bar!"
Sleep 2s
```


### Border Radius

<img width="600" src="./set-border-radius.gif">

```
Output "examples/settings/set-border-radius.gif"
Set FontSize 25
Set Width 600
Set Height 300
Set Padding 20

Set MarginFill "#79B8C3"
Set Margin 20

Set BorderRadius 20

Type "I have round corners."
Sleep 2s
```


### Theme

<img width="600" src="./set-theme.gif" />

```
Output examples/settings/set-theme.gif
Set FontSize 42
Set Height 225
Set Theme { "name": "Whimsy", "black": "#535178", "red": "#ef6487", "green": "#5eca89", "yellow": "#fdd877", "blue": "#65aef7", "purple": "#aa7ff0", "cyan": "#43c1be", "white": "#ffffff", "brightBlack": "#535178", "brightRed": "#ef6487", "brightGreen": "#5eca89", "brightYellow": "#fdd877", "brightBlue": "#65aef7", "brightPurple": "#aa7ff0", "brightCyan": "#43c1be", "brightWhite": "#ffffff", "background": "#29283b", "foreground": "#b3b0d6", "selectionBackground": "#3d3c58", "cursorAccent": "#b3b0d6", "cursor": "#b3b0d6" }

Type "I can't make up my mind."
Sleep 1
```

### Typing Speed

<img width="600" src="./set-typing-speed.gif" />

```
Output examples/settings/set-typing-speed.gif
Set Height 400
Set FontSize 32

Set TypingSpeed 25ms
Type "Bunny"
Ctrl+C
Set TypingSpeed 50ms
Type "Human"
Ctrl+C
Set TypingSpeed 100ms
Type "Tortoise"
Ctrl+C
Type@250ms "Sloth"
Ctrl+C
Sleep 1
```



================================================
FILE: examples/settings/height.tape
================================================
Output examples/settings/height.gif

Set Height 1000
Set Width 1000
Set FontSize 50

Type "I'm a big teapot"

Sleep 1s



================================================
FILE: examples/settings/set-border-radius.tape
================================================
Output examples/settings/set-border-radius.gif
Set FontSize 32
Set Width 800
Set Height 400
Set Padding 30

Set MarginFill "#674EFF"
Set Margin 40
Set BorderRadius 14

Type "I hate sharp edges."
Sleep 2s


================================================
FILE: examples/settings/set-cursor-blink.tape
================================================
Output examples/settings/set-cursor-blink.gif
Set FontSize 42
Set Height 225
Set CursorBlink false

Type "Never blink..."

Sleep 1



================================================
FILE: examples/settings/set-font-family.tape
================================================
Output examples/settings/set-font-family.gif

Set FontSize 42
Set Height 225
Set FontFamily "Monoflow"

Type "One moment please..."

Sleep 0.5s



================================================
FILE: examples/settings/set-font-size-10.tape
================================================
Output examples/settings/set-font-size-10.gif

Set Height 225

Set FontSize 10

Type "Super Mushroom!!!"

Sleep 1



================================================
FILE: examples/settings/set-font-size-20.tape
================================================
Output examples/settings/set-font-size-20.gif

Set Height 225

Set FontSize 20

Type "Super Mushroom!!!"

Sleep 1



================================================
FILE: examples/settings/set-font-size-40.tape
================================================
Output examples/settings/set-font-size-40.gif

Set Height 225

Set FontSize 40

Type "Super Mushroom!!!"

Sleep 1



================================================
FILE: examples/settings/set-letter-spacing.tape
================================================
Output examples/settings/set-letter-spacing.gif
Set FontSize 42
Set Height 225
Set LetterSpacing 20

Type "Smooooooooooooth"

Sleep 2



================================================
FILE: examples/settings/set-line-height.tape
================================================
Output examples/settings/set-line-height.gif
Set Height 400
Set FontSize 32
Set LineHeight 1.8

Type "Stay far away!"
Sleep .5
Enter
Sleep 1



================================================
FILE: examples/settings/set-loop-offset.tape
================================================
Output examples/settings/set-loop-offset.gif

Set FontSize 40
Set LoopOffset 50% # % is optional

Type "Round and 'round we go \" Enter
Sleep 1s

Type "Round and 'round we go \" Enter
Sleep 1s

# GIF will start here

Type "Round and 'round we go \" Enter
Sleep 1s

Type "Round and 'round we go \" Enter
Sleep 1s




================================================
FILE: examples/settings/set-margin.tape
================================================
Output examples/settings/set-margin.gif

Set FontSize 24
Set Width 800
Set Height 400
Set Padding 40

Set Margin 60
Set MarginFill "#6B50FF"

Type "I have some margin! \" Enter
Type "Do you want some?"
Sleep 2s


================================================
FILE: examples/settings/set-padding.tape
================================================
Output examples/settings/set-padding.gif
Set FontSize 32
Set Height 150
Set Padding 0

Type "I'm so edgy!"
Sleep 1



================================================
FILE: examples/settings/set-shell-bash.tape
================================================
Output examples/settings/set-shell-bash.gif

Set FontSize 38
Set Height 225

Set Shell bash

Sleep 1s
Type "I am using BASH."
Sleep 2s



================================================
FILE: examples/settings/set-shell-cmd.tape
================================================
Output examples/settings/set-shell-cmd.gif

Set FontSize 38
Set Height 225

Set Shell cmd

Sleep 1s
Type "I am using CMD."
Sleep 2s



================================================
FILE: examples/settings/set-shell-custom.tape
================================================
Output examples/settings/set-shell-custom.gif

Set FontSize 38
Set Height 225

Set Shell ksh

Sleep 1s
Type "I am using KSH."
Sleep 2s



================================================
FILE: examples/settings/set-shell-fish.tape
================================================
Output examples/settings/set-shell-fish.gif

Set FontSize 38
Set Height 225

Set Shell fish

Sleep 1s
Type "I am using the friendly interactive shell"
Sleep 2s



================================================
FILE: examples/settings/set-shell-nu.tape
================================================
Output examples/settings/set-shell-nu.gif

Set FontSize 38
Set Height 225

Set Shell nu

Sleep 1s
Type "I am using nu."
Sleep 2s



================================================
FILE: examples/settings/set-shell-osh.tape
================================================
Output examples/settings/set-shell-osh.gif

Set FontSize 38
Set Height 225

Set Shell osh

Sleep 1s
Type "I am using OSH."
Sleep 2s



================================================
FILE: examples/settings/set-shell-pwsh.tape
================================================
Output examples/settings/set-shell-pwsh.gif

Set FontSize 38
Set Height 225

Set Shell pwsh

Sleep 1s
Type "I am using PWSH."
Sleep 2s



================================================
FILE: examples/settings/set-shell-xonsh.tape
================================================
Output examples/settings/set-shell-xonsh.gif

Set FontSize 38
Set Height 225

Set Shell xonsh

Sleep 1s
Type "I am using xonsh."
Sleep 2s



================================================
FILE: examples/settings/set-shell-zsh.tape
================================================
Output examples/settings/set-shell-zsh.gif

Set FontSize 38
Set Height 225

Set Shell zsh

Sleep 1s
Type "I am using ZSH."
Sleep 2s



================================================
FILE: examples/settings/set-theme-name.tape
================================================
Output examples/settings/set-theme-name.gif
Set FontSize 42
Set Height 225
Set Theme "Catppuccin Latte"

Type "I can't make up my mind."
Sleep 1



================================================
FILE: examples/settings/set-theme.tape
================================================
Output examples/settings/set-theme.gif
Set FontSize 42
Set Height 225
Set Theme { "name": "Whimsy", "black": "#535178", "red": "#ef6487", "green": "#5eca89", "yellow": "#fdd877", "blue": "#65aef7", "purple": "#aa7ff0", "cyan": "#43c1be", "white": "#ffffff", "brightBlack": "#535178", "brightRed": "#ef6487", "brightGreen": "#5eca89", "brightYellow": "#fdd877", "brightBlue": "#65aef7", "brightPurple": "#aa7ff0", "brightCyan": "#43c1be", "brightWhite": "#ffffff", "background": "#29283b", "foreground": "#b3b0d6", "selectionBackground": "#3d3c58", "cursorAccent": "#b3b0d6", "cursor": "#b3b0d6" }

Type "I can't make up my mind."
Sleep 1



================================================
FILE: examples/settings/set-typing-speed.tape
================================================
Output examples/settings/set-typing-speed.gif
Set Height 400
Set FontSize 32

Set TypingSpeed 25ms
Type "Bunny"
Ctrl+C
Set TypingSpeed 50ms
Type "Human"
Ctrl+C
Set TypingSpeed 100ms
Type "Tortoise"
Ctrl+C
Type@250ms "Sloth"
Ctrl+C
Sleep 1


================================================
FILE: examples/settings/set-window-bar.tape
================================================
Output examples/settings/set-window-bar.gif

Set FontSize 25
Set Width 800
Set Height 400
Set Padding 20

Set WindowBar Colorful
Set WindowBarSize 40

Type "This terminal has window controls."
Sleep 2s


================================================
FILE: examples/settings/width.tape
================================================
Output examples/settings/width.gif

Set Height 200
Set Width 475

Type "I'm a little teapot"

Sleep 1s



================================================
FILE: examples/slides/README.md
================================================
# Slides

<img width="600" src="./slides.gif" />

```
Output examples/slides/slides.gif
Set FontSize 32
Set Padding 0
Set Framerate 1
Set Width 1600
Set Height 1200

Hide
Type "slides"
Enter
Show

Sleep 1s

Type@1s "n"

Sleep 1s

Ctrl+E

Sleep 1s

Type@1s "nnn"

Sleep 1s
```



================================================
FILE: examples/slides/slides.tape
================================================
Output examples/slides/slides.gif
Set FontSize 32
Set Padding 0
Set Framerate 1
Set Width 1600
Set Height 1200

Hide
Type "slides"
Enter
Show

Sleep 1s

Type@1s "n"

Sleep 1s

Ctrl+E

Sleep 1s

Type@1s "nnn"

Sleep 1s



================================================
FILE: examples/split/split.tape
================================================
Output split.gif

Require tmux

Hide
  Type "tmux -f /dev/null -L test new-session -- bash" Enter
  Type "tmux split-window -d -h -- bash && \" Enter
  Type "tmux set status && \" Enter
  Type 'tmux setw pane-border-style "fg=0" && \' Enter
  Type 'tmux setw pane-active-border-style "fg=0"' Enter
  Sleep 0.5
  Ctrl+L
  Sleep 1
Show

Type "Window 1"
Sleep 1

# tmux bind to switch to next pane
Ctrl+B
Type o

Sleep 1
Type "Window 2"
Sleep 1



================================================
FILE: lexer/lexer.go
================================================
// Package lexer provides a lexer for the VHS Tape language.
package lexer

import "github.com/charmbracelet/vhs/token"

// Lexer is a lexer that tokenizes the input.
type Lexer struct {
	ch      byte
	input   string
	pos     int
	nextPos int
	line    int
	column  int
}

// New returns a new lexer for tokenizing the input string.
func New(input string) *Lexer {
	l := &Lexer{input: input, line: 1, column: 0}
	l.readChar()
	return l
}

// readChar advances the lexer to the next character.
func (l *Lexer) readChar() {
	l.column++
	l.ch = l.peekChar()
	l.pos = l.nextPos
	l.nextPos++
}

// NextToken returns the next token in the input.
func (l *Lexer) NextToken() token.Token {
	l.skipWhitespace()

	tok := token.Token{Line: l.line, Column: l.column}

	switch l.ch {
	case 0:
		tok = l.newToken(token.EOF, l.ch)
	case '@':
		tok = l.newToken(token.AT, l.ch)
		l.readChar()
	case '=':
		tok = l.newToken(token.EQUAL, l.ch)
		l.readChar()
	case ']':
		tok = l.newToken(token.RIGHT_BRACKET, l.ch)
		l.readChar()
	case '[':
		tok = l.newToken(token.LEFT_BRACKET, l.ch)
		l.readChar()
	case '-':
		tok = l.newToken(token.MINUS, l.ch)
		l.readChar()
	case '%':
		tok = l.newToken(token.PERCENT, l.ch)
		l.readChar()
	case '^':
		tok = l.newToken(token.CARET, l.ch)
		l.readChar()
	case '\\':
		tok = l.newToken(token.BACKSLASH, l.ch)
		l.readChar()
	case '#':
		tok.Type = token.COMMENT
		tok.Literal = l.readComment()
	case '+':
		tok = l.newToken(token.PLUS, l.ch)
		l.readChar()
	case '{':
		tok.Type = token.JSON
		tok.Literal = "{" + l.readJSON() + "}"
		l.readChar()
	case '`':
		tok.Type = token.STRING
		tok.Literal = l.readString('`')
		l.readChar()
	case '\'':
		tok.Type = token.STRING
		tok.Literal = l.readString('\'')
		l.readChar()
	case '"':
		tok.Type = token.STRING
		tok.Literal = l.readString('"')
		l.readChar()
	case '/':
		tok.Type = token.REGEX
		tok.Literal = l.readRegex('/')
		l.readChar()
	default:
		if isDigit(l.ch) || (isDot(l.ch) && isDigit(l.peekChar())) {
			tok.Literal = l.readNumber()
			tok.Type = token.NUMBER
		} else if isLetter(l.ch) || isDot(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdentifier(tok.Literal)
		} else {
			tok = l.newToken(token.ILLEGAL, l.ch)
			l.readChar()
		}
	}
	return tok
}

// newToken creates a new token with the given type and literal.
func (l *Lexer) newToken(tokenType token.Type, ch byte) token.Token {
	literal := string(ch)
	return token.Token{
		Type:    tokenType,
		Literal: literal,
		Line:    l.line,
		Column:  l.column,
	}
}

// readComment reads a comment.
// // Foo => Token(Foo).
func (l *Lexer) readComment() string {
	pos := l.pos + 1
	for {
		l.readChar()
		if isNewLine(l.ch) || l.ch == 0 {
			break
		}
	}
	// The current character is a newline.
	// skipWhitespace() will handle this for us and increment the line counter.
	return l.input[pos:l.pos]
}

// readString reads a string from the input.
// "Foo" => Token(Foo).
func (l *Lexer) readString(endChar byte) string {
	pos := l.pos + 1
	for {
		l.readChar()
		if l.ch == endChar || l.ch == 0 || isNewLine(l.ch) {
			break
		}
	}
	return l.input[pos:l.pos]
}

// readRegex reads a regex pattern from the input, handling escaped delimiters.
// It counts consecutive backslashes to determine if a delimiter is truly escaped.
// Examples:
//   /foo\/bar/ => Token(foo\/bar) - delimiter is escaped
//   /foo\\/    => Token(foo\\)    - delimiter is NOT escaped (backslash is escaped)
//   /foo\\\/bar/ => Token(foo\\\/bar) - delimiter is escaped
func (l *Lexer) readRegex(endChar byte) string {
	pos := l.pos + 1
	for {
		l.readChar()
		if l.ch == 0 || isNewLine(l.ch) {
			break
		}

		if l.ch == '\\' {
			backslashCount := 0

			for l.ch == '\\' && l.pos < len(l.input) {
				backslashCount++
				l.readChar()
			}

			if l.ch == endChar {
				if backslashCount%2 == 1 {
					continue
				}
				// Note: Even number of backslashes means the delimiter is NOT escaped
				// This is the end of the regex
				break
			}

			continue
		}

		if l.ch == endChar {
			break
		}
	}
	return l.input[pos:l.pos]
}

// readJSON reads a JSON object from the input.
// {"foo": "bar"} => Token({"foo": "bar"}).
func (l *Lexer) readJSON() string {
	pos := l.pos + 1
	for {
		l.readChar()
		if l.ch == '}' || l.ch == 0 {
			break
		}
	}
	return l.input[pos:l.pos]
}

// readNumber reads a number from the input.
// 123 => Token(123).
func (l *Lexer) readNumber() string {
	pos := l.pos
	for isDigit(l.ch) || isDot(l.ch) {
		l.readChar()
	}
	return l.input[pos:l.pos]
}

// readIdentifier reads an identifier from the input.
// Foo => Token(Foo).
func (l *Lexer) readIdentifier() string {
	pos := l.pos
	for isLetter(l.ch) || isDot(l.ch) || isDash(l.ch) || isUnderscore(l.ch) || isSlash(l.ch) || isPercent(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[pos:l.pos]
}

// skipWhitespace skips whitespace characters.
// If it encounters a newline, it increments the line counter to keep track
// of the token's line number.
func (l *Lexer) skipWhitespace() {
	for isWhitespace(l.ch) {
		// Note: we don't use isNewline since we don't want to double count \r\n on
		// windows and increment the l.line.
		if l.ch == '\n' {
			l.line++
			l.column = 0
		}
		l.readChar()
	}
}

// isDot returns whether a character is a dot.
func isDot(ch byte) bool {
	return ch == '.'
}

// isDash returns whether a character is a dash.
func isDash(ch byte) bool {
	return ch == '-'
}

// isUnderscore returns whether a character is an underscore.
func isUnderscore(ch byte) bool {
	return ch == '_'
}

// isPercent returns whether a character is a percent.
func isPercent(ch byte) bool {
	return ch == '%'
}

// isSlash returns whether a character is a slash.
func isSlash(ch byte) bool {
	return ch == '/'
}

// isLetter returns whether a character is a letter.
func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z'
}

// isDigit returns whether a character is a digit.
func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

// isWhitespace returns whether a character is a whitespace.
func isWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

// isNewLine returns whether a character is a newline.
//
// Note: in windows a single new line is \r\n so using isNewline is not
// recommended for counting the number of new lines.
func isNewLine(ch byte) bool {
	return ch == '\n' || ch == '\r'
}

// peekChar returns the next character in the input without advancing the lexer.
func (l *Lexer) peekChar() byte {
	if l.nextPos >= len(l.input) {
		return 0
	}
	return l.input[l.nextPos]
}



================================================
FILE: lexer/lexer_test.go
================================================
package lexer

import (
	"os"
	"testing"

	"github.com/charmbracelet/vhs/token"
)

func TestNextToken(t *testing.T) {
	input := `
Output examples/out.gif
Set FontSize 42
Set Padding 5
Set CursorBlink false
Type "echo 'Hello, world!'"
Enter
Type@.1 "echo 'Hello, world!'"
Left 3
Sleep 1
Right@100ms 3
Sleep 500ms
Ctrl+C
Enter
Ctrl+@
Ctrl+\
Alt+]
Shift+[
Sleep .1
Sleep 100ms
Sleep 2
Wait+Screen@1m /foobar/
Wait+Screen@1m /foo\/bar/
Wait+Screen@1m /foo\\/
Wait+Screen@1m /foo\\\/bar/`

	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
	}{
		{token.OUTPUT, "Output"},
		{token.STRING, "examples/out.gif"},
		{token.SET, "Set"},
		{token.FONT_SIZE, "FontSize"},
		{token.NUMBER, "42"},
		{token.SET, "Set"},
		{token.PADDING, "Padding"},
		{token.NUMBER, "5"},
		{token.SET, "Set"},
		{token.CURSOR_BLINK, "CursorBlink"},
		{token.BOOLEAN, "false"},
		{token.TYPE, "Type"},
		{token.STRING, "echo 'Hello, world!'"},
		{token.ENTER, "Enter"},
		{token.TYPE, "Type"},
		{token.AT, "@"},
		{token.NUMBER, ".1"},
		{token.STRING, "echo 'Hello, world!'"},
		{token.LEFT, "Left"},
		{token.NUMBER, "3"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, "1"},
		{token.RIGHT, "Right"},
		{token.AT, "@"},
		{token.NUMBER, "100"},
		{token.MILLISECONDS, "ms"},
		{token.NUMBER, "3"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, "500"},
		{token.MILLISECONDS, "ms"},
		{token.CTRL, "Ctrl"},
		{token.PLUS, "+"},
		{token.STRING, "C"},
		{token.ENTER, "Enter"},
		{token.CTRL, "Ctrl"},
		{token.PLUS, "+"},
		{token.AT, "@"},
		{token.CTRL, "Ctrl"},
		{token.PLUS, "+"},
		{token.BACKSLASH, "\\"},
		{token.ALT, "Alt"},
		{token.PLUS, "+"},
		{token.RIGHT_BRACKET, "]"},
		{token.SHIFT, "Shift"},
		{token.PLUS, "+"},
		{token.LEFT_BRACKET, "["},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, ".1"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, "100"},
		{token.MILLISECONDS, "ms"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, "2"},
		{token.WAIT, "Wait"},
		{token.PLUS, "+"},
		{token.STRING, "Screen"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.MINUTES, "m"},
		{token.REGEX, "foobar"},
		{token.WAIT, "Wait"},
		{token.PLUS, "+"},
		{token.STRING, "Screen"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.MINUTES, "m"},
		{token.REGEX, "foo\\/bar"},
		{token.WAIT, "Wait"},
		{token.PLUS, "+"},
		{token.STRING, "Screen"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.MINUTES, "m"},
		{token.REGEX, "foo\\\\"},
		{token.WAIT, "Wait"},
		{token.PLUS, "+"},
		{token.STRING, "Screen"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.MINUTES, "m"},
		{token.REGEX, "foo\\\\\\/bar"},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestLexTapeFile(t *testing.T) {
	input, err := os.ReadFile("../examples/fixtures/all.tape")
	if err != nil {
		t.Fatal("could not read all.tape file")
	}

	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
	}{
		{token.COMMENT, " All Commands"},
		{token.COMMENT, " Output:"},
		{token.OUTPUT, "Output"},
		{token.STRING, "examples/fixtures/all.gif"},
		{token.OUTPUT, "Output"},
		{token.STRING, "examples/fixtures/all.mp4"},
		{token.OUTPUT, "Output"},
		{token.STRING, "examples/fixtures/all.webm"},
		{token.COMMENT, " Settings:"},
		{token.SET, "Set"},
		{token.SHELL, "Shell"},
		{token.STRING, "fish"},
		{token.SET, "Set"},
		{token.FONT_SIZE, "FontSize"},
		{token.NUMBER, "22"},
		{token.SET, "Set"},
		{token.FONT_FAMILY, "FontFamily"},
		{token.STRING, "DejaVu Sans Mono"},
		{token.SET, "Set"},
		{token.HEIGHT, "Height"},
		{token.NUMBER, "600"},
		{token.SET, "Set"},
		{token.WIDTH, "Width"},
		{token.NUMBER, "1200"},
		{token.SET, "Set"},
		{token.LETTER_SPACING, "LetterSpacing"},
		{token.NUMBER, "1"},
		{token.SET, "Set"},
		{token.LINE_HEIGHT, "LineHeight"},
		{token.NUMBER, "1.2"},
		{token.SET, "Set"},
		{token.THEME, "Theme"},
		{token.JSON, "{ \"name\": \"Whimsy\", \"black\": \"#535178\", \"red\": \"#ef6487\", \"green\": \"#5eca89\", \"yellow\": \"#fdd877\", \"blue\": \"#65aef7\", \"purple\": \"#aa7ff0\", \"cyan\": \"#43c1be\", \"white\": \"#ffffff\", \"brightBlack\": \"#535178\", \"brightRed\": \"#ef6487\", \"brightGreen\": \"#5eca89\", \"brightYellow\": \"#fdd877\", \"brightBlue\": \"#65aef7\", \"brightPurple\": \"#aa7ff0\", \"brightCyan\": \"#43c1be\", \"brightWhite\": \"#ffffff\", \"background\": \"#29283b\", \"foreground\": \"#b3b0d6\", \"selectionBackground\": \"#3d3c58\", \"cursorColor\": \"#b3b0d6\" }"},
		{token.SET, "Set"},
		{token.THEME, "Theme"},
		{token.STRING, "Catppuccin Mocha"},
		{token.SET, "Set"},
		{token.PADDING, "Padding"},
		{token.NUMBER, "50"},
		{token.SET, "Set"},
		{token.FRAMERATE, "Framerate"},
		{token.NUMBER, "60"},
		{token.SET, "Set"},
		{token.PLAYBACK_SPEED, "PlaybackSpeed"},
		{token.NUMBER, "2"},
		{token.SET, "Set"},
		{token.TYPING_SPEED, "TypingSpeed"},
		{token.NUMBER, ".1"},
		{token.SET, "Set"},
		{token.LOOP_OFFSET, "LoopOffset"},
		{token.NUMBER, "60.4"},
		{token.SET, "Set"},
		{token.LOOP_OFFSET, "LoopOffset"},
		{token.NUMBER, "20.99"},
		{token.PERCENT, "%"},
		{token.SET, "Set"},
		{token.CURSOR_BLINK, "CursorBlink"},
		{token.BOOLEAN, "false"},
		{token.COMMENT, " Sleep:"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, "1"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, "500"},
		{token.MILLISECONDS, "ms"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, ".5"},
		{token.SLEEP, "Sleep"},
		{token.NUMBER, "0.5"},
		{token.COMMENT, " Type:"},
		{token.TYPE, "Type"},
		{token.AT, "@"},
		{token.NUMBER, ".5"},
		{token.STRING, "All"},
		{token.TYPE, "Type"},
		{token.AT, "@"},
		{token.NUMBER, "500"},
		{token.MILLISECONDS, "ms"},
		{token.STRING, "All"},
		{token.TYPE, "Type"},
		{token.STRING, "Double Quote"},
		{token.TYPE, "Type"},
		{token.STRING, "\"Single\" Quote"},
		{token.TYPE, "Type"},
		{token.STRING, `"Backtick" 'Quote'`},
		{token.COMMENT, " Keys:"},
		{token.BACKSPACE, "Backspace"},
		{token.BACKSPACE, "Backspace"},
		{token.NUMBER, "2"},
		{token.BACKSPACE, "Backspace"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.DELETE, "Delete"},
		{token.DELETE, "Delete"},
		{token.NUMBER, "2"},
		{token.DELETE, "Delete"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.INSERT, "Insert"},
		{token.INSERT, "Insert"},
		{token.NUMBER, "2"},
		{token.INSERT, "Insert"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.DOWN, "Down"},
		{token.DOWN, "Down"},
		{token.NUMBER, "2"},
		{token.DOWN, "Down"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.PAGE_DOWN, "PageDown"},
		{token.PAGE_DOWN, "PageDown"},
		{token.NUMBER, "2"},
		{token.PAGE_DOWN, "PageDown"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.ENTER, "Enter"},
		{token.ENTER, "Enter"},
		{token.NUMBER, "2"},
		{token.ENTER, "Enter"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.SPACE, "Space"},
		{token.SPACE, "Space"},
		{token.NUMBER, "2"},
		{token.SPACE, "Space"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.TAB, "Tab"},
		{token.TAB, "Tab"},
		{token.NUMBER, "2"},
		{token.TAB, "Tab"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.LEFT, "Left"},
		{token.LEFT, "Left"},
		{token.NUMBER, "2"},
		{token.LEFT, "Left"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.RIGHT, "Right"},
		{token.RIGHT, "Right"},
		{token.NUMBER, "2"},
		{token.RIGHT, "Right"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.UP, "Up"},
		{token.UP, "Up"},
		{token.NUMBER, "2"},
		{token.UP, "Up"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.PAGE_UP, "PageUp"},
		{token.PAGE_UP, "PageUp"},
		{token.NUMBER, "2"},
		{token.PAGE_UP, "PageUp"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.DOWN, "Down"},
		{token.DOWN, "Down"},
		{token.NUMBER, "2"},
		{token.DOWN, "Down"},
		{token.AT, "@"},
		{token.NUMBER, "1"},
		{token.NUMBER, "3"},
		{token.COMMENT, " Control:"},
		{token.CTRL, "Ctrl"},
		{token.PLUS, "+"},
		{token.STRING, "C"},
		{token.CTRL, "Ctrl"},
		{token.PLUS, "+"},
		{token.STRING, "L"},
		{token.CTRL, "Ctrl"},
		{token.PLUS, "+"},
		{token.STRING, "R"},
		{token.COMMENT, " Alt:"},
		{token.ALT, "Alt"},
		{token.PLUS, "+"},
		{token.STRING, "."},
		{token.ALT, "Alt"},
		{token.PLUS, "+"},
		{token.STRING, "L"},
		{token.ALT, "Alt"},
		{token.PLUS, "+"},
		{token.STRING, "i"},
		{token.COMMENT, " Display:"},
		{token.HIDE, "Hide"},
		{token.SHOW, "Show"},
	}

	l := New(string(input))

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}



================================================
FILE: parser/parser.go
================================================
// Package parser provides a parser for the VHS Tape language.
package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/vhs/lexer"
	"github.com/charmbracelet/vhs/token"
)

// NewError returns a new parser.Error with the given token and message.
func NewError(token token.Token, msg string) Error {
	return Error{
		Token: token,
		Msg:   msg,
	}
}

// CommandType is a type that represents a command.
type CommandType token.Type

// CommandTypes is a list of the available commands that can be executed.
var CommandTypes = []CommandType{ //nolint: deadcode
	token.BACKSPACE,
	token.DELETE,
	token.INSERT,
	token.CTRL,
	token.ALT,
	token.DOWN,
	token.ENTER,
	token.ESCAPE,
	token.ILLEGAL,
	token.LEFT,
	token.PAGE_UP,
	token.PAGE_DOWN,
	token.RIGHT,
	token.SET,
	token.OUTPUT,
	token.SLEEP,
	token.SPACE,
	token.HIDE,
	token.REQUIRE,
	token.SHOW,
	token.TAB,
	token.TYPE,
	token.UP,
	token.WAIT,
	token.SOURCE,
	token.SCREENSHOT,
	token.COPY,
	token.PASTE,
	token.ENV,
}

// String returns the string representation of the command.
func (c CommandType) String() string { return token.ToCamel(string(c)) }

// Command represents a command with options and arguments.
type Command struct {
	Type    CommandType
	Options string
	Args    string
	Source  string
}

// String returns the string representation of the command.
// This includes the options and arguments of the command.
func (c Command) String() string {
	if c.Options != "" {
		return fmt.Sprintf("%s %s %s", c.Type, c.Options, c.Args)
	}
	return fmt.Sprintf("%s %s", c.Type, c.Options)
}

// Error represents an error with parsing a tape file.
// It tracks the token causing the error and a human readable error message.
type Error struct {
	Token token.Token
	Msg   string
}

// String returns a human readable error message printing the token line number
// and message.
func (e Error) String() string {
	return fmt.Sprintf("%2d:%-2d │ %s", e.Token.Line, e.Token.Column, e.Msg)
}

// Error implements the error interface.
func (e Error) Error() string {
	return e.String()
}

// Parser is the structure that manages the parsing of tokens.
type Parser struct {
	l      *lexer.Lexer
	errors []Error
	cur    token.Token
	peek   token.Token
}

// New returns a new Parser.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l, errors: []Error{}}

	// Read two tokens, so cur and peek are both set.
	p.nextToken()
	p.nextToken()

	return p
}

// Parse takes an input string provided by the lexer and parses it into a
// list of commands.
func (p *Parser) Parse() []Command {
	cmds := []Command{}

	for p.cur.Type != token.EOF {
		if p.cur.Type == token.COMMENT {
			p.nextToken()
			continue
		}
		cmds = append(cmds, p.parseCommand()...)
		p.nextToken()
	}

	return cmds
}

// parseCommand parses a command.
func (p *Parser) parseCommand() []Command {
	switch p.cur.Type {
	case token.SPACE,
		token.BACKSPACE,
		token.DELETE,
		token.INSERT,
		token.ENTER,
		token.ESCAPE,
		token.TAB,
		token.DOWN,
		token.LEFT,
		token.RIGHT,
		token.UP,
		token.PAGE_UP,
		token.PAGE_DOWN:
		return []Command{p.parseKeypress(p.cur.Type)}
	case token.SET:
		return []Command{p.parseSet()}
	case token.OUTPUT:
		return []Command{p.parseOutput()}
	case token.SLEEP:
		return []Command{p.parseSleep()}
	case token.TYPE:
		return []Command{p.parseType()}
	case token.CTRL:
		return []Command{p.parseCtrl()}
	case token.ALT:
		return []Command{p.parseAlt()}
	case token.SHIFT:
		return []Command{p.parseShift()}
	case token.HIDE:
		return []Command{p.parseHide()}
	case token.REQUIRE:
		return []Command{p.parseRequire()}
	case token.SHOW:
		return []Command{p.parseShow()}
	case token.WAIT:
		return []Command{p.parseWait()}
	case token.SOURCE:
		return p.parseSource()
	case token.SCREENSHOT:
		return []Command{p.parseScreenshot()}
	case token.COPY:
		return []Command{p.parseCopy()}
	case token.PASTE:
		return []Command{p.parsePaste()}
	case token.ENV:
		return []Command{p.parseEnv()}
	default:
		p.errors = append(p.errors, NewError(p.cur, "Invalid command: "+p.cur.Literal))
		return []Command{{Type: token.ILLEGAL}}
	}
}

func (p *Parser) parseWait() Command {
	cmd := Command{Type: token.WAIT}

	if p.peek.Type == token.PLUS {
		p.nextToken()
		if p.peek.Type != token.STRING || (p.peek.Literal != "Line" && p.peek.Literal != "Screen") {
			p.errors = append(p.errors, NewError(p.peek, "Wait+ expects Line or Screen"))
			return cmd
		}
		cmd.Args = p.peek.Literal
		p.nextToken()
	} else {
		cmd.Args = "Line"
	}

	cmd.Options = p.parseSpeed()
	if cmd.Options != "" {
		dur, _ := time.ParseDuration(cmd.Options)
		if dur <= 0 {
			p.errors = append(p.errors, NewError(p.peek, "Wait expects positive duration"))
			return cmd
		}
	}

	if p.peek.Type != token.REGEX {
		// fallback to default
		return cmd
	}
	p.nextToken()
	if _, err := regexp.Compile(p.cur.Literal); err != nil {
		p.errors = append(p.errors, NewError(p.cur, fmt.Sprintf("Invalid regular expression '%s': %v", p.cur.Literal, err)))
		return cmd
	}

	cmd.Args += " " + p.cur.Literal

	return cmd
}

// parseSpeed parses a typing speed indication.
//
// i.e. @<time>
//
// This is optional (defaults to 100ms), thus skips (rather than error-ing)
// if the typing speed is not specified.
func (p *Parser) parseSpeed() string {
	if p.peek.Type == token.AT {
		p.nextToken()
		return p.parseTime()
	}
	return ""
}

// parseRepeat parses an optional repeat count for a command.
//
// i.e. Backspace [count]
//
// This is optional (defaults to 1), thus skips (rather than error-ing)
// if the repeat count is not specified.
func (p *Parser) parseRepeat() string {
	if p.peek.Type == token.NUMBER {
		count := p.peek.Literal
		p.nextToken()
		return count
	}

	return "1"
}

// parseTime parses a time argument.
//
//	<number>[ms]
func (p *Parser) parseTime() string {
	var t string

	if p.peek.Type == token.NUMBER {
		t = p.peek.Literal
		p.nextToken()
	} else {
		p.errors = append(p.errors, NewError(p.cur, "Expected time after "+p.cur.Literal))
		return ""
	}

	// Allow TypingSpeed to have bare units (e.g. 50ms, 100ms)
	if p.peek.Type == token.MILLISECONDS || p.peek.Type == token.SECONDS || p.peek.Type == token.MINUTES {
		t += p.peek.Literal
		p.nextToken()
	} else {
		t += "s"
	}

	return t
}

// parseCtrl parses a control command.
// A control command takes one or multiples characters and/or modifiers to type while ctrl is held down.
//
//	Ctrl[+Alt][+Shift]+<char>
//	E.g:
//	Ctrl+Shift+O
//	Ctrl+Alt+Shift+P
func (p *Parser) parseCtrl() Command {
	var args []string

	inModifierChain := true
	for p.peek.Type == token.PLUS {
		p.nextToken()
		peek := p.peek

		// Get key from keywords and check if it's a valid modifier
		if k := token.Keywords[peek.Literal]; token.IsModifier(k) {
			if !inModifierChain {
				p.errors = append(p.errors, NewError(p.cur, "Modifiers must come before other characters"))
				// Clear args so the error is returned
				args = nil
				continue
			}

			args = append(args, peek.Literal)
			p.nextToken()
			continue
		}

		inModifierChain = false

		// Add key argument.
		switch {
		case peek.Type == token.ENTER,
			peek.Type == token.SPACE,
			peek.Type == token.BACKSPACE,
			peek.Type == token.MINUS,
			peek.Type == token.AT,
			peek.Type == token.LEFT_BRACKET,
			peek.Type == token.RIGHT_BRACKET,
			peek.Type == token.CARET,
			peek.Type == token.BACKSLASH,
			peek.Type == token.STRING && len(peek.Literal) == 1:
			args = append(args, peek.Literal)
		default:
			// Key arguments with len > 1 are not valid
			p.errors = append(p.errors,
				NewError(p.cur, "Not a valid modifier"),
				NewError(p.cur, "Invalid control argument: "+p.cur.Literal))
		}

		p.nextToken()
	}

	if len(args) == 0 {
		p.errors = append(p.errors, NewError(p.cur, "Expected control character with args, got "+p.cur.Literal))
	}

	ctrlArgs := strings.Join(args, " ")
	return Command{Type: token.CTRL, Args: ctrlArgs}
}

// parseAlt parses an alt command.
// An alt command takes a character to type while the modifier is held down.
//
//	Alt+<character>
func (p *Parser) parseAlt() Command {
	if p.peek.Type == token.PLUS {
		p.nextToken()
		if p.peek.Type == token.STRING ||
			p.peek.Type == token.ENTER ||
			p.peek.Type == token.LEFT_BRACKET ||
			p.peek.Type == token.RIGHT_BRACKET ||
			p.peek.Type == token.TAB {
			c := p.peek.Literal
			p.nextToken()
			return Command{Type: token.ALT, Args: c}
		}
	}

	p.errors = append(p.errors, NewError(p.cur, "Expected alt character, got "+p.cur.Literal))
	return Command{Type: token.ALT}
}

// parseShift parses a shift command.
// A shift command takes one character and types while shift is held down.
//
//	Shift+<char>
//	E.g.
//	Shift+A
//	Shift+Tab
//	Shift+Enter
func (p *Parser) parseShift() Command {
	if p.peek.Type == token.PLUS {
		p.nextToken()
		if p.peek.Type == token.STRING ||
			p.peek.Type == token.ENTER ||
			p.peek.Type == token.LEFT_BRACKET ||
			p.peek.Type == token.RIGHT_BRACKET ||
			p.peek.Type == token.TAB {
			c := p.peek.Literal
			p.nextToken()
			return Command{Type: token.SHIFT, Args: c}
		}
	}

	p.errors = append(p.errors, NewError(p.cur, "Expected shift character, got "+p.cur.Literal))
	return Command{Type: token.SHIFT}
}

// parseKeypress parses a repeatable and time adjustable keypress command.
// A keypress command takes an optional typing speed and optional count.
//
//	Key[@<time>] [count]
func (p *Parser) parseKeypress(ct token.Type) Command {
	cmd := Command{Type: CommandType(ct)}
	cmd.Options = p.parseSpeed()
	cmd.Args = p.parseRepeat()
	return cmd
}

// parseOutput parses an output command.
// An output command takes a file path to which to output.
//
//	Output <path>
func (p *Parser) parseOutput() Command {
	cmd := Command{Type: token.OUTPUT}

	if p.peek.Type != token.STRING {
		p.errors = append(p.errors, NewError(p.cur, "Expected file path after output"))
		return cmd
	}

	ext := filepath.Ext(p.peek.Literal)
	if ext != "" {
		cmd.Options = ext
	} else {
		cmd.Options = ".png"
		if !strings.HasSuffix(p.peek.Literal, "/") {
			p.errors = append(p.errors, NewError(p.peek, "Expected folder with trailing slash"))
		}
	}

	cmd.Args = p.peek.Literal
	p.nextToken()
	return cmd
}

// parseSet parses a set command.
// A set command takes a setting name and a value.
//
//	Set <setting> <value>
func (p *Parser) parseSet() Command {
	cmd := Command{Type: token.SET}

	if token.IsSetting(p.peek.Type) {
		cmd.Options = p.peek.Literal
	} else {
		p.errors = append(p.errors, NewError(p.peek, "Unknown setting: "+p.peek.Literal))
	}
	p.nextToken()

	switch p.cur.Type {
	case token.WAIT_TIMEOUT:
		cmd.Args = p.parseTime()
	case token.WAIT_PATTERN:
		cmd.Args = p.peek.Literal
		_, err := regexp.Compile(p.peek.Literal)
		if err != nil {
			p.errors = append(p.errors, NewError(p.peek, "Invalid regexp pattern: "+p.peek.Literal))
		}
		p.nextToken()
	case token.LOOP_OFFSET:
		cmd.Args = p.peek.Literal
		p.nextToken()
		// Allow LoopOffset without '%'
		// Set LoopOffset 20
		cmd.Args += "%"
		if p.peek.Type == token.PERCENT {
			p.nextToken()
		}
	case token.TYPING_SPEED:
		cmd.Args = p.peek.Literal
		p.nextToken()
		// Allow TypingSpeed to have bare units (e.g. 10ms)
		// Set TypingSpeed 10ms
		if p.peek.Type == token.MILLISECONDS ||
			p.peek.Type == token.SECONDS {
			cmd.Args += p.peek.Literal
			p.nextToken()
		} else if cmd.Options == "TypingSpeed" {
			cmd.Args += "s"
		}
	case token.WINDOW_BAR:
		cmd.Args = p.peek.Literal
		p.nextToken()

		windowBar := p.cur.Literal
		if !isValidWindowBar(windowBar) {
			p.errors = append(
				p.errors,
				NewError(p.cur, windowBar+" is not a valid bar style."),
			)
		}
	case token.MARGIN_FILL:
		cmd.Args = p.peek.Literal
		p.nextToken()

		marginFill := p.cur.Literal

		// Check if margin color is a valid hex string
		if strings.HasPrefix(marginFill, "#") {
			_, err := strconv.ParseUint(marginFill[1:], 16, 64)

			if err != nil || len(marginFill) != 7 {
				p.errors = append(
					p.errors,
					NewError(
						p.cur,
						"\""+marginFill+"\" is not a valid color.",
					),
				)
			}
		}
	case token.CURSOR_BLINK:
		cmd.Args = p.peek.Literal
		p.nextToken()

		if p.cur.Type != token.BOOLEAN {
			p.errors = append(
				p.errors,
				NewError(p.cur, "expected boolean value."),
			)
		}

	default:
		cmd.Args = p.peek.Literal
		p.nextToken()
	}

	return cmd
}

// parseSleep parses a sleep command.
// A sleep command takes a time for how long to sleep.
//
//	Sleep <time>
func (p *Parser) parseSleep() Command {
	cmd := Command{Type: token.SLEEP}
	cmd.Args = p.parseTime()
	return cmd
}

// parseHide parses a Hide command.
//
//	Hide
func (p *Parser) parseHide() Command {
	cmd := Command{Type: token.HIDE}
	return cmd
}

// parseRequire parses a Require command.
//
//	Require
func (p *Parser) parseRequire() Command {
	cmd := Command{Type: token.REQUIRE}

	if p.peek.Type != token.STRING {
		p.errors = append(p.errors, NewError(p.peek, p.cur.Literal+" expects one string"))
	}

	cmd.Args = p.peek.Literal
	p.nextToken()

	return cmd
}

// parseShow parses a Show command.
//
//	Show
func (p *Parser) parseShow() Command {
	cmd := Command{Type: token.SHOW}
	return cmd
}

// parseType parses a type command.
// A type command takes a string to type.
//
//	Type "string"
func (p *Parser) parseType() Command {
	cmd := Command{Type: token.TYPE}

	cmd.Options = p.parseSpeed()

	if p.peek.Type != token.STRING {
		p.errors = append(p.errors, NewError(p.peek, p.cur.Literal+" expects string"))
	}

	for p.peek.Type == token.STRING {
		p.nextToken()
		cmd.Args += p.cur.Literal

		// If the next token is a string, add a space between them.
		// Since tokens must be separated by a whitespace, this is most likely
		// what the user intended.
		//
		// Although it is possible that there may be multiple spaces / tabs between
		// the tokens, however if the user was intending to type multiple spaces
		// they would need to use a string literal.

		if p.peek.Type == token.STRING {
			cmd.Args += " "
		}
	}

	return cmd
}

// parseCopy parses a copy command
// A copy command takes a string to the clipboard
//
//	Copy "string"
func (p *Parser) parseCopy() Command {
	cmd := Command{Type: token.COPY}

	if p.peek.Type != token.STRING {
		p.errors = append(p.errors, NewError(p.peek, p.cur.Literal+" expects string"))
	}
	for p.peek.Type == token.STRING {
		p.nextToken()
		cmd.Args += p.cur.Literal

		// If the next token is a string, add a space between them.
		// Since tokens must be separated by a whitespace, this is most likely
		// what the user intended.
		//
		// Although it is possible that there may be multiple spaces / tabs between
		// the tokens, however if the user was intending to type multiple spaces
		// they would need to use a string literal.

		if p.peek.Type == token.STRING {
			cmd.Args += " "
		}
	}
	return cmd
}

// parsePaste parses paste command
// Paste Command the string from the clipboard buffer.
//
//	Paste
func (p *Parser) parsePaste() Command {
	cmd := Command{Type: token.PASTE}
	return cmd
}

// parseEnv parses Env command
// Env command takes in a key-value pair which is set.
//
//	Env key "value"
func (p *Parser) parseEnv() Command {
	cmd := Command{Type: token.ENV}

	cmd.Options = p.peek.Literal
	p.nextToken()

	if p.peek.Type != token.STRING {
		p.errors = append(p.errors, NewError(p.peek, p.cur.Literal+" expects string"))
	}

	cmd.Args = p.peek.Literal
	p.nextToken()

	return cmd
}

// parseSource parses source command.
// Source command takes a tape path to include in current tape.
//
//	Source <path>
func (p *Parser) parseSource() []Command {
	cmd := Command{Type: token.SOURCE}

	if p.peek.Type != token.STRING {
		p.errors = append(p.errors, NewError(p.cur, "Expected path after Source"))
		p.nextToken()
		return []Command{cmd}
	}

	srcPath := p.peek.Literal

	// Check if path has .tape extension
	ext := filepath.Ext(srcPath)
	if ext != ".tape" {
		p.errors = append(p.errors, NewError(p.peek, "Expected file with .tape extension"))
		p.nextToken()
		return []Command{cmd}
	}

	// Check if tape exist
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		notFoundErr := fmt.Sprintf("File %s not found", srcPath)
		p.errors = append(p.errors, NewError(p.peek, notFoundErr))
		p.nextToken()
		return []Command{cmd}
	}

	// Check if source tape contains nested Source command
	d, err := os.ReadFile(srcPath)
	if err != nil {
		readErr := fmt.Sprintf("Unable to read file: %s", srcPath)
		p.errors = append(p.errors, NewError(p.peek, readErr))
		p.nextToken()
		return []Command{cmd}
	}

	srcTape := string(d)
	// Check source tape is NOT empty
	if len(srcTape) == 0 {
		readErr := fmt.Sprintf("Source tape: %s is empty", srcPath)
		p.errors = append(p.errors, NewError(p.peek, readErr))
		p.nextToken()
		return []Command{cmd}
	}

	srcLexer := lexer.New(srcTape)
	srcParser := New(srcLexer)

	// Check not nested source
	srcCmds := srcParser.Parse()
	for _, cmd := range srcCmds {
		if cmd.Type == token.SOURCE {
			p.errors = append(p.errors, NewError(p.peek, "Nested Source detected"))
			p.nextToken()
			return []Command{cmd}
		}
	}

	// Check src errors
	srcErrors := srcParser.Errors()
	if len(srcErrors) > 0 {
		p.errors = append(p.errors, NewError(p.peek, fmt.Sprintf("%s has %d errors", srcPath, len(srcErrors))))
		p.nextToken()
		return []Command{cmd}
	}

	filtered := make([]Command, 0)
	for _, srcCmd := range srcCmds {
		// Output have to be avoid in order to not overwrite output of the original tape.
		if srcCmd.Type == token.SOURCE ||
			srcCmd.Type == token.OUTPUT {
			continue
		}
		filtered = append(filtered, srcCmd)
	}

	p.nextToken()
	return filtered
}

// parseScreenshot parses screenshot command.
// Screenshot command takes a file path for storing screenshot.
//
//	Screenshot <path>
func (p *Parser) parseScreenshot() Command {
	cmd := Command{Type: token.SCREENSHOT}

	if p.peek.Type != token.STRING {
		p.errors = append(p.errors, NewError(p.cur, "Expected path after Screenshot"))
		p.nextToken()
		return cmd
	}

	path := p.peek.Literal

	// Check if path has .png extension
	ext := filepath.Ext(path)
	if ext != ".png" {
		p.errors = append(p.errors, NewError(p.peek, "Expected file with .png extension"))
		p.nextToken()
		return cmd
	}

	cmd.Args = path
	p.nextToken()

	return cmd
}

// Errors returns any errors that occurred during parsing.
func (p *Parser) Errors() []Error {
	return p.errors
}

// nextToken gets the next token from the lexer
// and updates the parser tokens accordingly.
func (p *Parser) nextToken() {
	p.cur = p.peek
	p.peek = p.l.NextToken()
}

// Check if a given windowbar type is valid.
func isValidWindowBar(w string) bool {
	return w == "" ||
		w == "Colorful" || w == "ColorfulRight" ||
		w == "Rings" || w == "RingsRight"
}



================================================
FILE: parser/parser_test.go
================================================
package parser

import (
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/vhs/lexer"
	"github.com/charmbracelet/vhs/token"
)

func TestParser(t *testing.T) {
	input := `
Set TypingSpeed 100ms
Set WaitTimeout 1m
Set WaitPattern /foo/
Type "echo 'Hello, World!'"
Enter
Backspace@0.1 5
Backspace@.1 5
Backspace@1 5
Backspace@100ms 5
Delete 2
Insert 2
Right 3
Left 3
Up@50ms
Down 2
Ctrl+C
Ctrl+L
Alt+.
Sleep 100ms
Sleep 3
Wait
Wait+Screen
Wait@100ms /foobar/`

	expected := []Command{
		{Type: token.SET, Options: "TypingSpeed", Args: "100ms"},
		{Type: token.SET, Options: "WaitTimeout", Args: "1m"},
		{Type: token.SET, Options: "WaitPattern", Args: "foo"},
		{Type: token.TYPE, Options: "", Args: "echo 'Hello, World!'"},
		{Type: token.ENTER, Options: "", Args: "1"},
		{Type: token.BACKSPACE, Options: "0.1s", Args: "5"},
		{Type: token.BACKSPACE, Options: ".1s", Args: "5"},
		{Type: token.BACKSPACE, Options: "1s", Args: "5"},
		{Type: token.BACKSPACE, Options: "100ms", Args: "5"},
		{Type: token.DELETE, Options: "", Args: "2"},
		{Type: token.INSERT, Options: "", Args: "2"},
		{Type: token.RIGHT, Options: "", Args: "3"},
		{Type: token.LEFT, Options: "", Args: "3"},
		{Type: token.UP, Options: "50ms", Args: "1"},
		{Type: token.DOWN, Options: "", Args: "2"},
		{Type: token.CTRL, Options: "", Args: "C"},
		{Type: token.CTRL, Options: "", Args: "L"},
		{Type: token.ALT, Options: "", Args: "."},
		{Type: token.SLEEP, Args: "100ms"},
		{Type: token.SLEEP, Args: "3s"},
		{Type: token.WAIT, Args: "Line"},
		{Type: token.WAIT, Args: "Screen"},
		{Type: token.WAIT, Options: "100ms", Args: "Line foobar"},
	}

	l := lexer.New(input)
	p := New(l)

	cmds := p.Parse()

	if len(cmds) != len(expected) {
		t.Fatalf("Expected %d commands, got %d; %v", len(expected), len(cmds), cmds)
	}

	for i, cmd := range cmds {
		if cmd.Type != expected[i].Type {
			t.Errorf("Expected command %d to be %s, got %s", i, expected[i].Type, cmd.Type)
		}
		if cmd.Args != expected[i].Args {
			t.Errorf("Expected command %d to have args %s, got %s", i, expected[i].Args, cmd.Args)
		}
		if cmd.Options != expected[i].Options {
			t.Errorf("Expected command %d to have options %s, got %s", i, expected[i].Options, cmd.Options)
		}
	}
}

func TestParserErrors(t *testing.T) {
	input := `
Type Enter
Type "echo 'Hello, World!'" Enter
Foo
Sleep Bar`

	l := lexer.New(input)
	p := New(l)

	_ = p.Parse()

	expectedErrors := []string{
		" 2:6  │ Type expects string",
		" 4:1  │ Invalid command: Foo",
		" 5:1  │ Expected time after Sleep",
		" 5:7  │ Invalid command: Bar",
	}

	if len(p.errors) != len(expectedErrors) {
		t.Fatalf("Expected %d errors, got %d", len(expectedErrors), len(p.errors))
	}

	for i, err := range p.errors {
		if err.String() != expectedErrors[i] {
			t.Errorf("Expected error %d to be [%s], got (%s)", i, expectedErrors[i], err)
		}
	}
}

func TestParseTapeFile(t *testing.T) {
	input, err := os.ReadFile("../examples/fixtures/all.tape")
	if err != nil {
		t.Fatal("could not read fixture file")
	}

	expected := []Command{
		{Type: token.OUTPUT, Options: ".gif", Args: "examples/fixtures/all.gif"},
		{Type: token.OUTPUT, Options: ".mp4", Args: "examples/fixtures/all.mp4"},
		{Type: token.OUTPUT, Options: ".webm", Args: "examples/fixtures/all.webm"},
		{Type: token.SET, Options: "Shell", Args: "fish"},
		{Type: token.SET, Options: "FontSize", Args: "22"},
		{Type: token.SET, Options: "FontFamily", Args: "DejaVu Sans Mono"},
		{Type: token.SET, Options: "Height", Args: "600"},
		{Type: token.SET, Options: "Width", Args: "1200"},
		{Type: token.SET, Options: "LetterSpacing", Args: "1"},
		{Type: token.SET, Options: "LineHeight", Args: "1.2"},
		{Type: token.SET, Options: "Theme", Args: "{ \"name\": \"Whimsy\", \"black\": \"#535178\", \"red\": \"#ef6487\", \"green\": \"#5eca89\", \"yellow\": \"#fdd877\", \"blue\": \"#65aef7\", \"purple\": \"#aa7ff0\", \"cyan\": \"#43c1be\", \"white\": \"#ffffff\", \"brightBlack\": \"#535178\", \"brightRed\": \"#ef6487\", \"brightGreen\": \"#5eca89\", \"brightYellow\": \"#fdd877\", \"brightBlue\": \"#65aef7\", \"brightPurple\": \"#aa7ff0\", \"brightCyan\": \"#43c1be\", \"brightWhite\": \"#ffffff\", \"background\": \"#29283b\", \"foreground\": \"#b3b0d6\", \"selectionBackground\": \"#3d3c58\", \"cursorColor\": \"#b3b0d6\" }"},
		{Type: token.SET, Options: "Theme", Args: "Catppuccin Mocha"},
		{Type: token.SET, Options: "Padding", Args: "50"},
		{Type: token.SET, Options: "Framerate", Args: "60"},
		{Type: token.SET, Options: "PlaybackSpeed", Args: "2"},
		{Type: token.SET, Options: "TypingSpeed", Args: ".1s"},
		{Type: token.SET, Options: "LoopOffset", Args: "60.4%"},
		{Type: token.SET, Options: "LoopOffset", Args: "20.99%"},
		{Type: token.SET, Options: "CursorBlink", Args: "false"},
		{Type: token.SLEEP, Options: "", Args: "1s"},
		{Type: token.SLEEP, Options: "", Args: "500ms"},
		{Type: token.SLEEP, Options: "", Args: ".5s"},
		{Type: token.SLEEP, Options: "", Args: "0.5s"},
		{Type: token.TYPE, Options: ".5s", Args: "All"},
		{Type: token.TYPE, Options: "500ms", Args: "All"},
		{Type: token.TYPE, Options: "", Args: "Double Quote"},
		{Type: token.TYPE, Options: "", Args: "\"Single\" Quote"},
		{Type: token.TYPE, Options: "", Args: `"Backtick" 'Quote'`},
		{Type: token.BACKSPACE, Options: "", Args: "1"},
		{Type: token.BACKSPACE, Options: "", Args: "2"},
		{Type: token.BACKSPACE, Options: "1s", Args: "3"},
		{Type: token.DELETE, Options: "", Args: "1"},
		{Type: token.DELETE, Options: "", Args: "2"},
		{Type: token.DELETE, Options: "1s", Args: "3"},
		{Type: token.INSERT, Options: "", Args: "1"},
		{Type: token.INSERT, Options: "", Args: "2"},
		{Type: token.INSERT, Options: "1s", Args: "3"},
		{Type: token.DOWN, Options: "", Args: "1"},
		{Type: token.DOWN, Options: "", Args: "2"},
		{Type: token.DOWN, Options: "1s", Args: "3"},
		{Type: token.PAGE_DOWN, Options: "", Args: "1"},
		{Type: token.PAGE_DOWN, Options: "", Args: "2"},
		{Type: token.PAGE_DOWN, Options: "1s", Args: "3"},
		{Type: token.ENTER, Options: "", Args: "1"},
		{Type: token.ENTER, Options: "", Args: "2"},
		{Type: token.ENTER, Options: "1s", Args: "3"},
		{Type: token.SPACE, Options: "", Args: "1"},
		{Type: token.SPACE, Options: "", Args: "2"},
		{Type: token.SPACE, Options: "1s", Args: "3"},
		{Type: token.TAB, Options: "", Args: "1"},
		{Type: token.TAB, Options: "", Args: "2"},
		{Type: token.TAB, Options: "1s", Args: "3"},
		{Type: token.LEFT, Options: "", Args: "1"},
		{Type: token.LEFT, Options: "", Args: "2"},
		{Type: token.LEFT, Options: "1s", Args: "3"},
		{Type: token.RIGHT, Options: "", Args: "1"},
		{Type: token.RIGHT, Options: "", Args: "2"},
		{Type: token.RIGHT, Options: "1s", Args: "3"},
		{Type: token.UP, Options: "", Args: "1"},
		{Type: token.UP, Options: "", Args: "2"},
		{Type: token.UP, Options: "1s", Args: "3"},
		{Type: token.PAGE_UP, Options: "", Args: "1"},
		{Type: token.PAGE_UP, Options: "", Args: "2"},
		{Type: token.PAGE_UP, Options: "1s", Args: "3"},
		{Type: token.DOWN, Options: "", Args: "1"},
		{Type: token.DOWN, Options: "", Args: "2"},
		{Type: token.DOWN, Options: "1s", Args: "3"},
		{Type: token.CTRL, Options: "", Args: "C"},
		{Type: token.CTRL, Options: "", Args: "L"},
		{Type: token.CTRL, Options: "", Args: "R"},
		{Type: token.ALT, Options: "", Args: "."},
		{Type: token.ALT, Options: "", Args: "L"},
		{Type: token.ALT, Options: "", Args: "i"},
		{Type: token.HIDE, Options: "", Args: ""},
		{Type: token.SHOW, Options: "", Args: ""},
	}

	l := lexer.New(string(input))
	p := New(l)

	cmds := p.Parse()

	if len(cmds) != len(expected) {
		t.Fatalf("Expected %d commands, got %d", len(expected), len(cmds))
	}

	for i, cmd := range cmds {
		if cmd.Type != expected[i].Type {
			t.Errorf("Expected command %d to be %s, got %s", i, expected[i].Type, cmd.Type)
		}
		if cmd.Args != expected[i].Args {
			t.Errorf("Expected command %d to have args %s, got %s", i, expected[i].Args, cmd.Args)
		}
		if cmd.Options != expected[i].Options {
			t.Errorf("Expected command %d to have options %s, got %s", i, expected[i].Options, cmd.Options)
		}
	}
}

func TestParseCtrl(t *testing.T) {
	tests := []struct {
		name     string
		tape     string
		wantArgs []string
		wantErr  bool
	}{
		{
			name:     "should parse with multiple modifiers",
			tape:     "Ctrl+Shift+Alt+C",
			wantArgs: []string{"Shift", "Alt", "C"},
			wantErr:  false,
		},
		{
			name:    "should not parse with out of order modifiers",
			tape:    "Ctrl+Shift+C+Alt",
			wantErr: true,
		},
		{
			name:    "should not parse with out of order modifiers",
			tape:    "Ctrl+Shift+C+Alt+C",
			wantErr: true,
		},
		{
			tape:    "Ctrl+Alt+Right",
			wantErr: true,
		},
		{
			name:     "Ctrl+Backspace",
			tape:     "Ctrl+Backspace",
			wantArgs: []string{"Backspace"},
			wantErr:  false,
		},
		{
			name:     "Ctrl+Space",
			tape:     "Ctrl+Space",
			wantArgs: []string{"Space"},
			wantErr:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := lexer.New(tc.tape)
			p := New(l)

			cmd := p.parseCtrl()
			if tc.wantErr {
				if len(p.errors) == 0 {
					t.Errorf("Expected to parse with errors but was success")
				}
				return
			}

			if len(p.errors) > 0 {
				t.Errorf("Expected to parse with no errors but was failure")
			}

			args := strings.Split(cmd.Args, " ")
			if len(tc.wantArgs) != len(args) {
				t.Fatalf("Unable to parse args, expected args %d, got %d", len(tc.wantArgs), len(args))
			}

			for i, arg := range args {
				if tc.wantArgs[i] != arg {
					t.Errorf("Arg %d is wrong, expected %s, got %s", i, tc.wantArgs[i], arg)
				}
			}
		})
	}
}

type parseSourceTest struct {
	tape      string
	srcTape   string
	errors    []string
	writeFile bool
}

func (st *parseSourceTest) run(t *testing.T) {
	if st.writeFile {
		err := os.WriteFile("source.tape", []byte(st.srcTape), os.ModePerm)
		if err != nil {
			t.Fatal(err)
		}
	}

	l := lexer.New(st.tape)
	p := New(l)

	_ = p.Parse()

	if len(p.errors) != len(st.errors) {
		t.Fatalf("Expected errors: %d, errors: %d", len(st.errors), len(p.errors))
	}

	for i := range st.errors {
		err := p.errors[i].Msg
		expected := st.errors[i]

		if err != expected {
			t.Errorf("Expected error: %s, actual error %s", expected, err)
		}
	}

	os.Remove("source.tape")
}

func TestParseSource(t *testing.T) {
	t.Run("should not return errors when tape exist and is NOT empty", func(t *testing.T) {
		test := &parseSourceTest{
			tape:      "Source source.tape",
			srcTape:   `Type "echo 'Welcome to VHS!'"`,
			writeFile: true,
		}

		test.run(t)
	})

	t.Run("should return errors when tape NOT found", func(t *testing.T) {
		test := &parseSourceTest{
			tape:      "Source source.tape",
			errors:    []string{"File source.tape not found"},
			writeFile: false,
		}

		test.run(t)
	})

	t.Run("should return error when tape extension is NOT (.tape)", func(t *testing.T) {
		test := &parseSourceTest{
			tape:      "Source source.vhs",
			errors:    []string{"Expected file with .tape extension"},
			writeFile: true,
		}

		test.run(t)
	})

	t.Run("should return error when Source command does NOT have tape path", func(t *testing.T) {
		test := &parseSourceTest{
			tape:      "Source",
			errors:    []string{"Expected path after Source"},
			writeFile: true,
		}

		test.run(t)
	})

	t.Run("should return error when find nested Source commands", func(t *testing.T) {
		test := &parseSourceTest{
			tape: "Source source.tape",
			srcTape: `Type "echo 'Welcome to VHS!'"
	Source magic.tape
	Type "goodbye"
	`,
			errors:    []string{"Nested Source detected"},
			writeFile: true,
		}

		test.run(t)
	})
}

type parseScreenshotTest struct {
	tape   string
	errors []string
}

func (st *parseScreenshotTest) run(t *testing.T) {
	l := lexer.New(st.tape)
	p := New(l)

	_ = p.Parse()

	if len(p.errors) != len(st.errors) {
		t.Fatalf("Expected errors: %d, errors: %d", len(st.errors), len(p.errors))
	}

	for i := range st.errors {
		err := p.errors[i].Msg
		expected := st.errors[i]

		if err != expected {
			t.Errorf("Expected error: %s, actual error %s", expected, err)
		}
	}
}

func TestParseScreeenshot(t *testing.T) {
	t.Run("should return error when screenshot extension is NOT (.png)", func(t *testing.T) {
		test := &parseScreenshotTest{
			tape:   "Screenshot step_one_screenshot.jpg",
			errors: []string{"Expected file with .png extension"},
		}

		test.run(t)
	})

	t.Run("should return error when screenshot path is missing", func(t *testing.T) {
		test := &parseScreenshotTest{
			tape:   "Screenshot",
			errors: []string{"Expected path after Screenshot"},
		}

		test.run(t)
	})
}



================================================
FILE: scripts/download_theme.sh
================================================
#!/bin/sh

curl $1 |
	sed  \
		-e 's/"purple":/"magenta":/g' \
		-e 's/"brightPurple":/"brightMagenta":/g' \
		-e 's/selectionBackground/selection/g' \
		-e 's/cursorColor/cursor/g' |
	jq >$2.json



================================================
FILE: token/token.go
================================================
// Package token provides the token types and structures for the VHS Tape
// language.
package token

import (
	"strings"
)

// Type represents a token's type.
type Type string

// Token represents a lexer token.
type Token struct {
	Type    Type
	Literal string
	Line    int
	Column  int
}

// Tokens for the VHS language.
const (
	AT        = "@"
	EQUAL     = "="
	PLUS      = "+"
	PERCENT   = "%"
	SLASH     = "/"
	BACKSLASH = "\\"
	DOT       = "."
	DASH      = "-"

	MINUS         = "-"
	RIGHT_BRACKET = "]" //nolint:revive
	LEFT_BRACKET  = "[" //nolint:revive
	CARET         = "^"

	EM           = "EM"
	MILLISECONDS = "MILLISECONDS"
	MINUTES      = "MINUTES"
	PX           = "PX"
	SECONDS      = "SECONDS"

	EOF     = "EOF"
	ILLEGAL = "ILLEGAL"

	ALT       = "ALT"
	BACKSPACE = "BACKSPACE"
	CTRL      = "CTRL"
	DELETE    = "DELETE"
	END       = "END"
	ENTER     = "ENTER"
	ESCAPE    = "ESCAPE"
	HOME      = "HOME"
	INSERT    = "INSERT"
	PAGE_DOWN = "PAGE_DOWN" //nolint:revive
	PAGE_UP   = "PAGE_UP"   //nolint:revive
	SLEEP     = "SLEEP"
	SPACE     = "SPACE"
	TAB       = "TAB"
	SHIFT     = "SHIFT"

	COMMENT = "COMMENT"
	NUMBER  = "NUMBER"
	STRING  = "STRING"
	JSON    = "JSON"
	REGEX   = "REGEX"
	BOOLEAN = "BOOLEAN"

	DOWN  = "DOWN"
	LEFT  = "LEFT"
	RIGHT = "RIGHT"
	UP    = "UP"

	HIDE            = "HIDE"
	OUTPUT          = "OUTPUT"
	REQUIRE         = "REQUIRE"
	SET             = "SET"
	SHOW            = "SHOW"
	SOURCE          = "SOURCE"
	TYPE            = "TYPE"
	SCREENSHOT      = "SCREENSHOT"
	COPY            = "COPY"
	PASTE           = "PASTE"
	SHELL           = "SHELL"
	ENV             = "ENV"
	FONT_FAMILY     = "FONT_FAMILY" //nolint:revive
	FONT_SIZE       = "FONT_SIZE"   //nolint:revive
	FRAMERATE       = "FRAMERATE"
	PLAYBACK_SPEED  = "PLAYBACK_SPEED" //nolint:revive
	HEIGHT          = "HEIGHT"
	WIDTH           = "WIDTH"
	LETTER_SPACING  = "LETTER_SPACING" //nolint:revive
	LINE_HEIGHT     = "LINE_HEIGHT"    //nolint:revive
	TYPING_SPEED    = "TYPING_SPEED"   //nolint:revive
	PADDING         = "PADDING"
	THEME           = "THEME"
	LOOP_OFFSET     = "LOOP_OFFSET"     //nolint:revive
	MARGIN_FILL     = "MARGIN_FILL"     //nolint:revive
	MARGIN          = "MARGIN"          //nolint:revive
	WINDOW_BAR      = "WINDOW_BAR"      //nolint:revive
	WINDOW_BAR_SIZE = "WINDOW_BAR_SIZE" //nolint:revive
	BORDER_RADIUS   = "CORNER_RADIUS"   //nolint:revive
	WAIT            = "WAIT"            //nolint:revive
	WAIT_TIMEOUT    = "WAIT_TIMEOUT"    //nolint:revive
	WAIT_PATTERN    = "WAIT_PATTERN"    //nolint:revive
	CURSOR_BLINK    = "CURSOR_BLINK"    //nolint:revive
)

// Keywords maps keyword strings to tokens.
var Keywords = map[string]Type{
	"em":            EM,
	"px":            PX,
	"ms":            MILLISECONDS,
	"s":             SECONDS,
	"m":             MINUTES,
	"Set":           SET,
	"Sleep":         SLEEP,
	"Type":          TYPE,
	"Enter":         ENTER,
	"Space":         SPACE,
	"Backspace":     BACKSPACE,
	"Delete":        DELETE,
	"Insert":        INSERT,
	"Ctrl":          CTRL,
	"Alt":           ALT,
	"Shift":         SHIFT,
	"Down":          DOWN,
	"Left":          LEFT,
	"Right":         RIGHT,
	"Up":            UP,
	"PageUp":        PAGE_UP,
	"PageDown":      PAGE_DOWN,
	"Tab":           TAB,
	"Escape":        ESCAPE,
	"End":           END,
	"Hide":          HIDE,
	"Require":       REQUIRE,
	"Show":          SHOW,
	"Output":        OUTPUT,
	"Shell":         SHELL,
	"FontFamily":    FONT_FAMILY,
	"MarginFill":    MARGIN_FILL,
	"Margin":        MARGIN,
	"WindowBar":     WINDOW_BAR,
	"WindowBarSize": WINDOW_BAR_SIZE,
	"BorderRadius":  BORDER_RADIUS,
	"FontSize":      FONT_SIZE,
	"Framerate":     FRAMERATE,
	"Height":        HEIGHT,
	"LetterSpacing": LETTER_SPACING,
	"LineHeight":    LINE_HEIGHT,
	"PlaybackSpeed": PLAYBACK_SPEED,
	"TypingSpeed":   TYPING_SPEED,
	"Padding":       PADDING,
	"Theme":         THEME,
	"Width":         WIDTH,
	"LoopOffset":    LOOP_OFFSET,
	"WaitTimeout":   WAIT_TIMEOUT,
	"WaitPattern":   WAIT_PATTERN,
	"Wait":          WAIT,
	"Source":        SOURCE,
	"CursorBlink":   CURSOR_BLINK,
	"true":          BOOLEAN,
	"false":         BOOLEAN,
	"Screenshot":    SCREENSHOT,
	"Copy":          COPY,
	"Paste":         PASTE,
	"Env":           ENV,
}

// IsSetting returns whether a token is a setting.
func IsSetting(t Type) bool {
	switch t {
	case SHELL, FONT_FAMILY, FONT_SIZE, LETTER_SPACING, LINE_HEIGHT,
		FRAMERATE, TYPING_SPEED, THEME, PLAYBACK_SPEED, HEIGHT, WIDTH,
		PADDING, LOOP_OFFSET, MARGIN_FILL, MARGIN, WINDOW_BAR,
		WINDOW_BAR_SIZE, BORDER_RADIUS, CURSOR_BLINK, WAIT_TIMEOUT, WAIT_PATTERN:
		return true
	default:
		return false
	}
}

// IsCommand returns whether the string is a command.
func IsCommand(t Type) bool {
	switch t {
	case TYPE, SLEEP,
		UP, DOWN, RIGHT, LEFT, PAGE_UP, PAGE_DOWN,
		ENTER, BACKSPACE, DELETE, TAB,
		ESCAPE, HOME, INSERT, END, CTRL, SOURCE, SCREENSHOT, COPY, PASTE, WAIT:
		return true
	default:
		return false
	}
}

// IsModifier returns whether the token is a modifier.
func IsModifier(t Type) bool {
	return t == ALT || t == SHIFT
}

// String converts a token to it's human readable string format.
func (t Type) String() string {
	if IsCommand(t) || IsSetting(t) {
		return ToCamel(string(t))
	}
	return string(t)
}

// ToCamel converts a snake_case string to CamelCase.
func ToCamel(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		p = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		parts[i] = p
	}

	return strings.Join(parts, "")
}

// LookupIdentifier returns whether the identifier is a keyword.
// In `vhs`, there are no _actual_ identifiers, i.e. there are no variables.
// Instead, identifiers are simply strings (i.e. bare words).
func LookupIdentifier(ident string) Type {
	if t, ok := Keywords[ident]; ok {
		return t
	}
	return STRING
}



================================================
FILE: token/token_test.go
================================================
package token

import "testing"

func TestToCamel(t *testing.T) {
	// simple case
	res := ToCamel("SIMPLE")
	if res != "Simple" {
		t.Errorf("expected Simple, got %s", res)
	}

	// multiple words
	res = ToCamel("MULTIPLE_WORDS")
	if res != "MultipleWords" {
		t.Errorf("expected MultipleWords, got %s", res)
	}
}



================================================
FILE: .github/CODEOWNERS
================================================
* @charmbracelet/everyone



================================================
FILE: .github/dependabot.yml
================================================
version: 2

updates:
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "weekly"
      day: "monday"
      time: "05:00"
      timezone: "America/New_York"
    labels:
      - "dependencies"
    commit-message:
      prefix: "chore"
      include: "scope"
    groups:
      all:
        patterns:
          - "*"
    ignore:
      - dependency-name: github.com/charmbracelet/bubbletea/v2
        versions:
          - v2.0.0-beta1

  - package-ecosystem: "github-actions"
    directory: "/"
    schedule:
      interval: "weekly"
      day: "monday"
      time: "05:00"
      timezone: "America/New_York"
    labels:
      - "dependencies"
    commit-message:
      prefix: "chore"
      include: "scope"
    groups:
      all:
        patterns:
          - "*"

  - package-ecosystem: "docker"
    directory: "/"
    schedule:
      interval: "weekly"
      day: "monday"
      time: "05:00"
      timezone: "America/New_York"
    labels:
      - "dependencies"
    commit-message:
      prefix: "chore"
      include: "scope"
    groups:
      all:
        patterns:
          - "*"



================================================
FILE: .github/ISSUE_TEMPLATE/bug_report.md
================================================
---
name: Bug report
about: Create a report to help us improve
title: ''
labels: ''
assignees: ''

---

**Describe the bug**
A clear and concise description of what the bug is.

**Setup**
Please complete the following information along with version numbers, if applicable.
 - OS [e.g. Ubuntu, macOS]
 - Shell [e.g. zsh, fish]
 - Terminal Emulator [e.g. kitty, iterm]
 - Terminal Multiplexer [e.g. tmux]

**To Reproduce**
Steps to reproduce the behavior:
1. Go to '...'
2. Click on '....'
3. Scroll down to '....'
4. See error

**Source Code**
Please include source code if needed to reproduce the behavior. 

**Expected behavior**
A clear and concise description of what you expected to happen.

**Screenshots**
Add screenshots to help explain your problem.

**Additional context**
Add any other context about the problem here.



================================================
FILE: .github/ISSUE_TEMPLATE/config.yml
================================================
blank_issues_enabled: true
contact_links:
- name: Discord
  url: https://charm.sh/discord
  about: Chat on our Discord.



================================================
FILE: .github/ISSUE_TEMPLATE/feature_request.md
================================================
---
name: Feature request
about: Suggest an idea for this project
title: ''
labels: enhancement
assignees: ''

---

**Is your feature request related to a problem? Please describe.**
A clear and concise description of what the problem is. Ex. I'm always frustrated when [...]

**Describe the solution you'd like**
A clear and concise description of what you want to happen.

**Describe alternatives you've considered**
A clear and concise description of any alternative solutions or features you've considered.

**Additional context**
Add any other context or screenshots about the feature request here.



================================================
FILE: .github/workflows/build.yml
================================================
name: build

on: [push, pull_request]

jobs:
  build:
    uses: charmbracelet/meta/.github/workflows/build.yml@main

  snapshot:
    uses: charmbracelet/meta/.github/workflows/snapshot.yml@main
    secrets:
      goreleaser_key: ${{ secrets.GORELEASER_KEY }}



================================================
FILE: .github/workflows/dependabot-sync.yml
================================================
name: dependabot-sync
on:
  schedule:
    - cron: "0 0 * * 0" # every Sunday at midnight
  workflow_dispatch: # allows manual triggering

permissions:
  contents: write
  pull-requests: write

jobs:
  dependabot-sync:
    uses: charmbracelet/meta/.github/workflows/dependabot-sync.yml@main
    with:
      repo_name: ${{ github.event.repository.name }}
    secrets:
      gh_token: ${{ secrets.PERSONAL_ACCESS_TOKEN }}



================================================
FILE: .github/workflows/goreleaser.yml
================================================
# yaml-language-server: $schema=https://json.schemastore.org/github-workflow.json

name: goreleaser

on:
  push:
    tags:
      - v*.*.*

concurrency:
  group: goreleaser
  cancel-in-progress: true

jobs:
  goreleaser:
    uses: charmbracelet/meta/.github/workflows/goreleaser.yml@main
    secrets:
      docker_username: ${{ secrets.DOCKERHUB_USERNAME }}
      docker_token: ${{ secrets.DOCKERHUB_TOKEN }}
      gh_pat: ${{ secrets.PERSONAL_ACCESS_TOKEN }}
      goreleaser_key: ${{ secrets.GORELEASER_KEY }}
      aur_key: ${{ secrets.AUR_KEY }}
      fury_token: ${{ secrets.FURY_TOKEN }}
      nfpm_gpg_key: ${{ secrets.NFPM_GPG_KEY }}
      nfpm_passphrase: ${{ secrets.NFPM_PASSPHRASE }}
      macos_sign_p12: ${{ secrets.MACOS_SIGN_P12 }}
      macos_sign_password: ${{ secrets.MACOS_SIGN_PASSWORD }}
      macos_notary_issuer_id: ${{ secrets.MACOS_NOTARY_ISSUER_ID }}
      macos_notary_key_id: ${{ secrets.MACOS_NOTARY_KEY_ID }}
      macos_notary_key: ${{ secrets.MACOS_NOTARY_KEY }}



================================================
FILE: .github/workflows/lint-sync.yml
================================================
name: lint-sync
on:
  schedule:
    # every Sunday at midnight
    - cron: "0 0 * * 0"
  workflow_dispatch: # allows manual triggering

permissions:
  contents: write
  pull-requests: write

jobs:
  lint:
    uses: charmbracelet/meta/.github/workflows/lint-sync.yml@main



================================================
FILE: .github/workflows/lint.yml
================================================
name: lint
on:
  push:
  pull_request:

jobs:
  lint:
    uses: charmbracelet/meta/.github/workflows/lint.yml@main



================================================
FILE: .github/workflows/nightly.yml
================================================
name: nightly

on:
  push:
    branches:
      - main

jobs:
  nightly:
    uses: charmbracelet/meta/.github/workflows/nightly.yml@main
    secrets:
      docker_username: ${{ secrets.DOCKERHUB_USERNAME }}
      docker_token: ${{ secrets.DOCKERHUB_TOKEN }}
      goreleaser_key: ${{ secrets.GORELEASER_KEY }}
      macos_sign_p12: ${{ secrets.MACOS_SIGN_P12 }}
      macos_sign_password: ${{ secrets.MACOS_SIGN_PASSWORD }}
      macos_notary_issuer_id: ${{ secrets.MACOS_NOTARY_ISSUER_ID }}
      macos_notary_key_id: ${{ secrets.MACOS_NOTARY_KEY_ID }}
      macos_notary_key: ${{ secrets.MACOS_NOTARY_KEY }}


