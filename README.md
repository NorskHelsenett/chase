# CHASE
> Certificate Hunting & Security Enumeration

![frontpage](.github/docs/frontpage.png)

Tool to find security issues for a given domain.
It checks for:
- security headers
- certificate best practices
- screenshots of the domain over time
- exposure of admin pages
- exposure of swagger endpoints

![frontpage](.github/docs/screenshot-2.png)

## Get started
```bash
git clone https://github.com/NorskHelsenett/chase.git
cd chase
code .
```

## Devcontainer

Open with VSCode Devcontainer support

## Setup OIDC (optional)
Create an `.env` file,
```bash
cat <<EOF > api/.env
OIDC_ISSUER_URL=
OIDC_CLIENT_ID=
OIDC_CLIENT_SECRET=
OIDC_REDIRECT_URL=http://localhost:5173/api/callback
EOF
```

The authorization code flow uses PKCE (S256), so `OIDC_CLIENT_SECRET` can be left empty if your identity provider allows public clients.

## Run docker
```bash
docker volume create chase_data
docker run --rm -v chase_data:/data alpine chown -R 101:101 /data
docker run --rm -it -p 8888:8080 -v fit_data:/data chase
```

## Test docker-compose
```bash
curl -X POST http://localhost:8081/screenshot \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'
```

## Start debugging
F5 to start debugging golang

<details>
<summary>Scripts to get started</summary>

Create a script to push multiple hosts at once:
```bash
cat << 'EOF' > create_servers.sh
#!/bin/bash

while IFS= read -r url; do
    if curl -X POST 'http://localhost:8080/api/servers' \
    -H 'Content-Type: application/json' \
    -d "{
        \"url\": \"$url\",
        \"active\": true,
        \"follow_redirect\": true,
        \"expected_status\": 200
    }"; then
        echo -e "\nSuccessfully processed: $url\n"
    else
        echo -e "\nError processing: $url\n" >&2
    fi
done
EOF
```

Then use it like:
```bash
chmod +x create_servers.sh
```

And mass insert domains with EOF:
```bash
cat << EOF | ./create_servers.sh
https://nhn.no
https://github.com/NorskHelsenett
EOF
```

</details>

## Environment Variables

Below are the environment variables used by CHASE. Set these in your `api/.env` file:

| Variable                  | Default Value | Description                                                      |
|--------------------------|---------------|------------------------------------------------------------------|
| CHASE_HOSTNAME            | (empty)       | URL in the `ChaseMonitor/1.0 (+<url>)` User-Agent; point it at a page explaining the scans. Falls back to the GitHub repo. Set on both the API and the screenshot service. |
| CHASE_CONTACT             | (empty)       | Contact email sent as the HTTP `From` header so site operators can reach you. Invalid values are logged and ignored. Set on both the API and the screenshot service (which sends it only on page loads of the target host). |
| SCREENSHOT_SERVICE_URL    | (empty)       | URL for screenshot microservice.                                 |
| MONITORING_INTERVAL       | 5             | Interval (minutes) for server monitoring.                        |
| OIDC_ISSUER_URL           | (empty)       | OIDC issuer URL for authentication.                              |
| OIDC_CLIENT_ID            | (empty)       | OIDC client ID.                                                  |
| OIDC_CLIENT_SECRET        | (empty)       | OIDC client secret.                                              |
| OIDC_REDIRECT_URL         | http://localhost:5173/api/callback | OIDC redirect URI.                      |
| CHASE_SECRET_KEY          | (empty)       | Secret key for API authentication.                               |
| ENV_FILE                  | api/.env      | Path to environment file to load.                                |

> Fill in the values as needed for your deployment. If a variable is not set, defaults will be used where applicable.

## License

Copyright 2024-2026 Norsk helsenett SF. Licensed under the [Apache License, Version 2.0](LICENSE); see [NOTICE](NOTICE) for attribution. The container image ships both files under `/licenses/`.
