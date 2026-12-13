walk(22.5, "fwd")
walk(27, "left")
rotate("left", 4)
walk(64, "fwd")
walk(5.5, "fwd", "right")
walk(36, "fwd")
if hive_slot == 3 then
  walk(2.7, "back")
else
  walk(1.5, "back")
  walk(35, "right")
  walk(2.7, "back")
end
