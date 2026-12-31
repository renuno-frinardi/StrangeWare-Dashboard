# First image setup
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src

# Setup file
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/

# Target host os
ARG TARGETOS
ARG TARGETARCH
RUN mkdir -p /out/data \
    && CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
       go build -trimpath -tags timetzdata -o /out/strangeware-backend .

# Copy build image to deployed image
FROM scratch
COPY --from=build /out/strangeware-backend /strangeware-backend
COPY --chown=10001:10001 --from=build /out/data/ /data/

# Expose and setup ENV
ENV SW_NETWORK_STATE_FILE=/data/network-state.json
ENV SW_TEMPERATURE_STATE_FILE=/data/temperature-history.json
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/strangeware-backend"]
