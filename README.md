# TermProbe

TermProbe plots data from log files in the terminal, in real time. It watches one or more files, picks a number out of each matching line with a regular expression, and draws the values as live line charts.

## Requirements

- Go 1.20 or later
- A terminal large enough for the plots you configure

## Quick start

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

You should see three plots, which need a terminal of at least 80 columns by 24 rows. Press `q` or `Ctrl-C` to quit.

To plot your own files, copy [sample-config.yml](sample-config.yml) to `config.yml`, edit it as described below, and run `go run .`. Git ignores `config.yml` and files starting with `local-`.

## Configuration

TermProbe reads `config.yml` from the directory you run it in. Use `-config <path>` to choose another file. Each top-level key defines one plot, and you can define as many as you like. TermProbe checks the configuration at startup and lists any problems.

| Key | Description |
|---|---|
| `title` | Title shown on the plot |
| `filePath` | File to watch. It must exist when TermProbe starts. Relative paths start from the directory you run TermProbe in |
| `regexPattern` | [Go regular expression](https://pkg.go.dev/regexp/syntax) with exactly one capture group, which must capture a number |
| `maxLines` | Maximum number of lines to read per second. Must be greater than 0 |
| `leftPadding`, `topPadding` | Position of the plot's top-left corner |
| `rightPadding`, `bottomPadding` | Position of the plot's bottom-right corner |

Positions are measured in character cells from the top-left of the terminal, so a plot's width is `rightPadding - leftPadding`. Each plot must be at least 10 cells wide and 6 cells high. If plots overlap, the one whose key comes last alphabetically is on top.

Put regular expressions in single quotes. In double quotes, YAML needs every backslash doubled (`"cpu=(\\d+)"`).

### How files are read

- Only lines added after TermProbe starts are plotted.
- Files are checked once a second. If lines arrive faster than `maxLines` per second, the plot falls behind, so raise `maxLines` for busy files.
- A line is read once it ends with a newline. Lines that don't match the pattern are skipped.
- If a file is deleted while TermProbe is running, its plot stays on screen and resumes when the file is back.
- If a file shrinks, for example after log rotation, reading resumes from its new end.

## Development

| File | Purpose |
|---|---|
| `termprobe.go` | Starts the program |
| `config.go` | Loads and validates the configuration |
| `reader.go` | Reads new lines from a file and extracts the values |
| `draw.go` | Runs the event loop and draws the plots |
| `examples/` | Sample log and a configuration to plot it |
| `*_test.go` | Unit tests, kept next to the code they cover |

Once a second, the event loop in `draw.go` starts one `ReadFile` goroutine per plot, collects one response from each over a channel, and redraws the plots.

Build a binary:

```sh
go build
```

Before submitting a change, format the code and run the checks:

```sh
gofmt -w .
go vet ./...
go test -race ./...
```

## License

[MIT](LICENSE)
