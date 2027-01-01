local TransportDSC   = {}
TransportDSC.__index = TransportDSC

local TAG            = "TransportDSC"

local cf_dsc         = require("cf.dsc")
local frame_dsc      = require("frame.dsc")

function TransportDSC.create(adapter, host, port, ssl, isipv6)
    local self = setmetatable({}, TransportDSC)
    self.dict = {}                 -- 全局字典
    self.dict_version = 0          -- 全局版本号
    self.dict_checksum = ''        -- 0号的密钥是空的

    self.client_id = ""            -- MQTT客户端ID
    self.dict_subscribe_topic = "" -- 字典下发订阅主题

    self.event_handlers = {}       -- 存储事件回调的表

    self.mqttc = mqtt.create(adapter, host, port, ssl, isipv6)

    self.updateLocalDict = function(topic, payload)
        log.info(TAG, "Received data: topic=%s, payload=%s", topic, payload)

        local dictRec = json.decode(payload)
        if dictRec == nil then
            log.error(TAG, "Failed to decode JSON payload")
            return
        end

        log.info(TAG, "version=%d, checksum=%s", dictRec["version"], dictRec["checksum"])

        -- 判断version、checksum是否存在
        if dictRec["version"] == nil or dictRec["checksum"] == nil then
            log.warn(TAG, "Illegal dictionary data")
            return
        end

        -- 满足条件全量更新
        if dictRec["version"] ~= self.dict_version or dictRec["checksum"] ~= self.dict_checksum then
            self.dict = {}
            self.dict_version = dictRec["version"]
            self.dict_checksum = dictRec["checksum"]
            log.info(TAG, "Full update")
        end

        -- 增量更新字典
        log.info(TAG, "Incremental update")
        for key, value in pairs(dictRec["dict"]) do
            self.dict[key] = value
            log.info(TAG, "Update key=%s, value=%s", key, value)
        end
    end

    -- 设置MQTT客户端的事件回调分发
    self.mqttc:on(function(mqtt_client, event, data, payload)
        -- 获取对应事件的处理函数并调用
        local handler = self.event_handlers[event]

        -- 本层私有逻辑
        if event == "conack" then
            -- 服务器鉴权完成,mqtt连接已经建立, 可以订阅和发布数据了,没有附加数据
            log.info(TAG, 'mqtt connected')
            -- 订阅字典下发订阅主题
            mqtt_client:subscribe(self.dict_subscribe_topic)
            sys.publish("tdsc_conack")
        elseif event == "recv" then
            -- 接收到数据,由服务器下发, data为topic值(string), payload为业务数据(string).metas是元数据(table), 一般不处理.
            if data == self.dict_subscribe_topic then
                -- 接收到字典下发数据，不使用用户代码进行处理
                self.updateLocalDict(data, payload)
                return
            end
        elseif event == "sent" then
            -- 发送完成, qos0会马上通知, qos1/qos2会在服务器应答会回调, data为消息id
        elseif event == "disconnect" then
            -- 服务器断开连接,网络问题或服务器踢了客户端,例如clientId重复,超时未上报业务数据
        elseif event == "pong" then
            -- 收到服务器心跳应答,没有附加数据
        end

        -- 用户自定义逻辑
        if handler then
            handler(mqtt_client, data, payload)
        end
    end)

    return self
end

function TransportDSC:auth(client_id, username, password, cleanSession)
    self.client_id = client_id
    self.dict_subscribe_topic = "/dsc/d/" .. client_id
    self.mqttc:auth(client_id, username, password, cleanSession)
end

function TransportDSC:publish(topic, data, qos, retain)
    local compressedData = cf_dsc.compress(data, self.dict)

    if compressedData == nil then -- 若压缩失败则原样推送
        return self.mqttc:publish(topic, data, qos, retain)
    end

    -- 压缩成功则构造DSC传输帧进行推送
    data = frame_dsc.encode(self.dict_checksum, self.dict_version, compressedData)
    return self.mqttc:publish(topic, data, qos, retain)
end

--[[
event可能出现的值有
  conack -- 服务器鉴权完成,mqtt连接已经建立, 可以订阅和发布数据了,没有附加数据
  recv   -- 接收到数据,由服务器下发, data为topic值(string), payload为业务数据(string).metas是元数据(table), 一般不处理.
             -- metas包含以下内容
             -- qos 取值范围0,1,2
             -- retain 取值范围 0,1
             -- dup 取值范围 0,1
  sent   -- 发送完成, qos0会马上通知, qos1/qos2会在服务器应答会回调, data为消息id
  disconnect -- 服务器断开连接,网络问题或服务器踢了客户端,例如clientId重复,超时未上报业务数据
  pong   -- 收到服务器心跳应答,没有附加数据
]]
function TransportDSC:on(event, callback)
    self.event_handlers[event] = callback
end

function TransportDSC:subscribe(topic, qos)
    return self.mqttc:subscribe(topic, qos)
end

function TransportDSC:unsubscribe(topic)
    self.mqttc:unsubscribe(topic)
end

function TransportDSC:debug(onoff)
    self.mqttc:debug(onoff)
end

function TransportDSC:keepalive(time)
    self.mqttc:keepalive(time)
end

function TransportDSC:connect()
    return self.mqttc:connect()
end

function TransportDSC:disconnect()
    return self.mqttc:disconnect()
end

function TransportDSC:autoreconn(reconnect, reconnect_time)
    self.mqttc:autoreconn(reconnect, reconnect_time)
end

function TransportDSC:close()
    return self.mqttc:close()
end

function TransportDSC:ready()
    return self.mqttc:ready()
end

function TransportDSC:state()
    return self.mqttc:state()
end

function TransportDSC:will(topic, payload, qos, retain)
    return self.mqttc:will(topic, payload, qos, retain)
end

return TransportDSC
