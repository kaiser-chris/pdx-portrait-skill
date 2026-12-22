---
name: pdx-portrait
description: Make the portrait of a character of a Paradox game (Victoria 3, Crusader Kings 3, Europa Universalis 5) from a description or reference pictures - choose its genes, colours, hair and headgear, draw its face to compare, check it and write its DNA into a mod. Use when asked to create, adjust or recreate a character's portrait, face or DNA for a Paradox game or mod.
---

# pdx-portrait

You decide what the character looks like; `pdx-portrait` tells you what the game
can do, draws the face you made, checks it and writes it into the mod.

The character lives in a **working file**, a JSON file holding every gene.
**Never edit it by hand**: change it with `set`, which checks every change
against the game's files and makes all of them or none.

## Running the tool

Run the wrapper from this skill's folder:

```
<skill>/scripts/pdx-portrait <command> [flags]       # bash / Git Bash
<skill>/scripts/pdx-portrait.ps1 <command> [flags]   # PowerShell
```

If it reports that `pdx-portrait` is not installed, tell the user to download it
from the [releases page](https://github.com/kaiser-chris/pdx-portrait-skill/releases)
into `<skill>/bin/`; don't install a compiler for them. `render` and `validate`
open a hidden window, so they need a computer with a display.

The game and mod folders are settings of the computer. `settings` shows them;
where the user has the PDX Portrait Creator, its folders are used already. If
none are set, ask the user for the game folder and run
`settings --game <folder>`, and `settings --mod <folder>` for a mod whose genes,
ethnicities or clothes the character needs.

| Command | Use it to |
|---|---|
| `settings` | show or set the game and mod folders |
| `new` | start a working file: `--from scratch`, `ethnicity:<key>`, `character:<key>` or `dna:<DNA string>` |
| `show` | see the character; genes left neutral are left out unless `--all` |
| `genes` | list the genes by category, `--search nose`, or one in full with `--gene <key>` |
| `ethnicities` | list the ethnicities to start from |
| `looks` | list the groups of portrait modifiers, and with `--group <group>` their modifiers |
| `colour` | find the place in the skin, hair or eye palette nearest to a colour; for hair, with the working file, by drawing it |
| `set` | change the working file with a JSON object |
| `render` | draw the face, beside a reference, or a sheet of a gene or of ethnicities |
| `validate` | find genes that are unknown or change nothing |
| `export` | write the DNA into a mod, or print it |
| `open` | open the character in the PDX Portrait Creator for the user to refine by hand |

`<command> -h` lists the flags.

`mara.json` in the examples here is a placeholder. **A command you give the user to run
must work as it is, from any folder**: write the full path of the wrapper and of a working
file that exists, quoted, and run it yourself first, unless it opens a window. In PowerShell
start it with `&`:

```
& "<skill>\scripts\pdx-portrait.ps1" show "<full path>\mara.json"
```

## What the pictures show

Pictures show the **head only**, from the front (`face`), `three-quarter` and
`profile`: face, hair, beard, headgear and glasses. The body and the clothes are
never drawn, and no flag changes that. So:

- the head ends in a ragged edge at the top of the shoulders in every picture; that
  is not a fault of the character;
- tall hair and headgear make the camera step back, so the face is drawn smaller.
  Judge the face without headgear, and put it on last;
- genes of the body and clothes cannot be judged here. Set them if asked to, say
  that you have not seen them, and point the user to the game or the PDX Portrait
  Creator to check them.

## Workflow

### 1. Know what is wanted

Collect sex, age, ethnicity, hair, beard, eye colour and what makes the face
recognisable. Look at the reference pictures yourself. Decide what is missing
rather than asking about every detail, but ask if you cannot tell which game or
mod it is for.

### 2. Start close

A fitting ethnicity saves most of the work. Compare some of them first:

```
pdx-portrait new mara.json --sex female --age 34 --notes "stern factory owner, narrow face, red hair"
pdx-portrait render mara.json --ethnicities caucasian,slavic,north_caucasian --size 256
pdx-portrait new mara.json --force --from ethnicity:slavic --sex female --age 34 --notes "…"
```

### 3. Rough in, then refine

Write one JSON object per step and apply it:

```
pdx-portrait set mara.json --input changes.json
```

```json
{
  "genes": {
    "gene_chin_width": 90,
    "hairstyles": ["european_hairstyles", 120],
    "hair_color": [144, 156]
  },
  "looks": {"headgear": "no_headgear"}
}
```

Then draw it beside the reference, open the PNG and compare:

```
pdx-portrait render mara.json --reference photo.jpg --crop 0.2,0.05,0.8,0.6 --mirror --views three-quarter,face
```

`--crop left,top,right,bottom`, in shares of the picture from 0 to 1, cuts the
reference to the head, so that both faces are about the same size. The tool draws
`three-quarter` and `profile` looking to the right: `--mirror` turns a reference that
looks to the left. With several references, compare with each.

**Pick hair, beard and moustache from a sheet** of every style the game has, each
labelled with the template and value to set:

```
pdx-portrait render mara.json --gene hairstyles --template all --size 200 --columns 8
```

Work from large to small: head shape and jaw, then the placing of eyes, nose and
mouth, then their details, then colours, hair and beard, then age and skin. Change
a few genes a round, name the biggest difference left, and fix that next. Three to
six rounds are usual. Stop when what is left is smaller than the genes can express.

**Do not guess which way a gene goes.** [references/genes.md](references/genes.md) says what
the genes of Victoria 3 do at 0 and 255, which of them mislead, and which change a face
most. Look at any other:

```
pdx-portrait render mara.json --gene gene_nose_length,gene_nose_size,gene_chin_forward --values 20,127,235 --views profile
```

Each row is a gene and each column a value, labelled below. Several genes in one sheet
save rounds; choose the view their change shows in.

### 4. Check and hand over

```
pdx-portrait validate mara.json
pdx-portrait export mara.json --mod <mod folder> --key mara_dna
```

Fix every error, and read the warnings: a gene that changes nothing is usually the
wrong one for the character's sex or age. Export into a mod only when the user
asked for it or named the mod; otherwise offer it, or print the DNA with
`--dna-string`. Show the user the last picture, name the key and the file that was
written, and say what could not be matched.

**Then offer to open it in the PDX Portrait Creator**, where the user can refine it by
hand. Check that the creator is there:

```
pdx-portrait open mara.json --print
```

It prints the command that opens the character, and exits with 1 where the creator is
not installed or has not been started yet: then leave the offer out, or mention where
to get it. Otherwise make the offer as easy to take as your client allows:

- with a tool that asks the user a question with buttons, ask with one, such as
  "Open in Portrait Creator", and run `pdx-portrait open mara.json` when it is chosen;
- otherwise put the printed command in a code block of its own for the user to run, and
  say that you can open it for them too.

Never open it unasked: it puts a window on the user's screen. The creator does not
write the working file. To go on from what the user changed there, have them use
**File > Copy DNA String** and start a working file anew with `new --from dna:<DNA string>`,
giving the sex and age again, which the string does not hold.

## Rules worth knowing

- Values run from 0 to 255. 127 is neutral for a morph gene. Values near 0 and 255
  look like caricatures; most genes stay within about 60 to 195, though a finished face
  has some six or seven beyond that.
- **Change enough genes.** The game's own historical characters move about 50 of their 85
  or so face genes off neutral, by small steps for the most part. A face with 20 changed
  still looks like the average head.
- The value of an accessory gene (hair, beard) picks among the accessories of its
  template, so small steps may change nothing and the next one everything.
  `genes --gene <key>` shows how many a template has for each sex.
- Colours are places in a palette, not RGB. For skin and eyes use
  `colour --what skin --rgb "#c09070"`. **For hair, name the working file**:
  `colour mara.json --what hair --rgb "#5a3a20"` draws the character's hair to find the
  place. Hair is drawn much lighter than its palette, so without the file the result is far
  too light. Pick the hairstyle first, and look again after changing it.
  Sample a reference where it is lit evenly, and check the result with `render`.
- The features a caricaturist would exaggerate carry the likeness. Be bolder with those
  two or three than with the rest: a timid version of every feature looks like nobody.
- Eyebrows are painted on the skin and stay dark whatever the hair colour. Their value is
  how dark they are: 110 to 200 is usual, and below 80 they all but vanish. Go that
  low only for brows that are pale or white in the reference.
- In Victoria 3 hair is white from the age of 60 on, whatever its colour is set to.
- Hair on the side away from the light looks darker than it is set.
- Looks are portrait modifiers the game itself picks by script. They are for
  seeing the character dressed, and are **not** part of the exported DNA.
- Real people of history are what these games are about; keep them recognisable
  and dignified.

More: [references/genes.md](references/genes.md) for what each gene does,
[references/working-file.md](references/working-file.md) for the file,
the changes and the export, [references/faces.md](references/faces.md) for turning a
reference into genes.
