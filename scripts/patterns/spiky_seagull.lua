local reps = math.floor(width or 1)

for _ = 1, reps do
	walk(10, "fwd")
	walk(2, "right")
	walk(8, "back")
	walk(2, "right")
	walk(8, "fwd")
	walk(2, "right")
	walk(8, "back")
	walk(2, "right")
	walk(8, "fwd")
	walk(2, "right")
	walk(8, "back")
	walk(2, "left")
	walk(8, "fwd")
	walk(2, "left")
	walk(8, "back")
	walk(2, "left")
	walk(8, "fwd")
	walk(6, "left")
	walk(14, "back")
end

