# Our Logo and One by Claude Opus 5.6

We made Awoofle's logo in Inkscape, from a photo of a Georgian shepherd. Then we gave **Claude Opus 5.6**, at **high effort**, the same photo and a detailed prompt, to see how close it gets. Awoofle uses our own logo. The other one is only here to compare.

| The photo | Our logo | Opus 5.6 |
|---|---|---|
| <img src="../reference/logo-georgian-shepherd-reference.png" width="250" alt="Photo of a black and white Georgian shepherd"> | <img src="../master-files/logo-optimized.svg" width="250" alt="Our logo"> | <img src="logo-opus-5.6.svg" width="250" alt="The logo made by Opus 5.6"> |

## This Wasn't a Blank Page
The prompt describes our finished logo very closely. It has the same colors, and exact coordinates for the ears, eyes, nose, tongue and chest. For example, it asks for eyes at (204, 229) and (322, 220), which is where ours are.

So this shows how well Opus can **draw from exact instructions**, and not whether it could design a logo alone. That the two look so alike, and that the eyes are in the right place, is mostly thanks to the prompt.

## What's Different

> Lets agree that our logo clearly looks better for the human eye, so ignore whatever Mr. Claude wrote here.
> Though, I'm not trying to say that I am the world's best SVG artist.

| Part | Our logo | Opus 5.6 | Better |
|---|---|---|---|
| **Ears** | Stick out from a round head, with a clear corner where they join it | The outer edges run almost straight into the head | Ours |
| **Head** | Round | Wider at the top, so it looks more like a box | Ours |
| **Muzzle** | Two separate halves with a dark gap under the nose | The halves meet under the nose, like in the photo | Opus 5.6 |
| **Mouth and tongue** | The tongue starts at a sharp point and has a small dent at the tip | A rounder tongue, inside a mouth that you can see | Opus 5.6 |
| **Nose** | Uneven nostrils with thin glints, seen a little from the side like in the photo | Two almost equal nostrils with round glints, a bit like a second pair of eyes | Ours |
| **Eyes** | Small, with a thin shadow | The same size and place, with bigger shadows that make them look deeper | Equal |
| **White marks** | Go down in a diagonal line, like in the photo | Three marks in a V shape | Ours |
| **Fur on the cheeks** | Uneven, no two points are alike | More even, like a zigzag | Ours |
| **At 32 pixels** | Ears, white stripe and tongue are easy to see | Also easy to see, but the ears stand out less | Ours, by a little |

And the files:

| | Our logo | Opus 5.6 |
|---|---|---|
| **Shapes** (paths and ellipses) | 30 | 24 |
| **Size of the drawing** | 9,630 bytes | 5,140 bytes |
| **Size of the whole file** | 9,630 bytes | 12,876 bytes |
| **Easy to read as code** | No, it's exported from Inkscape | Yes, every part has a comment with its name |

More than half of the Opus file isn't part of the drawing. It's a signed note (**C2PA**) saying that the file came from Claude. We left it in, so the file is exactly what we got.

## Which One Is Better?
**We're keeping ours.** A logo is mostly seen small, and there the outline matters most. Our round head with ears that stick out is easier to recognize, and the uneven details look more like this one dog.

Opus did better on the **mouth**. Its muzzle and tongue are closer to the photo and look cleaner, so that's the part we could learn from if we ever change ours. Its drawing is also about half the size.

This comparison was also written by Claude Opus 5.6, so it judged its own work. It's an opinion from looking at both next to the photo, and not a measurement. It's also only one try: the same prompt could give a different logo the next time.

## The Prompt
The photo was attached to it.

<details>
<summary>Show the whole prompt</summary>

```text
Create `logo-optimized.svg`: a flat-color vector portrait of the dog in the attached photo, to be used as an app logo. Trace the photo's proportions. Do not draw a generic dog.

OUTPUT
- One hand-written SVG, viewBox="0 0 512 512", width and height 512, under 12 KB.
- Only <path>, <ellipse> and <g>. No gradients, filters, text, embedded raster or auto-trace output.
- Transparent background. Ignore the rocks and grass.

ALIGNMENT
Scale the photo to 512 px wide and center it vertically on the canvas (scale 1.657, about 12 px empty at top and bottom).
Convert any photo pixel with: x = px * 1.657, y = py * 1.657 + 12.
All coordinates below are in the 512 canvas. "Left" and "right" mean the viewer's.

STYLE
- Clean cartoon: solid fills, uniform 2 px black outlines, smooth curves with few nodes.
- No fur texture or individual hairs. Suggest fur only through the silhouette.
- Shading is limited to a few flat, slightly darker shapes without outlines.
- Keep the photo's slight head tilt and asymmetry. Do not mirror one half.

PALETTE
- Black fur #23232a, fur shadow #16161a
- White fur (chest, blaze, muzzle) #e9e6da, a warm off-white
- Nose #191919, nostrils #050505, mouth interior #202026
- Tongue #a6768e, tongue shadow #7a5c74
- Iris #80664b, pupil #060403, eye catchlights #e3f3ff
- Outlines #000, small highlights #fff

LAYERS, BACK TO FRONT
1. Chest: one off-white shape running off the bottom edge. Starts at the cheeks (about 86,335 left and 436,360 right), slopes out to about x=48 and x=447, and meets the bottom at about x=54 and x=463. Gently wavy sides.
2. A thin fur-shadow sliver under the head's lower edge, where it overlaps the chest.
3. Head and ears: one black silhouette.
   - Head: broad and rounded. Crown at about y=105, sides at about x=92 and x=440, chin curve at about y=425.
   - Ears: folded, simplified to smooth rounded flaps with no inner-ear detail. Left ear peaks near (143,70) and reaches out to (70,142). Right ear is flatter on top, near (340,65), and reaches out to (418,150).
   - Draw the crown line across the base of each ear so the ears read as separate from the head.
   - Lower cheeks: a few chunky, irregular fur points, around x 88-160, y 335-397 on the left and x 378-436, y 362-395 on the right. The rest of the outline stays smooth.
4. Blaze and muzzle: one continuous off-white shape. A narrow, slightly wavy stripe starts at the crown (about 241,107), stays roughly 8-13 px wide, passes between the eyes at about (262,230), then flares into the muzzle. The muzzle has two hanging lobes: the left reaches x=203 and bottoms out near (238,378); the right reaches x=338 and bottoms out near (320,366).
5. Mouth: dark interior between the lobes under the nose, plus soft shadow shapes beside the lower muzzle.
6. Nose: wide rounded shape centered at (278,305), about 68 x 58. Two dark nostrils, a short vertical center line in the lower half, one tiny white glint per nostril.
7. Tongue: hangs from the mouth, x 241-318, y 351-439, with a rounded tip that overlaps the chin and chest. Darker band across the top, with a wavy lower edge. One slightly curved black center line that stops short of the tip.
8. Eyes: small horizontal ovals, about 21 x 17, centered at (204,229) and (322,220). Brown iris, black outline, pupil about 10 px wide shifted slightly toward the nose, one tiny catchlight each. Add a small fur-shadow patch behind each eye. Keep them small; do not enlarge them for cuteness.
9. White marks: three tiny irregular white flecks above the left eye, around (179-188, 203-215). They are in the photo and belong in the logo.

DEPART FROM THE PHOTO HERE
- Continue the black of the head into a full rounded chin behind the tongue, even where the photo shows white chest.
- Extend the chest to the canvas bottom, past where the photo ends.
- Drop the wispy fur around the ears, cheeks and chest.

BEFORE YOU FINISH
Render the SVG and overlay it on the aligned photo at 50% opacity. Fix any eye, nose, blaze or tongue that is off by more than about 5 px. Then view it at 32 px: the ears, blaze and tongue must still read. If you cannot render, check the coordinates against this brief instead.

Return only the SVG file.
```

</details>
