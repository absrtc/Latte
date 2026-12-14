local reps = math.floor(width or 1)

walk(6, "back")
walk(8, "back", "left")
walk(4, "left")
for _ = 1, reps do
	walk(8, "fwd")
	walk(4, "right")
	walk(6, "back")
	walk(4, "right")
	walk(6, "fwd")
	walk(4, "right")
	walk(6, "back")
	walk(2, "left")
	walk(6, "fwd")
	walk(4, "left")
	walk(6, "back")
	walk(4, "left")
	walk(4, "fwd")
	walk(4, "left")
	walk(10, "back")
end

