-- LuaTools需要PROJECT和VERSION这两个信息
PROJECT            = "DSC Encoder"
VERSION            = "1.0.0"

_G.sys             = require("sys")

local transportDSC = require("transport.dsc")

-- 获取设备的唯一ID
local device_id    = mcu.unique_id():toHex()

local mqtt_host    = "127.0.0.1"
local mqtt_port    = 1883
local client_id    = "D_" .. device_id

-- 设备所推送以及所订阅的主题
local pub_topic    = "/p/" .. device_id .. "/p"
local sub_topic    = "/p/" .. device_id .. "/s"

local client       = nil

sys.taskInit(function()
    -- 默认都等到联网成功
    print('Waiting network ...')
    sys.waitUntil('IP_READY')
    print('Network Connected!')

    client = transportDSC.create(nil, mqtt_host, mqtt_port)

    client:auth(client_id)
    client:connect()
end
)

sys.taskInit(function()
    -- 默认都等到联网成功
    print('Waiting tdsc_conack ...')
    sys.waitUntil('tdsc_conack')
    print('tdsc Connected!')

    local count = 0

    while count < 2 do
        local sampleJson =
        '{"type":1,"reason":1,"age":2,"number":15000,"targetTemp":21,"fanStateMap":[1,1,1,0,0,0,0],"curtainStateMap":[0,0],"tempList":[22.1,23.1,22.5],"activatedStrategy":1,"controlConfig":[[0.1,20,30,[1,2,2,0,0,0,0]],[0.1,20,30,[1,2,2,0,0,0,0]],[0.1,20,30,[1,2,2,0,0,0,0]],[0.1,20,30,[1,2,2,0,0,0,0]],[0.1,20,30,[1,2,2,0,0,0,0]],[0.1,20,30,[1,2,2,0,0,0,0]],[0.1,20,30,[1,2,2,0,0,0,0]],[0.1,20,30,[1,2,2,0,0,0,0]]],"curtainConfig":[[28.5,0.5,30,50],[28.5,0.5,30,50]],"curtainVoltage":[220,219],"lanTemp":[19,20,19,20]}'
        if client then
            client:publish(pub_topic, sampleJson)
        end
        sys.wait(1000) --延时1秒，这段时间里可以运行其他代码
        count = count + 1
    end
end
)

sys.run()
