# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
#
# The OSS-Fuzz Go builder ClusterFuzzLite compiles the fuzz targets in,
# pinned by digest. The image of 2026-12-26.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:ae0f88057e6e43e8dba06f9e78e89ad10005ff6db5893f14eba61a26110272d7

COPY . $SRC/draft
WORKDIR $SRC/draft
COPY .clusterfuzzlite/build.sh $SRC/
