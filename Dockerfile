FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/notification-service_linux_${TARGETARCH} /notification-service
ENTRYPOINT ["/notification-service"]
CMD ["help"]
