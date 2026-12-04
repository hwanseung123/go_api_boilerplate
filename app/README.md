1. Avoid mounting .env files directly; use a background daemon user account via useradd instaed.

This account has no login shell. Any attempt to log in directly 
as the myapp account-such as over SSH-is blocked at the source
it is used solely to provide a UID/GID when root runs a specific process 
(such as a systemd service or a Docker container)

