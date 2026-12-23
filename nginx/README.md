In Nginx, avoid direct mounts and use tmpfs

1. Clear & Direct (Best of documentation or notes):
Prevent backup files, test configurations, and sensitive files 
in /etc/nginx from being exposed to the container, and mount them as
read-only :ro to avoid accidental modifications

2. Use separate Docker networks for Nginx and the db to isolate internal traffic
go
 -> app-network 
nginx 
 -> app-network
postrsql
 -> db-network


3. Before switching to HTTPS, issue a certificate from a CA and mount it into Nginx,
Also , redirect incoming HTTP traffic to HTTPS using a 301 status

4. ssl_prefer_server_ciphers off; 
=> The Mozilla SSL configuration Generator, widely regarded as a standard for web server
TLS configuration, also adopts *off* default 

Note: When using ssl_prefer_server_ciphers off; the server's ssl_chiphers
list must contain only secure encryption algorithms
because if weak ciphers are mixed into the list, the client could potentially choose them.

