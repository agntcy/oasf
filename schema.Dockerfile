# Copyright AGNTCY Contributors (https://github.com/agntcy)
# SPDX-License-Identifier: Apache-2.0

# Data-only image holding one OASF schema under /schema, for the oasf-server
# image to mount. Build it with the schema/ directory as the context:
#
#   docker build -f schema.Dockerfile -t oasf-schema schema
#
# Kubernetes can mount it two ways:
# - as an init container that runs `cp -R /schema/. <emptyDir>`, which is why
#   the base is a static busybox rather than scratch;
# - as an image volume with `subPath: schema`, where nothing in it runs.

ARG base_image=busybox:1.38.0-musl@sha256:d08c8fa1bd2ff48a2e28bab531d5076edf66eed42730a526557206210ebe529c

FROM ${base_image}

# schema/test holds the schema test suite and the example extension, which a
# released schema must not serve.
COPY --exclude=test --exclude=.gitignore . /schema

USER 65534:65534
WORKDIR /schema
