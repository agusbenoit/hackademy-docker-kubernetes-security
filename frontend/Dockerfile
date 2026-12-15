FROM nginx:alpine@sha256:25a0ee122bb000ec1286aa01f6dd34c8e01fb1a2c730e723398c513093cdc2c8

# Upgrade vulnerable packages
RUN apk --no-cache upgrade busybox busybox-binsh ssl_client

# Remove default configuration and content
RUN rm -f /etc/nginx/conf.d/default.conf \
    && rm -rf /usr/share/nginx/html/*

# Copy custom configuration
COPY --chmod=0444 nginx.conf /etc/nginx/nginx.conf

# Copy static content
COPY --chmod=0444 index.html style.css app.js /usr/share/nginx/html/

# Run as non-root
USER 101:101

EXPOSE 8080

ENTRYPOINT ["nginx"]

CMD ["-g", "daemon off;"]