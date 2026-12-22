# pdx-portrait

Makes the portraits of characters of Paradox games from a description or reference
pictures, built as a skill for LLM agents (see [SKILL.md](SKILL.md)).

The agent makes the creative decisions. The command line tool tells it which genes,
ethnicities, colours and clothes the game and its mods have, keeps the character in a
working file that only takes checked changes, draws the face beside a reference, finds
genes that do nothing, and writes the DNA into a mod.

It reads and draws the game's own files with
[pdx-parser-go](https://github.com/kaiser-chris/pdx-parser-go) and
[pdx-asset-go](https://github.com/kaiser-chris/pdx-asset-go), as the
[PDX Portrait Creator](https://github.com/kaiser-chris/pdx-portrait-creator) does,
which is the tool to use for making portraits by hand.

## Only the face is drawn

Pictures show the head alone: face, hair, beard, headgear and glasses. The games'
bodies are naked under their clothes, and a picture of one can trip the safeguards of a
language model and end its session. The body is therefore left out of what is drawn,
rather than cropped, and no option brings it back.

## Install

Download the archive for your system from the
[releases page](https://github.com/kaiser-chris/pdx-portrait-skill/releases) and unzip
`pdx-portrait` into this folder's `bin/`, or anywhere on PATH:

| System | Archive |
|---|---|
| Windows | `pdx-portrait_<version>_windows_amd64.zip` |
| Linux | `pdx-portrait_<version>_linux_amd64.zip` |

The wrappers `scripts/pdx-portrait` (bash) and `scripts/pdx-portrait.ps1` (PowerShell)
use that binary. With Go 1.26+ and a C compiler installed, they build it from source
instead, and again whenever the sources change. Drawing needs a display.

To use it in Claude Code, clone this repository into your skills folder, or link a
checkout there:

```
git clone https://github.com/kaiser-chris/pdx-portrait-skill "$HOME/.claude/skills/pdx-portrait"
```

## Use

```
pdx-portrait settings --game "E:/SteamLibrary/steamapps/common/Victoria 3"
pdx-portrait new mara.json --from ethnicity:slavic --sex female --age 34
pdx-portrait set mara.json --json '{"genes": {"gene_chin_width": 90}}'
pdx-portrait render mara.json --reference photo.jpg --crop 0.2,0.05,0.8,0.6
pdx-portrait render mara.json --gene hairstyles --template all
pdx-portrait validate mara.json
pdx-portrait export mara.json --mod path/to/mod --key mara_dna
pdx-portrait open mara.json
```

The folders set in the PDX Portrait Creator are used where none are set here.
`PDX_PORTRAIT_GAME` names another game folder for one run.

`open` shows the character in the PDX Portrait Creator, to refine it by hand. The creator
notes where it is whenever it starts, so start it once before; version 1.3.0 and older
do not. The one from the Microsoft Store works as well.

## Development

```
go vet ./...
go test ./...
PDX_GAME_DIR="E:/SteamLibrary/steamapps/common/Victoria 3/game" go test -count=1 ./...
```

The last also runs the tests that read a real installation and draw in a hidden window.
A release is started by hand from the Actions tab (`Release`); it builds for Windows and
Linux, tags the version and publishes the archives.
