local reach, cols, step = length or 8, math.floor(width or 4), 1.5

walk((cols - 1) * step / 2, "left")
for i = 1, cols do
	walk(reach, i % 2 == 1 and "fwd" or "back")
	if i < cols then
		walk(step, "right")
	end
end
home()
