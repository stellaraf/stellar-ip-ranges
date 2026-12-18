<div align="center">
  <br/>
  <img src="https://res.cloudinary.com/stellaraf/image/upload/v1604277355/stellar-logo-gradient.svg" width="300" />
  <br/>
  <h3><a href="https://vercel.com" target="_blank">Vercel</a> Serverless Function for Serving Stellar's IP Ranges</a></h3>
</div>

## Go dependency reports

Open **Actions → Go dependency audit** for the latest report. Stellar’s public ephemeral runner checks same-repository pull requests, pushes to `main`, and the default branch each Monday at 13:27 UTC. You can also run it manually. It has read-only access, makes no dependency changes, and does not block releases.

The summary counts each advisory once and links to its Go vulnerability report. Review function matches first. The scan includes tests, and a call path alone cannot establish production exposure. An incomplete scan has a separate warning.

To reproduce locally with Go 1.26.12, run `go install golang.org/x/vuln/cmd/govulncheck@v1.11.0` and then `CGO_ENABLED=0 GOFLAGS=-mod=readonly govulncheck -test -show verbose ./...`. The local text report exits with status 3 for vulnerable function matches.
