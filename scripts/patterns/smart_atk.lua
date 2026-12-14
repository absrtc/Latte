local root2 = math.sqrt(2)

local function forward(y)
	return (529.48 - y) / 42.66
end

local function backward(y)
	return math.abs((y - 529.57) / 55.10)
end

local function sideways(x)
	return math.abs((906 - x) / 49.22 + 1)
end

local function chase(x, y)
	local h = x > 960 and "right" or "left"
	if math.abs(y - 540) <= 15 then
		walk(sideways(x), h)
		return
	end
	local v, fb = "fwd", 0
	if y < 540 then
		fb = forward(y)
	else
		v, fb = "back", backward(y)
	end
	if math.abs(x - 960) <= 15 then
		walk(fb, v)
		return
	end
	local side = sideways(x)
	if side > fb then
		walk(fb * root2, v, h)
		walk(side - fb, h)
	else
		walk(side * root2, v, h)
		walk(fb - side, v)
	end
end

local function scan()
	local found = false
	for _ = 1, 20 do
		tap("pgup", 4)
		tap("o", 5)
		sleep(50)
		local best, dist
		for _, p in ipairs(targets()) do
			local d = (p[1] - 960) ^ 2 + (p[2] - 540) ^ 2
			if not dist or d < dist then
				best, dist = p, d
			end
		end
		if not best then
			return found
		end
		chase(best[1], best[2])
		found = true
	end
	return found
end

local moves = {
	{3, "back"}, {1, "right"}, {3, "fwd"}, {1, "right"}, {3, "back"}, {1, "right"}, {3, "fwd"}, {1, "left"},
	{3, "back"}, {1, "left"}, {3, "fwd"}, {1, "left"}, {3, "back"}, {1, "left"}, {3, "fwd"}, {1, "right"},
}

for _, m in ipairs(moves) do
	walk(m[1], m[2])
	if scan() then
		break
	end
end
