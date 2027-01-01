local utils = require "utils"

local function xor(plaintext, key)
    local result = {}
    key = string.fromHex(crypto.sha256(key))

    print("key", key, type(key))
    print("plaintext", utils.str_to_ascii_with_hex(plaintext))

    local key_len = #key
    local text_len = #plaintext

    for i = 1, text_len do
        -- 计算对应key中的位置
        local j = i % key_len
        if j == 0 then
            j = key_len
        end

        local byte_text = string.byte(plaintext, i)
        local byte_key = string.byte(key, j)
        local xor_byte = bit32.bxor(byte_text, byte_key)

        table.insert(result, string.char(xor_byte))
    end

    return table.concat(result)
end

local function versionEncode(version, length)
    local ver = (version & 0x07) << 5

    if length <= 23 then
        -- 直接返回长度值
        return string.char(ver|length)
    elseif length <= 255 then
        -- 1字节长度
        return string.char(ver|24) .. string.char(length)
    elseif length <= 65535 then
        -- 2字节长度
        return string.char(ver|25) .. string.char(math.floor(length / 256)) .. string.char(length % 256)
    elseif length <= 4294967295 then
        -- 4字节长度
        return string.char(ver|26) ..
            string.char(
                math.floor(length / 16777216),
                math.floor(length / 65536) % 256,
                math.floor(length / 256) % 256,
                length % 256
            )
    else
        error("versionEncode error: length too big")
    end
end

local function encode(key, version, paylod)
    -- 字符串按位异或
    local cipher = xor(paylod, key)
    print("cipher:", utils.str_to_ascii_with_hex(cipher))

    -- 构造byteHead
    local byte_head = versionEncode(version, #cipher)

    return byte_head .. cipher
end


return {
    encode = encode
}
