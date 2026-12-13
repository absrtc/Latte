local l = 6
local s, h = l / 4, l / 2
local loops = 2
local corner, dwAlign, dwDrift, hwAlign, hwDrift = 0.3, 1.5, 2, 1, 4

local function go(n, ...)
	walk(n, ...)
	sleep(20)
end

local function cam(dir, n)
	rotate(dir, n)
	sleep(35)
end

local function stop(ms)
	tap("o", 5)
	sleep(ms)
end

cam("up", 4)
for i = 1, loops do
	go(h, "left")
	go(s, "fwd")
	go(l, "right")
	go(s, "fwd")
	go(l, "left")
	cam("left", 1)

	go(l, "back", "left")
	go(dwAlign + dwDrift, "back", "left")
	go(dwAlign, "fwd", "right")
	if i ~= loops then stop(700) end
	go(s, "back", "right")
	go(l, "fwd", "right")
	go(s, "back", "right")
	go(h, "back", "left")
	cam("right", 1)

	go(h, "back")
	go(s, "right")
	go(l, "fwd")
	go(s, "right")
	go(hwAlign + hwDrift, "right")
	go(hwAlign, "left")
	if i == loops then stop(600) end
	go(l, "back")
	cam("left", 2)

	go(l, "fwd")
	go(s, "right")
	go(l, "back")
	go(s, "right")
	go(h, "fwd")
	cam("right", 2)

	go(h, "fwd", "left")
	if i ~= loops then stop(850) end
	go(s, "fwd", "right")
	go(l, "back", "right")
	go(s, "fwd", "right")
	go(l, "fwd", "left")
	cam("left", 1)

	go(l, "left")
	go(s + corner, "back")
	go(l, "right")
	go(s + corner, "back")
	go(h, "left")
	cam("right", 1)

	go(h, "back", "left")
	go(s, "back", "right")
	go(l, "fwd", "right")
	go(s, "back", "right")
	go(l, "back", "left")
	cam("left", 2)

	go(l, "fwd", "right")
	go(s, "back", "right")
	go(l, "back", "left")
	go(s, "back", "right")
	if i == loops then stop(700) end
	go(h, "fwd", "right")
	cam("right", 2)
end
cam("down", 4)
