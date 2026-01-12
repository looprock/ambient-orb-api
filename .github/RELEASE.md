# Release Process

## Automated Releases with GoReleaser and GitHub Actions

This project uses GoReleaser and GitHub Actions to automate the release process.

## Creating a Release

### 1. Update Version

Ensure your code is ready for release and all tests pass.

### 2. Create and Push a Git Tag

```bash
# Create a new tag (follow semantic versioning)
git tag -a v1.0.0 -m "Release v1.0.0"

# Push the tag to GitHub
git push origin v1.0.0
```

### 3. Automated Build Process

Once the tag is pushed, GitHub Actions will automatically:

1. **Run Tests** - Verify all tests pass
2. **Build Binaries** - Create binaries for:
   - Linux (amd64, arm64, arm/v7)
   - macOS (amd64, arm64)
   - Windows (amd64)
3. **Create GitHub Release** - With:
   - Release notes from changelog
   - Binary archives (.tar.gz, .zip)
   - Checksums file
4. **Build Docker Images** - For:
   - linux/amd64
   - linux/arm64
5. **Push to GHCR** - Images available at:
   ```
   ghcr.io/yourusername/ambient-orb-api:v1.0.0
   ghcr.io/yourusername/ambient-orb-api:1.0
   ghcr.io/yourusername/ambient-orb-api:1
   ```

## Using Released Artifacts

### Download Binary

Visit the [Releases page](https://github.com/yourusername/ambient-orb-api/releases) and download the appropriate binary for your platform.

```bash
# Example for Linux amd64
wget https://github.com/yourusername/ambient-orb-api/releases/download/v1.0.0/ambient-orb-api_1.0.0_linux_x86_64.tar.gz
tar xzf ambient-orb-api_1.0.0_linux_x86_64.tar.gz
./ambient-orb-api
```

### Pull Docker Image

```bash
# Specific version
docker pull ghcr.io/yourusername/ambient-orb-api:v1.0.0

# Latest release
docker pull ghcr.io/yourusername/ambient-orb-api:latest

# Run container
docker run -d \
  -p 8080:8080 \
  -e NEWS_API_KEY=your_key \
  -e API_KEY=your_api_key \
  -e REDIS_ADDR=redis:6379 \
  ghcr.io/yourusername/ambient-orb-api:v1.0.0
```

## Semantic Versioning

Follow [Semantic Versioning](https://semver.org/):

- **MAJOR** (v2.0.0): Incompatible API changes
- **MINOR** (v1.1.0): New functionality, backwards compatible
- **PATCH** (v1.0.1): Backwards compatible bug fixes

## Pre-releases

For testing releases before official release:

```bash
# Create pre-release tag
git tag -a v1.0.0-rc.1 -m "Release candidate 1"
git push origin v1.0.0-rc.1
```

GoReleaser will automatically mark these as pre-releases on GitHub.

## Manual Release (if needed)

If you need to create a release manually:

```bash
# Install GoReleaser
go install github.com/goreleaser/goreleaser@latest

# Create release locally (testing)
goreleaser release --snapshot --clean

# Create actual release (requires GITHUB_TOKEN)
export GITHUB_TOKEN=your_token
goreleaser release --clean
```

## Rollback

To rollback a release:

1. Delete the tag from GitHub
2. Delete the release from GitHub Releases page
3. Users can continue using previous versions

## Troubleshooting

### Release Failed

Check the GitHub Actions logs for errors:
- Go to Actions tab
- Click on the failed workflow
- Review logs for build or push errors

### Docker Image Not Available

Ensure:
- GITHUB_TOKEN has write:packages permission
- Repository settings allow package publishing
- Image name matches repository name (lowercase)

## Configuration Files

- `.goreleaser.yaml` - GoReleaser configuration
- `.github/workflows/release.yml` - Release workflow
- `.github/workflows/docker.yml` - Docker build workflow (main branch)
- `.github/workflows/test.yml` - Test workflow
