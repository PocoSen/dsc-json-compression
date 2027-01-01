local cf_dsc = {}

local utils = require "utils"

local cbor = require "cbor"
local dict_replace_arr, dict_replace_obj, dict_replace

function cf_dsc.compress(data, dict)
    local json_data = json.decode(data)
    if json_data == nil then
        log.error("jsonStr is illegal: ", data)
        return nil
    end

    print("json_data:", data, "len:", #data)

    -- 进行字典替换 字典替换为不完全替换
    local replaced_data = dict_replace(json_data, dict)
    if replaced_data == nil then
        log.error("replace failed: ", data)
        return nil
    end
    print("rep:", utils.get_table_str(replaced_data))

    -- CBOR编码
    local cbor_data = cbor.encode(replaced_data)
    if cbor_data == nil then
        log.error("cbor encode failed:", data)
        return nil
    end
    print("cbor:", utils.str_to_ascii_with_hex(cbor_data), "len:", #cbor_data)


    -- 压缩
    local fastlz_data = fastlz.compress(cbor_data)
    if fastlz_data == nil then
        log.error("fastlz encode failed:", data)
    end
    print("fastlz", utils.str_to_ascii_with_hex(fastlz_data), "len:", #fastlz_data)

    return fastlz_data
end

-- 数组对象替换
dict_replace_arr = function(json_arr, dict)
    -- 若json_data为空则不替换
    if json_arr == nil then
        return nil
    end

    -- 若dict为空则返回原JSON
    if dict == nil then
        return json_arr
    end

    local replacedJson = {}

    -- 需要判断每一个value是否为table
    for key, value in pairs(json_arr) do
        -- 判断value类型
        if type(value) == "table" then -- table进行递归处理
            local sub_key = next(value)

            -- 判断table中的元素是数组还是对象
            if type(sub_key) == "number" then     -- value是一个数组
                replacedJson[key] = dict_replace_arr(value, dict)
            elseif type(sub_key) == "string" then -- value是一个对象
                replacedJson[key] = dict_replace_obj(value, dict)
            elseif type(sub_key) == "nil" then    -- value 是 nil
                replacedJson[key] = {}
            else
                log.error("dict_replace_arr unknow type:", type(next(value)))
            end
        else -- 只要不是table 则不进行递归处理
            replacedJson[key] = value
        end
    end

    replacedJson = setmetatable(replacedJson, { __tocbor = cbor.type_encoders.array })
    return replacedJson
end

-- 处理 对象
dict_replace_obj = function(json_obj, dict)
    -- 若json_data为空则不替换
    if json_obj == nil then
        return nil
    end

    -- 若dict为空则返回原JSON
    if dict == nil then
        return json_obj
    end

    local replacedJson = {}

    for key, value in pairs(json_obj) do
        -- 尝试进行Key替换
        local newkey = dict[key] or key

        -- 判断value类型
        if type(value) == "table" then -- table进行递归处理
            local sub_key = next(value)

            -- 判断table中的元素是数组还是对象
            if type(sub_key) == "number" then     -- value是一个数组
                replacedJson[newkey] = dict_replace_arr(value, dict)
            elseif type(sub_key) == "string" then -- value是一个对象
                replacedJson[newkey] = dict_replace_obj(value, dict)
            elseif type(sub_key) == "nil" then    -- value nil
                replacedJson[newkey] = setmetatable({}, { __tocbor = cbor.type_encoders.map })
            else
                log.error("dict_replace_obj unknow type:", type(next(value)))
            end
        else -- 只要不是table 则不进行递归处理
            replacedJson[newkey] = value
        end
    end

    replacedJson = setmetatable(replacedJson, { __tocbor = cbor.type_encoders.map })
    return replacedJson
end

-- 定义 dict_replace 函数
dict_replace = function(json_data, dict)
    -- 若json_data为空则不替换
    if json_data == nil then
        return nil
    end

    -- 若dict为空则返回原JSON
    if dict == nil then
        return json_data
    end

    local replacedJson = {}

    -- 对JSON顶层进行处理
    for key, value in pairs(json_data) do
        -- 尝试进行Key替换
        local newkey = dict[key] or key

        -- 判断value类型
        if type(value) == "table" then -- table进行递归处理
            local sub_key = next(value)

            -- 判断table中的元素是数组还是对象
            if type(sub_key) == "number" then     -- value是一个数组
                replacedJson[newkey] = dict_replace_arr(value, dict)
            elseif type(sub_key) == "string" then -- value是一个对象
                replacedJson[newkey] = dict_replace_obj(value, dict)
            elseif type(sub_key) == "nil" then    -- value是 nil
                replacedJson[newkey] = setmetatable({}, { __tocbor = cbor.type_encoders.map })
            else
                log.error("dict_replace unknow type:", type(next(value)))
            end
        else -- 只要不是table 则不进行递归处理
            replacedJson[newkey] = value
        end
    end

    replacedJson = setmetatable(replacedJson, { __tocbor = cbor.type_encoders.map })
    return replacedJson
end

return cf_dsc
