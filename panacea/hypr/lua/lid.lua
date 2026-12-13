-- Lid handling for the desktop.
--
-- logind is set to ignore the lid switch. It starts before the graphical
-- session and suspends as soon as it sees a closed lid, which hangs a reboot
-- started with the lid shut. It also has no concept of connected displays, so
-- an HDMI monitor never made it treat the machine as docked.
--
-- This module owns both halves: suspend when the lid is closed and no external
-- display is attached, and disable only the internal panel when one is.

local internal_prefixes = { "eDP", "LVDS", "DSI" }

local function is_internal(name)
    for _, prefix in ipairs(internal_prefixes) do
        if name:sub(1, #prefix) == prefix then
            return true
        end
    end
    return false
end

local function lid_closed()
    local handle = io.popen("cat /proc/acpi/button/lid/*/state 2>/dev/null")
    if not handle then
        return false
    end
    local text = handle:read("*a") or ""
    handle:close()
    return text:find("closed", 1, true) ~= nil
end

local function external_attached()
    for _, monitor in ipairs(hl.get_monitors()) do
        if monitor.enabled and not is_internal(monitor.name) then
            return true
        end
    end
    return false
end

local ok, saved = pcall(require, "lua.monitors_data")
if not ok or type(saved) ~= "table" then
    saved = {}
end

local function restore(name)
    for _, entry in ipairs(saved) do
        if entry.output == name then
            if entry.disabled then
                hl.monitor({ output = entry.output, disabled = true })
            else
                hl.monitor({
                    output = entry.output,
                    mode = entry.mode,
                    position = entry.position or "auto",
                    scale = entry.scale or 1.0,
                    transform = entry.transform or 0,
                    vrr = entry.vrr or 0,
                    mirror = entry.mirror,
                })
            end
            return
        end
    end
    hl.monitor({ output = name, mode = "preferred", position = "auto", scale = 1.0 })
end

local function suspend_on_close()
    local path = (os.getenv("HOME") or "") .. "/.config/hypr/lua/lid_data.lua"
    local chunk = loadfile(path)
    if not chunk then
        return true
    end
    local ok, data = pcall(chunk)
    if ok and type(data) == "table" and data.suspend ~= nil then
        return data.suspend
    end
    return true
end

local function apply()
    local closed = lid_closed()
    local docked = closed and external_attached()
    if closed and not docked and suspend_on_close() then
        hl.exec_cmd("systemctl suspend")
        return
    end
    local hideInternal = closed
    for _, monitor in ipairs(hl.get_monitors()) do
        if is_internal(monitor.name) then
            if hideInternal and monitor.enabled then
                hl.monitor({ output = monitor.name, disabled = true })
            elseif not hideInternal and not monitor.enabled then
                local anyOther = false
                for _, m in ipairs(hl.get_monitors()) do
                    if m.enabled and m.name ~= monitor.name then anyOther = true; break end
                end
                if anyOther then
                    restore(monitor.name)
                else
                    hl.monitor({ output = monitor.name, mode = "preferred", position = "auto", scale = 1.0 })
                end
            end
        end
    end
end

hl.on("monitor.added", apply)
hl.on("monitor.removed", apply)
hl.on("hyprland.start", apply)

return { apply = apply }
