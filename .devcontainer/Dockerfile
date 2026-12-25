FROM golang:1.27.5-bookworm AS go

FROM mcr.microsoft.com/devcontainers/go:2.3.7-1.27-bookworm

ENV PATH="/go/bin:${PATH}"
# The Go of the base image is older than go.mod requires, and GOTOOLCHAIN=local
# keeps it from downloading a newer one.
RUN rm -rf /usr/local/go
COPY --from=go /usr/local/go /usr/local/go
# Named volumes inherit ownership from these paths on first use.
RUN mkdir -p /workspaces/wat /home/vscode/.claude \
	&& chown -R vscode:vscode /workspaces /home/vscode/.claude
# The build uses its own caches, so root owns none of the user's Go directories.
RUN GOPATH=/tmp/go GOCACHE=/tmp/go/cache GOBIN=/usr/local/bin \
	go install github.com/sviatsviatsviat/opinionated/changelog@v0.4.0 \
	&& go install github.com/sviatsviatsviat/opinionated/adr@v0.1.0 \
	&& rm -rf /tmp/go
