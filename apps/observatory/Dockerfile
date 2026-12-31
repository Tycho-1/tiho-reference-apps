# The build image is pinned by digest. When you update Java, change the tag and the digest together.
FROM eclipse-temurin:21-jdk@sha256:a23dfdaf46f0fed2a5332565fe504fc02cfe0149ca68f6a58722ab96020cf68d AS build

RUN apt-get update \
 && apt-get upgrade -y \
 && apt-get install -y --no-install-recommends curl ca-certificates \
 && rm -rf /var/lib/apt/lists/*

ARG SBT_VERSION=1.10.11
RUN curl -fsSL -o /tmp/sbt.tgz "https://github.com/sbt/sbt/releases/download/v${SBT_VERSION}/sbt-${SBT_VERSION}.tgz" \
 && tar -xzf /tmp/sbt.tgz -C /usr/local \
 && rm /tmp/sbt.tgz
ENV PATH="/usr/local/sbt/bin:${PATH}"

WORKDIR /src
COPY build.sbt .
COPY project project
RUN --mount=type=cache,target=/root/.cache/coursier \
    --mount=type=cache,target=/root/.sbt \
    sbt -batch update
COPY src src
RUN --mount=type=cache,target=/root/.cache/coursier \
    --mount=type=cache,target=/root/.sbt \
    sbt -batch stage

FROM eclipse-temurin:21-jre@sha256:29a28010cbba870b62ada5c495c258393aef8476c9ba886059de4901024bbd6b

RUN apt-get update \
 && apt-get upgrade -y \
 && rm -rf /var/lib/apt/lists/* \
 && rm -f /usr/bin/pebble

WORKDIR /app
COPY --from=build /src/target/universal/stage /app
COPY interaction2.html /app/
COPY static /app/static

ENV OBSERVATORY_DATA=/data \
    OBSERVATORY_WORK=/app \
    OBSERVATORY_HOST=0.0.0.0 \
    OBSERVATORY_PORT=8080 \
    HOME=/tmp \
    HADOOP_USER_NAME=observatory \
    JAVA_OPTS="-Xmx4g -Djava.awt.headless=true --add-opens=java.base/java.lang=ALL-UNNAMED --add-opens=java.base/java.lang.invoke=ALL-UNNAMED --add-opens=java.base/java.lang.reflect=ALL-UNNAMED --add-opens=java.base/java.io=ALL-UNNAMED --add-opens=java.base/java.net=ALL-UNNAMED --add-opens=java.base/java.nio=ALL-UNNAMED --add-opens=java.base/java.util=ALL-UNNAMED --add-opens=java.base/java.util.concurrent=ALL-UNNAMED --add-opens=java.base/java.util.concurrent.atomic=ALL-UNNAMED --add-opens=java.base/sun.nio.ch=ALL-UNNAMED --add-opens=java.base/sun.nio.cs=ALL-UNNAMED --add-opens=java.base/sun.security.action=ALL-UNNAMED --add-opens=java.base/sun.util.calendar=ALL-UNNAMED --add-exports=java.base/sun.nio.ch=ALL-UNNAMED --add-opens=java.security.jgss/sun.security.krb5=ALL-UNNAMED"

# 65532 is the nonroot user of the distroless images. The chart also sets it.
# Hadoop refuses to start unless that UID exists in /etc/passwd.
RUN groupadd -g 65532 observatory \
 && useradd -u 65532 -g 65532 -d /tmp -s /usr/sbin/nologin observatory \
 && mkdir -p /app/target /data /tmp/spark \
 && chown -R 65532:65532 /app /data /tmp/spark
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/bin/observatory"]
