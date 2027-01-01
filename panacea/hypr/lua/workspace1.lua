local fitted = nil

local function find_window(windows, address)
    for _, win in ipairs(windows) do
        if win.address == address then return win end
    end
end

local function release(windows)
    if not fitted then return end
    local win = find_window(windows, fitted)
    if win and win.floating then
        hl.dispatch(hl.dsp.window.float({ action = "toggle", window = win }))
    end
    fitted = nil
end

local function coord_pair(v, k1, k2, i1, i2)
    if type(v) ~= "table" then return nil, nil end
    return v[k1] or v[i1], v[k2] or v[i2]
end

local function size_pair(v)
    if type(v) ~= "table" then return nil, nil end
    return v.w or v.x or v[1], v.h or v.y or v[2]
end

return function(opts)
    opts = opts or {}
    local windows = hl.get_windows() or {}
    local ws1 = {}
    for _, win in ipairs(windows) do
        if win.mapped ~= false and win.hidden ~= true
           and win.workspace and win.workspace.id == 1 then
            table.insert(ws1, win)
        end
    end

    if not opts.enabled then
        release(windows)
        return
    end

    if #ws1 ~= 1 then
        release(windows)
        return
    end

    local win = ws1[1]
    if win.fullscreen and win.fullscreen ~= 0 then
        release(windows)
        return
    end

    if fitted == win.address then
        if not win.floating then
            fitted = nil
            return
        end
    elseif win.floating then
        return
    else
        release(windows)
        hl.dispatch(hl.dsp.window.float({ action = "toggle", window = win }))
        fitted = win.address
    end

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
