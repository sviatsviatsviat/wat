FROM mcr.microsoft.com/devcontainers/go:2.3.7-1.27-bookworm

ENV PATH="/go/bin:${PATH}"
# Named volumes inherit ownership from these paths on first use.
RUN mkdir -p /workspaces/wat /home/vscode/.claude \
	&& chown -R vscode:vscode /workspaces /home/vscode/.claude
# The build uses its own caches, so root owns none of the user's Go directories.
# It downloads the toolchain the tool needs, as the one of the image can be older.
RUN GOTOOLCHAIN=auto GOPATH=/tmp/go GOCACHE=/tmp/go/cache GOBIN=/usr/local/bin \
	go install github.com/sviatsviatsviat/opinionated/changelog@v0.1.0 \
	&& rm -rf /tmp/go
