local size, rings = length or 8, math.floor(width or 4)

for i = 1, rings do
	local half = size / 2 * i / rings
	walk(half * math.sqrt(2), "back", "left")
	walk(half * 2, "fwd")
	walk(half * 2, "right")
	walk(half * 2, "back")
	walk(half * 2, "left")
	home()
end
