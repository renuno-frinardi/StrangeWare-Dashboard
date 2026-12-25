# First image setup
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY routing/go.mod routing/main.go ./

# Target host os
ARG TARGETOS
ARG TARGETARCH
RUN mkdir -p /out \
    && CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
       go build -trimpath -o /out/strangeware-frontend .

# Copy build image to deployed image
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/strangeware-frontend /strangeware-frontend
COPY index.html /site/index.html
COPY assets/ /site/assets/
COPY css/ /site/css/
COPY js/ /site/js/

# Expose and setup ENV
ENV SW_FRONTEND_ADDR=0.0.0.0:3000 SW_FRONTEND_DIR=/site
USER 10001:10001
EXPOSE 3000
ENTRYPOINT ["/strangeware-frontend"]
