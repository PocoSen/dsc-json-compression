local utils = {}

-- 定义一个函数来递归打印表的内容
function utils.print_table_format(tbl, indent)
    indent = indent or 0
    local indent_str = string.rep(" ", indent)

    -- 检查传入的是否是表
    if type(tbl) ~= "table" then
        print(indent_str .. tostring(tbl))
        return
    end

    print(indent_str .. "{")
    for key, value in pairs(tbl) do
        local key_str = tostring(key)
        if type(value) == "table" then
            print(indent_str .. "  [" .. key_str .. "] = ")
            utils.print_table_format(value, indent + 4)
        else
            local value_str = tostring(value)
            print(indent_str .. "  [" .. key_str .. "] = " .. value_str .. ",")
        end
    end
    print(indent_str .. "}")
end

function utils.get_table_str(tbl)
    local function serialize_table(tbl)
        local result = "{"
        local first = true
        for key, value in pairs(tbl) do
            if not first then
                result = result .. ", "
            end
            first = false
            local key_str = tostring(key)
            if type(value) == "table" then
                result = result .. "[" .. key_str .. "] = " .. serialize_table(value)
            else
                local value_str = tostring(value)
                result = result .. "[" .. key_str .. "] = " .. value_str
            end
        end
        result = result .. "}"
        return result
    end

    if type(tbl) == "table" then
        return serialize_table(tbl)
    else
        return tostring(tbl)
    end
end

function utils.print_table(tbl)
    local function serialize_table(tbl)
        local result = "{"
        local first = true
        for key, value in pairs(tbl) do
            if not first then
                result = result .. ", "
            end
            first = false
            local key_str = tostring(key)
            if type(value) == "table" then
                result = result .. "[" .. key_str .. "] = " .. serialize_table(value)
            else
                local value_str = tostring(value)
                result = result .. "[" .. key_str .. "] = " .. value_str
            end
        end
        result = result .. "}"
        return result
    end

    if type(tbl) == "table" then
        print(serialize_table(tbl))
    else
        print(tostring(tbl))
    end
end

function utils.print_table_hex(tbl)
    local function to_hex_string(str)
        local hex_str = ""
        for i = 1, #str do
            hex_str = hex_str .. string.format("%02X", string.byte(str, i))
            if i < #str then
                hex_str = hex_str .. " "
            end
        end
        return hex_str
    end

    local function serialize_table(tbl)
        local result = "{"
        local first = true
        for key, value in pairs(tbl) do
            if not first then
                result = result .. ", "
            end
            first = false
            local key_str = tostring(key)
            if type(value) == "table" then
                result = result .. "[" .. key_str .. "] = " .. serialize_table(value)
            elseif type(value) == "string" then
                result = result .. "[" .. key_str .. "] = " .. to_hex_string(value)
            else
                local value_str = tostring(value)
                result = result .. "[" .. key_str .. "] = " .. value_str
            end
        end
        result = result .. "}"
        return result
    end

    if type(tbl) == "table" then
        print(serialize_table(tbl))
    else
        print(tostring(tbl))
    end
end

function utils.table_size(tbl)
    local size = 0

    local function size_of(value)
        if type(value) == "number" then
            return 8 -- 假设是双精度浮点数
        elseif type(value) == "boolean" then
            return 1
        elseif type(value) == "string" then
            return #value                  -- 字符串的长度
        elseif type(value) == "table" then
            return utils.table_size(value) -- 递归计算表的大小
        else
            return 0                       -- 其他类型不处理
        end
    end

    for key, value in pairs(tbl) do
        size = size + size_of(key) + size_of(value)
    end

    return size
end

-- 将16进制字符串转换为字节数组
function utils.hex_to_bytes(hex)
    local bytes = {}
    for i = 1, #hex, 2 do
        local hex_byte = hex:sub(i, i + 1)
        table.insert(bytes, tonumber(hex_byte, 16))
    end
    return bytes
end

-- 将字节数组转换为 ASCII 字符串
function utils.bytes_to_ascii_string(bytes)
    local ascii_str = ""

    for i = 1, #bytes do
        ascii_str = ascii_str .. string.char(bytes[i])
    end
    return ascii_str
end

-- 将字符串的ascii组合成为hex字符串
function utils.str_to_ascii_with_hex(str)
    local hex_str = ""
    for i = 1, #str do
        local c = str:sub(i, i)
        local hex_value = string.format("%02X", string.byte(c))
        hex_str = hex_str .. hex_value .. " "
    end
    return hex_str:sub(1, -2) -- 移除最后一个多余的空格
end

return utils
