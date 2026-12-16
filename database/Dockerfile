FROM postgres@sha256:69bacad2d537e24ac7f3e54cf875c3f0c2e8a985a40db3f63d27ab777748cd67

#RUN rm /usr/local/bin/gosu

COPY --chmod=0444 init.sql /docker-entrypoint-initdb.d/01-init.sql

COPY --chmod=0555 create-app-user.sh /docker-entrypoint-initdb.d/02-create-app-user.sh

USER 70:70