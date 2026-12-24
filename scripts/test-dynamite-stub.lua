-- Runs the Dynamite stub from the top of Tpp.lua in plain Lua 5.1 and checks what the scripts get when the DLL
-- registers nothing. scripts/check-lua.sh runs it with the names of every Dynamite function the scripts call:
--   lua5.1 scripts/test-dynamite-stub.lua moddata/standalone/Tpp.lua IsHost Log ...

local path = assert(arg[1], "usage: lua5.1 test-dynamite-stub.lua <Tpp.lua> <function name>...")
local file = assert(io.open(path, "r"))
local source = file:read("*a")
file:close()

-- the stub is the first top-level block: everything up to the first unindented "end"
local stub = assert(source:match("^(.-\nend\n)"), "no stub block at the top of " .. path)
assert(stub:find("if Dynamite == nil then", 1, true), "the first block of " .. path .. " isn't the Dynamite stub")
local run = assert(loadstring(stub, "stub"))

-- the game's vars table, as far as the stub reads it
vars = { weapons = { [0] = 11, [1] = 22 } }

Dynamite = nil
run()
assert(Dynamite.Disabled == true, "Disabled")
assert(Dynamite.IsHost() == false, "IsHost")
assert(Dynamite.IsClient() == false, "IsClient")
assert(Dynamite.IsSynchronized() == false, "IsSynchronized")
assert(Dynamite.IsNearestEnemyThreadRunning() == false, "IsNearestEnemyThreadRunning")
assert(Dynamite.GetEquipIDInSlot(0, 1, 0) == 22, "GetEquipIDInSlot for the local player")
assert(Dynamite.GetEquipIDInSlot(1, 1, 0) == nil, "GetEquipIDInSlot for the partner")

-- every function the scripts call runs without an error
local count = 0
for i = 2, #arg do
	count = count + 1
	local ok, err = pcall(Dynamite[arg[i]], 0, 0, 0)
	assert(ok, "Dynamite." .. arg[i] .. " failed: " .. tostring(err))
end
assert(count > 0, "no function names given")

-- a table the DLL registered is left alone
local real = { IsHost = function()
	return true
end }
Dynamite = real
run()
assert(Dynamite == real and Dynamite.IsHost() == true, "the stub replaced a registered table")

print("lua: Dynamite stub covers " .. count .. " functions the scripts call")
