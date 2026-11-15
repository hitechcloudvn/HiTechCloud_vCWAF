package = "ingress-nginx-hitechcloud-vcwaf"
version = "1.0.3-1"
source = {
   url = "git://github.com/xbingW/ingress-nginx-hitechcloud-vcwaf.git"
}
description = {
   summary = "Ingress-Nginx plugin for HiTechCloud vCWAF Web Application Firewall",
   homepage = "https://github.com/xbingW/ingress-nginx-hitechcloud-vcwaf",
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
