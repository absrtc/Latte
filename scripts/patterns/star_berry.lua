local size, reps = (length or 8) / 8, math.floor(width or 1)

rotate("up", 8)
walk(22.5, "left")
walk(10, "fwd")
for _ = 1, reps do
	walk(10 * size, "right")
	walk(13 * size, "left", "back")
	walk(10 * size, "right")
	walk(2 * size, "fwd")
	walk(10 * size, "left")
	walk(2 * size, "fwd")
	walk(10 * size, "right")
	walk(2 * size, "fwd")
	walk(10 * size, "left")
	walk(2 * size, "fwd")
end

