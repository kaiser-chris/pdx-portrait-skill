# What the genes do

Seen on a grown man's head in Victoria 3, one gene at a time at 0 and at 255. For another
game, a mod's genes or a gene that is not listed, look with
`render --gene <gene> --values 0,127,255`.

## Which genes change a face most

Measured as the change of the whole picture, strongest first. Set them in this order:

1. `gene_head_height`, by far; then `gene_bs_body_type` and `gene_head_profile`
2. `gene_head_top_height`, `gene_jaw_height`, `gene_jaw_forward`, `gene_forehead_angle`,
   `gene_eye_height`, `gene_chin_height`, `gene_jaw_angle`, `gene_forehead_brow_height`
3. `gene_cheek_width`, `gene_chin_forward`, `gene_jaw_width`, `gene_jaw_def`,
   `gene_head_top_width`, `gene_cheek_prom`, `gene_cheek_forward`, `gene_chin_width`

Eyes, nose and lips change few pixels but carry the likeness: judge them on a picture of
512 pixels or more. `gene_head_width` does little, so make a face narrow or wide with
`gene_head_height`, `gene_jaw_width` and `gene_cheek_width`.

## Names that mislead

| Gene | at 0 | at 255 |
|---|---|---|
| `gene_nose_height` | long nose, its base low | short nose, its base high |
| `gene_nose_length` | flat, short in profile | sticks out far in profile |
| `gene_jaw_angle` | broad, square jaw | jaw tapering to the chin |
| `gene_eye_shut` | wide open | narrowed |
| `gene_mouth_height` | mouth low, near the chin | mouth high, near the nose |
| `gene_forehead_angle` | forehead slopes back | forehead upright, bulging |
| `gene_head_profile` | lower face set back | lower face pushed forward |
| `gene_cheek_prom` | smooth cheeks | strong bones over hollow cheeks |

## The others

| Gene | at 0 | at 255 |
|---|---|---|
| `gene_head_height`, `gene_head_top_height` | short head, low crown | long head, high crown |
| `gene_head_top_width` | skull narrows upwards | skull widens upwards |
| `gene_bs_body_type` | gaunt | fat, with a double chin |
| `gene_jaw_height`, `gene_chin_height` | short lower face | long lower face |
| `gene_jaw_width`, `gene_chin_width` | narrow | wide |
| `gene_chin_forward` | receding chin | jutting chin |
| `gene_forehead_brow_height` | brows low on the eyes | brows high |
| `gene_forehead_brow_inner_height` | angry | worried |
| `gene_forehead_brow_outer_height` | outer ends hang | outer ends rise |
| `gene_forehead_brow_curve` | straight | arched |
| `gene_forehead_brow_forward` | flat brow | heavy brow ridge |
| `gene_eye_angle` | outer corners hang | outer corners rise |
| `gene_eye_distance`, `gene_eye_height` | close together, low | far apart, high |
| `gene_nose_forward`, `gene_nose_tip_forward` | flat | sticks out |
| `gene_nose_hawk`, `gene_nose_curve` | scooped bridge | hooked bridge |
| `gene_nose_tip_angle` | tip points down | tip turned up |
| `gene_nose_nostril_width` | pinched | very broad; breaks near both ends |
| `gene_mouth_corner_height` | corners hang | corners rise |
| `gene_mouth_width` | narrow | wide |
| `gene_mouth_lower_lip_full`, `_size` | thin lower lip | full lower lip |
| `gene_ear_out`, `gene_ear_size` | flat, small | sticking out, large |

## Brows, wrinkles and skin

- The value of `gene_eyebrows_shape` and `gene_eyebrows_fullness` is how dark and dense
  the brows are, and the two add up. The template says how thick they are and how far apart.
- The `gene_old_*` genes show with age. Their **template** changes the wrinkles far more than
  their value: try `_01`, `_02` and `_03`. Age itself changes them most.
- `gene_old_nose`, `gene_old_ears`, `gene_neck_width` and `gene_face_dacals` changed nothing in
  the pictures.
