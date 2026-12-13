local reach, laps = (length or 8) / 2, math.floor(width or 4)
local spokes = {
	{ "fwd" }, { "fwd", "right" }, { "right" }, { "back", "right" },
	{ "back" }, { "back", "left" }, { "left" }, { "fwd", "left" },
}

for lap = 1, math.max(1, math.floor(laps / 2)) do
	for _, keys in ipairs(spokes) do
		walk(reach, unpack(keys))
		home()
	end
end
