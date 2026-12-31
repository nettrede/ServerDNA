ARG BASE=ubuntu:24.04
FROM ${BASE}
ARG ARCH
COPY dist/serverdna_*_${ARCH}.deb /srv/serverdna.deb
RUN apt-get update && apt-get install -y --no-install-recommends python3 strace && dpkg -i /srv/serverdna.deb && dpkg -r serverdna && test ! -e /usr/bin/serverdna && dpkg -i /srv/serverdna.deb
COPY files/smoke.sh files/trace.sh /srv/
USER 65534:65534
CMD ["sh","/srv/smoke.sh"]
