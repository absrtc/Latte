local sweep, rows, step = length or 8, math.floor(width or 4), 1.5

walk(sweep / 2, "right")
for i = 1, rows do
	walk(sweep, i % 2 == 1 and "left" or "right")
	walk(step, "fwd")
end
home()
