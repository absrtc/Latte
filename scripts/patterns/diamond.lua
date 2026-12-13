local size, rings = length or 8, math.floor(width or 4)
local d = math.sqrt(2)

for i = 1, rings do
	local r = size / 2 * i / rings
	walk(r, "fwd")
	walk(r * d, "back", "right")
	walk(r * d, "back", "left")
	walk(r * d, "fwd", "left")
	walk(r * d, "fwd", "right")
	home()
end
