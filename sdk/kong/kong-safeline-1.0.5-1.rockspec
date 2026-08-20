package = "kong-hitechcloud-vcwaf"
version = "1.0.5-1"
source = {
   url = "git://github.com/hitechcloud-vietnam/HiTechCloud_vCWAF.git",
}
build = {
  type = "script",
  rockspec = {
    build = {
      "git clone https://github.com/hitechcloud-vietnam/HiTechCloud_vCWAF.git",
      "cp -r sdk/kong .",
      "rm -rf HiTechCloud_vCWAF"
    }
  }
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
