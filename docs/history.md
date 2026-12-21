# History register

Dagome is set in the Piast lands of c. 920s–990s. Every mechanic, ware,
building and chain in the game must be historically defensible for that time.
This file holds one section for every game element, built or queued, and says
what is documented, what is inferred and what is invented.

Every pull request that adds or changes a game element updates its section in
the same commit. One that removes an element deletes its section, and the
sections it touched name what is now missing as a simplification.

Each section has these fields:

- **In game**: what the element does in the game now, or will do in the queued
  step.
- **Historical basis**: what the element stands for in the 10th century.
- **Evidence**: the kind of source that supports the basis: written sources,
  archaeology, palaeobotany or analogy with later sources.
- **Invented or simplified**: every part of the element that has no source or
  that the game simplifies. Each one is a game decision, not a claim about the
  past.
- **Confidence**: one of
  - *documented*: written sources or excavations show it for the Piast lands in
    the 10th century;
  - *inferred*: it follows from nearby evidence (an earlier or later century, a
    neighbouring region, or indirect finds), but nothing shows it directly;
  - *invented*: a game rule with no historical source.

The confidence is for the element as a whole. Its invented parts are listed
even when the element is documented.

## Stronghold

- **In game**: built (STEP-3, STEP-9, STEP-12, STEP-13, STEP-14, STEP-17,
  STEP-18, STEP-32, STEP-46, STEP-47). A 2×2-tile stronghold (gród) stands near the map centre
  from the start with 10 logs and 10 grain. It is the one log stock: woodcutters
  carry each log to it, it pays for new houses, and households on stronghold duty
  take logs from it for the palisade ring (see Stronghold duty). It is also the granary every household eats from (see Granary and
  Eating). It holds no people yet.
- **Historical basis**: the early Piast state was held together by a network of
  fortified strongholds in Greater Poland, such as Gniezno, Poznań, Giecz, Ląd
  and Ostrów Lednicki. The ruler and his armed retinue (drużyna) were based in
  them. That the surrounding settlements brought their dues to a stronghold is
  inferred from 12th–13th-century sources (see Granary).
- **Evidence**: archaeology of the Greater Poland strongholds, whose
  dendrochronological dates put the building of the main centres in roughly the
  920s–940s; the account of Ibrahim ibn Yaqub (c. 965–966), which names Mieszko
  as ruler of a large realm with a retinue of 3,000 armoured men; Thietmar of
  Merseburg's chronicle (written 1012–1018) for the strongholds of the late 10th
  century.
- **Invented or simplified**: the stronghold stands from the start instead of
  being built; it is 2×2 tiles, far smaller than a real stronghold with its
  ramparts; it stands near the map centre on four grass tiles, never on forest,
  and only where the closed palisade cuts no land off from its gate;
  it starts with 10 logs; its store is the one pool for every household's logs
  (see Logs); it has no earth-and-timber rampart, outer bailey (podgrodzie) or
  inhabitants; it burns no wood, although a real one needed fuel to cook all year
  and to heat in the cold.
- **Confidence**: documented.

## House

- **In game**: built (STEP-4, STEP-11, STEP-12, STEP-13, STEP-17, STEP-18,
  STEP-30, STEP-42, STEP-47, STEP-53, STEP-70, STEP-71, STEP-72) as a house in an open settlement. The player picks
  House in the panel, which then shows the price, and places it with a left click
  on any free grass tile outside the stronghold and its palisade ring, for 5 logs
  from the stronghold stock; with fewer than 5 logs the placement is refused and the screen says why. With fewer than 10 logs, so that
  paying would leave less than the price of another house, a placement is also
  refused, with the reason on screen, when less than 5 reachable wood stands
  within 6 tiles of the tile and no household already on the map has
  5 reachable wood in range; wood that another house also uses still counts in
  full, so two houses may share too little wood. With 10 logs or more the house
  may stand on open land far from any trees.
  One household lives in it, with a job that the player sets: a new household has
  no job. On the map a "!" marks a house that is stuck or has no job. A left click on
  a house selects it, and the panel shows its job, why it is stuck and the rules for
  it, with a button for each job: no job, woodcutter, farmer and stronghold duty. One
  worker cuts the nearby forest (see Woods) or works a field (see Field) and hauls
  each load to the stronghold, or raises the palisade (see Stronghold duty). Each
  household eats 1 grain from the stronghold granary every 2000 ticks (about
  33 s), idle ones too; a household with no grain is stuck with "no grain" and stops
  working unless it is a farmer household, which keeps working (see Eating). A
  house whose trees run out later still stalls with "no trees within 6 tiles".
- **Historical basis**: most people lived in open, unfortified settlements
  around the strongholds, in small log houses or partly sunken huts with a
  hearth or a clay or stone oven. A household lived, farmed and gathered wood
  from its house; there is no source for a hut that stands alone in a forest
  and is used only to cut wood.
- **Evidence**: excavations of open settlements and outer baileys in Greater
  Poland, with ground-level log (corner-notched) houses and sunken-floored huts
  of the 10th century.
- **Invented or simplified**: the house stands alone on the map instead of in an
  open settlement with other houses; only one household member is shown; the
  household does one job at a time, while a real one farmed and cut wood side by
  side; the player gives it the job, and it changes at once; placement anywhere
  on grass outside the stronghold and its palisade ring; the 5-log price and the
  refusal while fewer than 5 logs are in stock; the refusal of a house with less
  reachable wood in range than its price while no household has that
  much wood in range, and its end at 10 logs in stock, which have no historical
  source and only prevent a dead end; counting wood shared with another house in
  full; one tile per building; one person walks one tile in 90 ticks (1.5 s);
  the logs are hauled to the stronghold instead of being kept at the house; the
  house has no yard, farm or other buildings; the household burns no wood,
  although a real one needed fuel to cook all year and to heat in the cold;
  eating from the shared granary and stalling at once with no grain (see
  Eating).
- **Confidence**: inferred.

## Woods

- **In game**: built (STEP-5, STEP-6, STEP-7, STEP-66, STEP-70, STEP-71, STEP-81, STEP-85). Among the forest tiles with
  wood within 6 tiles (Manhattan) of his house, the woodcutter walks to the
  one nearest to himself; a chop takes 480 ticks (8 s), and he carries one log
  to the stronghold and starts again. So after each delivery he goes to the one
  nearest the stronghold, and his house says so when selected. A selected
  woodcutter also shows his current activity: "walking to wood", "chopping" or
  "carrying a log", and the wood left within the 6-tile range. With no forest he
  can reach in range, the house gets a "!" and, when selected, says "no trees
  within 6 tiles".
- **Historical basis**: people felled and gathered wood in the woods near their
  settlement for building, fencing and fuel. Felling with iron axes is well
  attested.
- **Evidence**: iron axes are common finds in 10th-century settlements and
  graves; the huge amount of timber in stronghold ramparts and houses shows
  felling on a large scale.
- **Invented or simplified**: woodcutting as the full-time job of one person;
  the 6-tile range; a chop takes 480 ticks (8 s); one log per trip; free use of any forest
  (later sources show the ruler's rights over forests, but not how they worked
  in the 10th century).
- **Confidence**: inferred.

## Logs

- **In game**: built (STEP-6, STEP-12, STEP-13, STEP-14, STEP-46, STEP-47). One log
  is the ware that a woodcutter carries to the stronghold. The stronghold starts
  with 10 logs and shows its stock on screen. A house costs 5 logs from it and
  the palisade 2 logs per tile.
- **Historical basis**: timber was the main building material of the time, for
  houses, ramparts, palisades, bridges and roads; oak and pine were common.
- **Evidence**: preserved timbers in stronghold ramparts, houses and bridges
  (for example the bridges to Ostrów Lednicki), dated by dendrochronology.
- **Invented or simplified**: one kind of log for every use, with no tree
  species, size or seasoning; one log as the unit of every cost; no log is used
  as fuel; the stronghold starts with 10 logs; one central pool holds every
  household's logs instead of each household keeping its own timber.
- **Confidence**: documented.

## Forest

- **In game**: built (STEP-1, STEP-2, STEP-5, STEP-24). Forest tiles come from the map
  generator or the hand-made start map. Each one starts with 5 wood; when the last wood is chopped it
  turns to grass. A palisade tile raised on forest also clears it to grass (see
  Palisade). Forest never grows back.
- **Historical basis**: the Piast lands were largely wooded, and the land
  around the new strongholds was cleared for timber, fuel and fields in the
  10th century.
- **Evidence**: pollen cores and other palaeobotanical studies from Greater
  Poland, which show forest clearance around the strongholds in the 10th
  century.
- **Invented or simplified**: the 5 wood per tile; a cleared tile becomes grass
  at once; no regrowth; one kind of forest.
- **Confidence**: documented.

## Palisade

- **In game**: built (STEP-13, STEP-14, STEP-24, STEP-47, STEP-49, STEP-75). A 12-tile
  ring around the stronghold's 2×2 tiles costs 2 logs per tile and skips water
  tiles. Only households on stronghold duty raise it (see Stronghold duty). A
  tile raised on forest clears it to grass, and its wood is lost. The wall
  appears tile by tile on screen. Every raised tile blocks all units at once,
  own workers included; the gate and the gaps not yet raised stay passable (see
  Gate). A left click on the stronghold or on a ring tile, raised or not, selects
  it, and the panel shows how many palisade tiles are raised and the rule of
  stronghold duty; for a ring tile it also says whether the tile is gate or wall
  and whether it is raised.
- **Historical basis**: Piast strongholds were defended by earth-and-timber
  ramparts built from timber boxes or hooked log frames filled with earth and
  stone, with a wooden breastwork on top. A palisade alone stands for this
  timber defence.
- **Evidence**: excavated rampart sections of Gniezno, Poznań, Giecz and other
  Greater Poland strongholds, with dated timbers.
- **Invented or simplified**: a single palisade instead of an earth-and-timber
  rampart; the 12-tile ring; 2 logs per tile; trees in its way vanish at once and
  their wood is not used; no earth or stone; it never needs a repair; a tile
  blocks all units at once and never opens again.
- **Confidence**: inferred.

## Stronghold duty

- **In game**: built (STEP-47, STEP-71, STEP-75). The player gives a household stronghold duty as its
  job. Its worker takes 2 logs from the stronghold, carries them to the next tile of
  the palisade ring and raises it in 600 ticks (10 s), then starts again. He
  takes logs only if 5 logs, the price of a house, stay in the stronghold;
  otherwise the house gets a "!" and, when selected, says "needs 7 logs in stock: 2
  for the next tile and 5 kept for a house". With every tile raised or in the hands of
  another household it says "no wall to build". When the household gets another job, he
  first brings the logs he carries back to the stronghold. A selected house on duty, the
  selected stronghold and a selected ring tile say that duty builds the palisade and any
  house can take it, that the household takes 2 logs from the stronghold for each
  palisade tile and raises it, and that a raised tile clears any forest on it and that
  wood is lost.
- **Historical basis**: people had to build and repair strongholds for the ruler.
  It was a duty beside their own farming, not a craft. K. Modzelewski derives it
  from the common defence works of the tribes, which the Piast state took over on a
  far larger scale.
- **Evidence**: 13th-century sources, read back to the 10th century: charters that
  free church villages from the duty or keep it, and the complaint of Bishop Thomas
  I of Wrocław to the pope in 1236 that peasants were kept far from home for a long
  time to build wooden strongholds (K. Modzelewski, [Chłopi w monarchii
  wczesnopiastowskiej](https://bibliotekanauki.pl/books/1790346.pdf), pp. 69–70 of
  the online edition). The size of the 10th-century ramparts shows that many people
  built them.
- **Invented or simplified**: one household does the work of many, while people were
  called up from a wide area; the duty is a full-time job that lasts until the player
  changes it; 2 logs per trip; 600 ticks (10 s) per tile; the 5 logs it leaves
  in the stronghold; timber comes from the shared stock; only building, no
  repairs.
- **Confidence**: inferred.

## Gate

- **In game**: built (STEP-15). Walkers path around the raised palisade and
  pass only through a fixed two-tile gate on the south side. The gate is raised
  with the ring, at the same price per tile, and is passable before and after it
  stands.
- **Historical basis**: strongholds were entered through one or a few gates,
  often a timber-lined passage through the rampart.
- **Evidence**: gate passages found in excavated strongholds of the time.
- **Invented or simplified**: the gate is always on the south side, is two
  tiles wide and stands in line with the stronghold; it cannot be closed; its
  tiles never block, while every other raised palisade tile blocks all units at
  once.
- **Confidence**: documented.

## Granary

- **In game**: built (STEP-17, STEP-18). The stronghold holds the grain stock and
  shows it on screen, starting with 10 grain. Farmer households carry every
  harvest to it, and every household eats 1 grain from it every 2000 ticks
  (about 33 s; see Eating).
- **Historical basis**: grain was stored in pits and in timber storehouses.
  Settlements probably owed the ruler's strongholds dues in kind.
- **Evidence**: storage pits and finds of burnt grain at settlements and
  strongholds; 12th–13th-century documents on dues to the ruler, read back to
  the 10th century.
- **Invented or simplified**: one shared granary for all households, while
  households ordinarily kept their own stores; every harvest goes whole to the
  stronghold; the 10 grain at the start; the store has no size limit and no
  losses.
- **Confidence**: inferred.

## Field

- **In game**: built (STEP-17, STEP-31, STEP-34, STEP-57, STEP-70, STEP-71, STEP-72, STEP-84). The player picks Field
  in the panel and places it with a left click on any free grass tile outside the
  stronghold and its palisade ring, at no cost. A field has one farmer at a time. The farmer of a
  household works the nearest free field to his house for 1800 ticks (30 s) per
  harvest and carries each harvest of 3 grain to the stronghold, so one farmer
  feeds about two households; a field becomes free when its
  household gets another job. A left click on a field selects it, and
  the panel shows its harvests left; after 3 harvests it turns back to grass. A farmer works the free fields
  already placed before tilling a new one. When he wears out a field and no free
  field stands, his household tills a new one by itself on the free grass tile
  nearest to its house, other than the tile just worn out. When a field wears
  out the screen announces it and the field the farmer moves to or the tile of
  the new field; a selected farmer house, and the panel while Field is picked,
  says that each farmer works any free placed field first and a worn-out field
  renews only when no placed field is free. A selected farmer house also says
  that a hungry farmer household keeps working.
  Fields belong to no house. When no free field is left the farmer's house gets
  a "!" and, when selected, says "no free field left: place one; any farmer works any field".
- **Historical basis**: fields were tilled with an ard (radło) and used for a
  few years, then left to rest or go back to bush while new land was cleared,
  sometimes by burning.
- **Evidence**: ard parts and iron ard shares found in settlements;
  palaeobotanical studies of crops and weeds; the shifting, extensive farming of
  the early Middle Ages in the region.
- **Invented or simplified**: exactly 3 harvests; 1800 ticks (30 s) of work and 3
  grain per harvest; one tile per field; a free field with no seed grain or draught
  animals; a farmer works it at any distance from the house; one farmer per field
  at a time, so other farmers go to the next nearest free field or stall; fields
  placed on grass, not cleared from forest; no seasons; no fallow cycle and no
  regrowth to bush, as a worn-out field only turns back to grass; the household
  picks the new tile, and tills it at once with no work.
- **Confidence**: inferred.

## Grain

- **In game**: built (STEP-17, STEP-18). Grain is the ware a field yields and
  the food every household eats. A farmer carries one harvest, 3 grain, per trip
  to the stronghold granary, and every household takes 1 grain from it every
  2000 ticks (about 33 s; see Eating).
- **Historical basis**: the main crops were millet, wheat, rye and barley, with
  oats; rye grew in importance during the period.
- **Evidence**: charred grain and seeds from settlement and stronghold
  excavations.
- **Invented or simplified**: one generic grain for all cereals; 3 grain per
  harvest in one load; no threshing, milling or baking.
- **Confidence**: documented.

## Eating

- **In game**: built (STEP-18, STEP-47, STEP-53, STEP-65, STEP-70, STEP-71, STEP-76, STEP-79). Every household takes
  1 grain from the stronghold granary every 2000 ticks (about 33 s), including
  one with no job. With no grain a household stops working until it can eat again,
  and its house gets a "!" and, when selected, says "no grain", unless it is a farmer
  household, which keeps working. The farmer rule says that a hungry farmer
  household keeps working.
  A selected house states that each household eats 1 grain every 2000 ticks. The
  screen says, during a shortage, how many households are idle with no grain, and
  with grain at 0 the status and the selected-house panel say "a hungry farmer
  household keeps working; switching a house to farmer is free". The stronghold
  starts with 10 grain, so the first households can eat until the first harvest. A newly
  built household starts unfed and counts as fed only after its first meal; if that meal
  finds no grain, it stays unfed until it eats.
- **Historical basis**: cereals, eaten as porridge and bread, were the bulk of
  the diet, with meat, fish, milk and gathered food on the side.
- **Evidence**: plant remains and animal bones from settlements; studies of the
  diet from skeletons in 10th-century cemeteries.
- **Invented or simplified**: households eat only grain; they eat from the
  shared granary; the 2000 ticks (about 33 s) and the 1-grain portion; the 10 grain
  at the start; an idle household still eats and is stuck with "no grain" when hungry; any other
  hungry household stops at once, while a hungry farmer household works on at full
  speed, so that the player can always end a shortage; a new household works before
  its first meal but is not counted as fed yet.
- **Confidence**: inferred.

## Scenario goal

- **In game**: built (STEP-56, STEP-61, STEP-63, STEP-64, STEP-77, STEP-79, STEP-83). The scenario is won
  once the palisade ring is complete and GoalHouseholds households (households
  that have eaten and are not hungry; a new household counts after its first meal)
  have stayed fed for GoalHoldTicks ticks in a row. Fewer fed
  households or an incomplete ring clear the hold, but a win stays. The screen
  shows the tick count, the fed household count, the hold progress and, after the
  win, a message with the tick of the first win. While the game is not won, a line
  under the hold says "the hold needs the full palisade and 4 fed households at once
  and resets to 0 if either condition fails". When hunger clears a hold that has
  started, a notice gives the tick and the fed count for 20 s. STEP-57 set the goal
  from balance runs and STEP-83 shortened the hold to one meal interval: 4
  households fed for 2000 ticks (about 33 s).
- **Historical basis**: none. A finished palisade and fed households are a game
  frame for a peaceful settlement, not a historical event or institution.
- **Evidence**: no historical source; this is a game rule.
- **Invented or simplified**: the whole goal and win state, the two numbers, the
  hold time and keeping the win when the households go hungry later.
- **Confidence**: invented.
