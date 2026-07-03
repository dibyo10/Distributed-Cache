math.randomseed(os.time())
request = function()
  local k = math.random(1, 1000)
  wrk.method = "POST"
  wrk.body = '{"key":"key' .. k .. '","value":"v"}'
  return wrk.format("POST", "/set")
end