-- control.lua for save-stats-every-tick mod

-- Main function
function save_stats(tick)
    global = global or {}
    global.storage = global.storage or {}

    local storage = global.storage
    storage.game_id = 11111 

    local data = {}
    data['game_id'] = storage.game_id
    data['in_game_time'] = tick

    -- Rockets launched 
    data['rockets_launched'] = game.forces["player"].rockets_launched

    local player = nil
    local playersForce = nil
    for _, p in pairs(game.players) do
        if p.force ~= nil then
            player = p
            playersForce = p.force
            break
        end
    end
    local playersSurface = nil
    for _, p in pairs(game.players) do
        if p.surface ~= nil then
            playersSurface = p.surface
            break
        end
    end
    if playersSurface and playersSurface.has_global_electric_network then
        playersSurface.destroy_global_electric_network()
    end

    if player and not storage.static_pole then
        local e_pole = player.surface.create_entity{name = "big-electric-pole", position = {0,0}, force = player.force}
        e_pole.destructible = false
        e_pole.minable = false
        storage.static_pole = e_pole
    end

    if playersForce then
        data['kill'] = {}
        local killTotals = {}
        -- Aggregate kill stats from all surfaces
        for surface_name, _ in pairs(game.surfaces) do
            local killStats = playersForce.get_kill_count_statistics(surface_name)
            for key, value in pairs(killStats.input_counts) do
                killTotals[key] = (killTotals[key] or 0) + value
            end
        end
        for key, value in pairs(killTotals) do
            table.insert(data['kill'], {item = key, amount = value})
        end

        data['items'] = {}
        data['items_output'] = {}
        local itemInputTotals = {}
        local itemOutputTotals = {}
        -- Aggregate item production stats from all surfaces
        for surface_name, _ in pairs(game.surfaces) do
            local prodStats = playersForce.get_item_production_statistics(surface_name)
            for key, value in pairs(prodStats.input_counts) do
                itemInputTotals[key] = (itemInputTotals[key] or 0) + value
            end
            for key, value in pairs(prodStats.output_counts) do
                itemOutputTotals[key] = (itemOutputTotals[key] or 0) + value
            end
        end
        for key, value in pairs(itemInputTotals) do
            table.insert(data['items'], {item = key, amount = value})
        end
        for key, value in pairs(itemOutputTotals) do
            table.insert(data['items_output'], {item = key, amount = value})
        end

        data['fluids'] = {}
        local fluidTotals = {}
        -- Aggregate fluid production stats from all surfaces
        for surface_name, _ in pairs(game.surfaces) do
            local fluidStats = playersForce.get_fluid_production_statistics(surface_name)
            for key, value in pairs(fluidStats.input_counts) do
                fluidTotals[key] = (fluidTotals[key] or 0) + value
            end
        end
        for key, value in pairs(fluidTotals) do
            table.insert(data['fluids'], {item = key, amount = value})
        end

        data['build'] = {}
        local buildTotals = {}
        -- Aggregate build stats from all surfaces
        for surface_name, _ in pairs(game.surfaces) do
            local buildStats = playersForce.get_entity_build_count_statistics(surface_name)
            for key, value in pairs(buildStats.output_counts) do
                buildTotals[key] = (buildTotals[key] or 0) + value
            end
        end
        for key, value in pairs(buildTotals) do
            table.insert(data['build'], {item = key, amount = value})
        end
    end

    if storage.static_pole and storage.static_pole.valid then
        -- Conversion from J / s to KW / h
        data['electric'] = {}
        local elecStats = storage.static_pole.electric_network_statistics
        for key, value in pairs(elecStats.output_counts) do
            table.insert(data['electric'], {item = key, amount = (value / 1000 / 3600)})
        end
    end

    local jsondata = helpers.table_to_json(data)
    game.print("Saved stats 4")
    helpers.write_file("stats_".. storage.game_id .. ".json", jsondata)
end

-- Register event to run every tick
script.on_nth_tick(900, function(event)
    if event.tick % 1800 == 0 then
        save_stats(event.tick)
    end
end)