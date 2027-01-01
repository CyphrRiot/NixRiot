local fitted = {}
local manual = {}
local last_opts = { enabled = false, margin = 5 }

local SPECIAL_CLASS = "nixriot-float-term"

local function is_special(win)
    if not win then return false end
    local class = win.class or win.initial_class or ""
    return class == SPECIAL_CLASS
end

local function find_window(windows, address)
    for _, win in ipairs(windows) do
        if win.address == address then return win end
    end
end

local function release_workspace(windows, wsid)
    local address = fitted[wsid]
    if not address then return false end
    local win = find_window(windows, address)
    if win and win.floating then
        hl.dispatch(hl.dsp.window.float({ action = "toggle", window = win }))
    end
    fitted[wsid] = nil
    return true
end

local function release_all(windows)
    local ids = {}
    for wsid in pairs(fitted) do table.insert(ids, wsid) end
    for _, wsid in ipairs(ids) do release_workspace(windows, wsid) end
    manual = {}
end

local function collect(windows)
    local groups = {}
    for _, win in ipairs(windows) do
        if win.mapped ~= false and win.hidden ~= true and win.workspace
           and not is_special(win) then
            local id = tonumber(win.workspace.id)
            if id and id > 0 then
                groups[id] = groups[id] or {}
                table.insert(groups[id], win)
            end
        end
    end
    return groups
end

local function coord_pair(v, k1, k2, i1, i2)
    if type(v) ~= "table" then return nil, nil end
    return v[k1] or v[i1], v[k2] or v[i2]
end

local function size_pair(v)
    if type(v) ~= "table" then return nil, nil end
    return v.w or v.x or v[1], v.h or v.y or v[2]
end

local function fit_window(win, opts)
    local mon = win.monitor or hl.get_active_monitor()
    if not mon then return end

    local margin = opts.margin or 5
    local left, top, right, bottom = margin, margin, margin, margin
    if opts.screen and opts.screen ~= "" and mon.name == opts.screen then
        left = opts.left or margin
        top = opts.top or margin
        right = opts.right or margin
        bottom = opts.bottom or margin
    end

    local x = mon.x + left
    local y = mon.y + top
    local w = mon.width - left - right
    local h = mon.height - top - bottom
    if w < 120 or h < 120 then return end

    local atx, aty = coord_pair(win.at, "x", "y", 1, 2)
    local sw, sh = size_pair(win.size)
    if atx and aty and sw and sh
       and math.abs(atx - x) < 1 and math.abs(aty - y) < 1
       and math.abs(sw - w) < 1 and math.abs(sh - h) < 1 then
        return
    end

    hl.dispatch(hl.dsp.window.resize({ x = w, y = h, relative = false, window = win }))
    hl.dispatch(hl.dsp.window.move({ x = x, y = y, relative = false, window = win }))
end

local function apply(opts)
    opts = opts or {}
    last_opts = opts
    local windows = hl.get_windows() or {}

    if not opts.enabled then
        release_all(windows)
        return
    end

    local groups = collect(windows)
    local present = {}
    for _, win in ipairs(windows) do present[win.address] = true end
    for address in pairs(manual) do
        if not present[address] then manual[address] = nil end
    end

    local released = false
    for wsid, address in pairs(fitted) do
        local list = groups[wsid]
        if not list or #list ~= 1 or list[1].address ~= address then
            if release_workspace(windows, wsid) then released = true end
        end
    end
    for wsid, list in pairs(groups) do
        if #list ~= 1 then
            for _, win in ipairs(list) do manual[win.address] = nil end
            if release_workspace(windows, wsid) then released = true end
        end
    end
    if released then
        windows = hl.get_windows() or {}
        groups = collect(windows)
    end

    for wsid, list in pairs(groups) do
        if #list == 1 then
            local win = list[1]
            if not (win.fullscreen and win.fullscreen ~= 0) and not manual[win.address] then
                local address = fitted[wsid]
                if address == win.address then
                    if not win.floating then
                        hl.dispatch(hl.dsp.window.float({ action = "toggle", window = win }))
                    end
                    fit_window(win, opts)
                else
                    if not win.floating then
                        hl.dispatch(hl.dsp.window.float({ action = "toggle", window = win }))
                    end
                    fitted[wsid] = win.address
                    fit_window(win, opts)
                end
            end
        end
    end
end

local function toggle(win)
    if not win or not last_opts.enabled or is_special(win) then return false end
    if win.fullscreen and win.fullscreen ~= 0 then return false end
    local id = win.workspace and tonumber(win.workspace.id)
    if not id or id <= 0 then return false end
    local groups = collect(hl.get_windows() or {})
    local list = groups[id]
    if not list or #list ~= 1 or list[1].address ~= win.address then return false end

    if win.floating and fitted[id] == win.address then
        hl.dispatch(hl.dsp.window.float({ action = "toggle", window = win }))
        fitted[id] = nil
        manual[win.address] = true
        return true
    end
    if not win.floating then
        manual[win.address] = nil
        hl.dispatch(hl.dsp.window.float({ action = "toggle", window = win }))
        fitted[id] = win.address
        fit_window(win, last_opts)
        return true
    end
    return false
end

local module = {
    apply = apply,
    toggle = toggle,
    is_special = is_special,
}
return setmetatable(module, {
    __call = function(_, opts) return apply(opts) end,
})
