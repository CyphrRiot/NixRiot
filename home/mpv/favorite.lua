local function clean(s)
    if s == nil then return "" end
    return (tostring(s):gsub("[\t\r\n]+", " "))
end

local function logpath()
    return os.getenv("MPV_FAVORITES_FILE") or (os.getenv("HOME") .. "/.local/share/mpv/favorites.tsv")
end

local function already(path, file)
    local f = io.open(file, "r")
    if not f then return false end
    for line in f:lines() do
        local p = line:match("\t([^\t]*)$")
        if p == path then f:close(); return true end
    end
    f:close(); return false
end

mp.add_key_binding("f", "favorite-track", function()
    local path = mp.get_property("path", "")
    if path == "" then return end
    local meta = mp.get_property_native("metadata") or {}
    local artist = meta["artist"] or meta["ARTIST"] or meta["album_artist"] or ""
    local album = meta["album"] or meta["ALBUM"] or ""
    local title = meta["title"] or meta["TITLE"] or mp.get_property("media-title", "")
    local label = artist ~= "" and (artist .. " - " .. title) or title
    local file = logpath()
    if already(path, file) then
        mp.osd_message("Already favorited: " .. label, 2)
        return
    end
    local f = io.open(file, "a")
    if not f then
        mp.osd_message("Could not save favorite", 2)
        return
    end
    f:write(os.date("%Y-%m-%dT%H:%M:%S"), "\t", clean(artist), "\t", clean(album), "\t", clean(title), "\t", clean(path), "\n")
    f:close()
    mp.osd_message("Favorited: " .. label, 2)
end)
