# From a reference to genes

## Read the reference first

Write down what you see before touching a gene, as proportions rather than
impressions, because proportions can be compared in the picture drawn:

- **Outline**: height against width; where it is widest (temples, cheekbones, jaw);
  how the jaw runs to the chin.
- **Thirds**: hairline to brow, brow to the base of the nose, base of the nose to the
  chin. Which is longest?
- **Eyes**: the gap between them in eye widths; tilt; lid fold; how deep they sit.
- **Nose**: width against the gap between the eyes; bridge in profile; tip up or down.
- **Mouth**: width against the pupils; upper against lower lip; corners.
- **What anyone would draw in a caricature**: two or three features. Get these right
  first; they carry the likeness.

A painting or an old photograph flatters and flattens. Where several references
disagree, follow the ones that agree with each other.

## Measure the outline first

Compare the height of the head with its width at the cheekbones, in the reference and in
the picture drawn, before any detail. The neutral head is short with a broad jaw, and it is
easy to leave it so: for a long or narrow face be bold with `gene_head_height` (180 to 240)
and take `gene_jaw_width` down (60 to 105). A broad, fleshy face wants the opposite and more
`gene_bs_body_type`.

Then go through every part of the face once, ears, lips, lids and nostrils as well, and
ask of each whether it is average. Where it is not, move it, if only by 15 to 40. Lids
droop and lips thin with age: for older faces try `gene_eye_fold_droop` above 127 and the
lip fullness below it.

## Match the angle

Cut the reference to the head with `--crop`, and turn it with `--mirror` if it looks to
the left. Compare like with like: a frontal reference with `--views face`, a side view with
`--views profile`. Depth (nose projection, brow ridge, chin projection) hardly shows
from the front, so check it in `profile` even if the reference is frontal, if only to
keep it believable. A wide lens close up makes the nose larger and the ears smaller;
don't copy that.

## Find the genes

`genes --category <id>` lists those of one part of the face, and
`genes --search <word>` finds them by name. Genes that do similar things overlap:
the width of a face comes from head, cheek and jaw genes together. Move the one that
names the feature, look again, and only then its neighbours.

Use a sheet (`render --gene`, several genes at once) for any gene you have not used in
this session. It answers which way it goes, and how far it can go before it looks wrong.

## Colours, age and skin

- Skin: start from the ethnicity's and move a little. Wrong skin is mostly too light
  or too dark, and rarely of the wrong hue.
- Age does more than wrinkles: the game changes a face by its age, so set it before
  refining, not after.
- **A black and white picture says how light a colour is, not which colour.** Never pass
  its greys to `colour`: that finds olive and grey hair at the edge of the palette. Take what
  is known of the person, otherwise a natural colour of the right lightness. In Victoria 3,
  brown hair is around [155, 175] when light and [155, 235] when dark, and pale skin around
  [45, 15].
- Pale eyes glow easily, so start from a darker, greyer colour than you want, and look
  at the face at 512 pixels.
- Hair, beard and brows usually share the hair colour. Grey hair is a place in the
  palette too, so look it up with `colour <file> --what hair`, once the hairstyle is
  picked. In Victoria 3 hair turns white by itself at 60, and its colour no longer shows.

## Hair and beard

- Judge the outline: where the hairline runs, how far the hair stands out over the
  ears, how wide and long the beard is. Beards are easily picked too large; look for
  `sideburns` as well as `beards` templates for side whiskers.
- Compare the choice again after the face is done, and with the one before it: a later
  pick is not always the better one.
- Styles take the hair colour differently. A white beard can come with a yellowish
  moustache, as `historical_mustache_clemenceau` does; if they clash, take another style.
- Hair under a hat is a guess. Go by what shows at the temples, and say that you guessed.
- Glasses are a template of `props`. They are drawn in the pictures, but whether the game
  shows them from the DNA has not been checked: tell the user to look in the game.

## When it will not match

Some things the genes cannot do, such as scars, asymmetry or a particular haircut.
Pick the nearest, and tell the user what is missing instead of pushing other genes to
extremes to make up for it.
