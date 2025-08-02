FROM alpine:latest

# set the time zone to Beijing Time in the Eastern 8th Time Zone
RUN apk add --no-cache tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app

# set build arg for platform
ARG TARGETPLATFORM

# copy all binaries into image
COPY gmail-system-amd64 .
COPY gmail-system-arm64 .

# select binary according to platform
RUN if [ "$TARGETPLATFORM" = "linux/amd64" ]; then cp gmail-system-amd64 gmail-system; elif [ "$TARGETPLATFORM" = "linux/arm64" ]; then cp gmail-system-arm64 gmail-system; fi

# copy docs and support files
COPY docs ./docs
COPY support-files ./support-files

EXPOSE 8000

# set entrypoint 
ENTRYPOINT ["./gmail-system"]
