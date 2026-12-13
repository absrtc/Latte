# Latte

A Bee Swarm Simulator macro in Go. Routes and patterns are Lua scripts.

## Build

```
build.bat         latte.exe, everything in one file
build.bat tools   also latte-tools.exe, the dev command line for making routes and templates
```

Builds the UI in `frontend/` (React, Vite, TypeScript) with Bun first. Needs Go and Bun.

## Use

Open `latte.exe` and press Start; it gathers (see Gathering). Run the tools from the Latte folder:

```
latte-tools record name   # reset, then record yourself walking a route into scripts/paths/name.lua
latte-tools check         # which prompts Latte sees right now, your speed and your bag
latte-tools shot name     # save a screenshot of Roblox to shots/name.png
latte-tools crop ...      # turn a screenshot into a template
latte-tools rdp           # Remote Desktop setup, see below
```

Keep Roblox as the active window: Latte stops rather than send keys anywhere else.
Routes start from a fresh respawn, where the camera always faces the hive.

In the app F1 starts, pauses and resumes, and F2 stops; recording a route ends with F3. Settings are in `latte.yml` (made on first run; `latte.example.yml` shows every setting):

| Setting | Meaning |
|---|---|
| `hive_slot` | 1-6, counted from the cannon side |
| `move_speed` | your Movement Speed stat with no buffs |
| `move_method` | `cannon` or `walk` |
| `fields` | the gathering rotation, set from the Gather tab: each has a `field`, a `pattern` from `scripts/patterns` and `minutes` (0 stays for good) |
| `wealth_clock` | collect the Wealth Clock between trips, once an hour |

## Layout

```
cmd/latte             the app: opens the window
cmd/tools             latte-tools
files.go              files built into the exe
frontend              the window's page (React); bun run dev for live edits with LATTE_DEV set
internal/ui           the window and its bridge to the page
internal/win          Roblox window, screen capture, keyboard/mouse
internal/vision       template matching
internal/engine       movement, hive, cannon, routines, Lua API
internal/config       latte.yml
scripts/paths         Lua routes
assets/templates      screenshots of game UI Latte looks for
```

Files in `scripts/` and `assets/` next to `latte.exe` override the built-in ones.

## Lua API

`walk(tiles, dir...)`, `move(tiles)` (wait while already-held keys move you), `hold(key...)`, `release(key...)`, `tap(key, n)`, `sleep(ms)`,
`rotate("left"|"right"|"up"|"down", n)`, `zoom("in"|"out", n)`, `jump()`, `reset()`,
`goto_cannon()`, `see(template)`, `wait_for(template, ms)`, `log(msg)`.
Directions are `fwd`, `back`, `left`, `right`. Globals: `hive_slot`, `move_speed`, `move_method`.

## Recording routes

`latte-tools record <name>` resets you, then records WASD, Space, E, `,` `.` PgUp PgDn (camera) and
I/O (zoom) until F3. Walking time is saved as tiles at your `move_speed`, so record with no
speed buffs. Turn the camera with the keys, not the mouse, or the turn isn't recorded.
Flying (cannon, glider) doesn't depend on speed: change those `move(n)` lines to `sleep(ms)`.
Add `--no-reset` to start from where you're standing (the route then skips the hive slot shift), e.g. stand
at the red cannon and run `latte-tools record cannon_to_clock --no-reset` for the cannon route to the clock.

## Gathering

Start works down the Gather tab's fields, giving each its minutes of gathering before moving to
the next, then starts over; a field with no routes recorded is skipped. Each trip: reset, walk to the field, hold the mouse and repeat the pattern until
the pollen bar reads 97% (or 15 minutes pass), then walk home and make honey. It never resets
with pollen in the bag, since that empties it. A failed trip is logged and the next one starts
from a reset; it only stops after 5 failed trips in a row. Everything is also logged to `latte.log`. Record the
route to a field with `latte-tools record hive_to_<field>`, and the way back by standing in the field
and running `latte-tools record <field>_to_hive --no-reset`, ending in front of your hive facing it. Patterns are Lua that should end where they
started, so the character doesn't drift out of the field; `bag()` returns how full the bag is (0-1).

## Remote Desktop

Latte can run in a Remote Desktop session (a VM or another PC), so you can use your own desktop
meanwhile. Run `latte-tools rdp` once on the account you connect from: it makes Remote Desktop keep
drawing the session while its window is minimised. In the session, set the display to 1920x1080
and maximise Roblox. If the screen stops being drawn (disconnected or locked), Latte stops.

## Disconnects

While gathering, Latte watches for the Disconnected dialog, a loading screen that won't go away,
or Roblox closing. It then closes Roblox, rejoins Bee Swarm through its join link, walks
`scripts/paths/join_to_hive1.lua` from the spawn to hive 1, and checks each hive along the row for
a free one, claims it and carries on from that slot. Record that route right after joining a
server, before touching the camera: `latte-tools record join_to_hive1 --no-reset`, ending in front of
hive 1 facing it. 

## Window

`latte.exe` opens a window with Start, Pause and Stop; Start runs gather. Pause lets go of every key and the mouse, and Resume puts them back
where they were. F1 is Start/Pause and F2 is Stop, even while Roblox is focused. The window needs the Microsoft Edge WebView2 runtime, which
comes with Windows 10 and 11. For live UI edits, run `bun run dev` in `frontend/` and start
Latte with `LATTE_DEV=http://localhost:5173`.

## Speed

`move_speed` is your Movement Speed stat as the game shows it with no temporary buffs (gear like
Hasty Guard is already in it). While walking, Latte reads the buff bar and applies haste (stack
count from its number), coconut haste (a second haste icon), Haste+ (haste with a yellow
background), oil, Super Smoothie and bear morphs.

## Templates

BSS prompts are see-through, so templates are masks of the prompt's white text: white must be
text, black must not be white, transparent is ignored. `hive` matches any `hive_*` template
("Make Honey", "Stop Making Honey", "To Make Honey, Collect Pollen..."). `ekey` is the grey E key,
which only shows when a prompt can be used (the Wealth Clock on cooldown shows a timer instead).
Buff icons live in `assets/templates/buffs`: `haste` (128 grey = the runner must be mid-grey, 64 =
must not be) and the stack labels `x2`...`x10`.
The labels are rendered from the game's own font (Roblox's `HWYGOTH.ttf`, 18px, 1px dark outline),
digit only: white inside the digit, dark on the outline. The best-fitting one is read.
`buffs/color` holds colour templates made from the wiki icons (oil, smoothie, bears): opaque pixels
are features, half-transparent ones are fill, and each may be a fifth off.

`latte-tools shot <name>` saves the Roblox window to `shots/`, and
`latte-tools crop <shot.png> <name> [x y w h]` turns a prompt screenshot into a mask. Leave out the
grey E key and anything that changes, like the clock's timer.

