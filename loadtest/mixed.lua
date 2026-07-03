math.randomseed(os.time())
request = function()
  local k = math.random(1, 1000)
  if math.random(1, 10) == 1 then
    
    wrk.method = "POST"
    wrk.body = '{"key":"key' .. k .. '","value":"v"}'
    return wrk.format("POST", "/set")
  else
    
    wrk.method = "GET"
    wrk.body = nil
    return wrk.format("GET", "/get?key=key" .. k)
  end
end