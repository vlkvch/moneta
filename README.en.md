# moneta

[Русский](README.md) | **English**

moneta is a command-line currency converter that uses the rates from the National Bank of the Republic of Belarus.

## Usage

You can get the usage with the `-h`/`--help` flag.

```
Usage: moneta [option...] <currency code> <amount>

Options:
  -force
        Refresh cache.
  -quiet
        Display less output.
```

On the first run, data is fetched from the network and then cached on your disk.

Examples:

```shell-session
$ moneta usd 100
$ moneta 50 cny
```

## Building

```shell-session
$ go build -trimpath -ldflags '-s -w' -o moneta .
```

## License

MIT
