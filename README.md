# niimbl

A command line tool for NIIMBOT label printers (developed for the D110),
talking Bluetooth LE through BlueZ.

`niimbl` itself only connects to printers, reads their state and sends
images. Everything that draws a label is a **plugin**: a separate executable
that receives printer state and parameters as JSON on stdin and answers with
a PNG on stdout.

```
$ niimbl status
Printer     D110 (model id 2304, 203 dpi, 96 px head)
Firmware    5.30, hardware 1.20
Battery     75%
Lid         closed
Roll        with-gaps, barcode 01222281, serial ...
Labels      118 left (42 of 160 used)
Label size  40x12 mm, 320x96 px canvas (from roll)

$ niimbl print qr --data https://example.com --text "Shelf 3" --text "Box 12"
[preview]
40x12 mm label on D110, 1 copy
Print? [y/N]
```

## Install

```sh
make build            # bin/niimbl and bin/niimbl-{qr,text,image}
make install          # niimbl to ~/.local/bin, plugins to ~/.local/share/niimbl/plugins
make uninstall
```

`PREFIX=...` changes where `niimbl` goes (`$PREFIX/bin`), `PLUGINDIR=...`
where the plugins go. Plugins are also found next to the `niimbl` binary,
so `bin/niimbl` works without installing.

## Getting started

```sh
niimbl scan                              # find printers
niimbl printer add d110 AA:BB:CC:DD:EE:FF
niimbl status
niimbl label set 40x12                   # once per roll type, see below
niimbl print text "Hello" "World"
```

Use `--printer fake` (or `niimbl printer add test fake`) to work against a
simulated D110 without hardware, e.g. while writing plugins. `fake-d110m`
simulates a D110_M with protocol v4 firmware.

### Label size

The roll's RFID tag tells the barcode, the label type and how many labels
are used, but not the label size. niimbl decides the size in this order:

1. `--label 40x12` on the command line,
2. the geometry reported by the printer, on models that support it,
3. the size remembered for the roll's barcode (`niimbl label set 40x12`
   or `niimbl label lookup`),
4. an online lookup, if `label_lookup = "niimbot"` is set (see below),
5. the printer's fallback (`niimbl printer add NAME ADDR --label 40x12`).

**Online lookup.** `niimbl label lookup` sends the inserted roll's barcode to
NIIMBOT's public label database (`print.niimbot.com`, no account needed) and
remembers the size. With `label_lookup = "niimbot"` in the config this
happens automatically the first time an unknown roll is seen; each barcode is
looked up only once. The endpoint is undocumented and may change, so it is
off by default.

Sizes are millimetres, either order (`40x12` = `12x40`). On sideways
printing models like the D110, the short side runs across the printhead and
plugins get a landscape canvas (320x96 px for 40x12).

## Printing

```
niimbl print PLUGIN [plugin flags] [print flags]
```

Print flags, shared by all plugins:

| flag | |
|---|---|
| `-p, --printer` | printer name or address |
| `-l, --label` | label size override |
| `-n, --copies` | number of copies |
| `-d, --density` | print density (D110: 1–3) |
| `-y, --yes` | do not ask before printing |
| `--dry-run` | render and preview only |
| `-o, --output FILE` | write the PNG instead of printing |
| `--preview MODE` | `kitty`, `iterm`, `sixel`, `blocks`, `none` |

With `--label` plus `--dry-run` or `--output`, no printer is needed.

The preview shows exactly what will print (thresholded to black and white).
The terminal protocol is detected (kitty/Ghostty/Konsole, iTerm2/WezTerm,
sixel via a device attributes query, Unicode half blocks otherwise);
override with `--preview`, `$NIIMBL_PREVIEW` or `preview = "..."` in the
config.

### Bundled plugins

- `niimbl print text TEXT...` – lines of text, auto sized. `--font`
  completes builtin and installed fonts.
- `niimbl print qr --data ... [--text ...]` – QR code with text beside it.
- `niimbl print image FILE` – PNG/JPEG/GIF, scaled and dithered.

`niimbl plugins` lists what is installed.

## Printer settings

Settings stored in the printer itself:

```sh
niimbl settings                          # show all
niimbl settings set auto-shutdown 4      # idle shutdown level 1-4
niimbl settings set connection-sound off
niimbl settings set power-sound off
```

Auto-shutdown levels mean different times per model: 1 is usually 15
minutes, 2 usually 30, 3 is 45 or 60, 4 is 60 or never.

## Shell completion

Completion covers niimbl's own commands and every plugin's flags, enum
values, file arguments and dynamic values (asked from the plugin).

```sh
# bash
niimbl completion bash > ~/.local/share/bash-completion/completions/niimbl
# zsh (fpath dir must be in $fpath)
niimbl completion zsh > "${fpath[1]}/_niimbl"
# fish
niimbl completion fish > ~/.config/fish/completions/niimbl.fish
```

Plugin manifests are cached in `~/.cache/niimbl/manifests.json` and
refreshed when a plugin binary changes, so TAB stays fast.

## Configuration

`~/.config/niimbl/config.toml` (override with `--config` or
`$NIIMBL_CONFIG`):

```toml
default_printer = "d110"
label_lookup = "niimbot"     # look up unknown rolls online (off if unset)
preview = ""                 # force a preview protocol
plugin_dirs = ["~/src/my-niimbl-plugins/bin"]

[printers.d110]
address = "AA:BB:CC:DD:EE:FF"  # MAC, advertised name, or "fake"
density = 2
label = "40x12"                # fallback size

[labels]                       # roll barcode -> size, see "niimbl label"
"01222281" = "40x12"
```

## Writing plugins

A plugin is any executable called `niimbl-<name>` in `$NIIMBL_PLUGIN_PATH`,
the config's `plugin_dirs`, `~/.local/share/niimbl/plugins`, next to
`niimbl`, or in `$PATH`. It is called as `niimbl print <name>` and must
support three subcommands. stderr is shown to the user.

**`niimbl-NAME describe`** prints a manifest:

```json
{
  "protocol": 1,
  "name": "qr",
  "description": "Print a QR code",
  "long": "optional longer help",
  "example": "  niimbl print qr --data foo",
  "flags": [
    {"name": "data", "short": "D", "type": "string", "help": "content", "required": true},
    {"name": "text", "type": "string", "repeated": true, "help": "line of text"},
    {"name": "ecc", "type": "enum", "default": "M", "help": "error correction",
     "values": [{"value": "L", "help": "7%"}, {"value": "M"}]},
    {"name": "font", "type": "string", "complete": "dynamic", "help": "font"},
    {"name": "logo", "type": "string", "complete": "file", "extensions": ["png"], "help": "logo"}
  ],
  "args": {"name": "FILE", "help": "input", "min": 0, "max": 1, "complete": "file"}
}
```

Types: `string`, `int`, `float`, `bool`, `enum`. Completion hints: `file`
(optionally filtered by `extensions`), `dir`, `dynamic`. `args` is omitted
when the plugin takes no positional arguments; `max: -1` means unlimited.
Flag names used by niimbl itself (`printer`, `label`, `copies`, `density`,
`yes`, `dry-run`, `output`, `no-preview`, `preview`, `help`) are ignored.

**`niimbl-NAME complete FLAG PREFIX`** prints `[{"value": "...", "help": "..."}]`
for flags with `"complete": "dynamic"`. `FLAG` is empty for positional
arguments.

**`niimbl-NAME render`** reads a request on stdin:

```json
{
  "protocol": 1,
  "printer": {"model": "D110", "dpi": 203, "printhead_px": 96, "battery": 75},
  "label": {"width_mm": 40, "height_mm": 12, "width_px": 320, "height_px": 96,
            "dpi": 203, "source": "roll", "type": "with-gaps",
            "barcode": "01222281", "total": 160, "used": 42, "remaining": 118},
  "params": {"data": "https://example.com", "text": ["Shelf 3"], "ecc": "M"},
  "args": []
}
```

Numbers arrive as JSON numbers, repeated flags as lists, unset flags with
their default (or absent). It answers on stdout with

```json
{"status": "ok", "warnings": ["optional"], "image": "<base64 PNG>"}
```

or `{"status": "error", "message": "data too long for this label"}`. The
image must be exactly `width_px` x `height_px`, in reading orientation; dark
pixels print. niimbl rotates and converts it for the printer.

Go plugins can use `github.com/schorsch3000/Niimbl/pkg/plugin` (protocol types and `plugin.Main`)
and `github.com/schorsch3000/Niimbl/pkg/labelkit` (fonts, text fitting); see `cmd/niimbl-text` for a
complete example in about 100 lines.

## Debugging

`--trace` logs every packet, `-v` logs more detail. `niimbl status --json`
gives the raw printer, RFID and label data.

## Credits

The protocol implementation follows
[niimbluelib](https://github.com/MultiMote/niimbluelib) (MIT) by MultiMote,
which also supplied the printer model table.
