local reps = math.floor(width or 1)

rotate("up", 12)
walk(20, "right")
walk(10, "fwd")
walk(1.8, "left")
walk(5, "back")
for _ = 1, reps do
	walk(1, "left")
	walk(3.5, "fwd")
	walk(1, "left")
	walk(3.5, "back")
	walk(1, "left")
	walk(3.5, "fwd")
	walk(1, "left")
	walk(3.5, "back")
	walk(1, "left")
	walk(3.5, "fwd")
	walk(6, "right")
	walk(3.5, "back")
end

