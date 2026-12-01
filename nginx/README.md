In Nginx, avoid direct mounts and use tmpfs

1. Clear & Direct (Best of documentation or notes):
Prevent backup files, test configurations, and sensitive files 
in /etc/nginx from being exposed to the container, and mount them as
read-only :ro to avoid accidental modifications

