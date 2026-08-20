# Usage:
#   docker build -t hitechcloud-vietnam/HiTechCloud_vCWAF-detector:t1k-ci-1.6.0 .
#   docker push hitechcloud-vietnam/HiTechCloud_vCWAF-detector:t1k-ci-1.6.0
FROM hitechcloud-vietnam/HiTechCloud_vCWAF-detector:1.6.0

RUN sed -i "s/^# bind_addr/bind_addr/; s/^# listen_port/listen_port/; s/^bind_addr: unix/# bind_addr: unix/;" /detector/snserver.yml
