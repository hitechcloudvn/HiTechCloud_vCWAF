package = "ingress-nginx-hitechcloud-vcwaf"
version = "1.0.4-1"
source = {
   url = "git+https://github.com/hitechcloudvn/HiTechCloud_vCWAF.git", dir = "sdk/ingress-nginx"
}
description = {
   summary = "Ingress-Nginx plugin for HiTechCloud vCWAF Web Application Firewall",
   homepage = "https://github.com/hitechcloudvn/HiTechCloud_vCWAF/tree/main/sdk/ingress-nginx",
   license = "Apache License 2.0",
   maintainer = "Xiaobing Wang <xiaobing.wang@hitechcloud.vn>"
}
dependencies = {
   "lua-resty-t1k >= 1.1.5"
}
build = {
   type = "builtin",
   modules = {
       ["hitechcloud_vcwaf.main"] = "lib/hitechcloud-vcwaf/main.lua"
   }
}
