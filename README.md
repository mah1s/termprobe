# TermProbe

TermProbe plots data from log files in the terminal, in real time. It watches one or more files, picks a value out of each matching line with a regular expression, and draws live line, scatter, bar and pie charts.

## Requirements

- macOS or Linux
- A terminal with room for your plots: see the [minimum sizes](#plot-types)

## Install

Download the archive for your platform from the [latest release](https://github.com/mah1s/termprobe/releases/latest) and unpack it. It contains the `termprobe` program and a sample configuration. On macOS, `darwin_arm64` is for Apple silicon and `darwin_amd64` is for Intel.

The macOS binary isn't notarized by Apple, so macOS may refuse to open it if you downloaded it with a browser. To allow it, run this in the unpacked directory:

```sh
xattr -d com.apple.quarantine termprobe
```

With Go 1.20 or later, you can install from source instead:

```sh
go install github.com/mah1s/termprobe@latest
```

`termprobe -version` prints the installed version.

## Quick start

This runs TermProbe from source with sample data, and needs Go 1.20 or later.

1. Clone the repository:

   ```sh
   git clone https://github.com/mah1s/termprobe.git
   cd termprobe
   ```

2. Replay the sample log into a new file, one line per second, and leave this running:

   ```sh
   while read -r line; do echo "$line"; sleep 1; done < examples/sample.log >> local-demo.log
   ```

3. In a second terminal, from the same directory, start TermProbe with the example configuration:

   ```sh
   go run . -config examples/demo-config.yml
   ```

You should see four plots, one of each type, laid out to fit your terminal. Press `q` or `Ctrl-C` to quit.

To plot your own files, copy [sample-config.yml](sample-config.yml) to `config.yml`, edit it as described below, and run `go run .`. Git ignores `config.yml` and files starting with `local-`.

## Configuration

TermProbe reads `config.yml` from the directory you run it in. Use `-config <path>` to choose another file. Each top-level key defines one plot, and you can define as many as you like. TermProbe checks the configuration at startup and lists any problems.

| Key | Description |
|---|---|
| `title` | Title shown on the plot |
| `filePath` | File to watch. It must exist when TermProbe starts. Relative paths start from the directory you run TermProbe in |
| `regexPattern` | [Go regular expression](https://pkg.go.dev/regexp/syntax) with exactly one capture group. It must capture a number, except for a `pie`, which counts any text |
| `maxLines` | Maximum number of lines to read per second. Must be greater than 0 |
| `type` | Optional. `line` (default), `scatter`, `bar` or `pie` |
| `leftPadding`, `topPadding` | Optional. Position of the plot's top-left corner |
| `rightPadding`, `bottomPadding` | Optional. Position of the plot's bottom-right corner |

Put regular expressions in single quotes. In double quotes, YAML needs every backslash doubled (`"cpu=(\\d+)"`).

### Plot types

| Type | Shows | Minimum size |
|---|---|---|
| `line` | Latest values over time | 10 columns by 6 rows |
| `scatter` | Latest values over time, as points | 10 columns by 6 rows |
| `bar` | Latest values over time, as bars with the value below each | 16 columns by 6 rows |
| `pie` | How often each captured text occurs in the latest 600 matches | 22 columns by 8 rows |

Bars shorten long values to four characters, so 12345 appears as `12k`. A pie shows the five most frequent texts and groups the rest as "(other)". For example, this shows the share of each status code:

```yaml
status:
  title: "Status codes"
  filePath: "access.log"
  regexPattern: 'status=(\d+)'
  maxLines: 100
  type: pie
```

### Layout

By default, plots fill the terminal in a grid, row by row, in the order they appear in the config file. The grid adjusts when the terminal is resized.

To place plots yourself, set the four position keys on every plot. A config can't mix positioned and automatic plots. Positions are measured in character cells from the top-left of the terminal, so a plot's width is `rightPadding - leftPadding`. They don't change with the terminal size. If plots overlap, the one that comes last in the file is on top.

### How files are read

- Only lines added after TermProbe starts are plotted.
- Files are checked once a second. If lines arrive faster than `maxLines` per second, the plot falls behind, so raise `maxLines` for busy files.
- A line is read once it ends with a newline. Lines that don't match the pattern are skipped, and so are negative values, except in a pie.
- If a file is deleted while TermProbe is running, its plot stays on screen and resumes when the file is back.
- If a file shrinks, for example after log rotation, reading resumes from its new end.

## Development

| File | Purpose |
|---|---|
| `termprobe.go` | Starts the program |
| `config.go` | Loads and validates the configuration |
| `reader.go` | Reads new lines from a file and extracts the values |
| `layout.go` | Works out where each plot goes |
| `plots.go`, `pie.go` | Draw each type of plot |
| `draw.go` | Runs the event loop |
| `examples/` | Sample log and a configuration to plot it |
| `*_test.go` | Unit tests, kept next to the code they cover |

Once a second, the event loop in `draw.go` starts one `ReadFile` goroutine per plot, collects one response from each over a channel, and redraws the plots.

Common tasks are in the `Makefile`:

| Command | What it does |
|---|---|
| `make build` | Builds the binary as `dist/termprobe` |
| `make release` | Builds the release archives for all platforms in `dist/release` |
| `make clean` | Deletes the `dist` directory |
| `make test` | Runs the tests with the race detector |
| `make fmt` | Formats the code |
| `make check` | Checks formatting, then runs `go vet` and the tests |

Run `make check` before submitting a change. GitHub Actions runs it on every pull request too, along with `make build` and `make release`, on Linux and macOS with Go 1.20 and the latest version.

## License

[MIT](LICENSE)
