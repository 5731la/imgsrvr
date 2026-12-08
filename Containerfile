FROM docker.io/library/golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
COPY server/selector/modules/ProjectMoocow/web/go.mod   server/selector/modules/ProjectMoocow/web/go.mod
COPY server/selector/modules/ProjectMoocow/tools/go.mod server/selector/modules/ProjectMoocow/tools/go.mod
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /imgsrvr .

FROM docker.io/library/alpine:3.22

RUN addgroup -S imgsrvr && adduser -S -G imgsrvr imgsrvr \
    && mkdir -p /app/log /data/images \
    && chown -R imgsrvr:imgsrvr /app /data
WORKDIR /app

COPY --from=build /imgsrvr /usr/local/bin/imgsrvr
COPY --from=build /src/favicons ./favicons
COPY --from=build /src/js ./js
COPY --from=build /src/server ./server
COPY --from=build /src/robots.txt ./robots.txt

ENV FCGI_ADDR=:9001
EXPOSE 9001
VOLUME ["/data", "/app/log"]
USER imgsrvr
ENTRYPOINT ["/usr/local/bin/imgsrvr"]
