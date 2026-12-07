# The image workflow's fixture (image-fixture.yml): a RUN step on the target's architecture, and
# a binary cross-compiled outside the image, copied from its platform's folder of dist/.
FROM alpine:3.22
RUN apk add --no-cache file
ARG TARGETOS TARGETARCH
# An artifact keeps no file mode: the binary is made executable here.
COPY --chmod=0755 dist/${TARGETOS}_${TARGETARCH}/hello /hello
# The RUN steps run natively: uname matches the platform the image is built for.
RUN case "$TARGETARCH" in amd64) m=x86_64 ;; arm64) m=aarch64 ;; esac \
 && test "$(uname -m)" = "$m" \
 && test "$(/hello)" = "$TARGETOS/$TARGETARCH"
ENTRYPOINT ["/hello"]
