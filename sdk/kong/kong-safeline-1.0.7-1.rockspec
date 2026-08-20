package = "kong-hitechcloud-vcwaf"
version = "1.0.7-1"
source = {
   url = "git://github.com/chaitin/kong-hitechcloud-vcwaf.git",
}
description = {
   summary = "Kong plugin for HiTechCloud vCWAF Web Application Firewall",
   homepage = "https://github.com/hitechcloud-vietnam/HiTechCloud_vCWAF",
   license = "Apache License 2.0",
   maintainer = "Xiaobing Wang <xiaobing.wang@chaitin.com>"
}
dependencies = {
   "lua-resty-t1k >= 1.1.5"
}
build = {
   type = "builtin",
   modules = {
      ["kong.plugins.hitechcloud_vcwaf.handler"] = "kong/plugins/hitechcloud-vcwaf/handler.lua",
      ["kong.plugins.hitechcloud_vcwaf.schema"] = "kong/plugins/hitechcloud-vcwaf/schema.lua"
   }
}
