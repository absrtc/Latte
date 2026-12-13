local size, turns = length or 8, math.floor(width or 4)
local step = size / (2 * turns)
local dirs = { "fwd", "right", "back", "left" }

for i = 1, turns * 4 do
	walk(step * math.ceil(i / 2), dirs[(i - 1) % 4 + 1])
end
home()
