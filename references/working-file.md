# The working file, changes and exports

## Working file

`new` writes it and `set` changes it. It can be kept in version control and
shared: it holds no folder of this computer.

| Field | What it is |
|---|---|
| `format` | version of the file format |
| `game`, `origin` | the game it was made for, and what it was started from |
| `notes` | what the character is meant to be; read them when picking the work up again |
| `sex`, `age` | `male`, `female`, `boy` or `girl`, and years |
| `genes` | every gene: `["template", value]`, or `[x, y]` for a colour |
| `looks` | the portrait modifier picked of a group |

## Changes

`set` takes one JSON object, from `--input <file>`, `--input -` (standard input) or
`--json '<object>'`. In PowerShell prefer a file, as quotes are lost on the way to
the program. Every field may be left out:

```json
{
  "sex": "female",
  "age": 34,
  "notes": "stern factory owner",
  "genes": {
    "gene_chin_width": 90,
    "gene_complexion": "complexion_01",
    "hairstyles": ["european_hairstyles", 120],
    "beards": {"template": "no_beard", "value": 0},
    "hair_color": [144, 156]
  },
  "looks": {"headgear": "no_headgear", "clothes": null}
}
```

- A number changes the value and keeps the template; a string changes the template
  and keeps the value; a pair or an object changes both or either.
- In `looks`, `""` picks nothing of a group, and `null` leaves the group to the game
  again.
- If one change is wrong, none is made, and every problem is named. Exit code 1.
- The templates above are examples. `genes --gene <key>` lists those of the folders
  that are set, which a mod may change.

## Pictures

`render` writes a PNG beside the working file, or to `--out`, and prints its path.

| Flag | Meaning |
|---|---|
| `--views` | any of `face`, `three-quarter`, `profile`, in order; all by default, `face` for a sheet |
| `--size` | pixels of each picture, 64 to 2048; 512 by default, 256 in a sheet |
| `--reference` | a PNG, JPEG, GIF or WebP put first |
| `--crop` | the part of the reference to show, `left,top,right,bottom` from 0 to 1 |
| `--mirror` | mirrors the reference, for a face that looks to the left |
| `--gene` | a sheet of these genes, separated by commas; the working file is not changed |
| `--template` | the templates drawn in it, or `all`; the character's own by default |
| `--values` | the values drawn in it; by default five steps of a morph gene, and every style of an accessory gene once |
| `--columns` | pictures in a row of a sheet of styles or ethnicities, 6 by default |
| `--ethnicities` | a sheet of ethnicities by key, or `all`, at the file's sex and age |

A character is always posed and lit the same, so pictures compare. Only the distance
of the camera changes, with the size of the head, its hair and its headgear. The
light is the game's, so colours look warmer or darker than in the palette, and hair
much lighter.

Every picture of a sheet is labelled with the gene, the template and the value that
give it. A style that several templates share is drawn once.

## Exports

- `--mod <folder> --key <key>` writes the DNA into the folder the game reads
  characters from, `--into` names the file (`pdx_portrait_characters.txt` by
  default). A DNA with the same key in that file is replaced, and the rest of the
  file is left as it is. `--replace <old key>` renames one.
- `--dna-string` prints the string the game's portrait editor takes by paste.
- `--persistent --key <key>` prints the DNA as the game writes it out, with sex and age.

The DNA alone shows nowhere: a character's definition or history in the mod has to
name its key. How depends on the game, so look at how the mod or the game does it.

To start from a character the game ships, search the same folder of the game for its
key and use `new --from character:<key>`.

## Opening in the PDX Portrait Creator

`open <file>` starts the creator last used on this computer with the working file: its
genes, sex, age and looks. The creator reads the game from its own settings, and refuses
a file made for another game than those are of. `--print` prints the command instead,
for PowerShell on Windows and a POSIX shell elsewhere. Exit code 1 means that no creator
was found.

The creator can be started by hand with any of these as well:

```
pdx-portrait-creator mara.json
pdx-portrait-creator --sex female --age 34 "<DNA string>"
```

The identifier it saves under is the file's name, where that is letters, digits and
underscores, so `mara_dna.json` is saved as `mara_dna`.
