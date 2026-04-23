# Audit Guide 1 — Forum Project

---


## Docker

### Does the project have Dockerfiles?
**YES** — `Dockerfile` at the project root. Multi-stage build: Go builder → Alpine final image (~18.6MB).

### Build the image and run `docker images`. Did all images build as above?

```bash
docker image build -t forum:latest .
docker images
```

**YES** — Image `forum:latest` is created successfully.

### Start the container and run `docker ps -a`. Are the Docker containers running?

```bash
#with redirect 8080 --> 8443 (http-->https)
docker container run -d -p 8080:8080 -p 8443:8443 \
-v $(pwd)/data:/app/data \
   -v $(pwd)/certs:/app/certs:ro \
   --env-file .env \
   --name forum forum:latest

#with out redirect 8080 -->8443
docker container run -d -p 8080:8080 -v $(pwd)/data:/app/data --name forum forum:latest
```
### Are the Docker containers running as above?
**YES** — Container is running with port `0.0.0.0:8080->8080/tcp`.

> **Note:** The `-v $(pwd)/data:/app/data` volume mount is required — without it the container exits immediately because SQLite cannot find the data directory.

### Does the project have no unused objects?
**YES** — Only one image and one container are needed. Clean up with:

```bash
docker container stop forum && docker container rm forum
docker image rm forum:latest
```


