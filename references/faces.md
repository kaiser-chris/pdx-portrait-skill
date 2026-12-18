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
- Hair, beard and brows usually share the hair colour. Grey hair is a place in the
  palette too, so look it up with `colour`.

## When it will not match

Some things the genes cannot do, such as scars, asymmetry or a particular haircut.
Pick the nearest, and tell the user what is missing instead of pushing other genes to
extremes to make up for it.
