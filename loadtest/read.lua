math.randomseed(os.time())
request = function()
  local k = math.random(1, 1000)
  return wrk.format("GET", "/get?key=key" .. k)
end