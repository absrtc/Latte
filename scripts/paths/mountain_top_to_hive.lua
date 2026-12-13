for _ = 1, 15 do
  walk(3, "back")
  walk(1, "left")
end
walk(36, "fwd", "right")
walk(100, "fwd")
walk(32, "right")
walk(37, "fwd")
if hive_slot == 3 then
  walk(2.7, "back")
else
  walk(1.5, "back")
  walk(35, "right")
  walk(2.7, "back")
end
