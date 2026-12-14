local reps = math.floor(width or 1)

for _ = 1, reps do
	walk(16, "right")
	walk(5, "fwd")
	walk(1, "back")
	sleep(250)
	walk(2, "left")
	walk(4, "back")
	walk(2, "left")
	walk(8, "fwd")
	walk(2, "left")
	walk(8, "back")
	walk(2, "left")
	walk(8, "fwd")
	walk(2, "left")
	walk(7, "back")
end

