#!/usr/bin/env bash

# Copyright 2026 The OpenSSF Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

set -o errexit
set -o nounset
set -o pipefail

REPO_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "${REPO_ROOT}"

echo "Running tests..."
go test -v ./generator/...

echo ""
echo "Verifying generated docs are up to date..."

# Save current state of generated files
tmpdir=$(mktemp -d)
trap "rm -rf ${tmpdir}" EXIT

# Files to check
get_interesting_files() {
    find . \( \
        -name "groups.yaml" -o \
        -path "./wg-*/README.md" -o \
        -path "./project-*/README.md" -o \
        -path "./sig-*/README.md" -o \
        -path "./committee-*/README.md" -o \
        -name "group-list.md" \
    \) -not -path "./generator/*" | sort
}

# Copy current state
for f in $(get_interesting_files); do
    mkdir -p "${tmpdir}/$(dirname "${f}")"
    cp "${f}" "${tmpdir}/${f}"
done

# Regenerate
go run ./generator/app.go

# Compare
ret=0
for f in $(get_interesting_files); do
    if ! diff -q "${tmpdir}/${f}" "${f}" > /dev/null 2>&1; then
        echo "ERROR: ${f} is out of date. Please run 'make generate' and commit the results."
        ret=1
    fi
done

# Restore original files
for f in $(get_interesting_files); do
    if [ -f "${tmpdir}/${f}" ]; then
        cp "${tmpdir}/${f}" "${f}"
    fi
done

if [ ${ret} -ne 0 ]; then
    echo ""
    echo "FAIL: Generated files are out of date."
    exit 1
fi

echo "OK: All generated files are up to date."
