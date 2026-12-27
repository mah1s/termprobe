# Example

`demo-config.yml` draws three plots from one log file: CPU, memory and latency. It needs a terminal of at least 80 columns by 24 rows.

TermProbe only plots lines added after it starts, so the example replays `sample.log` into a new file, one line per second. Run both commands from the repository root.

1. Start the replay and leave it running. It lasts about two minutes:

   ```sh
   while read -r line; do echo "$line"; sleep 1; done < examples/sample.log >> local-demo.log
   ```

2. In a second terminal, start TermProbe:

   ```sh
   go run . -config examples/demo-config.yml
   ```

Press `q` or `Ctrl-C` to quit. The replay writes to `local-demo.log`, which git ignores and you can delete afterwards.
