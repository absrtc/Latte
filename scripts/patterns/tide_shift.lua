local reps = math.floor(width or 1)

walk(7, "right")
walk(9, "back")
walk(3, "fwd")
walk(3, "left")
for _ = 1, reps do
	walk(10, "left")
	walk(5, "fwd")
	for _ = 1, 2 do
		walk(2, "right")
		walk(3, "back")
		walk(2, "right")
		walk(3, "fwd")
	end
	walk(2, "right")
	walk(5, "back")
end
walk(7, "right")
walk(9, "back")
walk(3, "fwd")
walk(3, "left")
for _ = 1, reps do
	for _ = 1, 2 do
		walk(2, "left")
		walk(3, "fwd")
		walk(2, "left")
		walk(3, "back")
	end
	walk(2, "left")
	walk(5, "fwd")
	walk(10, "right")
	walk(5, "back")
end
walk(7, "right")
walk(9, "back")
walk(8, "fwd")
walk(1.5, "left")
rotate("left", 1)
for _ = 1, reps do
	walk(6, "left")
	walk(2, "fwd")
	walk(4, "right")
	walk(2, "fwd")
	walk(4, "left")
	walk(2, "fwd")
	walk(6, "right")
	walk(2, "back")
	walk(4, "left")
	walk(2, "back")
	walk(4, "right")
	walk(2, "back")
end
rotate("right", 1)

