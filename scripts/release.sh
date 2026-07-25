#!/bin/bash
set -e

# Extract the base version without -dev
current_version=$(grep -oP 'var Version = "\K[0-9]+\.[0-9]+\.[0-9]+' main.go)

if [[ -z "$current_version" ]]; then
    echo "Could not find current version in main.go"
    exit 1
fi

echo "Current development version is $current_version-dev"

# Remove the -dev suffix for the production build
echo "Locking version to $current_version for release..."
sed -i "s/var Version = \"$current_version-dev\"/var Version = \"$current_version\"/" main.go

# Build the production binary
echo "Running production build..."
task build || { 
    echo "Build failed! Reverting version..."
    sed -i "s/var Version = \"$current_version\"/var Version = \"$current_version-dev\"/" main.go
    exit 1 
}

# Increment patch version for the next development cycle
IFS='.' read -r -a version_parts <<< "$current_version"
major="${version_parts[0]}"
minor="${version_parts[1]}"
patch="${version_parts[2]}"
next_patch=$((patch + 1))
next_version="$major.$minor.$next_patch-dev"

echo "Incrementing to next development version: $next_version..."
sed -i "s/var Version = \"$current_version\"/var Version = \"$next_version\"/" main.go

echo "Release complete! Production binary built and version incremented."
